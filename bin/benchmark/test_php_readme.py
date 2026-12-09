"""Publication checks for Phpurs 146/146 README rendering using synthetic measurements."""
import copy
from pathlib import Path
import unittest

from measure import aggregate
from php_readme import COLUMNS, DIAGNOSTIC_MAP, WIP_BENCHMARKS, compute_metrics, render
from publish import section_lines
from validate import expected_cases


def measurements(mode, count=None):
    cases = expected_cases(mode)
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
            'total_ms': None if mode == 'wip' else sum(times) / 1000,
        })
    return aggregate(samples)


def synthetic_archive():
    core_library = {}
    for col, mode, lib_count in [('php-pure', 'pure', None), ('php-ffi', 'ffi', 89), ('php-fficc', 'fficc', 89)]:
        entry = measurements(mode)
        entry['library'] = measurements('wip', count=lib_count)
        core_library[col] = entry
    diagnostics = {}
    for _label, (suite, field) in DIAGNOSTIC_MAP.items():
        diagnostics[suite] = {col: {field: 1000.0 * (i + 1)} for i, col in enumerate(COLUMNS)}
    return {'core_library': core_library, 'diagnostics': diagnostics}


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

    def test_renders_146_pure_and_106_ffi_idempotently(self):
        updated = render(self.original, self.archive, 'measurements.json')
        before, _ = section_lines(self.original, 'PHP')
        after, lines = section_lines(updated, 'PHP')
        self.assertEqual(self.original[:before.start(2)], updated[:after.start(2)])
        self.assertEqual(self.original[before.end(2):], updated[after.end(2):])

        stable_total_idx = next(i for i, line in enumerate(lines) if line.startswith('| **Total Stable** |'))
        wip_total_idx = next(i for i, line in enumerate(lines) if line.startswith('| **Total WIP** |'))
        total_line = next(line for line in lines if line.startswith('| **Total** |'))
        wip_total_line = lines[wip_total_idx]

        # All 40 WIP benchmarks sit between Total Stable and Total WIP, measured in php-pure and '—' in FFI cols
        for label in WIP_BENCHMARKS:
            idx = next(i for i, line in enumerate(lines) if line.startswith(f'| [{label}]'))
            self.assertGreater(idx, stable_total_idx)
            self.assertLess(idx, wip_total_idx)
            cells = [c.strip() for c in lines[idx].split('|')[1:-1]]
            self.assertTrue(cells[1].endswith('μs'))
            self.assertEqual(cells[2:], ['—', '—'])

        # Total WIP has numeric php-pure and '—' for partial FFI columns
        wip_cells = [c.strip() for c in wip_total_line.split('|')[1:-1]]
        self.assertIn('ms', wip_cells[1])
        self.assertEqual(wip_cells[2:], ['—', '—'])

        # Total has full 146/146 (no n=...) for php-pure and (n=106/146) for php-ffi/php-fficc
        total_cells = [c.strip() for c in total_line.split('|')[1:-1]]
        self.assertNotIn('(n=', total_cells[1])
        self.assertIn('(n=106/146)', total_cells[2])
        self.assertIn('(n=106/146)', total_cells[3])

        # Idempotent
        self.assertEqual(updated, render(updated, self.archive, 'measurements.json'))

    def test_rejects_unvalidated_or_invalid_diagnostics(self):
        bad = copy.deepcopy(self.archive)
        bad['core_library']['php-pure']['values'][0] = 'wrong'
        with self.assertRaises(ValueError):
            render(self.original, bad, 'measurements.json')
        bad_diag = copy.deepcopy(self.archive)
        bad_diag['diagnostics']['ArrayIndexing']['php-pure']['boxed_16384_us'] = -1.0
        with self.assertRaises(ValueError):
            render(self.original, bad_diag, 'measurements.json')


if __name__ == '__main__':
    unittest.main()
