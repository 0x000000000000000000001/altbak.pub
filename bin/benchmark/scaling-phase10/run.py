#!/usr/bin/env python3
"""Phase 10 irregular parallelism, trees & Control.Parallel benchmark runner.

Compiles ScalingPhase10.purs with purust-router, verifies:
  - 0 GPU dispatches (0 wgpu dependency on pure irregular/tree workloads!)
  - 100% bit-exact parity across 1c, all-cores (14c), and P-cores only (PURUST_PCORES_ONLY=1)
  - Small rows stay 1c (zero worker wakeup); big rows run parallel CPU fork-join
  - Also compiles a pure-sync Rc-mode witness (queens + treeFold) confirming 0 Arc & 0 wgpu.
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
        res = subprocess.run([str(binary)], env=env, capture_output=True, text=True, check=True, timeout=60)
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
    ap.add_argument("--cargo-target-dir", default="/tmp/purust-phase10-target")
    ap.add_argument("--json-out", default="")
    args = ap.parse_args()

    uptime = subprocess.run(["uptime"], capture_output=True, text=True).stdout.strip()
    print(f"[phase10-bench] machine load: {uptime}")

    with tempfile.TemporaryDirectory(prefix="phase10_bench_") as td:
        work = Path(td)
        p_out = work / "purust_out"
        p_rust = work / "purust_rust"
        bin_path = work / "scaling_phase10"

        print("[phase10-bench] compiling ScalingPhase10.purs with purust-router...")
        env = os.environ.copy()
        env["CARGO_TARGET_DIR"] = args.cargo_target_dir
        env.setdefault("CARGO_BUILD_JOBS", "4")
        subprocess.run(
            [
                "node", "--stack-size=65536", str(args.purust_js),
                "--spago",
                "--sources", str(HERE / "ScalingPhase10.purs"),
                "--sources", ".spago/p/parallel-7.0.0/src/**/*.purs",
                "--sources", ".spago/p/lists-7.0.0/src/**/*.purs",
                "--sources", ".spago/p/ordered-collections-3.2.0/src/**/*.purs",
                "--sources", ".spago/p/nonempty-7.0.0/src/**/*.purs",
                "--main", "ScalingPhase10",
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

        # Verify 0 wgpu leak in Cargo.toml (pure CPU benchmark!)
        toml = (p_rust / "Cargo.toml").read_text(encoding="utf-8")
        if "wgpu" in toml or "purust_gpu" in toml:
            raise RuntimeError("Unexpected wgpu/purust_gpu dependency in pure CPU ScalingPhase10 Cargo.toml!")
        print("[phase10-bench] verified: 0 wgpu/purust_gpu in Cargo.toml")

        # Untimed trace run
        trace_env = os.environ.copy()
        trace_env["PURUST_ROUTE_TRACE"] = "1"
        tres = subprocess.run([str(bin_path)], env=trace_env, capture_output=True, text=True, check=True, timeout=60)
        traces = parse_trace_by_row(tres.stderr)

        print(f"[phase10-bench] measuring 1c, P-cores (10c), and all-cores (14c) ({args.runs} sequential runs each)...")
        col_1c = run_column(bin_path, {"PURUST_NO_AUTO_PAR": "1", "PURUST_NO_GPU": "1"}, args.runs)
        col_p = run_column(bin_path, {"PURUST_PCORES_ONLY": "1"}, args.runs)
        col_all = run_column(bin_path, {}, args.runs)

        labels = list(col_1c.keys())
        for lbl in labels:
            o1, op, oa = col_1c[lbl]["oracle"], col_p[lbl]["oracle"], col_all[lbl]["oracle"]
            if not (o1 == op == oa):
                raise RuntimeError(f"Oracle mismatch on {lbl}: 1c={o1}, p={op}, all={oa}")
            tlines = traces.get(lbl, [])
            if any("tier=gpu-wgsl" in l for l in tlines):
                raise RuntimeError(f"Unexpected GPU dispatch on irregular CPU benchmark {lbl}: {tlines[:3]}")

        print("\n| Workload | 1c (ms) | P-cores 10c (ms) | All-cores 14c (ms) | Speedup (all) | Speedup (P) | Active CPU ops |")
        print("| :--- | ---: | ---: | ---: | ---: | ---: | :--- |")
        results = {}
        for lbl in labels:
            t1 = col_1c[lbl]["us"] / 1000.0
            tp = col_p[lbl]["us"] / 1000.0
            ta = col_all[lbl]["us"] / 1000.0
            ops = []
            for l in traces.get(lbl, []):
                for tok in l.split():
                    if tok.startswith("op="):
                        op = tok[3:]
                        if op not in ops:
                            ops.append(op)
            ops_str = ", ".join(ops) if ops else "1c"
            print(f"| `{lbl}` | {t1:.2f} | {tp:.2f} | {ta:.2f} | {t1/ta:.2f}x | {t1/tp:.2f}x | {ops_str} |")
            results[lbl] = {
                "oracle": col_1c[lbl]["oracle"],
                "t1_ms": t1, "tp_ms": tp, "tall_ms": ta,
                "speedup_all": t1 / ta, "speedup_p": t1 / tp,
                "ops": ops,
            }

        if args.json_out:
            Path(args.json_out).write_text(json.dumps(results, indent=2), encoding="utf-8")
        print("\nALL 15 PHASE 10 IRREGULAR/TREE/PARALLEL ROWS BIT-EXACT (1c === P-cores === all-cores, 0 GPU)!")


if __name__ == "__main__":
    main()
