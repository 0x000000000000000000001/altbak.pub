#!/usr/bin/env python3
"""Validate flat benchmark results and timings, forwarding stdin unchanged."""
import argparse
import json
from pathlib import Path
import re
import runpy
import sys

sys.dont_write_bytecode = True
ROOT = Path(__file__).resolve().parents[2]
_BENCH_DIR = str(ROOT / "bin/benchmark")
if _BENCH_DIR not in sys.path:
    sys.path.insert(0, _BENCH_DIR)

from status_suite import (
    ROW,
    SECTION_TITLES,
    all_cases,
    case_for,
    filter_cases_for_mode,
    suite_plan,
    validate_cases_output,
)

EXTENDED_CASES = [
    {"module": "Test.FileOps", "label": "File I/O (10k writes/reads):", "value": "10000"},
    {"module": "Test.STArray", "label": "STArray Operations:", "value": "10"},
    {"module": "Test.StringOps", "label": "String Operations (1k Regex/Split):", "value": "2000"},
    # Timer APIs can round a 10 ms deadline to their millisecond clock tick.
    # Allow one tick, while rejecting a no-op delay with the correct text output.
    {"module": "Test.AffOperations", "label": "Aff Operations (Asynchronous Delays)",
     "value": "10", "minimum_us": 9000.0},
    {"module": "Test.Parallelism", "label": "Parallelism (10 x Fib 42)",
     "value": "Checksum: 679142946"},
]


def expected_cases(mode="pure", test=None, expected=None, runtime=None, include_wip=False):
    if mode == "test":
        if not test or not re.fullmatch(r"(?:Test\.)?[A-Z][A-Za-z0-9_.]*", test):
            raise ValueError("--mode test requires a valid --test MODULE")
        return [case_for(test, expected)]
    if expected is not None or test:
        raise ValueError("--test and --expected require --mode test")
    if mode == "x":
        return [dict(case) for case in EXTENDED_CASES]
    if mode not in {"pure", "ffi", "fficc"}:
        raise ValueError(f"Unknown benchmark mode {mode}")
    if runtime is not None:
        return suite_plan(runtime, include_wip=include_wip, mode=mode)["cases"]
    suffix = {"pure": "", "ffi": "FFI", "fficc": "FFICheatcode"}[mode]
    result = []
    for case in all_cases():
        entry = dict(case)
        entry["module"] = entry["module"] + suffix
        result.append(entry)
    return result


def validate_output(output, mode="pure", test=None, expected=None,
                    runtime=None, include_wip=False, cases=None, selection=None):
    if mode not in {"pure", "ffi", "fficc", "test", "x"}:
        raise ValueError(f"Unknown benchmark mode {mode}")
    selected_cases = cases if cases is not None else expected_cases(
        mode, test=test, expected=expected, runtime=runtime, include_wip=include_wip
    )
    if selection is None:
        if mode == "test":
            selection = "test"
        elif mode == "x":
            selection = "extended"
        elif runtime is not None:
            selection = "wip-included" if include_wip else "stable"
        else:
            selection = "all"
    return validate_cases_output(
        output,
        selected_cases,
        mode=mode,
        selection=selection,
        require_total=(mode != "test"),
    )


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--mode", choices=["pure", "ffi", "fficc", "test", "x"], default="pure")
    parser.add_argument("--runtime", choices=sorted(SECTION_TITLES))
    parser.add_argument("--wip-included", action="store_true")
    parser.add_argument("--test")
    parser.add_argument("--expected")
    parser.add_argument("--input", type=Path, help="read an existing log instead of stdin")
    parser.add_argument("--output", type=Path, help="write validated results as JSON")
    args = parser.parse_args()
    chunks = []
    source = args.input.open() if args.input else sys.stdin
    try:
        for line in source:
            chunks.append(line)
            print(line, end="", flush=True)
        result = validate_output(
            "".join(chunks),
            mode=args.mode,
            test=args.test,
            expected=args.expected,
            runtime=args.runtime,
            include_wip=args.wip_included,
        )
        if args.output:
            args.output.parent.mkdir(parents=True, exist_ok=True)
            args.output.write_text(json.dumps(result, indent=2) + "\n")
        message = f"{len(result['values'])} expected {result['oracle']} results and timings verified"
        print("Benchmark validation: " + message, file=sys.stderr)
    except (ValueError, OSError) as error:
        print("Benchmark validation failed: " + str(error), file=sys.stderr)
        return 1
    finally:
        if args.input:
            source.close()
    return 0


if __name__ == "__main__":
    sys.exit(main())
