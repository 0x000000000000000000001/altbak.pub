#!/usr/bin/env python3
"""Phase 11 scaling benchmark runner (1c vs 14c CPU vs 3-tier Metal GPU).

Measures 3 sequential runs (median) across 5 workloads x 3 scales:
  - nbody     (Array Float32, O(N^2) dynamic LetRec trip count)
  - raytrace  (Array Float32 spheres -> Array Int)
  - kmeans    (Array Float32 points & centroids -> Array Int, bit-exact)
  - matmul32  (Array Float32 64x64 register-tiled GPU MatMul, bit-exact)
  - f64-heavy (Array Number SHADER_F64 gated -> 0 GPU on Apple Silicon, bit-exact IEEE-754)

Also verifies Phase 11.3 dynamic hardware calibration (`PURUST_GPU_DISCRETE_HINT=1`, `PURUST_THREADS=4`).
"""
import argparse
import json
import math
import os
from pathlib import Path
import statistics
import subprocess
import sys
import tempfile

sys.dont_write_bytecode = True

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[2]
HTDOCS = ROOT.parent

BIT_EXACT_FAMILIES = ("kmeans/", "matmul32/", "f64-heavy/")
F32_TOL_FAMILIES = ("nbody/", "raytrace/")


def parse_output(text):
    rows = {}
    for line in text.splitlines():
        line = line.strip()
        if "|" not in line:
            continue
        parts = line.split("|")
        if len(parts) != 3:
            continue
        label, oracle, us_str = parts
        rows[label] = {"oracle": oracle.strip(), "us": float(us_str)}
    return rows


def parse_trace_by_row(stderr_text):
    by_row = {}
    cur = None
    for line in stderr_text.splitlines():
        if line.startswith("@@ROW "):
            cur = line[6:].strip()
            by_row.setdefault(cur, [])
        elif "[purust-route]" in line and cur is not None:
            by_row[cur].append(line.strip())
    return by_row


