"""Read per-runtime Stable/WIP benchmark status from README.md and build AppStable."""
from functools import lru_cache
import json
import math
from pathlib import Path
import re
import sys

sys.dont_write_bytecode = True
ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "bin/benchmark"))
from library_suite import library_cases
from validate import CASES, ROW, case_for

SECTION_TITLES = {
    "rust": "Rust",
    "go": "Go",
    "js": "JavaScript",
    "php": "PHP",
}

APP_README_TO_SHORT = {
    "AST Evaluation": "AstTree",
    "Fibonacci": "Fib",
    "List Processing": "ListOps",
    "Tail Call Optimization": "TCO",
    "Deep Record Updates": "Records",
    "Ackermann": "Ackermann",
    "Church Numerals": "Church",
    "Prime Sieve": "Primes",
    "Red-Black Tree": "RBTree",
    "Polymorphism": "Polymorphism",
    "State Monad": "StateMonad",
    "Lazy Evaluation": "LazyEvaluation",
    "Array Processing": "ArrayOps",
    "RowToList": "RowToList",
}

DIAGNOSTIC_README_TO_NAME = {
    "Array Indexing": "ArrayIndexing",
    "JSON to Typed AST": "JsonTypedAst",
    "JSON Decoding": "JsonDecoding",
}


def all_descriptors():
    """Return a dict mapping every README benchmark label to its runner descriptor."""
    descriptors = {}
    for readme_label, short in APP_README_TO_SHORT.items():
        info = case_for(short)
        descriptors[readme_label] = {
            "kind": "app",
            "readme_label": readme_label,
            "module": info["module"],
            "short": short,
            "output_label": info["label"],
            "value": info["value"],
        }
    for case in library_cases():
        descriptors[case["label"]] = {
            "kind": "library",
            "readme_label": case["label"],
            "module": case["module"],
            "prepare": case["prepare"],
            "output_label": case["label"],
            "value": case["value"],
        }
    for readme_label, diag_name in DIAGNOSTIC_README_TO_NAME.items():
        descriptors[readme_label] = {
            "kind": "diagnostic",
            "readme_label": readme_label,
            "diagnostic": diag_name,
        }
    return descriptors


def parse_readme_statuses(runtime, readme_path=None):
    """Parse ordered (readme_label, 'Stable' | 'WIP') pairs for column 1 of runtime's section."""
    if runtime not in SECTION_TITLES:
        raise ValueError(f"Unsupported runtime for Stable/WIP status: {runtime!r}")
    title = SECTION_TITLES[runtime]
    path = Path(readme_path) if readme_path is not None else ROOT / "README.md"
    text = path.read_text()
    match = re.search(r"#### " + re.escape(title) + r"\n(.*?)(?=\n#### |\n### |\n## |\Z)", text, re.S)
    if match is None:
        raise ValueError(f"Missing README section: #### {title}")
    status = "Stable"
    ordered = []
    seen = set()
    for line in match.group(1).splitlines():
        if line.startswith("|  |"):
            cells = [cell.strip() for cell in line.split("|")[1:-1]]
            if len(cells) > 1:
                col1 = cells[1]
                if "**Stable**" in col1 and "Coming soon" not in col1:
                    status = "Stable"
                elif "**WIP**" in col1:
                    status = "WIP"
            continue
        if not line.startswith("| ["):
            continue
        cells = [cell.strip() for cell in line.split("|")[1:-1]]
        label = re.sub(r"^\[([^\]]+)\]\([^)]+\)", r"\1", cells[0])
        if label in seen:
            raise ValueError(f"Repeated benchmark row in #### {title}: {label}")
        seen.add(label)
        ordered.append((label, status))
    descriptors = all_descriptors()
    if seen != set(descriptors):
        diff = sorted(seen ^ set(descriptors))
        raise ValueError(f"Unexpected benchmark inventory in #### {title}: {diff}")
    return ordered


def suite_plan(runtime, include_wip=False, readme_path=None):
    """Return ordered in-process cases and standalone diagnostics for runtime."""
    descriptors = all_descriptors()
    ordered = parse_readme_statuses(runtime, readme_path=readme_path)
    selected = [
        descriptors[label]
        for label, state in ordered
        if include_wip or state == "Stable"
    ]
    app_cases = [item for item in selected if item["kind"] in {"app", "library"}]
    diagnostics = [item["diagnostic"] for item in selected if item["kind"] == "diagnostic"]
    return {
        "runtime": runtime,
        "include_wip": bool(include_wip),
        "app_cases": app_cases,
        "diagnostics": diagnostics,
    }


