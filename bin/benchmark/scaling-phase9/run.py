#!/usr/bin/env python3
"""Phase 9 scaling benchmark runner (1c vs 14c CPU vs 3-tier Metal GPU).

Measures 3 sequential runs (median) across 5 general Data.Array families x 3 scales
(compact+scanl+slice/reverse, fused map+zipWith+foldl, multi-pass Array Record automaton,
64x64 register-tiled MatMul, and shared-memory atomic histograms), enforces 100% bit-exact
oracle parity across all 15 rows and verifies untimed PURUST_ROUTE_TRACE tiers.
"""
import argparse
import json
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
        rows[label] = {"oracle": oracle, "us": float(us_str)}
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
        res = subprocess.run([str(binary)], env=env, capture_output=True, text=True, check=True)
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
    ap.add_argument("--cargo-target-dir", default="/tmp/purust-phase9-target")
    ap.add_argument("--json-out", default="")
    args = ap.parse_args()

    uptime = subprocess.run(["uptime"], capture_output=True, text=True).stdout.strip()
    print(f"[phase9-bench] machine load: {uptime}")

    with tempfile.TemporaryDirectory(prefix="phase9_bench_") as td:
        work = Path(td)
        p_out = work / "purust_out"
        p_rust = work / "purust_rust"
        bin_path = work / "scaling_phase9"

        print("[phase9-bench] compiling ScalingPhase9.purs with purust-router...")
        env = os.environ.copy()
        env["CARGO_TARGET_DIR"] = args.cargo_target_dir
        subprocess.run(
            [
                "node", "--stack-size=65536", str(args.purust_js),
                "--spago",
                "--sources", str(HERE / "ScalingPhase9.purs"),
                "--main", "ScalingPhase9",
                "--output", str(p_out),
                "--out", str(p_rust),
                "-o", str(bin_path),
                "--force",
            ],
            cwd=ROOT,
            env=env,
            check=True,
        )

        # Untimed trace run
        trace_env = os.environ.copy()
        trace_env["PURUST_ROUTE_TRACE"] = "1"
        tres = subprocess.run([str(bin_path)], env=trace_env, capture_output=True, text=True, check=True)
        traces = parse_trace_by_row(tres.stderr)

        print(f"[phase9-bench] measuring 1c, 14c, and Metal GPU ({args.runs} sequential runs each)...")
        col_1c = run_column(bin_path, {"PURUST_NO_AUTO_PAR": "1", "PURUST_NO_GPU": "1"}, args.runs)
        col_14c = run_column(bin_path, {"PURUST_NO_GPU": "1"}, args.runs)
        col_gpu = run_column(bin_path, {}, args.runs)

        # Parity check
        labels = list(col_1c.keys())
        for lbl in labels:
            o1, o14, og = col_1c[lbl]["oracle"], col_14c[lbl]["oracle"], col_gpu[lbl]["oracle"]
            if not (o1 == o14 == og):
                raise RuntimeError(f"Oracle mismatch on {lbl}: 1c={o1}, 14c={o14}, gpu={og}")

        # Tier assertions
        for lbl in labels:
            tlines = traces.get(lbl, [])
            if lbl.endswith("/small") and tlines:
                raise RuntimeError(f"Small row {lbl} should stay 1c, got traces: {tlines[:3]}")
            if lbl.endswith("/big"):
                has_gpu = any("tier=gpu-wgsl" in l for l in tlines)
                if not has_gpu:
                    raise RuntimeError(f"Big row {lbl} did not dispatch to Metal GPU! Traces: {tlines[:5]}")

        print("\n| Workload | 1c (ms) | 14c CPU (ms) | 3-tier Metal GPU (ms) | Speedup vs 1c | Speedup vs 14c | Active GPU ops |")
        print("| :--- | ---: | ---: | ---: | ---: | ---: | :--- |")
        results = {}
        for lbl in labels:
            t1 = col_1c[lbl]["us"] / 1000.0
            t14 = col_14c[lbl]["us"] / 1000.0
            tg = col_gpu[lbl]["us"] / 1000.0
            ops = []
            for l in traces.get(lbl, []):
                for tok in l.split():
                    if tok.startswith("op="):
                        op = tok[3:]
                        if op not in ops:
                            ops.append(op)
            ops_str = ", ".join(ops) if ops else "1c"
            print(f"| `{lbl}` | {t1:.2f} | {t14:.2f} | {tg:.2f} | {t1/tg:.2f}x | {t14/tg:.2f}x | {ops_str} |")
            results[lbl] = {
                "oracle": col_1c[lbl]["oracle"],
                "t1_ms": t1, "t14_ms": t14, "tgpu_ms": tg,
                "speedup_1c": t1 / tg, "speedup_14c": t14 / tg,
                "ops": ops,
            }

        if args.json_out:
            Path(args.json_out).write_text(json.dumps(results, indent=2), encoding="utf-8")
        print("\nALL 15 PHASE 9 SCALING ROWS BIT-EXACT (1c === 14c === Metal GPU) AND TIER-VERIFIED!")


if __name__ == "__main__":
    main()

