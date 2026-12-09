"""Publication checks for Purust 106/106 README rendering using synthetic measurements."""
import copy
from pathlib import Path
import unittest

from measure import aggregate
from rust_readme import DIAGNOSTICS, STABLE_BENCHMARKS, metrics, render, section_lines
from validate import expected_cases


def measurements(mode):
    cases = expected_cases(mode)
    samples = []
    for scale in [1.0, 2.0, 3.0]:
        times = [scale * (i + 1) for i in range(len(cases))]
        samples.append({'mode': mode, 'values_validated': True,
                        'values': [case['value'] for case in cases],
                        'labels': [case['label'] for case in cases],
                        'times_us': times,
                        'total_ms': None if mode == 'wip' else sum(times) / 1000})
    return aggregate(samples)


class RustReadmeTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.original = (Path(__file__).resolve().parents[2] / 'README.md').read_text()
        cls.result = measurements('pure')
        cls.result['library'] = measurements('wip')
        cls.diagnostics = {
            'Array Indexing': 5000.0,
            'JSON to Typed AST': 12000.0,
            'JSON Decoding': 900.0,
        }

    def test_matched_totals_and_statistics(self):
        result = metrics({'a': 2.0, 'b': 12.0}, {'a': 1.0, 'b': 3.0, 'unmeasured': 1000.0})
        self.assertEqual(result['/'], 3.5)
        self.assertEqual(result['μ'], 3.0)
        self.assertEqual(result['Q₂'], 3.0)
        self.assertEqual(result['Q₄'], 4.0)
        self.assertAlmostEqual(result['G'], 8 ** .5)

    def test_preserves_other_sections_and_columns_and_is_idempotent(self):
        updated = render(self.original, self.result, self.diagnostics, 'measurements.json')
        before, original_lines = section_lines(self.original, 'Rust')
        after, lines = section_lines(updated, 'Rust')
        self.assertEqual(self.original[:before.start(2)], updated[:after.start(2)])
        self.assertEqual(self.original[before.end(2):], updated[after.end(2):])
        core = next(line for line in lines if line.startswith('| [AST Evaluation]'))
        old_core = next(line for line in original_lines if line.startswith('| [AST Evaluation]'))
        self.assertEqual(core.split('|')[3:], old_core.split('|')[3:])
        library = next(line for line in lines if line.startswith('| [array/map-10000]'))
        old_library = next(line for line in original_lines if line.startswith('| [array/map-10000]'))
        self.assertEqual(library.split('|')[3:], old_library.split('|')[3:])
        self.assertNotIn('—', library)
        for diag in DIAGNOSTICS:
            diag_row = next(line for line in lines if line.startswith(f'| [{diag}]'))
            old_diag_row = next(line for line in original_lines if line.startswith(f'| [{diag}]'))
            self.assertNotIn('—', diag_row)
            self.assertEqual(diag_row.split('|')[3:], old_diag_row.split('|')[3:])
        # Verify Stable / WIP layout (no 'WIP library' and no '/ WIP sharpurs')
        self.assertFalse(any('WIP library' in line or 'WIP sharpurs' in line for line in lines))
        total_idx = next(i for i, line in enumerate(lines) if line.startswith('| **Total** |'))
        has_wip = len(STABLE_BENCHMARKS) < 146
        if has_wip:
            stable_total_idx = next(i for i, line in enumerate(lines) if line.startswith('| **Total Stable** |'))
            wip_total_idx = next(i for i, line in enumerate(lines) if line.startswith('| **Total WIP** |'))
            for label in STABLE_BENCHMARKS:
                idx = next(i for i, line in enumerate(lines) if line.startswith(f'| [{label}]'))
                self.assertLess(idx, stable_total_idx)
            self.assertLess(stable_total_idx, wip_total_idx)
            self.assertLess(wip_total_idx, total_idx)
        else:
            self.assertFalse(any('**Total Stable**' in line or '**Total WIP**' in line or '**WIP**' in line for line in lines))
            for label in STABLE_BENCHMARKS:
                idx = next(i for i, line in enumerate(lines) if line.startswith(f'| [{label}]'))
                self.assertLess(idx, total_idx)
        total = lines[total_idx]
        # All 5 Rust columns cover 146/146 benchmarks (no partial n=k/146 markers)
        self.assertNotIn('(n=', total)
        self.assertEqual(updated, render(updated, self.result, self.diagnostics, 'measurements.json'))

    def test_rejects_unvalidated_or_missing_diagnostics(self):
        bad = copy.deepcopy(self.result)
        bad['values'][0] = 'incorrect'
        with self.assertRaises(ValueError):
            render(self.original, bad, self.diagnostics, 'measurements.json')
        bad_diag = dict(self.diagnostics)
        del bad_diag['Array Indexing']
        with self.assertRaises(ValueError):
            render(self.original, self.result, bad_diag, 'measurements.json')

    def test_all_five_columns_full_146(self):
        all_labels = list(STABLE_BENCHMARKS)
        extra = {
            col: {lbl: float((i + 1) * (col + 1)) for i, lbl in enumerate(all_labels)}
            for col in (1, 2, 3, 4)
        }
        updated = render(self.original, self.result, self.diagnostics, 'measurements.json', extra_columns=extra)
        _, lines = section_lines(updated, 'Rust')
        total_line = next(line for line in lines if line.startswith('| **Total** |'))
        self.assertNotIn('(n=', total_line)
        for lbl in all_labels:
            row_line = next(line for line in lines if line.startswith(f'| [{lbl}]'))
            self.assertNotIn('—', row_line)
        self.assertEqual(updated, render(updated, self.result, self.diagnostics, 'measurements.json', extra_columns=extra))


if __name__ == '__main__':
    unittest.main()
