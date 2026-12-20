#!/usr/bin/env python3
"""Mechanical guardrails for Adaptive Multi-Core & GPU Scaling (Phase 5.4).

Verifies automatically (no manual judgment):
  1. Source opacity across bin/benchmark/scaling-*/:
     - 0 GPU / Purwgsl / Purust / backend-specific imports or symbols in *.purs
     - 0 foreign imports and 0 sibling .rs/.go/.wgsl/.js files
     - 3 scales (small, mid, big) present per workload family
  2. Core stresstest (Stable) isolation:
     - Compiling Stable Core benchmarks (e.g. Test.ArrayOps) with default purust
       emits 0 wgpu/pollster/purust_gpu dependencies and 0 PURUST_ROUTE_TRACE=1 lines.
     - Compiling with gopurs-native emits 0 parallel dispatches under GOPURS_ROUTE_TRACE=1.
  3. Optional results JSON audit (--results):
     - 100% bit-exact oracle parity across all 12 rows x all 7 columns
     - small rows stay 1c, f64-wave stays on CPU, Bend 2 big rows dispatch to Metal GPU.
"""
import argparse
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile

sys.dont_write_bytecode = True

ROOT = Path(__file__).resolve().parents[2]
HTDOCS = ROOT.parent

sys.path.insert(0, str(ROOT / "bin/benchmark/scaling-bend2"))
from run import EXPECTED_ROWS, validate_scaling_sources  # noqa: E402


def check_stable_core_trace(purust_js, gopurs_bin, cargo_target_dir):
    """Verify Core stresstest (Stable) emits 0 GPU deps and 0 route trace lines."""
    stable_driver = (
        "module CoreTraceGuard where\n"
        "import Prelude\n"
        "import Effect (Effect)\n"
        "import Effect.Console (log)\n"
        "import Test.ArrayOps as ArrayOps\n"
        "import Test.ArrayMap10000 as ArrayMap10000\n"
        "import Test.ArrayFilter10000 as ArrayFilter10000\n"
        "import Test.ArrayFoldlSum10000 as ArrayFoldlSum10000\n"
        "import Test.ArrayZipUnzip10000 as ArrayZipUnzip10000\n"
        "main :: Effect Unit\n"
        "main = do\n"
        "  a1 <- ArrayOps.prepare >>= identity\n"
        "  a2 <- ArrayMap10000.prepare >>= identity\n"
        "  a3 <- ArrayFilter10000.prepare >>= identity\n"
        "  a4 <- ArrayFoldlSum10000.prepare >>= identity\n"
        "  a5 <- ArrayZipUnzip10000.prepare >>= identity\n"
        "  log (show (a1 + a2 + a3 + a4 + a5))\n"
    )
    with tempfile.TemporaryDirectory(prefix="core_trace_guard_") as td:
        work = Path(td)
        drv = work / "CoreTraceGuard.purs"
        drv.write_text(stable_driver, encoding="utf-8")

        # 1) purust check
        p_out = work / "purust_out"
        p_rust = work / "purust_rust"
        subprocess.run(
            [
                "node", str(purust_js),
                "--spago",
                "--sources", str(drv),
                "--main", "CoreTraceGuard",
                "--output", str(p_out),
                "--out", str(p_rust),
                "--force",
            ],
            cwd=ROOT,
            check=True,
            capture_output=True,
            text=True,
        )
        toml = (p_rust / "Cargo.toml").read_text(encoding="utf-8")
        for tok in ("wgpu", "pollster", "purust_gpu"):
            if tok in toml:
                raise RuntimeError(f"Core Stable leak: '{tok}' appeared in Cargo.toml for Stable array benchmarks")
        if (p_rust / "purust_gpu").exists():
            raise RuntimeError("Core Stable leak: purust_gpu crate emitted for Stable array benchmarks")

        env = os.environ.copy()
        if cargo_target_dir:
            env["CARGO_TARGET_DIR"] = str(cargo_target_dir)
        subprocess.run(
            ["cargo", "build", "--release", "--manifest-path", str(p_rust / "Cargo.toml")],
            env=env,
            check=True,
            capture_output=True,
            text=True,
        )
        target_root = Path(cargo_target_dir) if cargo_target_dir else (p_rust / "target")
        run_env = os.environ.copy()
        run_env["PURUST_ROUTE_TRACE"] = "1"
        res = subprocess.run(
            [str(target_root / "release/purust_output")],
            env=run_env,
            capture_output=True,
            text=True,
            check=True,
        )
        route_lines = [ln for ln in res.stderr.splitlines() if "[purust-route]" in ln]
        if route_lines:
            raise RuntimeError(
                f"Core Stable guardrail failed: PURUST_ROUTE_TRACE=1 emitted {len(route_lines)} lines:\n"
                + "\n".join(route_lines[:10])
            )
        print("[guardrail] Core Stable purust check OK (5 Stable Array benchmarks: 0 wgpu deps, 0 PURUST_ROUTE_TRACE lines)")

        # 2) gopurs check (optional if gopurs-native exists)
        if gopurs_bin and Path(gopurs_bin).is_file() and (HTDOCS / "altbak.pub-gopurs").is_dir():
            g_out = work / "gopurs_out"
            g_bin = work / "gopurs_stable"
            subprocess.run(
                [
                    str(gopurs_bin),
                    "--spago",
                    "--sources", str(drv),
                    "--main", "CoreTraceGuard",
                    "--output", str(g_out),
                    "-o", str(g_bin),
                    "--force",
                ],
                cwd=HTDOCS / "altbak.pub-gopurs",
                check=True,
                capture_output=True,
                text=True,
            )
            g_env = os.environ.copy()
            g_env["GOPURS_ROUTE_TRACE"] = "1"
            gres = subprocess.run([str(g_bin)], env=g_env, capture_output=True, text=True, check=True)
            g_par = [ln for ln in gres.stderr.splitlines() if "-> par" in ln or "tier=par" in ln]
            if g_par:
                raise RuntimeError(
                    f"Core Stable guardrail failed: GOPURS_ROUTE_TRACE=1 emitted {len(g_par)} parallel lines:\n"
                    + "\n".join(g_par[:10])
                )
            print("[guardrail] Core Stable gopurs check OK (5 Stable Array benchmarks: 0 parallel dispatches)")


