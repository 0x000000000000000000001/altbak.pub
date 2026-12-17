#!/usr/bin/env python3
"""Publish one validated Sharpurs campaign into README.md #### F#/C#.

Input is a flat measure.aggregate result (up to all 143 in-process benchmarks),
or that result under --result-key in a larger archived comparison.
Optional ffi and fficc archive entries refresh their measured FFI columns.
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
from publish import format_number, row_label, section_lines, table_cells, verify
from status_suite import all_cases

ROOT = Path(__file__).resolve().parents[2]
DIAGNOSTICS = ['Array Indexing', 'JSON to Typed AST', 'JSON Decoding']
METRICS = ['/', 'μ', 'Q₂', 'Q₄', 'G']
NOTE_PREFIX = '<sub>Sharpurs runtime campaign:'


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
        statistics.fmean(ratios), statistics.median(ratios), max(ratios),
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


def render(original, result, archive_link, ffi=None, fficc=None):
    in_process_cases = all_cases()
    in_process_labels = [case['label'] for case in in_process_cases]
    all_labels = in_process_labels + DIAGNOSTICS
    verify('sharp-pure', result)
    if result['mode'] != 'pure':
        raise ValueError('Expected pure measurements')
    times = dict(zip(result['labels'], result['times_us']))
    ffi_times = []
    for mode, candidate in [('ffi', ffi), ('fficc', fficc)]:
        if candidate is not None:
            verify('sharp-' + mode, candidate)
            if candidate['mode'] != mode:
                raise ValueError('Expected ' + mode + ' measurements')
            ffi_times.append(dict(zip(candidate['labels'], candidate['times_us'])))
        else:
            ffi_times.append(None)

    references = {key: reference_times(original, title, all_labels)
                  for key, title in [('C', 'C (reference)'), ('JS', 'JavaScript')]}
    found = section_lines(original, 'F#/C#')
    if found is None:
        raise ValueError('Missing F#/C# section')
    match, lines = found
    existing = benchmark_rows(lines)
    if set(existing) != set(all_labels):
        raise ValueError('Unexpected F#/C# benchmark inventory')
    if any(len(cells) != 4 for cells, _ in existing.values()):
        raise ValueError('Expected three F#/C# columns')

    all_total = original_total(lines, '**Total**')
    header = next(i for i, line in enumerate(lines) if line.startswith('F#/C# Benchmark'))
    table_end = header + 2
    while table_end < len(lines) and '|' in lines[table_end] and lines[table_end].strip():
        table_end += 1
    suffix = list(lines[table_end:])
    prefix = list(lines[:header + 2])
    for index in range(len(prefix) - 1, -1, -1):
        if prefix[index].startswith(NOTE_PREFIX):
            del prefix[index:index + (2 if index + 1 < len(prefix) and not prefix[index + 1] else 1)]
    note = (NOTE_PREFIX + ' median per case of three processes, best of ten calibrated batches; '
            f'{len(times)}/{len(all_labels)} benchmarks validated in WIP. '
            f'[Measurements]({archive_link}). /C and /JS use the matching '
            'published README timings (rounded); Q₄ is the maximum ratio.</sub>')
    header_idx = next(i for i, line in enumerate(prefix) if line.startswith('F#/C# Benchmark'))
    prefix[header_idx:header_idx] = [note, '']
    output = list(prefix)

    output.append('|  | <div align="center">**Stable**<br>↓<br>Coming soon...</div> |  |  |')
    output.append('|  | <div align="center">**WIP**<br>↓</div> |  |  |')

    # Preserve unrefreshed FFI columns from the existing table
    trailing_maps = []
    for col_idx, fresh in enumerate(ffi_times):
        if fresh is not None:
            trailing_maps.append(fresh)
        else:
            cell_idx = col_idx + 2
            trailing_maps.append({
                label: val for label in all_labels
                if (val := parse_us_cell(existing[label][0][cell_idx])) is not None
            })

    for label in all_labels:
        cells, old_ratios = existing[label]
        pure_measured = label in times
        trailing_cells = []
        for col_idx, fresh in enumerate(ffi_times):
            if fresh is not None:
                trailing_cells.append(format_number(fresh[label]) + ' μs' if label in fresh else '—')
            else:
                trailing_cells.append(cells[col_idx + 2])
        if not pure_measured and all(cell == '—' for cell in trailing_cells):
            output.append(row([cells[0], '—', '—', '—']))
            continue
        pure_cell = format_number(times[label]) + ' μs' if pure_measured else '—'
        output.append(row([cells[0], pure_cell, *trailing_cells]))
        for reference in ['C', 'JS']:
            metric = '↳ /' + reference
            old = old_ratios.get(metric, ['—', '—', '—'])
            pure_ratio = (format_number(times[label] / references[reference][label]) + 'x'
                          if pure_measured else '—')
            trailing_ratios = []
            for col_idx, fresh in enumerate(ffi_times):
                if fresh is not None:
                    trailing_ratios.append(
                        format_number(fresh[label] / references[reference][label]) + 'x'
                        if label in fresh else '—'
                    )
                else:
                    trailing_ratios.append(old[col_idx + 1] if col_idx + 1 < len(old) else '—')
            output.append(row([metric, pure_ratio, *trailing_ratios]))

    def total_cell(values):
        if not values:
            return '—'
        text = '<strong>' + format_number(sum(values.values()) / 1000) + ' ms</strong>'
        return text + (f' (n={len(values)}/{len(all_labels)})' if len(values) != len(all_labels) else '')

    tot_cells = [total_cell(times)]
    for col_idx, fresh in enumerate(ffi_times):
        if fresh is not None:
            tot_cells.append(total_cell(fresh))
        else:
            tot_cells.append(all_total[0][col_idx + 2])
    output.append(row(['**Total**', *tot_cells]))
    for reference in ['C', 'JS']:
        pure_metrics = metrics(times, references[reference])
        ffi_metrics = [None if fresh is None else metrics(fresh, references[reference])
                       for fresh in ffi_times]
        for statistic in METRICS:
            metric = '↳ ' + ('' if statistic == '/' else statistic) + '/' + reference
            stat_cells = ['<strong>' + format_number(pure_metrics[statistic]) + 'x</strong>']
            old_row = all_total[1][metric]
            for col_idx, m in enumerate(ffi_metrics):
                if m is not None:
                    stat_cells.append('<strong>' + format_number(m[statistic]) + 'x</strong>')
                else:
                    stat_cells.append(old_row[col_idx + 1])
            output.append(row([metric, *stat_cells]))

    output.extend(suffix)
    return original[:match.start(2)] + '\n'.join(output) + '\n' + original[match.end(2):]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--campaign', type=Path, required=True)
    parser.add_argument('--result-key', help='Top-level key holding the aggregated post-change result')
    parser.add_argument('--readme', type=Path, default=ROOT / 'README.md')
    args = parser.parse_args()
    archive = json.loads(args.campaign.read_text())
    result = archive[args.result_key] if args.result_key else archive
    original = args.readme.read_text()
    archive_link = os.path.relpath(args.campaign.resolve(), args.readme.resolve().parent)
    updated = render(original, result, archive_link, archive.get('ffi'), archive.get('fficc'))
    if args.readme.read_text() != original:
        raise RuntimeError('README changed while preparing publication')
    args.readme.write_text(updated)
    print('Published validated Sharpurs measurements; other backend sections preserved.')


if __name__ == '__main__':
    main()
