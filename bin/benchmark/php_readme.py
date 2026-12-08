#!/usr/bin/env python3
"""Publish one complete validated 106-case PHP campaign (3 columns) to README.md.

Input is an archived JSON file containing:
  - core_library: measure.py results for php-pure, php-ffi, php-fficc (each with 14 core + 89 library)
  - diagnostics: 3-process validated results for ArrayIndexing, JsonTypedAst, JsonDecoding

Mirrors the #### Go / #### Rust Stable / WIP table layout:
  - `Stable` holds benchmarks at their general PHP Zend JIT ceiling.
  - `WIP` holds benchmarks with remaining general compiler/FFI optimization headroom.
"""
import argparse
import json
import math
import os
from pathlib import Path
import re
import statistics
import sys

sys.dont_write_bytecode = True
from publish import ROWS, format_number, row_label, section_lines, table_cells, verify
from validate import expected_cases

ROOT = Path(__file__).resolve().parents[2]
COLUMNS = ['php-pure', 'php-ffi', 'php-fficc']
DIAGNOSTIC_MAP = {
    'Array Indexing': ('ArrayIndexing', 'boxed_16384_us'),
    'JSON to Typed AST': ('JsonTypedAst', 'combined'),
    'JSON Decoding': ('JsonDecoding', 'combined'),
}
DIAGNOSTICS = ['Array Indexing', 'JSON to Typed AST', 'JSON Decoding']
WIP_BENCHMARKS = ()
METRICS = ['/', 'μ', 'Q₂', 'Q₄', 'G']
NOTE_PREFIX = '<sub>Phpurs runtime campaign:'


def benchmark_rows(lines):
    result = {}
    order = []
    for line in lines:
        cells = table_cells(line) if line.startswith('| [') else []
        if not cells:
            continue
        label = row_label(cells[0])
        if label in result:
            raise ValueError('Repeated benchmark row: ' + label)
        order.append(label)
        result[label] = cells[0]
    return order, result


def reference_times(original, title, labels):
    found = section_lines(original, title)
    if found is None:
        raise ValueError('Missing reference section: ' + title)
    _, lines = found
    times = {}
    for line in lines:
        if not line.startswith('| ['):
            continue
        cells = table_cells(line)
        label = row_label(cells[0])
        match = re.fullmatch(r'([\d.]+) μs', cells[1])
        if match is None or float(match[1]) <= 0:
            raise ValueError(f'Missing positive published reference: {title}: {label}')
        times[label] = float(match[1])
    missing = [label for label in labels if label not in times]
    if missing:
        raise ValueError(f'Missing reference rows in {title}: {missing}')
    return {label: times[label] for label in labels}


def compute_metrics(values, references):
    ratios = [value / references[label] for label, value in values.items()]
    return dict(zip(METRICS, [
        sum(values.values()) / sum(references[label] for label in values),
        statistics.fmean(ratios),
        statistics.median(ratios),
        max(ratios),
        math.exp(statistics.fmean(math.log(r) for r in ratios)),
    ]))


def row(cells):
    return '| ' + ' | '.join(cells) + ' |'


def verify_library_prefix(key, result, all_cases):
    """Verify a library block covering all or a prefix of expected_cases('wip')."""
    labels = result.get('labels', [])
    if not labels or len(labels) > len(all_cases):
        raise ValueError(f'Invalid library case count for {key}: {len(labels)}')
    prefix = all_cases[:len(labels)]
    expected_labels = [case['label'] for case in prefix]
    expected_values = [str(case['value']) for case in prefix]
    if labels != expected_labels:
        raise ValueError('Incorrect library benchmark labels: ' + key)
    if not result.get('values_validated') or result.get('values') != expected_values:
        raise ValueError('Missing or incorrect library oracles: ' + key)
    samples = result.get('process_runs', [])
    if len(samples) != 3:
        raise ValueError('Expected three processes: ' + key)
    if any(not s.get('values_validated') or s.get('values') != expected_values for s in samples):
        raise ValueError('Invalid per-process library outputs: ' + key)
    if any(s.get('labels') != labels for s in samples):
        raise ValueError('Inconsistent per-process library labels: ' + key)
    if len(result.get('times_us', [])) != len(expected_values):
        raise ValueError('Incomplete library column: ' + key)
    for i, value in enumerate(result['times_us']):
        if not math.isfinite(value) or value <= 0:
            raise ValueError('Invalid library timing: ' + key)
        median = statistics.median(s['times_us'][i] for s in samples)
        if not math.isclose(value, median, rel_tol=1e-12, abs_tol=1e-12):
            raise ValueError('Library cell is not the median of recorded processes: ' + key)


def extract_column_times(archive):
    core_lib = archive['core_library']
    diags = archive['diagnostics']
    all_cases = expected_cases('wip')
    per_col = {}
    measured_sets = []
    for col in COLUMNS:
        entry = core_lib[col]
        verify(col, entry)
        if 'library' not in entry:
            raise ValueError('Missing library section for ' + col)
        verify_library_prefix(col, entry['library'], all_cases)
        times = dict(zip(ROWS, entry['times_us']))
        times.update(zip(entry['library']['labels'], entry['library']['times_us']))
        for label, (suite, field) in DIAGNOSTIC_MAP.items():
            val = diags[suite][col][field]
            if not isinstance(val, (int, float)) or not math.isfinite(val) or val <= 0:
                raise ValueError(f'Invalid diagnostic timing {suite}/{col}/{field}: {val}')
            times[label] = float(val)
        measured_sets.append(set(times))
        per_col[col] = times
    if len({frozenset(s) for s in measured_sets}) != 1:
        raise ValueError('Inconsistent benchmark coverage across PHP columns')
    return per_col


