#!/usr/bin/env python3
"""Validate flat Stable/WIP suite logs and oracles without executing benchmarks."""
from pathlib import Path
import sys
import unittest

sys.dont_write_bytecode = True
ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "bin/benchmark"))
import status_suite
import validate


def log_for(cases):
    rows = [
        f"(Test)\n{case['label']}\n(Output & Warm-up)\n{case['value']}\n"
        "(Execution time - best of 10)\n1000.000000 μs\nBatch iterations: 32\n"
        for case in cases
    ]
    return "\n".join(rows) + f"\nTotal exec time: {len(cases)}.000000 ms\n"


class FlatSuiteValidation(unittest.TestCase):
    def test_all_modes_validate_flat_143_suite_with_single_total(self):
        cases = status_suite.all_cases()
        self.assertEqual(len(cases), 143)
        for mode in ["pure", "ffi", "fficc"]:
            with self.subTest(mode=mode):
                result = validate.validate_output(log_for(cases), mode)
                self.assertEqual(result["total_ms"], 143.0)
                self.assertEqual(len(result["values"]), 143)
                self.assertEqual(result["values"][0], "7")
                self.assertEqual(result["values"][14], "75025000")

    def test_corrupt_or_truncated_flat_suite_is_rejected(self):
        cases = status_suite.all_cases()
        good = log_for(cases)
        for defect in [
            good.replace("\n75025000\n", "\n75025001\n", 1),
            good.replace("\n75025000\n", "\n\n", 1),
            log_for(cases[:14]),
        ]:
            with self.assertRaises(ValueError):
                validate.validate_output(defect, "pure")

    def test_per_runtime_stable_and_wip_plans_validate(self):
        for runtime in status_suite.SECTION_TITLES:
            for include_wip in (False, True):
                plan = status_suite.suite_plan(runtime, include_wip=include_wip, mode="pure")
                if not plan["cases"]:
                    self.assertIn(runtime, {"sharp", "java"})
                    self.assertFalse(include_wip)
                    continue
                checked = status_suite.validate_cases_output(
                    log_for(plan["cases"]), plan["cases"], mode="pure", selection=plan["selection"]
                )
                self.assertEqual(len(checked["values"]), len(plan["cases"]))
                self.assertEqual(checked["selection"], plan["selection"])


if __name__ == "__main__":
    unittest.main()
