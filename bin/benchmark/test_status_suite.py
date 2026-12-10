"""Unit checks for README-driven Stable/WIP benchmark plans across all 6 active backends."""
from pathlib import Path
import tempfile
import unittest

from status_suite import (
    SECTION_TITLES,
    all_cases,
    generate_single_test_module,
    generate_suite_module,
    parse_readme_statuses,
    suite_plan,
    validate_cases_output,
)


def synthetic_report(cases, replacements=None):
    replacements = replacements or {}
    rows, total = [], 0.0
    for index, case in enumerate(cases):
        elapsed = 10.0 * (index + 1)
        value = replacements.get(case["label"], case["value"])
        rows.append(
            f"(Test)\n{case['label']}\n(Output & Warm-up)\n{value}\n"
            f"(Execution time - best of 10)\n{elapsed:.6f} μs\nBatch iterations: 2\n"
        )
        total += elapsed / 1000.0
    return "\n".join(rows) + f"\nTotal exec time: {total:.6f} ms\n"


class StatusSuiteTests(unittest.TestCase):
    def test_all_six_backends_registered_and_parse_flat_146_inventory(self):
        self.assertEqual(set(SECTION_TITLES), {"go", "rust", "js", "php", "sharp", "java"})
        for runtime in SECTION_TITLES:
            with self.subTest(runtime=runtime):
                ordered = parse_readme_statuses(runtime)
                self.assertEqual(len(ordered), 146)
                states = {state for _, state in ordered}
                self.assertTrue(states.issubset({"Stable", "WIP"}))

    def test_all_six_backends_stable_and_wip_plans(self):
        self.assertEqual(len(all_cases()), 143)
        # Go, Rust, JS: 143 in-process + 3 diagnostics in Stable and WIP (pure)
        for runtime in ("go", "rust", "js"):
            stable = suite_plan(runtime, include_wip=False, mode="pure")
            wip = suite_plan(runtime, include_wip=True, mode="pure")
            self.assertEqual(stable["entry"], "AppStable")
            self.assertEqual(wip["entry"], "AppWip")
            self.assertEqual(len(stable["cases"]), 143)
            self.assertEqual(len(wip["cases"]), 143)
            self.assertEqual(set(stable["diagnostics"]), {"ArrayIndexing", "JsonTypedAst", "JsonDecoding"})
            self.assertEqual(set(wip["diagnostics"]), {"ArrayIndexing", "JsonTypedAst", "JsonDecoding"})

        # PHP: 103 in-process + 3 diagnostics Stable (= 106), 143 + 3 WIP (= 146)
        php_stable = suite_plan("php", include_wip=False, mode="pure")
        php_wip = suite_plan("php", include_wip=True, mode="pure")
        self.assertEqual(len(php_stable["cases"]), 103)
        self.assertEqual(len(php_stable["diagnostics"]), 3)
        self.assertEqual(len(php_wip["cases"]), 143)
        self.assertEqual(len(php_wip["diagnostics"]), 3)

        # Sharp and Java: 0 Stable (Coming soon...), 143 pure WIP + 3 diagnostics
        for runtime in ("sharp", "java"):
            stable = suite_plan(runtime, include_wip=False, mode="pure")
            wip = suite_plan(runtime, include_wip=True, mode="pure")
            self.assertEqual(stable["cases"], [])
            self.assertEqual(stable["diagnostics"], [])
            self.assertEqual(len(wip["cases"]), 143)
            self.assertEqual(len(wip["diagnostics"]), 3)

    def test_ffi_mode_filters_by_available_foreign_sources(self):
        for runtime, expected_count in [("go", 143), ("rust", 143), ("php", 143),
                                        ("js", 103), ("sharp", 14), ("java", 14)]:
            for mode in ("ffi", "fficc"):
                with self.subTest(runtime=runtime, mode=mode):
                    plan = suite_plan(runtime, include_wip=True, mode=mode)
                    self.assertEqual(len(plan["cases"]), expected_count)
                    self.assertEqual(plan["total_in_process"], 143)

    def test_rejects_legacy_wip_library_and_backlog_banners(self):
        readme = (Path(__file__).resolve().parents[2] / "README.md").read_text()
        for legacy in ("**WIP library**", "**Backlog**"):
            with self.subTest(legacy=legacy), tempfile.TemporaryDirectory() as tmp:
                bad = Path(tmp) / "README.md"
                bad.write_text(readme.replace(
                    "\n|  | <div align=\"center\">**WIP**<br>↓</div> |  |  |\n",
                    f"\n|  | <div align=\"center\">{legacy}<br>↓</div> |  |  |\n",
                    1,
                ))
                with self.assertRaisesRegex(ValueError, "Legacy status banner"):
                    parse_readme_statuses("php", readme_path=bad)

    def test_generate_and_validate_app_stable_and_app_wip(self):
        for module_name, include_wip, selection in [("AppStable", False, "stable"), ("AppWip", True, "wip-included")]:
            plan = suite_plan("php", include_wip=include_wip, mode="pure")
            src = generate_suite_module(plan["cases"], module_name=module_name, mode="pure")
            self.assertIn(f"module {module_name} where", src)
            self.assertIn("import Test.AstTree as Case0", src)
            self.assertIn("Case0.prepare", src)
            last_idx = len(plan["cases"]) - 1
            last_case = plan["cases"][-1]
            self.assertIn(f"import {last_case['module']} as Case{last_idx}", src)
            self.assertIn(f'runBench (log "{last_case["label"]}") act', src)

            ffi_src = generate_suite_module(plan["cases"], module_name=module_name, mode="ffi")
            self.assertIn("import Test.AstTreeFFI as Case0", ffi_src)
            self.assertIn(f"import {last_case['module']}FFI as Case{last_idx}", ffi_src)

            checked = validate_cases_output(
                synthetic_report(plan["cases"]), plan["cases"], mode="pure", selection=selection
            )
            self.assertTrue(checked["values_validated"])
            self.assertEqual(checked["selection"], selection)
            self.assertEqual(checked["oracle"], selection)
            self.assertEqual(len(checked["values"]), len(plan["cases"]))
            with self.assertRaises(ValueError):
                validate_cases_output(
                    synthetic_report(plan["cases"], {"Fibonacci": "wrong"}),
                    plan["cases"],
                    mode="pure",
                    selection=selection,
                )

    def test_generate_single_test_module_uses_prepare(self):
        case = all_cases()[1]
        src = generate_single_test_module(case)
        self.assertIn("module AppX where", src)
        self.assertIn("import Test.Fib as Case", src)
        self.assertIn("act <- Case.prepare", src)
        self.assertIn('runBench (log "Fibonacci") act', src)


if __name__ == "__main__":
    unittest.main()
