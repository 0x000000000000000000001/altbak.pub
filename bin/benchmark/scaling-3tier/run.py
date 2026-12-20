#!/usr/bin/env python3
"""Build and measure the 3-tier scaling demo (JS, C -O3, purust 1c, 2-tier, 3-tier).

Measures 3 compute-heavy 32-bit bit-exact workloads (bitmix64, Mandelbrot Q16.16,
Monte Carlo PCG32) across 3 scales (100, 10k, 1M / 1024^2), asserting 100% bit-exact
oracle parity across all 5 columns and reporting the median of 3 independent runs.
"""
import argparse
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

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[2]
ROW_RE = re.compile(
    r"\(Test\)\s*\n\s*([^\n]+)\s*\n\s*\(Output & Warm-up\)\s*\n\s*(-?\d+)\s*\n"
    r".*?\(Execution time - best of 10\)\s*\n\s*([0-9.]+)\s+μs\s*\n\s*Batch iterations:\s*(\d+)",
    re.S,
)

EXPECTED_LABELS = [
    "bitmix64/N=100",
    "bitmix64/N=10k",
    "bitmix64/N=1M",
    "mandelbrot-q16/10x10",
    "mandelbrot-q16/100x100",
    "mandelbrot-q16/1024x1024",
    "mc-pcg32/N=100",
    "mc-pcg32/N=10k",
    "mc-pcg32/N=1M",
]


def parse_output(text):
    rows = {}
    for label, oracle, us, iters in ROW_RE.findall(text):
        rows[label.strip()] = {
            "oracle": int(oracle),
            "us": float(us),
            "iters": int(iters),
        }
    missing = [lbl for lbl in EXPECTED_LABELS if lbl not in rows]
    if missing:
        raise RuntimeError(f"Missing benchmark rows: {missing}\n--- RAW ---\n{text[-1200:]}")
    return rows


def collect_js_sources():
    pkg_dirs = [
        ROOT.parent / "purwgsl-router/.spago/p",
        ROOT.parent / "purust-router/purust/.spago/p",
        ROOT / "run/bak/js/spago/p",
    ]
    modules = {}
    for pkg_dir in pkg_dirs:
        if not pkg_dir.is_dir():
            continue
        for p in sorted(pkg_dir.iterdir()):
            src = p / "src"
            if not src.is_dir():
                continue
            for f in sorted(src.rglob("*.purs")):
                text = f.read_text()
                m = re.search(r"(?m)^module\s+([A-Z][\w.]*)\b", text)
                if m and m.group(1) not in modules:
                    modules[m.group(1)] = f
    modules["Bench"] = ROOT / "src/Bench.purs"
    modules["Scaling3Tier"] = HERE / "Scaling3Tier.purs"

    selected = {}
    pending = ["Scaling3Tier"]
    while pending:
        name = pending.pop()
        if name in selected or name == "Prim" or name.startswith("Prim."):
            continue
        if name not in modules:
            raise RuntimeError(f"Missing JS module dependency: {name}")
        path = modules[name]
        selected[name] = path
        pending.extend(re.findall(r"(?m)^import\s+([A-Z][\w.]*)\b", path.read_text()))
    return [str(path) for _, path in sorted(selected.items())]


def build_js(work):
    purs_bin = ROOT / "run/bak/js/node_modules/purescript/purs.bin"
    if not purs_bin.is_file():
        purs_bin = Path(shutil.which("purs") or "purs")
    js_out = work / "js_output"
    sources = collect_js_sources()
    cmd = [str(purs_bin), "compile", "--codegen", "js", "--output", str(js_out), *sources]
    res = subprocess.run(cmd, cwd=work, capture_output=True, text=True)
    if res.returncode != 0:
        raise RuntimeError(f"purs JS compile failed:\n{res.stdout}\n{res.stderr}")
    return ["node", "--input-type=module", "-e", f"import {{ main }} from '{js_out}/Scaling3Tier/index.js'; main();"]


