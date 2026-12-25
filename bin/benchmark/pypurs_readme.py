#!/usr/bin/env python3
"""Publish one complete validated 153-case Python campaign (3 columns) to README.md.

Input is an archived JSON file containing:
  - suite: measure.py results for pypurs-pure, pypurs-ffi, and pypurs-fficc (150 flat cases each)
  - diagnostics: 3-process validated results for ArrayIndexing, JsonTypedAst, JsonDecoding

Mirrors php_readme.py / #### Go / #### Rust Stable / WIP table layout:
  - `Stable` holds all 151 stabilized benchmarks (148 in-process + 3 diagnostics).
  - `WIP` holds `array/record-pipeline` and `crypto/sha3-256` (all 3 columns measured).
  - Total covers all 153/153 benchmarks across all 3 columns with zero empty cells.
"""
import argparse
import json
import math
from pathlib import Path
import re
import statistics
import sys

sys.dont_write_bytecode = True
from publish import format_number, row_label, section_lines, table_cells, verify
from status_suite import all_cases

ROOT = Path(__file__).resolve().parents[2]
COLUMNS = ["pypurs-pure", "pypurs-ffi", "pypurs-fficc"]
DIAGNOSTIC_MAP = {
    "Array Indexing": ("ArrayIndexing", "boxed_16384_us"),
    "JSON to Typed AST": ("JsonTypedAst", "combined_us"),
    "JSON Decoding": ("JsonDecoding", "combined_us"),
}
DIAGNOSTICS = ["Array Indexing", "JSON to Typed AST", "JSON Decoding"]
WIP_BENCHMARKS = ("array/record-pipeline", "crypto/sha3-256")
METRICS = ["/", "μ", "Q₂", "Q₄", "G"]


def benchmark_rows(lines):
    result = {}
    order = []
    for line in lines:
        cells = table_cells(line) if line.startswith("| [") else []
        if not cells:
            continue
        label = row_label(cells[0])
        if label in result:
            raise ValueError("Repeated benchmark row: " + label)
        order.append(label)
        result[label] = cells[0]
    return order, result


def reference_times(original, title, labels, allow_missing=False):
    found = section_lines(original, title)
    if found is None:
        raise ValueError("Missing reference section: " + title)
    _, lines = found
    times = {}
    for line in lines:
        if not line.startswith("| ["):
            continue
        cells = table_cells(line)
        label = row_label(cells[0])
        match = re.fullmatch(r"([\d.]+) μs", cells[1])
        if match is not None and float(match[1]) > 0:
            times[label] = float(match[1])
    missing = [label for label in labels if label not in times]
    if missing and not allow_missing:
        raise ValueError(f"Missing reference rows in {title}: {missing}")
    return {label: times[label] for label in labels if label in times}


def compute_metrics(values, references):
    matched = {label: val for label, val in values.items() if label in references}
    if not matched:
        return None
    ratios = [value / references[label] for label, value in matched.items()]
    return dict(
        zip(
            METRICS,
            [
                sum(matched.values()) / sum(references[label] for label in matched),
                statistics.fmean(ratios),
                statistics.median(ratios),
                max(ratios),
                math.exp(statistics.fmean(math.log(r) for r in ratios)),
            ],
        )
    )


def row(cells):
    return "| " + " | ".join(cells) + " |"


def extract_column_times(archive):
    suite_map = archive["suite"]
    diags = archive["diagnostics"]
    in_process_cases = all_cases()
    cases_by_label = {case["label"]: case for case in in_process_cases}
    per_col = {}
    for col in COLUMNS:
        entry = suite_map[col]
        labels = entry.get("labels", [])
        unknown = [label for label in labels if label not in cases_by_label]
        if unknown:
            raise ValueError(f"{col} measures unknown benchmarks: {unknown[:5]}")
        expected_subset = [cases_by_label[label] for label in labels]
        verify(col, entry, cases=expected_subset)
        times = dict(zip(entry["labels"], entry["times_us"]))
        for label, (suite, field) in DIAGNOSTIC_MAP.items():
            val = diags[suite][col][field]
            if not isinstance(val, (int, float)) or not math.isfinite(val) or val <= 0:
                raise ValueError(f"Invalid diagnostic timing {suite}/{col}/{field}: {val}")
            times[label] = float(val)
        per_col[col] = times
    return per_col


