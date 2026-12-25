#!/usr/bin/env python3
"""Build and measure the 4/5 pypurs Extended benchmarks across 3 independent processes."""
import argparse
from datetime import datetime, timezone
import json
import os
from pathlib import Path
import re
import shutil
import statistics
import subprocess
import sys
import tempfile

sys.dont_write_bytecode = True
ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "bin/benchmark"))
from status_suite import ROW, copy_suite_sources, suite_config

PYPURS_NATIVE = ROOT.parent / "pypurs/pypurs/bin/pypurs-native"
PYPURS_JS = ROOT.parent / "pypurs/pypurs/bin/pypurs.js"

APP_X4 = """module AppX4 where

import Prelude

import Effect (Effect)
import Effect.Console (log)
import Effect.Class (liftEffect)
import Effect.Aff (launchAff_)
import Bench (formatNumber)
import Bench.Extended (runBenchSync, runBenchAff)
import Test.AffOperations as AffOperations
import Test.FileOps as FileOps
import Test.STArray as STArray
import Test.StringOps as StringOps

main :: Effect Unit
main = do
  t15 <- runBenchSync FileOps.describe FileOps.act
  t16 <- runBenchSync STArray.describe STArray.act
  t17 <- runBenchSync StringOps.describe StringOps.act
  launchAff_ do
    t18 <- runBenchAff AffOperations.describe AffOperations.act
    let totalMs = (t15 / 1000.0) + (t16 / 1000.0) + (t17 / 1000.0) + (t18 / 1000.0)
    liftEffect $ log $ "\\n==================================================\\n\\nTotal exec time: " <> formatNumber totalMs <> " ms\\n"
"""

EXPECTED = [
    ("File I/O", "File I/O (10k writes/reads):", "10000", 0.0),
    ("STArray Operations", "STArray Operations:", "10", 0.0),
    ("String Operations", "String Operations (1k Regex/Split):", "2000", 0.0),
    ("Aff Operations", "Aff Operations (Asynchronous Delays)", "10", 9000.0),
]


def detect_python(preferred=None):
    for exe in [preferred, os.environ.get("PYPURS_PYTHON"), "python3.13", "python3.12", "python3"]:
        if exe:
            found = shutil.which(exe)
            if found:
                return found
    return sys.executable


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--processes", type=int, default=3)
    parser.add_argument("--python")
    parser.add_argument("--output", type=Path, default=ROOT / "var/benchmark/pypurs-extended-final.json")
    args = parser.parse_args()

    py_exe = detect_python(args.python)
    py_ver = subprocess.check_output([py_exe, "--version"], text=True).strip()
    env = dict(os.environ)
    bin_dirs = [str(p) for p in (ROOT.parent / "pypurs/pypurs/node_modules/.bin",) if p.is_dir()]
    if bin_dirs:
        env["PATH"] = env.get("PATH", "") + os.pathsep + os.pathsep.join(bin_dirs)

    with tempfile.TemporaryDirectory(prefix="polypurs-pypurs-ext-") as tmp:
        work = Path(tmp) / "ext"
        work.mkdir(parents=True)
        copy_suite_sources(work / "src", source_root=ROOT / "src", suffixes={".purs", ".py"})
        ext_root = ROOT / "src/extended"
        for src in ext_root.rglob("*"):
            if src.is_file() and src.suffix in {".purs", ".py"}:
                dst = work / "src" / src.relative_to(ext_root)
                dst.parent.mkdir(parents=True, exist_ok=True)
                shutil.copyfile(src, dst)
        (work / "src/AppX4.purs").write_text(APP_X4)
        base = ROOT / "run/bak/pypurs"
        pypurs_parent = (ROOT.parent / "pypurs").resolve()
        yaml_text = (base / "spago.pypurs.yaml").read_text().replace("../pypurs/", f"{pypurs_parent}/")
        (work / "spago.yaml").write_text(suite_config(yaml_text))
        if (base / "spago.lock").is_file():
            shutil.copyfile(base / "spago.lock", work / "spago.lock")
        if (base / ".spago").is_dir():
            shutil.copytree(base / ".spago", work / ".spago", symlinks=False)
        subprocess.run(["spago", "fetch"], cwd=work, env=env, check=True, stdout=subprocess.DEVNULL)
        pypurs_cmd = [str(PYPURS_NATIVE)] if PYPURS_NATIVE.is_file() else ["node", "--stack-size=4096", str(PYPURS_JS)]
        subprocess.run(pypurs_cmd + ["--main", "AppX4"], cwd=work, env=env, check=True)
        (work / "var").mkdir(exist_ok=True)

        per_case = {name: [] for name, _, _, _ in EXPECTED}
        for p_idx in range(args.processes):
            out = subprocess.check_output([py_exe, "-B", "./output/AppX4/main.py"], cwd=work, env=env, text=True)
            rows = ROW.findall(out)
            assert len(rows) == len(EXPECTED), f"Expected {len(EXPECTED)} rows, got {len(rows)}"
            for (label, val, us_s), (name, exp_label, exp_val, min_us) in zip(rows, EXPECTED):
                assert label.strip() == exp_label, f"{label!r} != {exp_label!r}"
                assert val.strip() == exp_val, f"{name}: {val!r} != {exp_val!r}"
                us = float(us_s)
                assert us >= min_us, f"{name}: {us} < {min_us}"
                per_case[name].append(us)
            print(f"[ext proc {p_idx + 1}/{args.processes}] " + ", ".join(f"{n}={per_case[n][-1]:.2f}us" for n, _, _, _ in EXPECTED), flush=True)

    results = {}
    for name, _, _, _ in EXPECTED:
        runs = per_case[name]
        results[name] = {"median_us": statistics.median(runs), "runs_us": runs}
    archive = {
        "created_at_utc": datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
        "python_version": py_ver,
        "results": results,
    }
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(archive, indent=2) + "\n")
    print(f"Wrote {args.output}", flush=True)


if __name__ == "__main__":
    main()