def build_c(work):
    c_bin = work / "c_scaling3tier"
    subprocess.run(
        ["clang", "-O3", "-std=c11", str(HERE / "c_reference.c"), "-o", str(c_bin)],
        check=True,
        capture_output=True,
        text=True,
    )
    return [str(c_bin)]


def build_purust(work, purust_bin, cargo_target_dir):
    # 1. Verify --no-gpu produces zero wgpu/pollster/purust_gpu dependency
    nogpu_out = work / "purust_nogpu_out"
    nogpu_rust = work / "purust_nogpu_rust"
    subprocess.run(
        [
            str(purust_bin),
            "--spago",
            "--sources", str(HERE / "Scaling3Tier.purs"),
            "--main", "Scaling3Tier",
            "--output", str(nogpu_out),
            "--out", str(nogpu_rust),
            "--no-gpu",
            "--force",
        ],
        cwd=ROOT,
        check=True,
        capture_output=True,
        text=True,
    )
    nogpu_toml = (nogpu_rust / "Cargo.toml").read_text()
    if any(tok in nogpu_toml for tok in ("wgpu", "pollster", "purust_gpu")):
        raise RuntimeError("--no-gpu leaked GPU dependencies into Cargo.toml")
    if (nogpu_rust / "purust_gpu").exists():
        raise RuntimeError("--no-gpu emitted purust_gpu crate")

    # 2. Build full 3-tier Rust binary
    out_dir = work / "purust_3tier_out"
    rust_dir = work / "purust_3tier_rust"
    res = subprocess.run(
        [
            str(purust_bin),
            "--spago",
            "--sources", str(HERE / "Scaling3Tier.purs"),
            "--main", "Scaling3Tier",
            "--output", str(out_dir),
            "--out", str(rust_dir),
            "--force",
        ],
        cwd=ROOT,
        check=True,
        capture_output=True,
        text=True,
    )
    lib_rs = (rust_dir / "Purs_Scaling3Tier/src/lib.rs").read_text()
    gpu_calls = re.findall(r"purust_gpu::try_\w+\(\"([^\"]+)\"", lib_rs)
    print(f"[scaling-3tier] purust codegen OK ({len(gpu_calls)} GPU dispatch sites, unique kernels={len(set(gpu_calls))})", flush=True)

    env = os.environ.copy()
    if cargo_target_dir:
        env["CARGO_TARGET_DIR"] = str(cargo_target_dir)
    subprocess.run(
        ["cargo", "build", "--release", "--manifest-path", str(rust_dir / "Cargo.toml")],
        env=env,
        check=True,
        capture_output=True,
        text=True,
    )
    target_root = Path(cargo_target_dir) if cargo_target_dir else (rust_dir / "target")
    rust_bin = work / "purust_scaling3tier"
    shutil.copy2(target_root / "release/purust_output", rust_bin)
    return [str(rust_bin)], len(gpu_calls), len(set(gpu_calls))


def measure_column(name, cmd, extra_env, runs):
    samples = []
    for r in range(runs):
        env = os.environ.copy()
        env.update(extra_env)
        proc = subprocess.run(cmd, env=env, check=True, capture_output=True, text=True)
        parsed = parse_output(proc.stdout)
        samples.append(parsed)
    merged = {}
    for lbl in EXPECTED_LABELS:
        oracles = {s[lbl]["oracle"] for s in samples}
        if len(oracles) != 1:
            raise RuntimeError(f"Unstable oracle in {name}/{lbl}: {oracles}")
        times = [s[lbl]["us"] for s in samples]
        merged[lbl] = {
            "oracle": next(iter(oracles)),
            "median_us": statistics.median(times),
            "runs_us": times,
        }
    return merged


