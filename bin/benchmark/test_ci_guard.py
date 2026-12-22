"""Unit tests for bin/benchmark/ci_guard.py guardrail parsing and threshold logic."""
import unittest

import ci_guard


def make_sample_report():
    return {
        "created_at_utc": "2026-12-09T15:00:00Z",
        "compile": {
            "release": {
                "backend_wall_s": 5.2,
                "go_build_wall_s": 2.4,
                "total_wall_s": 7.6,
                "phases": {"mu_compiled": 295, "mu_cached": 0, "optimized": 295, "reused": 0, "emitted": 295},
                "code_size": {"total_bytes": 1000000, "file_count": 295, "max_file_bytes": 50000, "max_file_name": "Big.go"},
            },
            "warm": {
                "backend_wall_s": 0.4,
                "go_build_wall_s": 0.2,
                "total_wall_s": 0.6,
                "phases": {"mu_compiled": 0, "mu_cached": 295, "optimized": 0, "reused": 295, "emitted": 0},
            },
            "dev": {
                "backend_wall_s": 1.1,
                "go_build_wall_s": 1.8,
                "total_wall_s": 2.9,
                "phases": {"mu_compiled": 295, "mu_cached": 0, "optimized": 295, "reused": 0, "emitted": 295},
            },
        },
        "runtime": {
            "runs": 2,
            "total_ms": 5.6,
            "times_us": {"zero_case": 0.01, "alloc_case": 40.0, "macro_a": 20.0, "macro_b": 30.0},
            "allocations": {
                "zero_case": {"bytes_per_op": 0, "allocs_per_op": 0},
                "alloc_case": {"bytes_per_op": 10000, "allocs_per_op": 50},
                "macro_a": {"bytes_per_op": 4096, "allocs_per_op": 12},
                "macro_b": {"bytes_per_op": 8192, "allocs_per_op": 24},
            },
        },
        "macro40_c_ratios": {
            "count": 2,
            "G_over_C": 2.0,
            "mu_over_C": 2.5,
            "Q2_over_C": 2.5,
            "Q4_over_C": 3.0,
            "Q4_case": "macro_b",
            "per_case": {"macro_a": 2.0, "macro_b": 3.0},
        },
    }


def make_sample_baseline():
    r = make_sample_report()
    return ci_guard.build_baseline_payload(r)