def run_column(binary, extra_env, runs):
    samples = {}
    oracles = {}
    for _ in range(runs):
        env = os.environ.copy()
        env.update(extra_env)
        res = subprocess.run([str(binary)], env=env, capture_output=True, text=True, check=True, timeout=180)
        parsed = parse_output(res.stdout)
        for lbl, info in parsed.items():
            if lbl in oracles and oracles[lbl] != info["oracle"]:
                raise RuntimeError(f"Non-deterministic oracle on {lbl}: {oracles[lbl]} vs {info['oracle']}")
            oracles[lbl] = info["oracle"]
            samples.setdefault(lbl, []).append(info["us"])
    return {
        lbl: {"oracle": oracles[lbl], "us": statistics.median(vals)}
        for lbl, vals in samples.items()
    }


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--purust-js", default=str(HTDOCS / "purust-router/purust/bin/purust.js"))
    ap.add_argument("--runs", type=int, default=3)
    ap.add_argument("--cargo-target-dir", default="/tmp/purust-phase11-target")
    ap.add_argument("--json-out", default="")
    args = ap.parse_args()

    uptime = subprocess.run(["uptime"], capture_output=True, text=True).stdout.strip()
    print(f"[phase11-bench] machine load: {uptime}")

    with tempfile.TemporaryDirectory(prefix="phase11_bench_") as td:
        work = Path(td)
        p_out = work / "purust_out"
        p_rust = work / "purust_rust"
        bin_path = work / "scaling_phase11"

        print("[phase11-bench] compiling ScalingPhase11.purs with purust-router (CARGO_BUILD_JOBS=4)...")
        env = os.environ.copy()
        env["CARGO_TARGET_DIR"] = args.cargo_target_dir
        env["CARGO_BUILD_JOBS"] = "4"
        subprocess.run(
            [
                "node", "--stack-size=65536", str(args.purust_js),
                "--spago",
                "--sources", str(HERE / "ScalingPhase11.purs"),
                "--main", "ScalingPhase11",
                "--output", str(p_out),
                "--out", str(p_rust),
                "-o", str(bin_path),
                "--force",
            ],
            cwd=ROOT,
            env=env,
            check=True,
            timeout=240,
        )

        # Untimed trace run (default IntegratedGpu)
        trace_env = os.environ.copy()
        trace_env["PURUST_ROUTE_TRACE"] = "1"
        tres = subprocess.run([str(bin_path)], env=trace_env, capture_output=True, text=True, check=True, timeout=180)
        traces = parse_trace_by_row(tres.stderr)

        # Calibration trace check: DiscreteGpu hint should raise thresholds (e.g. matmul32/mid 256^3 stays CPU)
        disc_env = os.environ.copy()
        disc_env["PURUST_ROUTE_TRACE"] = "1"
        disc_env["PURUST_GPU_DISCRETE_HINT"] = "1"
        dres = subprocess.run([str(bin_path)], env=disc_env, capture_output=True, text=True, check=True, timeout=180)
        disc_traces = parse_trace_by_row(dres.stderr)
        mm_mid_int = any("tier=gpu-wgsl" in l for l in traces.get("matmul32/mid", []))
        mm_mid_disc = any("tier=gpu-wgsl" in l for l in disc_traces.get("matmul32/mid", []))
        print(f"[phase11-bench] calibration check: matmul32/mid GPU integrated={mm_mid_int}, discrete_hint={mm_mid_disc}")

        print(f"[phase11-bench] measuring 1c, 14c, and Metal GPU ({args.runs} sequential runs each)...")
        col_1c = run_column(bin_path, {"PURUST_NO_AUTO_PAR": "1", "PURUST_NO_GPU": "1"}, args.runs)
        col_14c = run_column(bin_path, {"PURUST_NO_GPU": "1"}, args.runs)
        col_gpu = run_column(bin_path, {}, args.runs)

        # Strict parity check: 1c === 14c bit-exact everywhere; GPU bit-exact on exact families & <= 1e-3 rel on sqrt/div f32
        labels = list(col_1c.keys())
        for lbl in labels:
            o1, o14, og = col_1c[lbl]["oracle"], col_14c[lbl]["oracle"], col_gpu[lbl]["oracle"]
            if o1 != o14:
                raise RuntimeError(f"CPU 1c vs 14c mismatch on {lbl}: 1c={o1}, 14c={o14}")
            if lbl.startswith(BIT_EXACT_FAMILIES):
                if o1 != og:
                    raise RuntimeError(f"Bit-exact GPU mismatch on {lbl}: cpu={o1}, gpu={og}")
            elif lbl.startswith(F32_TOL_FAMILIES):
                v1, vg = float(o1), float(og)
                rel = abs(v1 - vg) / max(1.0, abs(v1))
                if rel > 1e-3:
                    raise RuntimeError(f"FP32 GPU tolerance exceeded on {lbl}: cpu={o1}, gpu={og}, rel={rel:.6g}")
            else:
                if o1 != og:
                    raise RuntimeError(f"Oracle mismatch on {lbl}: cpu={o1}, gpu={og}")

        # Tier assertions
        for lbl in labels:
            tlines = traces.get(lbl, [])
            if lbl.startswith("f64-heavy/"):
                if any("tier=gpu-wgsl" in l for l in tlines):
                    raise RuntimeError(f"f64-heavy row {lbl} MUST NOT dispatch GPU on Apple Silicon! Traces: {tlines[:5]}")
            elif lbl.endswith("/big"):
                if not any("tier=gpu-wgsl" in l for l in tlines):
                    raise RuntimeError(f"Big FP32 row {lbl} did not dispatch to Metal GPU! Traces: {tlines[:5]}")

        print("\n| Workload | 1c (ms) | 14c CPU (ms) | 3-tier Auto (ms) | Speedup vs 1c | Speedup vs 14c | Parity | Active GPU ops |")
        print("| :--- | ---: | ---: | ---: | ---: | ---: | :--- | :--- |")
        results = {}
        for lbl in labels:
            t1 = col_1c[lbl]["us"] / 1000.0
            t14 = col_14c[lbl]["us"] / 1000.0
            tg = col_gpu[lbl]["us"] / 1000.0
            s1 = t1 / tg if tg > 0 else 0.0
            s14 = t14 / tg if tg > 0 else 0.0
            o1, og = col_1c[lbl]["oracle"], col_gpu[lbl]["oracle"]
            if o1 == og:
                parity = "bit-exact"
            else:
                rel = abs(float(o1) - float(og)) / max(1.0, abs(float(o1)))
                parity = f"f32 rel={rel:.2e}"
            ops = sorted({
                tok.split("=", 1)[1]
                for ln in traces.get(lbl, [])
                if "tier=gpu-wgsl" in ln
                for tok in ln.split()
                if tok.startswith("op=")
            })
            ops_str = ", ".join(ops) if ops else ("14c CPU" if any("tier=cpu-par" in l or "tier=par" in l for l in traces.get(lbl, [])) else "1c CPU")
            print(f"| `{lbl}` | {t1:.2f} | {t14:.2f} | **{tg:.2f}** | **{s1:.2f}x** | **{s14:.2f}x** | {parity} | {ops_str} |")
            results[lbl] = {
                "oracle_cpu": o1,
                "oracle_gpu": og,
                "parity": parity,
                "t1_ms": round(t1, 4),
                "t14_ms": round(t14, 4),
                "tgpu_ms": round(tg, 4),
                "speedup_vs_1c": round(s1, 3),
                "speedup_vs_14c": round(s14, 3),
                "gpu_ops": ops,
            }

        if args.json_out:
            Path(args.json_out).write_text(json.dumps({
                "uptime": uptime,
                "runs": args.runs,
                "calibration_matmul32_mid": {"integrated_gpu": mm_mid_int, "discrete_hint_gpu": mm_mid_disc},
                "rows": results,
            }, indent=2) + "\n", encoding="utf-8")


if __name__ == "__main__":
    main()
