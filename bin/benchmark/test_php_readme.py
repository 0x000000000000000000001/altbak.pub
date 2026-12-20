"""Publication checks for Phpurs 151/151 README rendering using synthetic measurements."""
import copy
from pathlib import Path
import unittest

from measure import aggregate
from php_readme import COLUMNS, DIAGNOSTIC_MAP, WIP_BENCHMARKS, compute_metrics, render
from publish import section_lines
from status_suite import all_cases


def measurements(mode, count=None):
    cases = all_cases()
    if count is not None:
        cases = cases[:count]
    samples = []
    for scale in [1.0, 2.0, 3.0]:
        times = [scale * (i + 1) for i in range(len(cases))]
        samples.append({
            'mode': mode,
            'values_validated': True,
            'values': [case['value'] for case in cases],
            'labels': [case['label'] for case in cases],
            'times_us': times,
            'total_ms': sum(times) / 1000,
        })
    return aggregate(samples)


def synthetic_archive(ffi_count=None):
    suite_map = {}
    for col, mode, count in [
        ('php-pure', 'pure', None),
        ('php-ffi', 'ffi', ffi_count),
        ('php-fficc', 'fficc', ffi_count),
    ]:
        suite_map[col] = measurements(mode, count=count)
    diagnostics = {}
    for _label, (suite, field) in DIAGNOSTIC_MAP.items():
        diagnostics[suite] = {col: {field: 1000.0 * (i + 1)} for i, col in enumerate(COLUMNS)}
    return {'suite': suite_map, 'diagnostics': diagnostics}


class PhpReadmeTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.original = (Path(__file__).resolve().parents[2] / 'README.md').read_text()
        cls.archive = synthetic_archive()

    def test_matched_totals_and_statistics(self):
        result = compute_metrics({'a': 2.0, 'b': 12.0}, {'a': 1.0, 'b': 3.0, 'unmeasured': 1000.0})
        self.assertEqual(result['/'], 3.5)
        self.assertEqual(result['μ'], 3.0)
        self.assertEqual(result['Q₂'], 3.0)
        self.assertEqual(result['Q₄'], 4.0)
        self.assertAlmostEqual(result['G'], 8 ** .5)

    def test_renders_full_151_across_all_three_columns_idempotently(self):
        updated = render(self.original, self.archive, 'measurements.json')
        before, _ = section_lines(self.original, 'PHP')
        after, lines = section_lines(updated, 'PHP')
        self.assertEqual(self.original[:before.start(2)], updated[:after.start(2)])
        self.assertEqual(self.original[before.end(2):], updated[after.end(2):])

        self.assertEqual(WIP_BENCHMARKS, ('array/record-pipeline', 'crypto/sha3-256'))
        self.assertTrue(any('**Stable**' in line for line in lines))
        self.assertTrue(any('**WIP**' in line for line in lines))
        self.assertTrue(any(line.startswith('| **Total Stable** |') for line in lines))
        self.assertTrue(any(line.startswith('| **Total WIP** |') for line in lines))
        total_line = next(line for line in lines if line.startswith('| **Total** |'))

        bench_rows = [line for line in lines if line.startswith('| [')]
        self.assertEqual(len(bench_rows), 153)
        for line in bench_rows:
            cells = [c.strip() for c in line.split('|')[1:-1]]
            for cell in cells[1:]:
                self.assertTrue(cell.endswith('μs'), f'Missing measurement in row: {line}')

        # Full 153/153 coverage across all 3 columns (no partial n=... suffix)
        total_cells = [c.strip() for c in total_line.split('|')[1:-1]]
        for cell in total_cells[1:]:
            self.assertIn('ms', cell)
            self.assertNotIn('(n=', cell)

        # Preserves foldable details wrapper
        self.assertIn('<details>', lines)
        self.assertEqual(lines[-2:], ['', '</details>'])

        # Idempotent
        self.assertEqual(updated, render(updated, self.archive, 'measurements.json'))

    def test_renders_partial_ffi_coverage_with_matched_subtotals(self):
        partial = synthetic_archive(ffi_count=103)
        updated = render(self.original, partial, 'measurements.json')
        _, lines = section_lines(updated, 'PHP')
        total_line = next(line for line in lines if line.startswith('| **Total** |'))
        total_cells = [c.strip() for c in total_line.split('|')[1:-1]]
        self.assertNotIn('(n=', total_cells[1])
        self.assertIn('(n=106/153)', total_cells[2])
        self.assertIn('(n=106/153)', total_cells[3])

    def test_rejects_unvalidated_or_invalid_diagnostics(self):
        bad = copy.deepcopy(self.archive)
        bad['suite']['php-pure']['values'][0] = 'wrong'
        with self.assertRaises(ValueError):
            render(self.original, bad, 'measurements.json')
        bad_diag = copy.deepcopy(self.archive)
        bad_diag['diagnostics']['ArrayIndexing']['php-pure']['boxed_16384_us'] = -1.0
        with self.assertRaises(ValueError):
            render(self.original, bad_diag, 'measurements.json')


if __name__ == '__main__':
    unittest.main()