def audit_results_json(path):
    data = json.loads(Path(path).read_text(encoding="utf-8"))
    cols = data["columns"]
    required_cols = {"js_es", "c_o3", "gopurs_1c", "gopurs_auto", "purust_1c", "purust_2tier", "purust_3tier"}
    missing_cols = required_cols - set(cols.keys())
    if missing_cols:
        raise RuntimeError(f"Results JSON missing columns: {sorted(missing_cols)}")
    for lbl, expected in EXPECTED_ROWS:
        for cname in sorted(required_cols):
            got = cols[cname][lbl]["oracle"]
            if got != expected:
                raise RuntimeError(f"Results JSON oracle mismatch {lbl}/{cname}: {got} != {expected}")
    p_tiers = data["tiers"]["purust_3tier"]
    g_tiers = data["tiers"]["gopurs_auto"]
    for lbl, _ in EXPECTED_ROWS:
        if lbl.endswith("/small") and (p_tiers[lbl] != "1c" or g_tiers[lbl] != "1c"):
            raise RuntimeError(f"Results JSON tier violation on {lbl}: purust={p_tiers[lbl]}, gopurs={g_tiers[lbl]}")
        if lbl.startswith("f64-wave/") and "GPU" in p_tiers[lbl]:
            raise RuntimeError(f"Results JSON f64 GPU violation on {lbl}: {p_tiers[lbl]}")
    for big_lbl in ("gameoflife/big", "mandelbrot/big", "merkle/big"):
        if "Metal GPU" not in p_tiers[big_lbl]:
            raise RuntimeError(f"Results JSON big GPU violation on {big_lbl}: {p_tiers[big_lbl]}")
    print(f"[guardrail] Results JSON audit OK ({len(EXPECTED_ROWS)} rows x {len(required_cols)} cols, 100% bit-exact parity + tiers)")


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--purust-js", default=str(HTDOCS / "purust-router/purust/bin/purust.js"))
    ap.add_argument("--gopurs-bin", default=str(HTDOCS / "gopurs/gopurs/bin/gopurs-native"))
    ap.add_argument("--cargo-target-dir", default="/tmp/purust-phase3-target")
    ap.add_argument("--skip-core-trace", action="store_true")
    ap.add_argument("--results", help="Audit a scaling-bend2 results JSON file")
    args = ap.parse_args()

    n_purs = validate_scaling_sources()
    print(f"[guardrail] Source opacity OK ({n_purs} scaling .purs files checked, 0 GPU/FFI imports)")

    if not args.skip_core_trace:
        check_stable_core_trace(args.purust_js, args.gopurs_bin, args.cargo_target_dir)

    if args.results:
        audit_results_json(args.results)

    print("ALL SCALING GUARDRAILS PASSED!")


if __name__ == "__main__":
    main()
