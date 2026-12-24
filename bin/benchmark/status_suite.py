"""Single flat benchmark inventory, README Stable/WIP planner, and PureScript entrypoint generator."""
from functools import lru_cache
import hashlib
import json
import math
from pathlib import Path
import re
import shutil
import sys

sys.dont_write_bytecode = True
ROOT = Path(__file__).resolve().parents[2]
SOURCE_ROOT = ROOT / "src"
COMMON_ROOT = SOURCE_ROOT / "common"
CORE_ROOT = SOURCE_ROOT / "core"
EXTENDED_ROOT = SOURCE_ROOT / "extended"
SCALING_ROOT = SOURCE_ROOT / "scaling"
MANIFEST = ROOT / "bin/benchmark/cases.json"

SECTION_TITLES = {
    "go": "Go",
    "rust": "Rust",
    "js": "JavaScript",
    "php": "PHP",
    "pypurs": "Python",
    "sharp": "F#/C#",
    "java": "Java",
}

FOREIGN_EXTENSIONS = {
    "go": ".go",
    "rust": ".rs",
    "js": ".js",
    "es": ".js",
    "php": ".php",
    "pypurs": ".py",
    "sharp": ".fs",
    "java": ".java",
    "cpp": ".cc",
    "scm": ".ss",
    "erl": ".erl",
}

MODE_SUFFIXES = {
    "pure": "",
    "ffi": "FFI",
    "fficc": "FFICheatcode",
}

DIAGNOSTIC_README_TO_NAME = {
    "Array Indexing": "ArrayIndexing",
    "JSON to Typed AST": "JsonTypedAst",
    "JSON Decoding": "JsonDecoding",
}

SEPARATE_DIAGNOSTICS = ("JsonTypedAst", "JsonDecoding")

SUITE_DEPENDENCIES = (
    "foldable-traversable", "refs", "enums", "tailrec",
    "exceptions", "foreign-object", "functions", "integers", "lazy",
    "lists", "numbers", "ordered-collections", "record", "tuples", "unfoldable",
    "transformers", "identity", "newtype", "nonempty", "control",
)

ROW = re.compile(
    r"\(Test\)\s*\n\s*([^\n]+)\s*\n\s*\(Output & Warm-up\)\s*\n"
    r"(.*?)\(Execution time - best of 10\)\s*\n\s*(\S+)\s+μs",
    re.S,
)


def _load_cases_uncached(manifest_path):
    raw = json.loads(Path(manifest_path).read_text())
    if not isinstance(raw, list) or not raw:
        raise ValueError("cases.json must contain a nonempty list")
    cases = []
    seen_modules = set()
    seen_labels = set()
    for entry in raw:
        if not isinstance(entry, dict):
            raise ValueError("Each benchmark case in cases.json must be an object")
        module = entry.get("module", "")
        prepare = entry.get("prepare", "")
        label = entry.get("label", "")
        expected = entry.get("expected")
        if not isinstance(module, str) or not re.fullmatch(r"Test\.[A-Z][A-Za-z0-9_]*", module):
            raise ValueError(f"Invalid benchmark module: {module!r}")
        if module in seen_modules:
            raise ValueError(f"Repeated benchmark module: {module!r}")
        if not isinstance(prepare, str) or not re.fullmatch(r"[a-z][A-Za-z0-9_]*", prepare):
            raise ValueError(f"Invalid preparation function for {module}: {prepare!r}")
        if (not isinstance(label, str) or not label or label.strip() != label
                or "\n" in label or label in seen_labels):
            raise ValueError(f"Missing, repeated or invalid benchmark label: {label!r}")
        if type(expected) is not int or not -(2 ** 31) <= expected < 2 ** 31:
            raise ValueError(f"Benchmark oracle must be a signed 32-bit integer: {label}")
        seen_modules.add(module)
        seen_labels.add(label)
        short = module.removeprefix("Test.")
        cases.append({
            "module": module,
            "short": short,
            "prepare": prepare,
            "label": label,
            "expected": expected,
            "value": str(expected),
        })
    return cases


@lru_cache(maxsize=4)
def _cached_cases(manifest_str):
    return tuple(_load_cases_uncached(manifest_str))


