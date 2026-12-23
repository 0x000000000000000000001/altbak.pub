#!/usr/bin/env python3
"""Sharpurs Stable/WIP selection and frozen-run contracts; no compiler is launched."""
import argparse
from contextlib import redirect_stderr, redirect_stdout
import importlib.util
import io
import json
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch

sys.dont_write_bytecode = True
ROOT = Path(__file__).resolve().parents[1]
SPEC = importlib.util.spec_from_file_location("sharp_driver", ROOT / "bin/sharp/driver.py")
driver = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(driver)
import status_suite


def arguments(mode="pure", wip_included=True):
    return argparse.Namespace(mode=mode, stable=not wip_included, wip_included=wip_included,
                              test=None, expected=None, clean=False)


def output_for(cases):
    return "".join(
        f"(Test)\n{case['label']}\n(Output & Warm-up)\n{case['value']}\n"
        "(Execution time - best of 10)\n1000.000000 μs\nBatch iterations: 32\n"
        for case in cases
    ) + f"Total exec time: {len(cases)}.000000 ms\n"


class SharpRunner(unittest.TestCase):
    def test_selection_requires_a_suite_mode(self):
        for flag in ["--stable", "--wip-included"]:
            for mode in [[], ["--ffi"], ["--fficc"]]:
                with patch.object(sys, "argv", ["driver.py", *mode, flag]):
                    opts = driver.options()
                    self.assertEqual(opts.wip_included, flag == "--wip-included")
            for mode in [["--test", "Fib"], ["--x"]]:
                with patch.object(sys, "argv", ["driver.py", *mode, flag]), \
                        redirect_stderr(io.StringIO()), self.assertRaises(SystemExit):
                    driver.options()

    def test_default_stable_with_zero_cases_exits_cleanly(self):
        buf = io.StringIO()
        with patch.object(sys, "argv", ["driver.py", "--build-only"]), \
                redirect_stdout(buf):
            driver.main()
        self.assertIn("0 stable benchmarks", buf.getvalue())
        self.assertIn("--wip-included", buf.getvalue())

    def test_snapshot_generates_app_wip_and_resolves_local_packages(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            source = root / "src/core"
            for name in ["AstTree", "ArrayMap10000"]:
                for suffix in ["", "FFI", "FFICheatcode"]:
                    for extension in [".purs", ".fs", ".cs"]:
                        path = source / f"Test/{name}/{name}{suffix}{extension}"
                        path.parent.mkdir(parents=True, exist_ok=True)
                        path.write_text(path.name)
            (source / "Test/JsonTypedAst").mkdir(parents=True, exist_ok=True)
            (source / "Test/JsonTypedAst/JsonTypedAst.purs").write_text("excluded")
            cache = root / "run/bak/sharp"
            (cache / "spago/p").mkdir(parents=True)
            port = root / "port"
            (port / "src").mkdir(parents=True)
            (port / "src/Port.purs").write_text("module Port where\n")
            (port / "spago.yaml").write_text(
                "package:\n  name: prelude\n  dependencies:\n    - control\n"
                "workspace:\n  extraPackages:\n    control:\n      path: ../outside\n")
            (cache / "spago.sharp.yaml").write_text(
                'package:\n  dependencies:\n    - prelude\nworkspace:\n'
                '  extraPackages:\n    prelude:\n      path: "port"\n')
            with patch.object(driver, "ROOT", root):
                for mode, suffix in [("pure", ""), ("ffi", "FFI"), ("fficc", "FFICheatcode")]:
                    work = root / mode
                    work.mkdir()
                    plan = driver.selected_plan(arguments(mode, wip_included=True))
                    driver.snapshot(work, arguments(mode, wip_included=True), plan=plan)
                    self.assertTrue((work / "src/AppWip.purs").is_file())
                    self.assertFalse(list((work / "src").rglob("JsonTypedAst*")))
                    generated = (work / "src/AppWip.purs").read_text()
                    self.assertIn(f"import Test.AstTree{suffix} as Case0", generated)
                    config = (work / "spago.yaml").read_text()
                    self.assertIn("    - foreign-object\n", config)
                    local = (work / ".spago/p/local-prelude/spago.yaml").read_text()
                    self.assertIn("    - control\n", local)
                    self.assertNotIn("workspace:", local)
                    self.assertIn('path: ".spago/p/local-prelude"', config)

    def test_build_records_selection_and_rejects_changed_oracles(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary) / "polypurs"
            root.mkdir()
            backend = root.parent / "sharpurs/sharpurs/bin/sharpurs-native"
            backend.parent.mkdir(parents=True)
            backend.write_text("compiler fixture")
            work = root / "work"
            work.mkdir()
            plan = driver.selected_plan(arguments("pure", wip_included=True))

            def command(argv, directory, env, name, commands):
                commands.append(argv)
                if name == "sharpurs":
                    self.assertEqual(argv[-1], "AppWip")
                    project = work / "output/Main/Program.fsproj"
                    project.parent.mkdir(parents=True, exist_ok=True)
                    project.write_text("project fixture")
                if name == "dotnet":
                    (work / "binary").mkdir(exist_ok=True)
                    (work / "binary/Program.dll").write_text("binary fixture")

            with patch.object(driver, "ROOT", root), patch.object(driver, "snapshot"), \
                    patch.object(driver, "cases_digest", return_value="sha-original") as digest_mock, \
                    patch.object(driver.native_common, "spago_cache_ready", return_value=True), \
                    patch.dict(driver.HELPERS, command=command), \
                    patch.object(driver.subprocess, "check_output", return_value="8.0.fixture"):
                driver.build(work, arguments("pure", wip_included=True), plan, {}, "dotnet")
                manifest = json.loads((work / "manifest.json").read_text())
                self.assertEqual(manifest["selection"], "wip-included")
                self.assertEqual(manifest["entry"], "AppWip")
                self.assertEqual(len(manifest["cases"]), 143)
                self.assertEqual(manifest["cases_sha256"], "sha-original")
                (work / "manifest.json").unlink()
                digest_mock.side_effect = ["sha-original", "sha-changed"]
                with self.assertRaisesRegex(RuntimeError, "changed during build"):
                    driver.build(work, arguments("pure", wip_included=True), plan, {}, "dotnet")
                self.assertFalse((work / "manifest.json").exists())

    def test_run_only_rejects_stale_selection_and_validates_every_oracle(self):
        plan = driver.selected_plan(arguments("pure", wip_included=True))
        with tempfile.TemporaryDirectory() as temporary:
            work = Path(temporary)
            manifest = {"mode": "pure", "selection": "wip-included", "test": None, "expected": None,
                        "entry": "AppWip", "cases": [c["label"] for c in plan["cases"]],
                        "cases_sha256": "sha-original",
                        "dotnet": "8.0.fixture", "binary_sha256": {}}
            (work / "manifest.json").write_text(json.dumps(manifest))
            output = output_for(plan["cases"])
            with patch.object(driver, "cases_digest", return_value="sha-original") as digest_mock, \
                    patch.object(driver.subprocess, "check_output", return_value="8.0.fixture"), \
                    patch.object(driver.subprocess, "run", return_value=subprocess.CompletedProcess([], 0, output, "")) as run, \
                    redirect_stdout(io.StringIO()), redirect_stderr(io.StringIO()):
                stable_plan = {**plan, "selection": "stable"}
                with self.assertRaisesRegex(RuntimeError, "selection differs"):
                    driver.execute(work, arguments("pure", wip_included=False), stable_plan, {}, "dotnet")
                digest_mock.return_value = "sha-changed"
                with self.assertRaisesRegex(RuntimeError, "oracles changed"):
                    driver.execute(work, arguments("pure", wip_included=True), plan, {}, "dotnet")
                run.assert_not_called()
                digest_mock.return_value = "sha-original"
                run.return_value.stdout = output_for(plan["cases"][:14])
                with self.assertRaisesRegex(ValueError, "Expected exactly 143"):
                    driver.execute(work, arguments("pure", wip_included=True), plan, {}, "dotnet")
                run.return_value.stdout = output.replace("\n75025000\n", "\n75025001\n", 1)
                with self.assertRaisesRegex(ValueError, "expected '75025000'"):
                    driver.execute(work, arguments("pure", wip_included=True), plan, {}, "dotnet")
                run.return_value.stdout = output
                driver.execute(work, arguments("pure", wip_included=True), plan, {}, "dotnet")
                checked = json.loads((work / "validated.json").read_text())
                self.assertEqual(len(checked["values"]), 143)
                self.assertEqual(checked["selection"], "wip-included")


if __name__ == "__main__":
    unittest.main()
