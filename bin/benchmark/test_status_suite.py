"""Unit checks for README-driven Stable/WIP benchmark plans and AppStable validation."""
import unittest

from rust_readme import DIAGNOSTICS, STABLE_BENCHMARKS
from status_suite import generate_app_stable, suite_plan, validate_cases_output


def synthetic_report(cases, replacements=None):
    replacements = replacements or {}
    rows, total = [], 0.0
    for index, case in enumerate(cases):
        elapsed = 10.0 * (index + 1)
        value = replacements.get(case["readme_label"], case["value"])
        rows.append(
            f"(Test)\n{case['output_label']}\n(Output & Warm-up)\n{value}\n"
            f"(Execution time - best of 10)\n{elapsed:.6f} μs\nBatch iterations: 2\n"
        )
        total += elapsed / 1000.0
    return "\n".join(rows) + f"\nTotal exec time: {total:.6f} ms\n"


class StatusSuiteTests(unittest.TestCase):
    def test_rust_stable_and_all_plans(self):
        stable = suite_plan("rust", include_wip=False)
        expected_app = [lbl for lbl in STABLE_BENCHMARKS if lbl not in DIAGNOSTICS]
        self.assertEqual(len(stable["app_cases"]), len(expected_app))
        self.assertEqual(set(stable["diagnostics"]), {"ArrayIndexing", "JsonTypedAst", "JsonDecoding"})
        self.assertEqual(
            [c["readme_label"] for c in stable["app_cases"]],
            expected_app,
        )
        full = suite_plan("rust", include_wip=True)
        self.assertEqual(len(full["app_cases"]), 143)
        self.assertEqual(set(full["diagnostics"]), {"ArrayIndexing", "JsonTypedAst", "JsonDecoding"})

    def test_go_and_js_stable_plans(self):
        go_stable = suite_plan("go", include_wip=False)
        self.assertEqual(len(go_stable["app_cases"]), 143)
        self.assertEqual(set(go_stable["diagnostics"]), {"ArrayIndexing", "JsonTypedAst", "JsonDecoding"})
        go_full = suite_plan("go", include_wip=True)
        self.assertEqual(len(go_full["app_cases"]), 143)
        js_stable = suite_plan("js", include_wip=False)
        self.assertEqual(len(js_stable["app_cases"]), 143)
        self.assertEqual(set(js_stable["diagnostics"]), {"ArrayIndexing", "JsonTypedAst", "JsonDecoding"})

    def test_generate_and_validate_app_stable(self):
        plan = suite_plan("rust", include_wip=False)
        src = generate_app_stable(plan["app_cases"], mode="pure")
        self.assertIn("module AppStable where", src)
        self.assertIn("import Test.AstTree as Case0", src)
        last_idx = len(plan["app_cases"]) - 1
        last_case = plan["app_cases"][-1]
        self.assertIn(f"import {last_case['module']} as Case{last_idx}", src)
        self.assertIn(f'runBench (log "{last_case["output_label"]}") act', src)
        ffi_src = generate_app_stable(plan["app_cases"], mode="ffi")
        self.assertIn("import Test.AstTreeFFI as Case0", ffi_src)
        self.assertIn(f"import {last_case['module']}FFI as Case{last_idx}", ffi_src)

        checked = validate_cases_output(synthetic_report(plan["app_cases"]), plan["app_cases"])
        self.assertTrue(checked["values_validated"])
        self.assertEqual(checked["oracle"], "stable")
        self.assertEqual(len(checked["values"]), len(plan["app_cases"]))
        with self.assertRaises(ValueError):
            validate_cases_output(
                synthetic_report(plan["app_cases"], {"Fibonacci": "wrong"}),
                plan["app_cases"],
            )


if __name__ == "__main__":
    unittest.main()