def all_cases(manifest_path=None):
    """Return a fresh list of all flat in-process benchmark descriptors from cases.json."""
    path = Path(manifest_path).resolve() if manifest_path is not None else MANIFEST.resolve()
    return [dict(case) for case in _cached_cases(str(path))]


def all_descriptors(manifest_path=None):
    """Return a dict mapping every README benchmark label (in-process + diagnostics) to its descriptor."""
    descriptors = {}
    for case in all_cases(manifest_path=manifest_path):
        descriptors[case["label"]] = {**case, "is_diagnostic": False}
    for readme_label, diag_name in DIAGNOSTIC_README_TO_NAME.items():
        descriptors[readme_label] = {
            "is_diagnostic": True,
            "label": readme_label,
            "diagnostic": diag_name,
        }
    return descriptors


def case_for(module, expected=None, manifest_path=None):
    """Resolve any in-process benchmark (pure, FFI, or FFICheatcode) or custom --test module."""
    name = module.removeprefix("Test.")
    base = name.removesuffix("FFICheatcode").removesuffix("FFI")
    by_short = {case["short"]: case for case in all_cases(manifest_path=manifest_path)}
    known = by_short.get(base)
    if known is not None:
        return {
            "module": "Test." + name,
            "short": base,
            "prepare": known["prepare"],
            "label": known["label"],
            "expected": known["expected"] if expected is None else expected,
            "value": known["value"] if expected is None else str(expected),
        }
    if expected is None:
        raise ValueError(f"No oracle for {module}; supply --expected VALUE for a custom --test")
    source = CORE_ROOT / "Test" / base.replace(".", "/") / (name.rsplit(".", 1)[-1] + ".purs")
    if not source.is_file():
        raise ValueError(f"Missing source for {module}: {source}")
    return {
        "module": "Test." + name,
        "short": base,
        "prepare": "prepare",
        "label": name,
        "expected": expected,
        "value": str(expected),
    }


def workspace_source_path(relative_path):
    """Map a repo-relative src/{common,core,extended}/... path to an isolated workspace src/... path."""
    rel = Path(relative_path)
    if len(rel.parts) >= 2 and rel.parts[0] == "src" and rel.parts[1] in ("common", "core", "extended"):
        return str(Path("src", *rel.parts[2:]))
    return str(rel)


def is_separate_diagnostic_source(relative_path):
    """Return True for standalone diagnostic modules managed in dedicated workspaces."""
    rel = Path(relative_path)
    parts = rel.parts[1:] if rel.parts[:1] == ("core",) else rel.parts
    if len(parts) >= 2 and parts[0] == "Test" and parts[1] in SEPARATE_DIAGNOSTICS:
        return True
    return any(rel.stem == name and parts[:1] == ("Test",) for name in SEPARATE_DIAGNOSTICS)


def has_foreign_source(short, runtime, mode, source_root=None):
    """Check whether runtime has a foreign source file for short in the requested mode."""
    if mode == "pure":
        return True
    if mode not in MODE_SUFFIXES:
        raise ValueError(f"Unsupported benchmark mode: {mode!r}")
    ext = FOREIGN_EXTENSIONS.get(runtime)
    if ext is None:
        raise ValueError(f"No foreign extension configured for runtime: {runtime!r}")
    root = Path(source_root) if source_root is not None else CORE_ROOT
    if (root / "core" / "Test").is_dir():
        root = root / "core"
    suffix = MODE_SUFFIXES[mode]
    return (root / "Test" / short / f"{short}{suffix}{ext}").is_file()


def filter_cases_for_mode(cases, runtime, mode="pure", source_root=None):
    """Keep cases supported by runtime in mode, suffixing their module name for FFI modes."""
    if mode not in MODE_SUFFIXES:
        raise ValueError(f"Unsupported benchmark mode: {mode!r}")
    suffix = MODE_SUFFIXES[mode]
    selected = []
    for case in cases:
        if has_foreign_source(case["short"], runtime, mode, source_root=source_root):
            entry = dict(case)
            base_module = entry["module"].removesuffix("FFICheatcode").removesuffix("FFI")
            entry["module"] = base_module + suffix
            selected.append(entry)
    return selected