def render(original, archive, archive_link):
    per_col = extract_column_times(archive)
    found = section_lines(original, 'PHP')
    if found is None:
        raise ValueError('Missing PHP section')
    match, lines = found
    existing_order, link_cells = benchmark_rows(lines)
    libraries = [case['label'] for case in expected_cases('wip')]
    all_labels = list(ROWS) + libraries + DIAGNOSTICS
    if len(existing_order) != len(all_labels) or set(existing_order) != set(all_labels):
        raise ValueError(f'Unexpected PHP benchmark inventory ({len(existing_order)} rows)')

    measured_set = set(per_col[COLUMNS[0]])
    wip_set = set(WIP_BENCHMARKS)
    if not wip_set.issubset(all_labels):
        raise ValueError('Unknown WIP benchmarks: ' + str(wip_set - set(all_labels)))
    stable_labels = [label for label in all_labels if label in measured_set and label not in wip_set]
    wip_labels = [label for label in all_labels if label not in measured_set or label in wip_set]

    references = {
        key: reference_times(original, title, all_labels)
        for key, title in [('C', 'C (reference)'), ('JS', 'JavaScript')]
    }

    header = next(i for i, line in enumerate(lines) if line.startswith('PHP Benchmark'))
    prefix = list(lines[:header + 2])
    prefix[header] = prefix[header].replace('[phpurs](https://github.com/0x000000000000000000001/phpurs) (WIP)', '[phpurs](https://github.com/0x000000000000000000001/phpurs)')
    for index in range(len(prefix) - 1, -1, -1):
        if prefix[index].startswith(NOTE_PREFIX):
            del prefix[index:index + (2 if index + 1 < len(prefix) and not prefix[index + 1] else 1)]

    output = list(prefix)

    def emit_rows(labels):
        for label in labels:
            if label not in measured_set:
                output.append(row([link_cells[label], *('—' for _ in COLUMNS)]))
                continue
            output.append(row([link_cells[label], *(format_number(per_col[col][label]) + ' μs' for col in COLUMNS)]))
            for ref_key in ['C', 'JS']:
                ref_val = references[ref_key][label]
                output.append(row([
                    '↳ /' + ref_key,
                    *(format_number(per_col[col][label] / ref_val) + 'x' for col in COLUMNS),
                ]))

    def emit_total(total_label, labels, population_size=None):
        measured = [label for label in labels if label in measured_set]
        if not measured:
            output.append(row([total_label, *('—' for _ in COLUMNS)]))
            for ref_key in ['C', 'JS']:
                for stat in METRICS:
                    metric_label = '↳ ' + ('' if stat == '/' else stat) + '/' + ref_key
                    output.append(row([metric_label, *('—' for _ in COLUMNS)]))
            return
        sub = {col: {label: per_col[col][label] for label in measured} for col in COLUMNS}
        suffix = (
            f' (n={len(measured)}/{population_size})'
            if population_size is not None and len(measured) != population_size
            else ''
        )
        output.append(row([
            total_label,
            *('<strong>' + format_number(sum(sub[col].values()) / 1000.0) + ' ms</strong>' + suffix for col in COLUMNS),
        ]))
        for ref_key in ['C', 'JS']:
            col_metrics = [compute_metrics(sub[col], references[ref_key]) for col in COLUMNS]
            for stat in METRICS:
                metric_label = '↳ ' + ('' if stat == '/' else stat) + '/' + ref_key
                output.append(row([
                    metric_label,
                    *('<strong>' + format_number(m[stat]) + 'x</strong>' for m in col_metrics),
                ]))

    output.append('|  | <div align="center">**Stable**<br>↓</div> |  |  |')
    emit_rows(stable_labels)
    if wip_labels:
        emit_total('**Total Stable**', stable_labels)
        output.append('|  | <div align="center">**WIP**<br>↓</div> |  |  |')
        emit_rows(wip_labels)
        emit_total('**Total WIP**', wip_labels)

    emit_total('**Total**', all_labels, population_size=len(all_labels))

    return original[:match.start(2)] + '\n'.join(output) + '\n' + original[match.end(2):]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--campaign', type=Path, required=True)
    parser.add_argument('--readme', type=Path, default=ROOT / 'README.md')
    args = parser.parse_args()
    archive = json.loads(args.campaign.read_text())
    original = args.readme.read_text()
    archive_link = os.path.relpath(args.campaign.resolve(), args.readme.resolve().parent)
    updated = render(original, archive, archive_link)
    if args.readme.read_text() != original:
        raise RuntimeError('README changed while preparing publication')
    args.readme.write_text(updated)
    measured = len(extract_column_times(archive)[COLUMNS[0]])
    total = len(ROWS) + len(expected_cases('wip')) + len(DIAGNOSTICS)
    print(f'Published PHP table ({measured}/{total} measured: {measured - len(WIP_BENCHMARKS)} Stable + {total - measured + len(WIP_BENCHMARKS)} WIP) across all 3 columns; other sections preserved.')


if __name__ == '__main__':
    main()