class CiGuardTests(unittest.TestCase):
    def test_parse_gopurs_phases(self):
        log = (
            "[gopurs] mu: 0 compiled, 295 cached (295 total) [in-memory]\n"
            "[gopurs] mu frontend: 42 ms\n"
            "[gopurs] prepare delta: 12 ms\n"
            "[gopurs] module cache: optimized=0, reused=295, emitted=0, restored=295\n"
            "[gopurs] optimize + emit: 31 ms\n"
            "[gopurs] FFI validation: 8 ms\n"
            "[gopurs] Go packages: 15 ms\n"
            "[gopurs] backend total: 120 ms\n"
        )
        p = ci_guard.parse_gopurs_phases(log)
        self.assertEqual(p["mu_compiled"], 0)
        self.assertEqual(p["mu_cached"], 295)
        self.assertEqual(p["reused"], 295)
        self.assertEqual(p["emitted"], 0)
        self.assertEqual(p["backend_total_ms"], 120)

    def test_parse_memstats_stderr(self):
        err = "some log\nPOLYPURS_MEMSTATS 0 0 0\nPOLYPURS_MEMSTATS 1 4096 12\n"
        parsed = ci_guard.parse_memstats_stderr(err, 2)
        self.assertEqual(parsed, [{"bytes_per_op": 0, "allocs_per_op": 0}, {"bytes_per_op": 4096, "allocs_per_op": 12}])
        with self.assertRaises(ValueError):
            ci_guard.parse_memstats_stderr("POLYPURS_MEMSTATS 0 0 0\n", 2)
        with self.assertRaises(ValueError):
            ci_guard.parse_memstats_stderr("POLYPURS_MEMSTATS 1 0 0\n", 1)

    def test_clean_pass(self):
        res = ci_guard.evaluate_guards(make_sample_report(), make_sample_baseline())
        self.assertEqual(res["status"], "pass")
        self.assertEqual(res["failures"], [])
        md = ci_guard.render_markdown_summary(make_sample_report(), res, make_sample_baseline())
        self.assertIn("**PASS**", md)

    def test_warm_cache_regression_fails(self):
        r = make_sample_report()
        r["compile"]["warm"]["phases"]["emitted"] = 1
        res = ci_guard.evaluate_guards(r, make_sample_baseline())
        self.assertEqual(res["status"], "fail")
        self.assertTrue(any("incremental-cache-reuse" in f for f in res["failures"]))

    def test_zero_alloc_regression_fails(self):
        r = make_sample_report()
        r["runtime"]["allocations"]["zero_case"]["bytes_per_op"] = 128
        res = ci_guard.evaluate_guards(r, make_sample_baseline())
        self.assertEqual(res["status"], "fail")
        self.assertTrue(any("allocations-per-case" in f for f in res["failures"]))

    def test_large_alloc_regression_fails(self):
        r = make_sample_report()
        r["runtime"]["allocations"]["alloc_case"]["bytes_per_op"] = 20000
        res = ci_guard.evaluate_guards(r, make_sample_baseline())
        self.assertEqual(res["status"], "fail")
        self.assertTrue(any("allocations-per-case" in f for f in res["failures"]))
        self.assertTrue(any("allocations-total-bytes" in f for f in res["failures"]))

    def test_code_size_blowup_fails(self):
        r = make_sample_report()
        r["compile"]["release"]["code_size"]["total_bytes"] = 1500000
        res = ci_guard.evaluate_guards(r, make_sample_baseline())
        self.assertEqual(res["status"], "fail")
        self.assertTrue(any("emitted-go-total-size" in f for f in res["failures"]))

    def test_compile_timeout_ceiling_fails(self):
        r = make_sample_report()
        r["compile"]["release"]["backend_wall_s"] = 95.0
        res = ci_guard.evaluate_guards(r, make_sample_baseline())
        self.assertEqual(res["status"], "fail")
        self.assertTrue(any("compile-release-backend" in f for f in res["failures"]))

    def test_c_ratio_regression_fails(self):
        r = make_sample_report()
        r["macro40_c_ratios"]["G_over_C"] = 3.2
        r["macro40_c_ratios"]["per_case"]["macro_a"] = 5.0
        res = ci_guard.evaluate_guards(r, make_sample_baseline())
        self.assertEqual(res["status"], "fail")
        self.assertTrue(any("runtime-macro40-G/C" in f for f in res["failures"]))
        self.assertTrue(any("runtime-macro40-per-case" in f for f in res["failures"]))

    def test_ab_runtime_and_compile_regressions_fail(self):
        r = make_sample_report()
        r["ab"] = {
            "compile": {"release_backend_s": {"base_s": 10.0, "head_s": 14.0, "ratio": 1.4, "delta_s": 4.0}},
            "runtime": {
                "count": 2,
                "G_head_over_base": 1.25,
                "total_ratio": 1.30,
                "per_case": {"macro_a": {"base_us": 20.0, "head_us": 40.0, "ratio": 2.0}},
            },
        }
        res = ci_guard.evaluate_guards(r, make_sample_baseline())
        self.assertEqual(res["status"], "fail")
        self.assertTrue(any("ab-compile-release_backend_s" in f for f in res["failures"]))
        self.assertTrue(any("ab-runtime-geomean" in f for f in res["failures"]))
        self.assertTrue(any("ab-runtime-per-case" in f for f in res["failures"]))

    def test_aggregate_suite_runs_with_partial_memstats(self):
        r1 = {"labels": ["a"], "times_us": {"a": 10.0}, "total_ms": 0.01, "allocations": {"a": {"bytes_per_op": 64, "allocs_per_op": 2}}}
        r2 = {"labels": ["a"], "times_us": {"a": 12.0}, "total_ms": 0.012, "allocations": None}
        agg = ci_guard.aggregate_suite_runs([r1, r2])
        self.assertEqual(agg["times_us"]["a"], 11.0)
        self.assertEqual(agg["allocations"]["a"], {"bytes_per_op": 64, "allocs_per_op": 2})

    def test_per_host_macro40_baseline_selection(self):
        self.assertEqual(
            ci_guard.host_platform_key({"system": "Linux-7.0.0-aws-x86_64", "machine": "x86_64"}),
            "linux-x86_64",
        )
        self.assertEqual(
            ci_guard.host_platform_key({"system": "macOS-15.4-arm64", "machine": "arm64"}),
            "darwin-arm64",
        )
        b = make_sample_baseline()
        b["macro40_c_ratios_by_host"] = {
            "linux-x86_64": {
                "count": 2,
                "G_over_C": 3.0,
                "mu_over_C": 3.5,
                "Q2_over_C": 3.0,
                "Q4_over_C": 4.0,
                "Q4_case": "macro_a",
                "per_case": {"macro_a": 4.0, "macro_b": 2.0},
            }
        }
        r = make_sample_report()
        r["host"] = {"system": "Linux-7.0.0-aws-x86_64", "machine": "x86_64"}
        r["macro40_c_ratios"] = {
            "count": 2,
            "G_over_C": 3.1,
            "mu_over_C": 3.6,
            "Q2_over_C": 3.1,
            "Q4_over_C": 4.1,
            "Q4_case": "macro_a",
            "per_case": {"macro_a": 4.1, "macro_b": 2.1},
        }
        res = ci_guard.evaluate_guards(r, b)
        self.assertEqual(res["status"], "pass")
        self.assertTrue(any("[linux-x86_64]" in c["detail"] for c in res["checks"]))

        # Unknown host falls back to default macro40_c_ratios
        r["host"] = {"system": "FreeBSD-14", "machine": "amd64"}
        res_fb = ci_guard.evaluate_guards(r, b)
        self.assertEqual(res_fb["status"], "fail")

    def test_legacy_allocation_baseline_labels_match_canonical_names(self):
        r = make_sample_report()
        r["runtime"]["allocations"] = {
            "Fibonacci": {"bytes_per_op": 0, "allocs_per_op": 0},
            "List Processing": {"bytes_per_op": 100000, "allocs_per_op": 500},
        }
        b = make_sample_baseline()
        b["allocations"] = {
            "Fibonacci:": {"bytes_per_op": 0, "allocs_per_op": 0},
            "List Processing (900 elements):": {"bytes_per_op": 100000, "allocs_per_op": 500},
        }
        res = ci_guard.evaluate_guards(r, b)
        self.assertEqual(res["status"], "pass")
        self.assertTrue(any("(2/2 cases)" in c["detail"] for c in res["checks"]))

        # Regression on a legacy-named baseline entry must still fail
        r["runtime"]["allocations"]["Fibonacci"]["bytes_per_op"] = 128
        res_reg = ci_guard.evaluate_guards(r, b)
        self.assertEqual(res_reg["status"], "fail")
        self.assertTrue(any("Fibonacci: 0 -> 128 B/op" in f for f in res_reg["failures"]))

        # Unmatched baseline label fails explicitly instead of silently skipping
        b["allocations"]["Missing Benchmark"] = {"bytes_per_op": 100, "allocs_per_op": 1}
        r["runtime"]["allocations"]["Fibonacci"]["bytes_per_op"] = 0
        res_miss = ci_guard.evaluate_guards(r, b)
        self.assertEqual(res_miss["status"], "fail")
        self.assertTrue(any("matched 2/3 cases" in f for f in res_miss["failures"]))


if __name__ == "__main__":
    unittest.main()