def parse_readme_statuses(runtime, readme_path=None, manifest_path=None):
    """Parse ordered (label, 'Stable' | 'WIP') pairs for column 1 of runtime's README section."""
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
                if "**WIP library**" in col1 or "**Backlog**" in col1:
                    raise ValueError(f"Legacy status banner in #### {title}: {col1}")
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
    descriptors = all_descriptors(manifest_path=manifest_path)
    if seen != set(descriptors):
        diff = sorted(seen ^ set(descriptors))
        raise ValueError(f"Unexpected benchmark inventory in #### {title}: {diff}")
    return ordered


def entry_module_name(include_wip=False):
    """Return the generated PureScript entrypoint module name for the selection."""
    return "AppWip" if include_wip else "AppStable"


def suite_plan(runtime, include_wip=False, mode="pure", readme_path=None,
               manifest_path=None, source_root=None):
    """Return the ordered Stable or Stable+WIP plan (in-process cases + diagnostics) for runtime."""
    if mode not in MODE_SUFFIXES:
        raise ValueError(f"Unsupported benchmark mode: {mode!r}")
    descriptors = all_descriptors(manifest_path=manifest_path)
    ordered = parse_readme_statuses(runtime, readme_path=readme_path, manifest_path=manifest_path)
    selected = [
        descriptors[label]
        for label, state in ordered
        if include_wip or state == "Stable"
    ]
    raw_cases = [item for item in selected if not item["is_diagnostic"]]
    filtered_cases = filter_cases_for_mode(raw_cases, runtime, mode=mode, source_root=source_root)
    diagnostics = [item["diagnostic"] for item in selected if item["is_diagnostic"]]
    return {
        "runtime": runtime,
        "include_wip": bool(include_wip),
        "selection": "wip-included" if include_wip else "stable",
        "entry": entry_module_name(include_wip),
        "mode": mode,
        "cases": filtered_cases,
        "total_in_process": len(raw_cases),
        "diagnostics": diagnostics,
    }


