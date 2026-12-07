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
WIP_BENCHMARKS = (
    'string/uncons-countPrefix-1k',
    'string/regex-tokenize-1k',
    'string/regex-replace-fn-500',
    'typeclass/generic-eq-ord-show-2000',
    'exceptions/try-loop-100',
    'parser/combinator-expr-100',
    'map/composite-key-1000',
    'map/union-with-asymmetric-2000',
    'set/ops-1000',
    'transformers/writer-tell-1000',
)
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


def render(original, archive, archive_link):
    per_col = extract_column_times(archive)
    found = section_lines(original, 'PHP')
    if found is None:
        raise ValueError('Missing PHP section')
    match, lines = found
    existing_order, link_cells = benchmark_rows(lines)
    libraries = [case['label'] for case in expected_cases('wip')]
    all_labels = list(ROWS) + libraries + DIAGNOSTICS
    if len(existing_order) != 106 or set(existing_order) != set(all_labels):
        raise ValueError(f'Unexpected PHP benchmark inventory ({len(existing_order)} rows)')

    wip_set = set(WIP_BENCHMARKS)
    if not wip_set.issubset(all_labels):
        raise ValueError('Unknown WIP benchmarks: ' + str(wip_set - set(all_labels)))
    stable_labels = [label for label in all_labels if label not in wip_set]
    wip_labels = [label for label in all_labels if label in wip_set]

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

    php_ver = archive.get('php_version', '').splitlines()[0].split('(')[0].strip() or 'PHP 8.5'
    note = (
        f'{NOTE_PREFIX} median per case of three independent processes on a frozen build '
        f'({php_ver} + OPcache JIT 1255); all 106/106 benchmarks validated '
        f'({len(stable_labels)} Stable + {len(wip_labels)} WIP). '
        f'[Measurements]({archive_link}). `Stable` contains only benchmarks at their general PHP Zend JIT ceiling; '
        'benchmarks with remaining general compiler/FFI optimization headroom stay in `WIP`. '
        '/C and /JS use the matching published README timings (rounded); Q₄ is the maximum ratio.</sub>'
    )
    header_in_prefix = next(i for i, line in enumerate(prefix) if line.startswith('PHP Benchmark'))
    prefix[header_in_prefix:header_in_prefix] = [note, '']
    output = list(prefix)

    def emit_rows(labels):
        for label in labels:
            output.append(row([link_cells[label], *(format_number(per_col[col][label]) + ' μs' for col in COLUMNS)]))
            for ref_key in ['C', 'JS']:
                ref_val = references[ref_key][label]
                output.append(row([
                    '↳ /' + ref_key,
                    *(format_number(per_col[col][label] / ref_val) + 'x' for col in COLUMNS),
                ]))

    def emit_total(total_label, labels):
        sub = {col: {label: per_col[col][label] for label in labels} for col in COLUMNS}
        output.append(row([
            total_label,
            *('<strong>' + format_number(sum(sub[col].values()) / 1000.0) + ' ms</strong>' for col in COLUMNS),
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
    emit_total('**Total Stable**', stable_labels)

    output.append('|  | <div align="center">**WIP**<br>↓</div> |  |  |')
    emit_rows(wip_labels)
    emit_total('**Total WIP**', wip_labels)

    emit_total('**Total**', all_labels)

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
    print(f'Published complete 106/106 PHP table ({106 - len(WIP_BENCHMARKS)} Stable + {len(WIP_BENCHMARKS)} WIP) across all 3 columns; other sections preserved.')


if __name__ == '__main__':
    main()