def render(original, archive):
    per_col = extract_column_times(archive)
    found = section_lines(original, "Python")
    if found is None:
        raise ValueError("Missing Python section")
    match, lines = found
    existing_order, link_cells = benchmark_rows(lines)
    all_labels = [case["label"] for case in all_cases()] + DIAGNOSTICS
    if len(existing_order) != len(all_labels) or set(existing_order) != set(all_labels):
        raise ValueError(f"Unexpected Python benchmark inventory ({len(existing_order)} rows)")

    wip_set = set(WIP_BENCHMARKS)
    stable_labels = [label for label in all_labels if label not in wip_set]
    wip_labels = [label for label in all_labels if label in wip_set]

    references = {
        "C": reference_times(original, "C (reference)", all_labels, allow_missing=False),
        "JS": reference_times(original, "JavaScript", all_labels, allow_missing=True),
    }

    header = next(i for i, line in enumerate(lines) if line.startswith("Python Benchmark"))
    table_end = header + 2
    while table_end < len(lines) and "|" in lines[table_end] and lines[table_end].strip():
        table_end += 1
    suffix = list(lines[table_end:])
    prefix = list(lines[: header + 2])
    output = list(prefix)

    def emit_rows(labels):
        for label in labels:
            output.append(
                row(
                    [
                        link_cells[label],
                        *(
                            format_number(per_col[col][label]) + " μs"
                            if label in per_col[col]
                            else "-"
                            for col in COLUMNS
                        ),
                    ]
                )
            )
            for ref_key in ["C", "JS"]:
                ref_val = references[ref_key].get(label)
                output.append(
                    row(
                        [
                            "↳ /" + ref_key,
                            *(
                                format_number(per_col[col][label] / ref_val) + "x"
                                if ref_val is not None and label in per_col[col]
                                else "-"
                                for col in COLUMNS
                            ),
                        ]
                    )
                )

    def emit_total(total_label, labels, population_size=None):
        sub = {
            col: {label: per_col[col][label] for label in labels if label in per_col[col]}
            for col in COLUMNS
        }
        total_cells = []
        for col in COLUMNS:
            if not sub[col]:
                total_cells.append("-")
                continue
            cov = (
                f" (n={len(sub[col])}/{population_size})"
                if population_size is not None and len(sub[col]) != population_size
                else ""
            )
            total_cells.append(
                "<strong>" + format_number(sum(sub[col].values()) / 1000.0) + " ms</strong>" + cov
            )
        output.append(row([total_label, *total_cells]))
        for ref_key in ["C", "JS"]:
            col_metrics = [
                compute_metrics(sub[col], references[ref_key]) if sub[col] else None
                for col in COLUMNS
            ]
            for stat in METRICS:
                metric_label = "↳ " + ("" if stat == "/" else stat) + "/" + ref_key
                output.append(
                    row(
                        [
                            metric_label,
                            *(
                                "<strong>" + format_number(m[stat]) + "x</strong>"
                                if m is not None
                                else "-"
                                for m in col_metrics
                            ),
                        ]
                    )
                )

    output.append('|  | <div align="center">**Stable**<br>↓</div> |  |  |')
    emit_rows(stable_labels)
    emit_total("**Total Stable**", stable_labels)
    output.append('|  | <div align="center">**WIP**<br>↓</div> |  |  |')
    emit_rows(wip_labels)
    emit_total("**Total WIP**", wip_labels)
    emit_total("**Total**", all_labels, population_size=len(all_labels))
    output.extend(suffix)

    return original[: match.start(2)] + "\n".join(output) + "\n" + original[match.end(2) :]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--campaign", type=Path, required=True)
    parser.add_argument("--readme", type=Path, default=ROOT / "README.md")
    args = parser.parse_args()
    archive = json.loads(args.campaign.read_text())
    original = args.readme.read_text()
    updated = render(original, archive)
    args.readme.write_text(updated)
    per_col = extract_column_times(archive)
    print(
        f"Published Python table: pure={len(per_col['pypurs-pure'])}/153, "
        f"ffi={len(per_col['pypurs-ffi'])}/153, fficc={len(per_col['pypurs-fficc'])}/153."
    )


if __name__ == "__main__":
    main()