def generate_suite_module(cases, module_name="AppStable", mode="pure"):
    """Generate a self-contained PureScript benchmark entrypoint for the selected cases."""
    if not cases:
        raise ValueError(f"Cannot generate {module_name} with zero benchmark cases")
    if mode not in MODE_SUFFIXES:
        raise ValueError(f"Unsupported suite mode: {mode!r}")
    suffix = MODE_SUFFIXES[mode]
    lines = [
        f"module {module_name} where",
        "",
        "import Prelude",
        "import Bench (formatNumber, runBench)",
        "import Data.Foldable (foldl, for_)",
        "import Data.Traversable (traverse)",
        "import Effect (Effect)",
        "import Effect.Console (log)",
    ]
    for index, case in enumerate(cases):
        base = case["module"].removesuffix("FFICheatcode").removesuffix("FFI")
        lines.append(f"import {base}{suffix} as Case{index}")
    lines.extend([
        "",
        "type Prepared = { warmup :: Effect Unit, run :: Effect Number }",
        "",
        "entries :: Array (Effect Prepared)",
        "entries =",
    ])
    for index, case in enumerate(cases):
        prefix = "  [ " if index == 0 else "  , "
        lit = json.dumps(case["label"])
        prepare = case.get("prepare", "prepare")
        lines.append(
            f"{prefix}map (\\act -> {{ warmup: void act, run: runBench (log {lit}) act }}) Case{index}.{prepare}"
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


def generate_single_test_module(case, module_name="AppX"):
    """Generate a single-benchmark entrypoint module using the uniform prepare API."""
    lit = json.dumps(case["label"])
    prepare = case.get("prepare", "prepare")
    return "\n".join([
        f"module {module_name} where",
        "",
        "import Prelude",
        "import Bench (runBench)",
        "import Effect (Effect)",
        "import Effect.Console (log)",
        f"import {case['module']} as Case",
        "",
        "main :: Effect Unit",
        "main = do",
        f"  act <- Case.{prepare}",
        f"  void $ runBench (log {lit}) act",
        "",
    ])


def copy_suite_sources(destination, source_root=None, suffixes=None):
    """Copy common + core benchmark sources into destination, excluding separate JSON diagnostics."""
    src = Path(source_root) if source_root is not None else SOURCE_ROOT
    dest = Path(destination)
    if (src / "common").is_dir() or (src / "core").is_dir():
        roots = [(src / "common", False), (src / "core", True)]
    else:
        roots = [(src, True)]
    for subroot, filter_diag in roots:
        if not subroot.is_dir():
            continue
        for path in sorted(subroot.rglob("*")):
            if not path.is_file():
                continue
            if suffixes is not None and path.suffix not in suffixes:
                continue
            relative = path.relative_to(subroot)
            if filter_diag and is_separate_diagnostic_source(relative):
                continue
            target = dest / relative
            target.parent.mkdir(parents=True, exist_ok=True)
            shutil.copy2(path, target)


def suite_config(config):
    """Add direct suite dependencies to a private workspace's existing Spago YAML text."""
    match = re.search(r"(?m)^  dependencies:\n((?:    - [^\n]+\n)*)", config)
    if match is None:
        raise ValueError("Cannot find package dependencies in the backend configuration")
    existing = set(re.findall(r"(?m)^    - ([^\n]+)$", match[1]))
    additions = "".join(f"    - {name}\n" for name in SUITE_DEPENDENCIES if name not in existing)
    return config[:match.end()] + additions + config[match.end():]


def suite_source_hashes(suffixes=(".purs",), root=None, include_extended=True, include_srx=None):
    """Return sha256 digests for all non-diagnostic Core + Extended benchmark sources matching suffixes."""
    if include_srx is not None:
        include_extended = include_srx
    base_root = Path(root) if root is not None else ROOT
    result = {}
    if (base_root / "src/common").is_dir() or (base_root / "src/core").is_dir():
        folders = [("src/common", False), ("src/core", True)]
        if include_extended:
            folders.append(("src/extended", False))
    else:
        folders = [("src", True)]
        if include_extended:
            folders.append(("srx", False))
    for folder, filter_diag in folders:
        folder_path = base_root / folder
        if not folder_path.is_dir():
            continue
        for path in sorted(folder_path.rglob("*")):
            if not path.is_file() or path.suffix not in suffixes:
                continue
            if filter_diag and is_separate_diagnostic_source(path.relative_to(folder_path)):
                continue
            result[str(path.relative_to(base_root))] = hashlib.sha256(path.read_bytes()).hexdigest()
    return result


def validate_cases_output(output, cases, mode="pure", selection="stable", require_total=True):
    """Validate flat benchmark stdout against an explicit ordered list of case descriptors."""
    rows = ROW.findall(output)
    if (len(rows) != len(cases) or output.count("(Test)") != len(cases)
            or output.count("(Output & Warm-up)") != len(cases)
            or output.count("(Execution time - best of 10)") != len(cases)):
        raise ValueError(f"Expected exactly {len(cases)} complete benchmark rows; found {len(rows)}")
    times, values, labels = [], [], []
    for (label, value, elapsed), case in zip(rows, cases):
        label, value = label.strip(), value.strip()
        if label != case["label"]:
            raise ValueError(f"Unexpected benchmark label {label!r}; expected {case['label']!r}")
        if case["value"] is not None and value != str(case["value"]):
            raise ValueError(f"{label} returned {value!r}; expected {case['value']!r}")
        duration = float(elapsed)
        if not math.isfinite(duration) or duration < 0:
            raise ValueError(f"Invalid duration for {label}: {elapsed}")
        if duration < case.get("minimum_us", 0):
            raise ValueError(f"{label} completed in {duration} μs; expected the 10 ms timer to elapse")
        labels.append(label)
        values.append(value)
        times.append(duration)
    totals = re.findall(r"Total exec time:\s*(\S+)\s+ms", output)
    if len(totals) != (1 if require_total else 0):
        raise ValueError("Missing or repeated benchmark total")
    summed = sum(times) / 1000.0
    tolerance = .005 + len(rows) * .005 / 1000 + 1e-8
    total = float(totals[0]) if totals else None
    if total is not None and (not math.isfinite(total) or total < 0 or abs(total - summed) > tolerance):
        raise ValueError(f"Printed total {total} ms differs from row sum {summed} ms")
    oracle = "extended" if mode == "x" else "single" if mode == "test" else selection
    return {
        "mode": mode,
        "selection": selection,
        "labels": labels,
        "values": values,
        "times_us": times,
        "total_ms": total,
        "sum_displayed_lines_ms": summed,
        "values_validated": True,
        "oracle": oracle,
        "timer_unit": "microseconds",
    }