def fmt_us(us):
    if us >= 1000.0:
        return f"{us / 1000.0:.2f} ms"
    return f"{us:.2f} μs"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--purust", default=str(ROOT.parent / "purust-router/purust/bin/purust-native"))
    parser.add_argument("--runs", type=int, default=3)
    parser.add_argument("--cargo-target-dir", default=os.environ.get("CARGO_TARGET_DIR", ""))
    parser.add_argument("--json-out", default="")
    args = parser.parse_args()

    work = Path(tempfile.mkdtemp(prefix="scaling-3tier-"))
    try:
        print(f"[scaling-3tier] building JS, C (-O3), and purust ({args.purust})...", flush=True)
        js_cmd = build_js(work)
        c_cmd = build_c(work)
        rust_cmd, gpu_sites, gpu_unique = build_purust(work, args.purust, args.cargo_target_dir)

        # Trace check once on 3-tier
        tr = subprocess.run(
            rust_cmd,
            env={**os.environ, "PURUST_ROUTE_TRACE": "1"},
            check=True,
            capture_output=True,
            text=True,
        )
        cpu_par_hits = sum(1 for ln in tr.stderr.splitlines() if "tier=cpu-par" in ln)
        gpu_hits = sum(1 for ln in tr.stderr.splitlines() if "tier=gpu" in ln)
        print(f"[scaling-3tier] route trace: cpu-par={cpu_par_hits}, gpu={gpu_hits}", flush=True)

        columns = [
            ("js", js_cmd, {}),
            ("c", c_cmd, {}),
            ("purust_1c", rust_cmd, {"PURUST_NO_GPU": "1", "PURUST_NO_AUTO_PAR": "1"}),
            ("purust_2tier", rust_cmd, {"PURUST_NO_GPU": "1"}),
            ("purust_3tier", rust_cmd, {}),
        ]
        results = {}
        for col_name, cmd, extra_env in columns:
            print(f"[scaling-3tier] measuring {col_name} ({args.runs} independent runs)...", flush=True)
            results[col_name] = measure_column(col_name, cmd, extra_env, args.runs)

        # Strict bit-exact oracle verification across ALL 5 columns
        for lbl in EXPECTED_LABELS:
            oracles = {col: results[col][lbl]["oracle"] for col, _, _ in columns}
            if len(set(oracles.values())) != 1:
                raise RuntimeError(f"BIT-EXACT PARITY FAILURE on {lbl}: {oracles}")
        print("[scaling-3tier] PASS: 100% bit-exact oracle parity across JS === C === purust 1c === 2-tier === 3-tier!", flush=True)

        print("\n| Benchmark | Oracle (Int32) | JS (V8 1c) | C (`clang -O3` 1c) | `purust` 1c | `purust` 2-tier | `purust + purwgsl` 3-tier | 3-tier vs C | 3-tier vs 1c | 3-tier vs 2-tier |")
        print("| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |")
        for lbl in EXPECTED_LABELS:
            o = results["c"][lbl]["oracle"]
            js_u = results["js"][lbl]["median_us"]
            c_u = results["c"][lbl]["median_us"]
            r1_u = results["purust_1c"][lbl]["median_us"]
            r2_u = results["purust_2tier"][lbl]["median_us"]
            r3_u = results["purust_3tier"][lbl]["median_us"]
            print(
                f"| `{lbl}` | `{o}` | {fmt_us(js_u)} | {fmt_us(c_u)} | {fmt_us(r1_u)} | {fmt_us(r2_u)} | **{fmt_us(r3_u)}** "
                f"| **{c_u / r3_u:.2f}x** | **{r1_u / r3_u:.2f}x** | **{r2_u / r3_u:.2f}x** |"
            )

        if args.json_out:
            payload = {
                "runs": args.runs,
                "gpu_sites": gpu_sites,
                "gpu_unique_kernels": gpu_unique,
                "trace_cpu_par": cpu_par_hits,
                "trace_gpu": gpu_hits,
                "results": results,
            }
            Path(args.json_out).write_text(json.dumps(payload, indent=2) + "\n")
    finally:
        shutil.rmtree(work, ignore_errors=True)


if __name__ == "__main__":
    main()
