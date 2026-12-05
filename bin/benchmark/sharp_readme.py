#!/usr/bin/env python3
"""Publish one validated Sharpurs campaign without changing other backends.

Input is a measure.aggregate result (14 core cases plus its 89-case library),
or that result under --result-key in a larger archived comparison.
Optional ffi and fficc archive entries refresh their 14 core measurements.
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


def reference_times(original, title, labels):
    found = section_lines(original, title)
    if found is None:
        raise ValueError('Missing reference section: ' + title)
    rows = benchmark_rows(found[1])
    result = {}
    for label in labels:
        cell = rows[label][0][1]
        match = re.fullmatch(r'([\d.]+) μs', cell)
        if match is None or float(match[1]) <= 0:
            raise ValueError('Missing positive published reference: ' + title + ': ' + label)
        result[label] = float(match[1])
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
    verify('sharp-pure', result)
    if result['mode'] != 'pure' or 'library' not in result:
        raise ValueError('Expected a complete pure campaign with the library section')
    verify('sharp-pure', result['library'])
    if result['library']['mode'] != 'wip':
        raise ValueError('Expected WIP library measurements')
    libraries = [case['label'] for case in expected_cases('wip')]
    labels = ROWS + libraries
    times = dict(zip(ROWS, result['times_us']))
    times.update(zip(libraries, result['library']['times_us']))
    ffi_times = []
    for mode, candidate in [('ffi', ffi), ('fficc', fficc)]:
        if candidate is not None:
            verify('sharp-' + mode, candidate)
            if candidate['mode'] != mode:
                raise ValueError('Expected ' + mode + ' measurements')
        ffi_times.append(None if candidate is None else dict(zip(ROWS, candidate['times_us'])))
    references = {key: reference_times(original, title, labels)
                  for key, title in [('C', 'C (reference)'), ('JS', 'JavaScript')]}
    found = section_lines(original, 'F#/C#')
    if found is None:
        raise ValueError('Missing F#/C# section')
    match, lines = found
    existing = benchmark_rows(lines)
    if set(existing) != set(labels + DIAGNOSTICS):
        raise ValueError('Unexpected F#/C# benchmark inventory')
    if any(len(cells) != 4 for cells, _ in existing.values()):
        raise ValueError('Expected three F#/C# columns')
    core_total = original_total(lines, '**Total WIP**')
    all_total = original_total(lines, '**Total**')
    first = next(i for i, line in enumerate(lines) if line.startswith('| ['))
    prefix = list(lines[:first])
    for index in range(len(prefix) - 1, -1, -1):
        if prefix[index].startswith(NOTE_PREFIX):
            del prefix[index:index + (2 if index + 1 < len(prefix) and not prefix[index + 1] else 1)]
    note = (NOTE_PREFIX + ' median per case of three processes, best of ten calibrated batches; '
            f'14 core + {len(libraries)} library results validated. '
            f'[Measurements]({archive_link}). The core and library subtotals are separate; '
            'charts compare the 14 common core cases. FFI library adapters and the three '
            'F# diagnostic drivers are not implemented. /C and /JS use the matching '
            'published README timings (rounded); Q₄ is the maximum ratio.</sub>')
    # Keep the existing headings, images and column headers intact.
    header = next(i for i, line in enumerate(prefix) if line.startswith('F#/C# Benchmark'))
    prefix[header:header] = [note, '']
    output = list(prefix)

    def measured(label, library=False):
        cells, old_ratios = existing[label]
        trailing = ['—', '—'] if library else cells[2:]
        if not library:
            for index, values in enumerate(ffi_times):
                if values is not None:
                    trailing[index] = format_number(values[label]) + ' μs'
        output.append(row([cells[0], format_number(times[label]) + ' μs', *trailing]))
        for reference in ['C', 'JS']:
            metric = '↳ /' + reference
            old = ['—', '—'] if library else old_ratios[metric][1:]
            if not library:
                for index, values in enumerate(ffi_times):
                    if values is not None:
                        old[index] = format_number(values[label] / references[reference][label]) + 'x'
            output.append(row([metric, format_number(times[label] / references[reference][label]) + 'x', *old]))

    def total_cell(values, count):
        text = '<strong>' + format_number(sum(values.values()) / 1000) + ' ms</strong>'
        return text + (f' (n={len(values)}/{len(existing)})' if count else '')

    def total(label, population, old=None, count=False):
        values = {name: times[name] for name in population}
        trailing = old[0][2:] if old else ['—', '—']
        if old:
            for index, fresh in enumerate(ffi_times):
                if fresh is not None:
                    trailing[index] = total_cell(fresh, count)
        output.append(row([label, total_cell(values, count), *trailing]))
        for reference in ['C', 'JS']:
            ffi_metrics = [None if fresh is None else metrics(fresh, references[reference])
                           for fresh in ffi_times]
            for statistic, value in metrics(values, references[reference]).items():
                metric = '↳ ' + ('' if statistic == '/' else statistic) + '/' + reference
                trailing = old[1][metric][1:] if old else ['—', '—']
                if old:
                    for index, fresh in enumerate(ffi_metrics):
                        if fresh is not None:
                            trailing[index] = '<strong>' + format_number(fresh[statistic]) + 'x</strong>'
                output.append(row([metric, '<strong>' + format_number(value) + 'x</strong>', *trailing]))

    for label in ROWS:
        measured(label)
    total('**Total WIP**', ROWS, core_total)
    output.append('|  | <div align="center">**WIP library**<br>↓</div> |  |  |')
    for label in libraries:
        measured(label, library=True)
    total('**Total WIP library**', libraries)
    output.append('|  | <div align="center">**Backlog**<br>↓</div> |  |  |')
    for label in DIAGNOSTICS:
        output.append(row([existing[label][0][0], '—', '—', '—']))
    total('**Total**', labels, all_total, count=True)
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
