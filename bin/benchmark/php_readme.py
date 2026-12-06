#!/usr/bin/env python3
"""Publish one complete validated 106-case PHP campaign (3 columns) to README.md.

Input is an archived JSON file containing:
  - core_library: measure.py results for php-pure, php-ffi, php-fficc (each with 14 core + 89 library)
  - diagnostics: 3-process validated results for ArrayIndexing, JsonTypedAst, JsonDecoding
"""
import argparse
import json
import math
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
METRICS = ['/', 'μ', 'Q₂', 'Q₄', 'G']


def benchmark_rows(lines):
    result = {}
    order = []
    for index, line in enumerate(lines):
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


def extract_column_times(archive):
    core_lib = archive['core_library']
    diags = archive['diagnostics']
    libraries = [case['label'] for case in expected_cases('wip')]
    expected_all = set(ROWS) | set(libraries) | set(DIAGNOSTIC_MAP)
    per_col = {}
    for col in COLUMNS:
        entry = core_lib[col]
        verify(col, entry)
        if 'library' not in entry:
            raise ValueError('Missing library section for ' + col)
        verify(col, entry['library'])
        times = dict(zip(ROWS, entry['times_us']))
        times.update(zip(libraries, entry['library']['times_us']))
        for label, (suite, field) in DIAGNOSTIC_MAP.items():
            val = diags[suite][col][field]
            if not isinstance(val, (int, float)) or not math.isfinite(val) or val <= 0:
                raise ValueError(f'Invalid diagnostic timing {suite}/{col}/{field}: {val}')
            times[label] = float(val)
        if set(times) != expected_all:
            raise ValueError(f'Incomplete benchmark set for {col}')
        per_col[col] = times
    return per_col


def render(original, archive):
    per_col = extract_column_times(archive)
    found = section_lines(original, 'PHP')
    if found is None:
        raise ValueError('Missing PHP section')
    match, lines = found
    order, link_cells = benchmark_rows(lines)
    if len(order) != 106 or set(order) != set(per_col['php-pure']):
        raise ValueError(f'Unexpected PHP benchmark inventory ({len(order)} rows)')

    references = {
        key: reference_times(original, title, order)
        for key, title in [('C', 'C (reference)'), ('JS', 'JavaScript')]
    }

    first = next(i for i, line in enumerate(lines) if line.startswith('| ['))
    output = list(lines[:first])

    for label in order:
        output.append(row([link_cells[label], *(format_number(per_col[col][label]) + ' μs' for col in COLUMNS)]))
        for ref_key in ['C', 'JS']:
            ref_val = references[ref_key][label]
            output.append(row([
                '↳ /' + ref_key,
                *(format_number(per_col[col][label] / ref_val) + 'x' for col in COLUMNS),
            ]))

    output.append(row([
        '**Total**',
        *('<strong>' + format_number(sum(per_col[col].values()) / 1000.0) + ' ms</strong>' for col in COLUMNS),
    ]))
    for ref_key in ['C', 'JS']:
        col_metrics = [compute_metrics(per_col[col], references[ref_key]) for col in COLUMNS]
        for stat in METRICS:
            metric_label = '↳ ' + ('' if stat == '/' else stat) + '/' + ref_key
            output.append(row([
                metric_label,
                *('<strong>' + format_number(m[stat]) + 'x</strong>' for m in col_metrics),
            ]))

    return original[:match.start(2)] + '\n'.join(output) + '\n' + original[match.end(2):]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--campaign', type=Path, required=True)
    parser.add_argument('--readme', type=Path, default=ROOT / 'README.md')
    args = parser.parse_args()
    archive = json.loads(args.campaign.read_text())
    original = args.readme.read_text()
    updated = render(original, archive)
    if args.readme.read_text() != original:
        raise RuntimeError('README changed while preparing publication')
    args.readme.write_text(updated)
    print('Published complete 106/106 PHP table across all 3 columns; other sections preserved.')


if __name__ == '__main__':
    main()
