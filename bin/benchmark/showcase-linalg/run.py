#!/usr/bin/env python3
"""Phase 13.2 real-world idiomatic linear algebra & vector showcase.

Measures 7 columns sequentially (median of 3 runs) across 6 families x 3 scales:
  - js_es (purs-backend-es / Node V8, 1c)
  - c_o3 (clang -O3 -ffp-contract=off, 1c)
  - gopurs_1c (GOPURS_NO_AUTO_PAR=1 GOPURS_NO_GPU=1)
  - gopurs_auto (3-tier Go + zero-CGo Metal GPU where eligible)
  - purust_1c (PURUST_NO_AUTO_PAR=1 PURUST_NO_GPU=1)
  - purust_2tier (PURUST_NO_GPU=1, 14c CPU)
  - purust_3tier (adaptive Metal GPU via Purwgsl.Kernel)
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
HTDOCS = ROOT.parent
SRC_DIR = ROOT / "src/scaling/showcase-linalg"

ROWS = [
    "dot-int/small", "dot-int/mid", "dot-int/big",
    "vec-f64/small", "vec-f64/mid", "vec-f64/big",
    "vec-f32/small", "vec-f32/mid", "vec-f32/big",
    "matmul-int/small", "matmul-int/mid", "matmul-int/big",
    "matmul-f64/small", "matmul-f64/mid", "matmul-f64/big",
    "matmul-f32/small", "matmul-f32/mid", "matmul-f32/big",
]
F32_TOL_ROWS = {"vec-f32/small", "vec-f32/mid", "vec-f32/big"}


def parse_output(text):
    rows = {}
    for line in text.splitlines():
        line = line.strip()
        if "|" not in line:
            continue
        parts = line.split("|")
        if len(parts) != 3:
            continue
        lbl, orc, us_s = parts
        if lbl in ROWS:
            rows[lbl] = {"oracle": int(orc.strip()), "us": float(us_s)}
    missing = [r for r in ROWS if r not in rows]
    if missing:
        raise RuntimeError(f"Missing rows: {missing}\n--- RAW ---\n{text[-1200:]}")
    return rows


def parse_route_trace(stderr_text, backend):
    by_row = {r: [] for r in ROWS}
    cur = None
    for raw in stderr_text.splitlines():
        line = raw.strip()
        if line.startswith("@@ROW "):
            cur = line[6:].strip()
        elif cur in by_row and (line.startswith("[purust-route]") or line.startswith("[gopurs-route]")):
            by_row[cur].append(line)
    tiers = {}
    for r in ROWS:
        lines = by_row[r]
        if backend == "purust":
            has_gpu = any("tier=gpu-wgsl" in l for l in lines)
            has_cpu = any("tier=cpu-par" in l for l in lines)
            if has_gpu and has_cpu:
                tiers[r] = "Metal GPU + CPU-par"
            elif has_gpu:
                tiers[r] = "Metal GPU"
            elif has_cpu:
                tiers[r] = "14c CPU"
            else:
                tiers[r] = "1c"
        elif backend == "gopurs":
            has_gpu = any("tier=gpu" in l or "gpu-wgsl" in l for l in lines)
            has_par = any("-> cpu-par" in l or "-> par" in l or "workers=" in l for l in lines)
            if has_gpu and has_par:
                tiers[r] = "Metal GPU + CPU-par"
            elif has_gpu:
                tiers[r] = "Metal GPU"
            elif has_par:
                tiers[r] = "14c CPU"
            else:
                tiers[r] = "1c"
        else:
            tiers[r] = "1c"
    return tiers, by_row


def collect_purs_sources():
    pkg_dirs = [
        HTDOCS / "purwgsl-router/.spago/p",
        HTDOCS / "purust-router/purust/.spago/p",
        ROOT / ".spago/p",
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
                text = f.read_text(encoding="utf-8")
                m = re.search(r"(?m)^module\s+([A-Z][\w.]*)\b", text)
                if m and m.group(1) not in modules:
                    modules[m.group(1)] = f
    modules["Bench"] = ROOT / "src/common/Bench.purs"
    modules["Data.Float32"] = HTDOCS / "purust-router/purust-float32/src/Data/Float32.purs"
    modules["ShowcaseLinAlg"] = SRC_DIR / "ShowcaseLinAlg.purs"
    selected = {}
    pending = ["ShowcaseLinAlg"]
    while pending:
        name = pending.pop()
        if name in selected or name == "Prim" or name.startswith("Prim."):
            continue
        if name not in modules:
            raise RuntimeError(f"Missing PureScript dependency: {name}")
        path = modules[name]
        selected[name] = path
        pending.extend(re.findall(r"(?m)^import\s+([A-Z][\w.]*)\b", path.read_text(encoding="utf-8")))
    return [str(path) for _, path in sorted(selected.items())]


def build_js_es(work):
    purs_bin = "/opt/homebrew/bin/purs"
    if not Path(purs_bin).is_file():
        purs_bin = shutil.which("purs") or "purs"
    pbes_bin = HTDOCS / "purust-router/purust/node_modules/.bin/purs-backend-es"
    cf_out = work / "es_corefn"
    es_out = work / "es_out"
    sources = collect_purs_sources()
    subprocess.run(
        [purs_bin, "compile", "--codegen", "corefn", "--output", str(cf_out), *sources],
        check=True,
        capture_output=True,
        text=True,
    )
    subprocess.run(
        [str(pbes_bin), "build", "--corefn-dir", str(cf_out), "--output-dir", str(es_out)],
        check=True,
        capture_output=True,
        text=True,
    )
    return ["node", "--input-type=module", "-e", f"import {{ main }} from '{es_out}/ShowcaseLinAlg/index.js'; main();"]


def build_c(work):
    c_bin = work / "c_linalg_ref"
    subprocess.run(
        ["clang", "-O3", "-ffp-contract=off", "-std=c11", str(SRC_DIR / "ref.c"), "-lm", "-o", str(c_bin)],
        check=True,
        capture_output=True,
        text=True,
    )
    return [str(c_bin)]


def build_purust(work, purust_js, cargo_target_dir):
    out_dir = work / "purust_out"
    rust_dir = work / "purust_rust"
    res = subprocess.run(
        [
            "node", str(purust_js),
            "--spago",
            "--main", "ShowcaseLinAlg",
            "--output", str(out_dir),
            "--out", str(rust_dir),
            "--explain-routing",
            "--force",
        ],
        cwd=ROOT,
        capture_output=True,
        text=True,
    )
    if res.returncode != 0:
        raise RuntimeError(f"purust failed:\n{res.stdout}\n{res.stderr}")
    explain = (res.stdout or "") + "\n" + (res.stderr or "")
    env = os.environ.copy()
    env["CARGO_BUILD_JOBS"] = "4"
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
    rust_bin = work / "purust_linalg"
    shutil.copy2(target_root / "release/purust_output", rust_bin)
    return [str(rust_bin)], explain


def build_gopurs(work, gopurs_js):
    gopurs_altbak = HTDOCS / "altbak.pub-gopurs"
    go_out = work / "gopurs_out"
    go_bin = work / "gopurs_linalg"
    res = subprocess.run(
        [
            "node", str(gopurs_js),
            "--spago",
            "--sources", str(SRC_DIR / "ShowcaseLinAlg.purs"),
            "--main", "ShowcaseLinAlg",
            "--output", str(go_out),
            "-o", str(go_bin),
            "--explain-routing",
            "--force",
        ],
        cwd=gopurs_altbak,
        capture_output=True,
        text=True,
    )
    if res.returncode != 0:
        raise RuntimeError(f"gopurs failed:\n{res.stdout}\n{res.stderr}")
    explain = (res.stdout or "") + "\n" + (res.stderr or "")
    return [str(go_bin)], explain


def check_oracle(ref_map, name, row, actual):
    expected = ref_map[row]
    if actual == expected:
        return
    if row in F32_TOL_ROWS:
        denom = max(1.0, abs(expected))
        rel = abs(actual - expected) / denom
        if rel <= 1e-4 or abs(actual - expected) <= 5:
            return
    raise RuntimeError(f"Oracle mismatch {name} {row}: actual={actual} != C ref={expected}")


def measure_col(name, cmd, extra_env, runs, ref_map):
    env = os.environ.copy()
    for k in ("PURUST_NO_AUTO_PAR", "PURUST_NO_GPU", "PURUST_ROUTE_TRACE", "GOPURS_NO_AUTO_PAR", "GOPURS_NO_GPU", "GOPURS_ROUTE_TRACE"):
        env.pop(k, None)
    env.update(extra_env)
    samples = {r: [] for r in ROWS}
    oracles = {}
    for i in range(1, runs + 1):
        res = subprocess.run(cmd, env=env, stdout=subprocess.PIPE, stderr=subprocess.DEVNULL, text=True, timeout=180)
        if res.returncode != 0:
            raise RuntimeError(f"{name} run {i} failed:\n{res.stdout}")
        parsed = parse_output(res.stdout)
        for r in ROWS:
            if ref_map is not None:
                check_oracle(ref_map, name, r, parsed[r]["oracle"])
            if parsed[r]["us"] < 0.005:
                raise RuntimeError(f"Suspicious near-zero timing {name} {r}: {parsed[r]['us']} us")
            oracles[r] = parsed[r]["oracle"]
            samples[r].append(parsed[r]["us"])
        print(
            f"[showcase-linalg] {name} run {i}/{runs}: "
            f"dot/big={parsed['dot-int/big']['us']/1000:.2f}ms, "
            f"vf64/big={parsed['vec-f64/big']['us']/1000:.2f}ms, "
            f"vf32/big={parsed['vec-f32/big']['us']/1000:.2f}ms, "
            f"mmI/big={parsed['matmul-int/big']['us']/1000:.2f}ms, "
            f"mm64/big={parsed['matmul-f64/big']['us']/1000:.2f}ms, "
            f"mm32/big={parsed['matmul-f32/big']['us']/1000:.2f}ms",
            flush=True,
        )
    return {
        r: {"oracle": oracles[r], "median_us": statistics.median(samples[r]), "runs_us": samples[r]}
        for r in ROWS
    }


def fmt_us(us):
    if us >= 1_000_000.0:
        return f"{us/1e6:.2f} s"
    if us >= 1000.0:
        return f"{us/1000.0:.2f} ms"
    return f"{us:.1f} us"


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--runs", type=int, default=3)
    ap.add_argument("--js-runs", type=int, default=3)
    ap.add_argument("--json-out", default="")
    args = ap.parse_args()

    purust_js = HTDOCS / "purust-router/purust/bin/purust.js"
    gopurs_js = HTDOCS / "gopurs/gopurs/bin/gopurs.js"
    cargo_target = HTDOCS / "altbak.pub-router/.cache/purust-router-target"
    gopurs_gpu_lib = HTDOCS / "gopurs/gpu-bridge/target/release/libgopurs_gpu.dylib"

    with tempfile.TemporaryDirectory(prefix="showcase_linalg_") as td:
        work = Path(td)
        print("[showcase-linalg] Building C -O3 reference...", flush=True)
        c_cmd = build_c(work)
        print("[showcase-linalg] Building purust...", flush=True)
        purust_cmd, purust_explain = build_purust(work, purust_js, cargo_target)
        print("=== PURUST --explain-routing (ShowcaseLinAlg) ===")
        for ln in purust_explain.splitlines():
            if "ShowcaseLinAlg" in ln:
                print("  " + ln)

        print("[showcase-linalg] Building gopurs...", flush=True)
        gopurs_cmd, gopurs_explain = build_gopurs(work, gopurs_js)
        print("=== GOPURS --explain-routing (ShowcaseLinAlg) ===")
        for ln in gopurs_explain.splitlines():
            if "ShowcaseLinAlg" in ln:
                print("  " + ln)

        print("[showcase-linalg] Building purs-backend-es (JS V8)...", flush=True)
        js_cmd = build_js_es(work)

        # C reference establishes authoritative oracles
        cols = {}
        cols["c_o3"] = measure_col("c_o3", c_cmd, {}, args.runs, None)
        ref_map = {r: cols["c_o3"][r]["oracle"] for r in ROWS}

        # Untimed route trace passes
        p_env = os.environ.copy()
        p_env["PURUST_ROUTE_TRACE"] = "1"
        p_tr = subprocess.run(purust_cmd, env=p_env, capture_output=True, text=True, check=True, timeout=180)
        p_tiers, _ = parse_route_trace(p_tr.stderr, "purust")
        print("[showcase-linalg] purust tiers: " + ", ".join(f"{k}={v}" for k, v in p_tiers.items()), flush=True)

        g_env = os.environ.copy()
        g_env["GOPURS_ROUTE_TRACE"] = "1"
        if gopurs_gpu_lib.is_file():
            g_env["GOPURS_GPU_LIB"] = str(gopurs_gpu_lib)
        g_tr = subprocess.run(gopurs_cmd, env=g_env, capture_output=True, text=True, check=True, timeout=180)
        g_tiers, _ = parse_route_trace(g_tr.stderr, "gopurs")
        print("[showcase-linalg] gopurs tiers: " + ", ".join(f"{k}={v}" for k, v in g_tiers.items()), flush=True)

        go_auto_env = {"GOPURS_GPU_LIB": str(gopurs_gpu_lib)} if gopurs_gpu_lib.is_file() else {}
        cols["js_es"] = measure_col("js_es", js_cmd, {}, args.js_runs, ref_map)
        cols["gopurs_1c"] = measure_col("gopurs_1c", gopurs_cmd, {"GOPURS_NO_AUTO_PAR": "1", "GOPURS_NO_GPU": "1"}, args.runs, ref_map)
        cols["gopurs_auto"] = measure_col("gopurs_auto", gopurs_cmd, go_auto_env, args.runs, ref_map)
        cols["purust_1c"] = measure_col("purust_1c", purust_cmd, {"PURUST_NO_AUTO_PAR": "1", "PURUST_NO_GPU": "1"}, args.runs, ref_map)
        cols["purust_2tier"] = measure_col("purust_2tier", purust_cmd, {"PURUST_NO_GPU": "1"}, args.runs, ref_map)
        cols["purust_3tier"] = measure_col("purust_3tier", purust_cmd, {}, args.runs, ref_map)

        order = ["js_es", "c_o3", "gopurs_1c", "gopurs_auto", "purust_1c", "purust_2tier", "purust_3tier"]
        print("\n=== SUMMARY (median of 3 runs, 100% parity verified) ===")
        hdr = f"{'Row':<18}{'Tier (purust)':<20}" + "".join(f"{c:>14}" for c in order) + f"{'3t vs C':>10}"
        print(hdr)
        print("-" * len(hdr))
        for r in ROWS:
            c_us = cols["c_o3"][r]["median_us"]
            p3_us = cols["purust_3tier"][r]["median_us"]
            ratio = c_us / p3_us
            line = f"{r:<18}{p_tiers[r]:<20}" + "".join(f"{fmt_us(cols[c][r]['median_us']):>14}" for c in order) + f"{ratio:9.2f}x"
            print(line)

        if args.json_out:
            Path(args.json_out).write_text(
                json.dumps({"tiers": {"purust": p_tiers, "gopurs": g_tiers}, "columns": cols}, indent=2),
                encoding="utf-8",
            )


if __name__ == "__main__":
    main()
