"""Unit checks for README-driven Stable/WIP benchmark plans and AppStable validation."""
import unittest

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
        self.assertEqual(len(stable["app_cases"]), 7)
        self.assertEqual(stable["diagnostics"], ["JsonTypedAst"])
        self.assertEqual(
            [c["readme_label"] for c in stable["app_cases"]],
            [
                "Fibonacci",
                "Ackermann",
                "Red-Black Tree",
                "pure/mutual-rec-1000",
                "number/math-chain-10000",
                "array/sortWith-records-2000",
                "int/bits-hash-10000",
            ],
        )
        full = suite_plan("rust", include_wip=True)
        self.assertEqual(len(full["app_cases"]), 103)
        self.assertEqual(set(full["diagnostics"]), {"ArrayIndexing", "JsonTypedAst", "JsonDecoding"})

    def test_go_and_js_stable_plans(self):
        go_stable = suite_plan("go", include_wip=False)
        self.assertEqual(len(go_stable["app_cases"]), 103)
        self.assertEqual(set(go_stable["diagnostics"]), {"ArrayIndexing", "JsonTypedAst", "JsonDecoding"})
        js_stable = suite_plan("js", include_wip=False)
        self.assertEqual(len(js_stable["app_cases"]), 103)
        self.assertEqual(set(js_stable["diagnostics"]), {"ArrayIndexing", "JsonTypedAst", "JsonDecoding"})

    def test_generate_and_validate_app_stable(self):
        plan = suite_plan("rust", include_wip=False)
        src = generate_app_stable(plan["app_cases"], mode="pure")
        self.assertIn("module AppStable where", src)
        self.assertIn("import Test.Fib as Case0", src)
        self.assertIn("import Test.IntBitsHash10000 as Case6", src)
        self.assertIn('runBench (log "int/bits-hash-10000") act6', src)
        ffi_src = generate_app_stable(plan["app_cases"], mode="ffi")
        self.assertIn("import Test.FibFFI as Case0", ffi_src)
        self.assertIn("import Test.IntBitsHash10000FFI as Case6", ffi_src)

        checked = validate_cases_output(synthetic_report(plan["app_cases"]), plan["app_cases"])
        self.assertTrue(checked["values_validated"])
        self.assertEqual(checked["oracle"], "stable")
        self.assertEqual(len(checked["values"]), 7)
        with self.assertRaises(ValueError):
            validate_cases_output(
                synthetic_report(plan["app_cases"], {"Fibonacci": "wrong"}),
                plan["app_cases"],
            )


if __name__ == "__main__":
    unittest.main()