def generate_app_stable(cases, mode="pure"):
    """Generate a self-contained AppStable PureScript module for the selected cases."""
    if not cases:
        raise ValueError("Cannot generate AppStable with zero benchmark cases")
    if mode not in {"pure", "ffi", "fficc"}:
        raise ValueError(f"Unsupported AppStable mode: {mode!r}")
    suffix = {"pure": "", "ffi": "FFI", "fficc": "FFICheatcode"}[mode]
    lines = [
        "module AppStable where",
        "",
        "import Prelude",
        "import Bench (formatNumber, runBench)",
        "import Data.Foldable (foldl, for_)",
        "import Data.Traversable (traverse)",
        "import Effect (Effect)",
        "import Effect.Console (log)",
    ]
    for index, case in enumerate(cases):
        module_name = case["module"] + suffix
        lines.append(f"import {module_name} as Case{index}")
    lines.extend([
        "",
        "type Prepared = { warmup :: Effect Unit, run :: Effect Number }",
        "",
        "entries :: Array (Effect Prepared)",
        "entries =",
    ])
    for index, case in enumerate(cases):
        prefix = "  [ " if index == 0 else "  , "
        if case["kind"] == "app":
            lines.append(
                f"{prefix}pure {{ warmup: void Case{index}.act, run: runBench Case{index}.describe Case{index}.act }}"
            )
        else:
            lit = json.dumps(case["output_label"])
            lines.append(
                f"{prefix}map (\\act -> {{ warmup: void act, run: runBench (log {lit}) act }}) Case{index}.{case['prepare']}"
            )
    lines.extend([
        "  ]",
        "",
        "main :: Effect Unit",
        "main = do",
        '  log "Preparing benchmark fixtures outside the measured actions..."',
        "  prepared <- traverse identity entries",
        '  log "Global warm-up in progress (this may take a moment)...\\n"',
        "  for_ [1, 2, 3] \\_ ->",
        "    for_ prepared _.warmup",
        '  log "Global warm-up complete. Starting benchmarks...\\n"',
        "  times <- traverse _.run prepared",
        "  let totalMs = foldl (\\acc t -> acc + t / 1000.0) 0.0 times",
        '  log $ "\\n==================================================\\n\\nTotal exec time: " <> formatNumber totalMs <> " ms\\n"',
        "",
    ])
    return "\n".join(lines)


def validate_cases_output(output, cases, mode="pure"):
    """Validate benchmark stdout against an explicit ordered list of case descriptors."""
    rows = ROW.findall(output)
    if (len(rows) != len(cases) or output.count("(Test)") != len(cases)
            or output.count("(Output & Warm-up)") != len(cases)
            or output.count("(Execution time - best of 10)") != len(cases)):
        raise ValueError(f"Expected exactly {len(cases)} complete benchmark rows; found {len(rows)}")
    times, values, labels = [], [], []
    for (label, value, elapsed), case in zip(rows, cases):
        label, value = label.strip(), value.strip()
        if label != case["output_label"]:
            raise ValueError(f"Unexpected benchmark label {label!r}; expected {case['output_label']!r}")
        if value != case["value"]:
            raise ValueError(f"{label} returned {value!r}; expected {case['value']!r}")
        duration = float(elapsed)
        if not math.isfinite(duration) or duration < 0:
            raise ValueError(f"Invalid duration for {label}: {elapsed}")
        labels.append(label)
        values.append(value)
        times.append(duration)
    totals = re.findall(r"Total exec time:\s*(\S+)\s+ms", output)
    if len(totals) != 1:
        raise ValueError("Missing or repeated benchmark total")
    summed = sum(times) / 1000.0
    tolerance = .005 + len(rows) * .005 / 1000 + 1e-8
    total = float(totals[0])
    if not math.isfinite(total) or total < 0 or abs(total - summed) > tolerance:
        raise ValueError(f"Printed total {total} ms differs from row sum {summed} ms")
    return {
        "mode": mode,
        "selection": "stable",
        "labels": labels,
        "values": values,
        "times_us": times,
        "total_ms": total,
        "sum_displayed_lines_ms": summed,
        "values_validated": True,
        "oracle": "stable",
        "timer_unit": "microseconds",
    }
