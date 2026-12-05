#!/usr/bin/env python3
"""Sharpurs WIP selection and frozen-run contracts; no compiler is launched."""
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
import library_suite


def arguments(mode="pure", include=True):
    return argparse.Namespace(mode=mode, include_library=include, test=None,
                              expected=None, clean=False)


def output_section(mode):
    cases = driver.VALIDATOR["expected_cases"](mode)
    return "".join(f"(Test)\n{case['label']}\n(Output & Warm-up)\n{case['value']}\n"
                   "(Execution time - best of 10)\n1000.000000 μs\nBatch iterations: 32\n"
                   for case in cases) + ("" if mode == "wip" else f"Total exec time: {len(cases)} ms\n")


class SharpRunner(unittest.TestCase):
    def test_wip_requires_a_core_mode(self):
        for mode in [[], ["--ffi"], ["--fficc"]]:
            with patch.object(sys, "argv", ["driver.py", *mode, "--wip-included"]):
                self.assertTrue(driver.options().include_library)
        for mode in [["--test", "Fib"], ["--x"]]:
            with patch.object(sys, "argv", ["driver.py", *mode, "--wip-included"]), \
                    redirect_stderr(io.StringIO()), self.assertRaises(SystemExit):
                driver.options()

    def test_snapshot_selects_native_library_files_and_dependencies(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            source = root / "src"
            for name in library_suite.SUPPORT_SOURCES:
                path = source / name
                path.parent.mkdir(parents=True, exist_ok=True)
                path.write_text("import App as Core\nimport Test.ArrayMap10000 as Selected\n")
            for suffix in ["", "FFI", "FFICheatcode"]:
                for extension in [".purs", ".fs", ".cs"]:
                    path = source / "Test/ArrayMap10000" / ("ArrayMap10000" + suffix + extension)
                    path.parent.mkdir(parents=True, exist_ok=True)
                    path.write_text(path.name)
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
            with patch.object(driver, "ROOT", root), \
                    patch.dict(driver.HELPERS["snapshot_sources"].__globals__, ROOT=root), \
                    patch.object(library_suite, "SOURCE_ROOT", source):
                for mode, suffix in [("pure", ""), ("ffi", "FFI"), ("fficc", "FFICheatcode")]:
                    work = root / mode
                    work.mkdir()
                    driver.snapshot(work, arguments(mode))
                    native = sorted(path.name for path in (work / "src/Test/ArrayMap10000").iterdir())
                    self.assertEqual(native, ["ArrayMap10000" + suffix + ext for ext in [".cs", ".fs", ".purs"]])
                    config = (work / "spago.yaml").read_text()
                    self.assertIn("    - foreign-object\n", config)
                    local = (work / ".spago/p/local-prelude/spago.yaml").read_text()
                    self.assertIn("    - control\n", local)
                    self.assertNotIn("workspace:", local)
                    self.assertIn('path: ".spago/p/local-prelude"', config)
                    if suffix:
                        self.assertIn("import App" + suffix + " as Core", (work / "src/AppAll.purs").read_text())
                core = root / "core"
                core.mkdir()
                driver.snapshot(core, arguments(include=False))
                self.assertFalse((core / "src/AppLibrary.purs").exists())

    def test_build_records_selection_and_rejects_changed_library(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary) / "altbak"
            root.mkdir()
            backend = root.parent / "sharpurs/sharpurs/bin/sharpurs-native"
            backend.parent.mkdir(parents=True)
            backend.write_text("compiler fixture")
            work = root / "work"
            work.mkdir()
            def command(argv, directory, env, name, commands):
                commands.append(argv)
                if name == "sharpurs":
                    self.assertEqual(argv[-1], "AppAll")
                    project = work / "output/Main/Program.fsproj"
                    project.parent.mkdir(parents=True, exist_ok=True)
                    project.write_text("project fixture")
                if name == "dotnet":
                    (work / "binary").mkdir(exist_ok=True)
                    (work / "binary/Program.dll").write_text("binary fixture")
            with patch.object(driver, "ROOT", root), patch.object(driver, "snapshot"), \
                    patch.object(driver, "library_inputs", return_value={"source": "original"}) as inputs, \
                    patch.object(driver.native_common, "spago_cache_ready", return_value=True), \
                    patch.dict(driver.HELPERS, command=command), \
                    patch.object(driver.subprocess, "check_output", return_value="8.0.fixture"):
                driver.build(work, arguments(), {}, "dotnet")
                manifest = json.loads((work / "manifest.json").read_text())
                self.assertTrue(manifest["include_library"])
                self.assertEqual(manifest["library_inputs"], {"source": "original"})
                (work / "manifest.json").unlink()
                inputs.side_effect = [{"source": "original"}, {"source": "changed"}]
                with self.assertRaisesRegex(RuntimeError, "changed during build"):
                    driver.build(work, arguments(), {}, "dotnet")
                self.assertFalse((work / "manifest.json").exists())

    def test_run_only_rejects_stale_or_missing_wip_and_validates_every_oracle(self):
        with tempfile.TemporaryDirectory() as temporary:
            work = Path(temporary)
            manifest = {"mode": "pure", "test": None, "expected": None,
                        "include_library": True, "library_inputs": {"source": "original"},
                        "dotnet": "8.0.fixture", "binary_sha256": {}}
            (work / "manifest.json").write_text(json.dumps(manifest))
            output = output_section("pure") + driver.VALIDATOR["LIBRARY_MARKER"] + "\n" + output_section("wip")
            with patch.object(driver, "library_inputs", return_value={"source": "original"}) as inputs, \
                    patch.object(driver.subprocess, "check_output", return_value="8.0.fixture"), \
                    patch.object(driver.subprocess, "run", return_value=subprocess.CompletedProcess([], 0, output, "")) as run, \
                    redirect_stdout(io.StringIO()), redirect_stderr(io.StringIO()):
                with self.assertRaisesRegex(RuntimeError, "selection differs"):
                    driver.execute(work, arguments(include=False), {}, "dotnet")
                inputs.return_value = {"source": "changed"}
                with self.assertRaisesRegex(RuntimeError, "sources or oracles changed"):
                    driver.execute(work, arguments(), {}, "dotnet")
                run.assert_not_called()
                inputs.return_value = {"source": "original"}
                run.return_value.stdout = output_section("pure")
                with self.assertRaisesRegex(ValueError, "Missing excluded WIP"):
                    driver.execute(work, arguments(), {}, "dotnet")
                run.return_value.stdout = output.replace("\n75025000\n", "\n75025001\n", 1)
                with self.assertRaisesRegex(ValueError, "expected '75025000'"):
                    driver.execute(work, arguments(), {}, "dotnet")
                run.return_value.stdout = output
                driver.execute(work, arguments(), {}, "dotnet")
                checked = json.loads((work / "validated.json").read_text())
                self.assertEqual(len(checked["values"]), 14)
                self.assertEqual(len(checked["library"]["values"]), 89)


if __name__ == "__main__":
    unittest.main()
