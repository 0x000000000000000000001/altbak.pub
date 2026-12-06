#!/usr/bin/env python3
"""Publish one validated Purust 106-benchmark campaign into README.md #### Rust.

Input is a JSON archive containing:
- `core_and_library`: measure.aggregate result (14 core + 89 WIP library = 103 cases)
- `diagnostics`: dict mapping `Array Indexing`, `JSON to Typed AST`, `JSON Decoding`
  to validated float microsecond medians (3 cases)

Mirrors the #### Go Stable / WIP table layout:
- `Stable` holds only benchmarks with no remaining general optimization headroom.
- `WIP` holds all remaining benchmarks.
- Partial-coverage trailing columns (sharpurs -> Fable -> Rust, F# -> Fable -> Rust,
  Rust FFI (FP), Rust FFI (imp.)) keep all their measured values untouched and compute
  matched subtotals (`n=k/m`) over their measured rows in each group.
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
DIAGNOSTICS = ['Array Indexing', 'JSON to Typed AST', 'JSON Decoding']
STABLE_BENCHMARKS = (
    'Fibonacci',
    'Ackermann',
    'Red-Black Tree',
    'array/sortWith-records-2000',
    'int/bits-hash-10000',
    'number/math-chain-10000',
    'pure/mutual-rec-1000',
    'JSON to Typed AST',
)
METRICS = ['/', 'μ', 'Q₂', 'Q₄', 'G']
NOTE_PREFIX = '<sub>Purust runtime campaign:'


def benchmark_rows(lines):
    result = {}
    for index, line in enumerate(lines):
        cells = table_cells(line) if line.startswith('| [') else []
        if not cells:
            continue
        label = row_label(cells[0])
        if label in result:
            raise ValueError('Repeated benchmark row: ' + label)
        ratios = {}
        end = index + 1
        while end < len(lines) and lines[end].startswith('| ↳ '):
            metric = table_cells(lines[end])
            ratios[metric[0]] = metric[1:]
            end += 1
        result[label] = (cells, ratios)
    return result


def parse_us_cell(cell):
    match = re.fullmatch(r'([\d.]+) μs', cell.strip())
    if match is None:
        return None
    value = float(match[1])
    return value if value > 0 else None


def reference_times(original, title, labels):
    found = section_lines(original, title)
    if found is None:
        raise ValueError('Missing reference section: ' + title)
    rows = benchmark_rows(found[1])
    result = {}
    for label in labels:
        value = parse_us_cell(rows[label][0][1])
        if value is None:
            raise ValueError('Missing positive published reference: ' + title + ': ' + label)
        result[label] = value
    return result


def metrics(values, references):
    ratios = [value / references[label] for label, value in values.items()]
    return dict(zip(METRICS, [
        sum(values.values()) / sum(references[label] for label in values),
        statistics.fmean(ratios),
        statistics.median(ratios),
        max(ratios),
        math.exp(statistics.fmean(math.log(value) for value in ratios)),
    ]))


def row(cells):
    return '| ' + ' | '.join(cells) + ' |'


def original_total(lines, label):
    index = next(i for i, line in enumerate(lines) if line.startswith('| ' + label + ' |'))
    cells = table_cells(lines[index])
    ratios = {}
    for line in lines[index + 1:]:
        if not line.startswith('| ↳ '):
            break
        metric = table_cells(line)
        ratios[metric[0]] = metric[1:]
    return cells, ratios


def render(original, result, diagnostics, archive_link):
    verify('rust-pure', result)
    if result['mode'] != 'pure' or 'library' not in result:
        raise ValueError('Expected a complete pure campaign with the library section')
    verify('rust-pure', result['library'])
    if result['library']['mode'] != 'wip':
        raise ValueError('Expected WIP library measurements')
    libraries = [case['label'] for case in expected_cases('wip')]
    for diag in DIAGNOSTICS:
        if diag not in diagnostics or float(diagnostics[diag]) <= 0:
            raise ValueError('Missing positive diagnostic timing: ' + diag)
    all_labels = ROWS + libraries + DIAGNOSTICS
    stable_set = set(STABLE_BENCHMARKS)
    if not stable_set.issubset(all_labels):
        raise ValueError('Unknown Stable benchmarks: ' + str(stable_set - set(all_labels)))
    stable_labels = [label for label in all_labels if label in stable_set]
    wip_labels = [label for label in all_labels if label not in stable_set]

    times = dict(zip(ROWS, result['times_us']))
    times.update(zip(libraries, result['library']['times_us']))
    for diag in DIAGNOSTICS:
        times[diag] = float(diagnostics[diag])

    references = {key: reference_times(original, title, all_labels)
                  for key, title in [('C', 'C (reference)'), ('JS', 'JavaScript')]}

    found = section_lines(original, 'Rust')
    if found is None:
        raise ValueError('Missing Rust section')
    match, lines = found
    existing = benchmark_rows(lines)
    if set(existing) != set(all_labels):
        raise ValueError(f'Unexpected Rust benchmark inventory: diff={set(existing) ^ set(all_labels)}')
    if any(len(cells) != 6 for cells, _ in existing.values()):
        raise ValueError('Expected five Rust value columns (6 cells per row)')

    all_total = original_total(lines, '**Total**')
    header = next(i for i, line in enumerate(lines) if line.startswith('Rust Benchmark'))
    prefix = list(lines[:header + 2])
    for index in range(len(prefix) - 1, -1, -1):
        if prefix[index].startswith(NOTE_PREFIX):
            del prefix[index:index + (2 if index + 1 < len(prefix) and not prefix[index + 1] else 1)]

    note = (NOTE_PREFIX + ' median per case of three independent processes on a frozen release build '
            f'(`rustc -O3` + thin LTO); all 106/106 benchmarks validated '
            f'({len(stable_labels)} Stable + {len(wip_labels)} WIP). '
            f'[Measurements]({archive_link}). `Stable` contains only benchmarks with no remaining '
            'general optimization headroom; all other benchmarks stay in `WIP`. Partial-coverage '
            'columns (`Fable`, `Rust FFI`) compute matched subtotals (`n=k/m`) over their measured '
            'rows. /C and /JS use the matching published README timings (rounded); Q₄ is the maximum ratio.</sub>')
    header_in_prefix = next(i for i, line in enumerate(prefix) if line.startswith('Rust Benchmark'))
    prefix[header_in_prefix:header_in_prefix] = [note, '']
    output = list(prefix)

    # Trailing columns (indices 2..5 in existing cells) preserve their exact published values.
    trailing_times = [
        {label: val for label in all_labels
         if (val := parse_us_cell(existing[label][0][col])) is not None}
        for col in range(2, 6)
    ]

    def measured(label):
        cells, old_ratios = existing[label]
        output.append(row([cells[0], format_number(times[label]) + ' μs', *cells[2:]]))
        for reference in ['C', 'JS']:
            metric = '↳ /' + reference
            old = old_ratios.get(metric, ['—'] * 5)[1:]
            output.append(row([metric, format_number(times[label] / references[reference][label]) + 'x', *old]))

    def total_cell(values, population_size):
        if not values:
            return '—'
        cell = '<strong>' + format_number(sum(values.values()) / 1000) + ' ms</strong>'
        if len(values) != population_size:
            cell += f' (n={len(values)}/{population_size})'
        return cell

    def group_total(label, population):
        purust_values = {name: times[name] for name in population}
        col_values = [
            {name: col_map[name] for name in population if name in col_map}
            for col_map in trailing_times
        ]
        all_col_values = [purust_values, *col_values]
        output.append(row([label, *(total_cell(vals, len(population)) for vals in all_col_values)]))
        for reference in ['C', 'JS']:
            col_metrics = [
                metrics(vals, references[reference]) if vals else None
                for vals in all_col_values
            ]
            for statistic in METRICS:
                metric = '↳ ' + ('' if statistic == '/' else statistic) + '/' + reference
                cells = [
                    '<strong>' + format_number(m[statistic]) + 'x</strong>' if m is not None else '—'
                    for m in col_metrics
                ]
                output.append(row([metric, *cells]))

    def grand_total(label, population, old):
        values = {name: times[name] for name in population}
        output.append(row([label, total_cell(values, len(population)), *old[0][2:]]))
        for reference in ['C', 'JS']:
            for statistic, value in metrics(values, references[reference]).items():
                metric = '↳ ' + ('' if statistic == '/' else statistic) + '/' + reference
                trailing = old[1][metric][1:]
                output.append(row([metric, '<strong>' + format_number(value) + 'x</strong>', *trailing]))

    output.append('|  | <div align="center">**Stable**<br>↓</div> | <div align="center">**WIP**<br>↓</div> |  |  |  |')
    for label in stable_labels:
        measured(label)
    group_total('**Total**<br>(Stable purust<br>/ WIP sharpurs)', stable_labels)

    output.append('|  | <div align="center">**WIP**<br>↓</div> | <div align="center">**WIP**<br>↓</div> |  |  |  |')
    for label in wip_labels:
        measured(label)
    group_total('**Total**<br>(WIP purust<br>/ WIP sharpurs)', wip_labels)

    grand_total('**Total**', all_labels, all_total)
    return original[:match.start(2)] + '\n'.join(output) + '\n' + original[match.end(2):]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--campaign', type=Path, required=True)
    parser.add_argument('--readme', type=Path, default=ROOT / 'README.md')
    args = parser.parse_args()
    archive = json.loads(args.campaign.read_text())
    original = args.readme.read_text()
    archive_link = os.path.relpath(args.campaign.resolve(), args.readme.resolve().parent)
    updated = render(original, archive['core_and_library'], archive['diagnostics'], archive_link)
    if args.readme.read_text() != original:
        raise RuntimeError('README changed while preparing publication')
    args.readme.write_text(updated)
    print('Published validated Purust 106/106 measurements (Stable / WIP layout); other columns and backend sections preserved.')


if __name__ == '__main__':
    main()
