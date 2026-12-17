"""Publication checks for Sharpurs flat Stable/WIP README rendering using synthetic measurements."""
import copy
from pathlib import Path
import unittest

from measure import aggregate
from sharp_readme import metrics, render, section_lines
from status_suite import all_cases


def measurements(mode, count=None):
    cases = all_cases()
    if count is not None:
        cases = cases[:count]
    samples = []
    for scale in [1.0, 2.0, 3.0]:
        times = [scale * (i + 1) for i in range(len(cases))]
        samples.append({'mode': mode, 'values_validated': True,
                        'values': [case['value'] for case in cases],
                        'labels': [case['label'] for case in cases],
                        'times_us': times,
                        'total_ms': sum(times) / 1000})
    return aggregate(samples)


class SharpReadmeTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.original = (Path(__file__).resolve().parents[2] / 'README.md').read_text()
        cls.result = measurements('pure')

    def test_matched_totals_and_statistics(self):
        result = metrics({'a': 2.0, 'b': 12.0}, {'a': 1.0, 'b': 3.0, 'unmeasured': 1000.0})
        self.assertEqual(result['/'], 3.5)
        self.assertEqual(result['μ'], 3.0)
        self.assertEqual(result['Q₂'], 3.0)
        self.assertEqual(result['Q₄'], 4.0)
        self.assertAlmostEqual(result['G'], 8 ** .5)

    def test_preserves_other_sections_and_ffi_and_has_no_legacy_banners(self):
        updated = render(self.original, self.result, 'measurements.json')
        before, _ = section_lines(self.original, 'F#/C#')
        after, lines = section_lines(updated, 'F#/C#')
        self.assertEqual(self.original[:before.start(2)], updated[:after.start(2)])
        self.assertEqual(self.original[before.end(2):], updated[after.end(2):])
        self.assertFalse(any('WIP library' in line or 'Backlog' in line for line in lines))
        core = next(line for line in lines if line.startswith('| [AST Evaluation]'))
        _, original_lines = section_lines(self.original, 'F#/C#')
        old_core = next(line for line in original_lines if line.startswith('| [AST Evaluation]'))
        self.assertEqual(core.split('|')[3:], old_core.split('|')[3:])
        self.assertIn('(n=148/151)', updated)
        library = next(line for line in lines if line.startswith('| [array/map-10000]'))
        self.assertEqual(library.split('|')[3:], [' — ', ' — ', ''])
        self.assertIn('<details>', lines)
        self.assertEqual(lines[-2:], ['', '</details>'])
        self.assertEqual(updated, render(updated, self.result, 'measurements.json'))

    def test_rejects_unvalidated_or_nonmedian_measurements(self):
        bad = copy.deepcopy(self.result)
        bad['values'][0] = 'incorrect'
        with self.assertRaises(ValueError):
            render(self.original, bad, 'measurements.json')
        bad = copy.deepcopy(self.result)
        bad['times_us'][0] *= 2
        with self.assertRaises(ValueError):
            render(self.original, bad, 'measurements.json')

    def test_optional_ffi_columns_keep_their_own_population(self):
        ffi, fficc = measurements('ffi', count=14), measurements('fficc', count=14)
        updated = render(self.original, self.result, 'measurements.json', ffi, fficc)
        _, lines = section_lines(updated, 'F#/C#')
        core = next(line for line in lines if line.startswith('| [AST Evaluation]'))
        self.assertEqual(core.split('|')[2:5], [' 2.00 μs ', ' 2.00 μs ', ' 2.00 μs '])
        total = next(line for line in lines if line.startswith('| **Total** |'))
        self.assertIn('(n=148/151)', total)
        self.assertEqual(total.count('0.21 ms</strong> (n=14/151)'), 2)
        self.assertFalse(any('WIP library' in line or 'Backlog' in line for line in lines))
        self.assertEqual(updated, render(updated, self.result, 'measurements.json', ffi, fficc))
        bad = copy.deepcopy(ffi)
        bad['process_runs'][0]['values'][0] = 'incorrect'
        with self.assertRaises(ValueError):
            render(self.original, self.result, 'measurements.json', bad, fficc)
        with self.assertRaises(ValueError):
            render(self.original, self.result, 'measurements.json', fficc, ffi)


if __name__ == '__main__':
    unittest.main()
