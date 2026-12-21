#!/usr/bin/env python3
"""Phase 17 full 16/16 official Bend 2 runtime showcase runner.

Benchmarks all 16 official pinned Bend 2 runtime workloads
(bend/bench/runtime/_pin_/apple_m4_max.txt) in 100% standard PureScript
(src/scaling/bend2-16/, 0 FFI, 0 GPU annotations) across:
  - js_es        (purs-backend-es / Node V8, 1c)
  - c_o3         (clang -O3 -ffp-contract=off, 1c verbatim Bend 2 C reference)
  - gopurs_1c    (GOPURS_NO_AUTO_PAR=1 GOPURS_NO_GPU=1)
  - gopurs_auto  (3-tier Go + zero-CGo Metal GPU where eligible)
  - purust_1c    (PURUST_NO_AUTO_PAR=1 PURUST_NO_GPU=1)
  - purust_2tier (PURUST_NO_GPU=1, 14c CPU)
  - purust_3tier (adaptive 1c -> 14c CPU -> Metal GPU)

Enforces 100% bit-exact oracle parity against Bend 2's official checksums and
mechanical per-row tier detection via untimed PURUST_ROUTE_TRACE / GOPURS_ROUTE_TRACE.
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
SRC_DIR = ROOT / "src/scaling/bend2-16"

sys.path.insert(0, str(ROOT / "bin/benchmark/scaling-bend2"))
from run import validate_scaling_sources  # noqa: E402

ALL_BENCHMARKS = [
    "bfs",
    "editdist",
    "gameoflife",
    "hashmap",
    "kmeans",
    "lexer",
    "mandelbrot",
    "merkle",
    "nbody",
    "queens",
    "raytrace",
    "symreg",
    "terrain",
    "tree-bitonic",
    "tree-matmul",
    "tree-radix",
]

BENCH_MODULE = {
    "bfs": "Scaling.Bend2.Bfs",
    "editdist": "Scaling.Bend2.EditDist",
    "gameoflife": "Scaling.Bend2.GameOfLife",
    "hashmap": "Scaling.Bend2.HashMap",
    "kmeans": "Scaling.Bend2.KMeans",
    "lexer": "Scaling.Bend2.Lexer",
    "mandelbrot": "Scaling.Bend2.Mandelbrot",
    "merkle": "Scaling.Bend2.Merkle",
    "nbody": "Scaling.Bend2.NBody",
    "queens": "Scaling.Bend2.Queens",
    "raytrace": "Scaling.Bend2.Raytrace",
    "symreg": "Scaling.Bend2.SymReg",
    "terrain": "Scaling.Bend2.Terrain",
    "tree-bitonic": "Scaling.Bend2.TreeBitonic",
    "tree-matmul": "Scaling.Bend2.TreeMatMul",
    "tree-radix": "Scaling.Bend2.TreeRadix",
}

EXPECTED_SMALL = {
    "bfs/small": "14600210",
    "editdist/small": "2065873279",
    "gameoflife/small": "2601177279",
    "hashmap/small": "2131256960",
    "kmeans/small": "4021637735",
    "lexer/small": "575312375",
    "mandelbrot/small": "887240761",
    "merkle/small": "524568222",
    "nbody/small": "53437610",
    "queens/small": "3689922158",
    "raytrace/small": "38950",
    "symreg/small": "1329786389",
    "terrain/small": "996862201",
    "tree-bitonic/small": "2456042130",
    "tree-matmul/small": "4292995302",
    "tree-radix/small": "708564684",
}

# Official pinned checksums from bend/bench/runtime/_pin_/apple_m4.txt
EXPECTED_BIG = {
    "bfs/big": "651176970",
    "editdist/big": "2229810577",
    "gameoflife/big": "2016151040",
    "hashmap/big": "1307803744",
    "kmeans/big": "1616398086",
    "lexer/big": "2401049475",
    "mandelbrot/big": "3101455856",
    "merkle/big": "3104235417",
    "nbody/big": "3516450380",
    "queens/big": "2063750025",
    "raytrace/big": "1924309504",
    "symreg/big": "2383953211",
    "terrain/big": "2572468224",
    "tree-bitonic/big": "3787129428",
    "tree-matmul/big": "3797651056",
    "tree-radix/big": "1998173798",
}

# Pinned Bend 2 M4 Max runtime table (ms) from bend/bench/runtime/_pin_/apple_m4_max.txt
BEND2_M4_MAX_MS = {
    "bfs":          {"par_cpu": 343.0, "par_gpu": 207.0, "c": 3585.0},
    "editdist":     {"par_cpu": 236.0, "par_gpu": 144.0, "c": 2002.0},
    "gameoflife":   {"par_cpu": 647.0, "par_gpu":  63.0, "c": 6776.0},
    "hashmap":      {"par_cpu": 238.0, "par_gpu": 521.0, "c":  622.0},
    "kmeans":       {"par_cpu": 268.0, "par_gpu": 191.0, "c": 2062.0},
    "lexer":        {"par_cpu": 198.0, "par_gpu": 1075.0, "c": 1036.0},
    "mandelbrot":   {"par_cpu": 395.0, "par_gpu":  57.0, "c": 3750.0},
    "merkle":       {"par_cpu": 422.0, "par_gpu":  71.0, "c": 3423.0},
    "nbody":        {"par_cpu": 516.0, "par_gpu":  59.0, "c": 5126.0},
    "queens":       {"par_cpu": 455.0, "par_gpu": 933.0, "c": 3599.0},
    "raytrace":     {"par_cpu": 396.0, "par_gpu": 151.0, "c": 3646.0},
    "symreg":       {"par_cpu": 266.0, "par_gpu": 529.0, "c": 2208.0},
    "terrain":      {"par_cpu": 197.0, "par_gpu": 106.0, "c": 2198.0},
    "tree-bitonic": {"par_cpu": 799.0, "par_gpu": 450.0, "c": 5719.0},
    "tree-matmul":  {"par_cpu": 226.0, "par_gpu": 231.0, "c": 2964.0},
    "tree-radix":   {"par_cpu": 445.0, "par_gpu": 314.0, "c": 2791.0},
}


def expected_map_for(benches, scale):
    out = {}
    for b in benches:
        if scale in ("small", "both"):
            k = f"{b}/small"
            out[k] = EXPECTED_SMALL[k]
        if scale in ("big", "both"):
            k = f"{b}/big"
            out[k] = EXPECTED_BIG[k]
    return out


def parse_output(text, expected_map):
    rows = {}
    for line in text.splitlines():
        line = line.strip()
        if "|" not in line:
            continue
        parts = line.split("|")
        if len(parts) != 3:
            continue
        lbl, orc, us_s = parts
        if lbl in expected_map:
            rows[lbl] = {"oracle": orc.strip(), "us": float(us_s)}
    missing = [k for k in expected_map if k not in rows]
    if missing:
        raise RuntimeError(f"Missing rows: {missing}\n--- RAW TAIL ---\n{text[-1200:]}")
    return rows


def parse_route_trace(stderr_text, expected_keys, backend):
    by_row = {k: [] for k in expected_keys}
    cur = None
    for raw in stderr_text.splitlines():
        line = raw.strip()
        if line.startswith("@@ROW "):
            cur = line[6:].strip()
        elif cur in by_row and (line.startswith("[purust-route]") or line.startswith("[gopurs-route]")):
            by_row[cur].append(line)
    tiers = {}
    for k in expected_keys:
        lines = by_row[k]
        if backend == "purust":
            has_gpu = any("tier=gpu-wgsl" in l for l in lines)
            has_cpu = any("tier=cpu-par" in l or "tier=cpu-fj" in l or "tier=par" in l for l in lines)
            if has_gpu and has_cpu:
                tiers[k] = "Metal GPU + CPU-par"
            elif has_gpu:
                tiers[k] = "Metal GPU"
            elif has_cpu:
                tiers[k] = "14c CPU"
            else:
                tiers[k] = "1c"
        elif backend == "gopurs":
            has_gpu = any("tier=gpu" in l or "gpu-wgsl" in l for l in lines)
            has_par = any("-> cpu-par" in l or "-> par" in l or "tier=par" in l or "workers=" in l for l in lines)
            if has_gpu and has_par:
                tiers[k] = "Metal GPU + CPU-par"
            elif has_gpu:
                tiers[k] = "Metal GPU"
            elif has_par:
                tiers[k] = "14c CPU"
            else:
                tiers[k] = "1c"
        else:
            tiers[k] = "1c"
    return tiers, by_row


def collect_purs_sources(entry_module):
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
    for f in sorted(SRC_DIR.glob("*.purs")):
        text = f.read_text(encoding="utf-8")
        m = re.search(r"(?m)^module\s+([A-Z][\w.]*)\b", text)
        if m:
            modules[m.group(1)] = f
    selected = {}
    pending = [entry_module]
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


def make_custom_entry(work, benches, scale):
    if benches == ALL_BENCHMARKS and scale == "big":
        return "Scaling.Bend2.All", None
    if benches == ALL_BENCHMARKS and scale == "small":
        return "Scaling.Bend2.Small", None
    if len(benches) == 1 and scale == "both":
        return BENCH_MODULE[benches[0]], None
    lines = [
        "module Bend2CustomEntry (main) where",
        "import Prelude",
        "import Effect (Effect)",
        "import Scaling.Bend2.Common (benchCase)",
    ]
    calls = {
        "bfs":          ("Scaling.Bend2.Bfs",        "runBfs",         "runBfs 3",              "runBfs 19",              200),
        "editdist":     ("Scaling.Bend2.EditDist",   "runEditDist",    "runEditDist 2",         "runEditDist 15",          50),
        "gameoflife":   ("Scaling.Bend2.GameOfLife", "runGameOfLife",  "runGameOfLife 1 2",     "runGameOfLife 18 32",    500),
        "hashmap":      ("Scaling.Bend2.HashMap",    "runHashMap",     "runHashMap 1 64",       "runHashMap 11 16384",    200),
        "kmeans":       ("Scaling.Bend2.KMeans",     "runKMeans",      "runKMeans 1 2 8",       "runKMeans 6 20 19",      200),
        "lexer":        ("Scaling.Bend2.Lexer",      "runLexer",       "runLexer 5",            "runLexer 23",            500),
        "mandelbrot":   ("Scaling.Bend2.Mandelbrot", "runMandelbrot",  "runMandelbrot 2 7",     "runMandelbrot 18 51",    500),
        "merkle":       ("Scaling.Bend2.Merkle",     "runMerkle",      "runMerkle 4 13",        "runMerkle 22 1337",      500),
        "nbody":        ("Scaling.Bend2.NBody",      "runNBody",       "runNBody 1 10",         "runNBody 17 300",        500),
        "queens":       ("Scaling.Bend2.Queens",     "runQueens",      "runQueens 12 8 4096",   "runQueens 17 17 11730",   50),
        "raytrace":     ("Scaling.Bend2.Raytrace",   "runRaytrace",    "runRaytrace 4 32",      "runRaytrace 12 6000",    200),
        "symreg":       ("Scaling.Bend2.SymReg",     "runSymReg",      "runSymReg 4 16 4",      "runSymReg 18 110 32",    200),
        "terrain":      ("Scaling.Bend2.Terrain",    "runTerrain",     "runTerrain 2 2",        "runTerrain 16 5",        200),
        "tree-bitonic": ("Scaling.Bend2.TreeBitonic","runTreeBitonic", "runTreeBitonic 6",      "runTreeBitonic 23",      500),
        "tree-matmul":  ("Scaling.Bend2.TreeMatMul", "runTreeMatMul",  "runTreeMatMul 3 2 3",   "runTreeMatMul 7 9 384",  200),
        "tree-radix":   ("Scaling.Bend2.TreeRadix",  "runTreeRadix",   "runTreeRadix 6",        "runTreeRadix 22",        500),
    }
    for b in benches:
        mod, fn, _, _, _ = calls[b]
        lines.append(f"import {mod} ({fn})")
    lines.append("main :: Effect Unit")
    lines.append("main = do")
    for b in benches:
        _, _, s_expr, b_expr, s_iters = calls[b]
        if scale in ("small", "both"):
            lines.append(f'  benchCase "{b}/small" {s_iters} (\\_ -> {s_expr})')
        if scale in ("big", "both"):
            lines.append(f'  benchCase "{b}/big" 1 (\\_ -> {b_expr})')
    drv = work / "Bend2CustomEntry.purs"
    drv.write_text("\n".join(lines) + "\n", encoding="utf-8")
    return "Bend2CustomEntry", drv


def build_c(work, benches, scale):
    c_bin = work / "c_bend2_16"
    subprocess.run(
        ["clang", "-O3", "-ffp-contract=off", "-std=c11", str(SRC_DIR / "c_reference.c"), "-lm", "-o", str(c_bin)],
        check=True,
        capture_output=True,
        text=True,
    )
    cmd = [str(c_bin), "--scale", scale]
    if benches != ALL_BENCHMARKS:
        cmd.extend(benches)
    return cmd


def build_js_es(work, entry_module, extra_drv):
    purs_bin = "/opt/homebrew/bin/purs"
    if not Path(purs_bin).is_file():
        purs_bin = shutil.which("purs") or "purs"
    pbes_bin = HTDOCS / "purust-router/purust/node_modules/.bin/purs-backend-es"
    cf_out = work / "es_corefn"
    es_out = work / "es_out"
    sources = collect_purs_sources(entry_module) if extra_drv is None else (
        collect_purs_sources("Scaling.Bend2.All") + [str(extra_drv)]
    )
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
    return ["node", "--input-type=module", "-e", f"import {{ main }} from '{es_out}/{entry_module}/index.js'; main();"]


def build_purust(work, purust_js, entry_module, extra_drv, cargo_target_dir):
    out_dir = work / "purust_out"
    rust_dir = work / "purust_rust"
    cmd = [
        "node", "--stack-size=65536", str(purust_js),
        "--spago",
        "--main", entry_module,
        "--output", str(out_dir),
        "--out", str(rust_dir),
        "--explain-routing",
        "--force",
    ]
    if extra_drv is not None:
        cmd.extend(["--sources", str(extra_drv)])
    res = subprocess.run(cmd, cwd=ROOT, capture_output=True, text=True)
    if res.returncode != 0:
        raise RuntimeError(f"purust failed:\n{res.stdout[-2000:]}\n{res.stderr[-2000:]}")
    explain = (res.stdout or "") + "\n" + (res.stderr or "")
    env = os.environ.copy()
    env["CARGO_BUILD_JOBS"] = "4"
    if cargo_target_dir:
        env["CARGO_TARGET_DIR"] = str(cargo_target_dir)
    res2 = subprocess.run(
        ["cargo", "build", "--release", "--manifest-path", str(rust_dir / "Cargo.toml")],
        env=env,
        capture_output=True,
        text=True,
    )
    if res2.returncode != 0:
        raise RuntimeError(f"cargo build failed:\n{res2.stderr[-3000:]}")
    target_root = Path(cargo_target_dir) if cargo_target_dir else (rust_dir / "target")
    rust_bin = work / "purust_bend2_16"
    shutil.copy2(target_root / "release/purust_output", rust_bin)
    return [str(rust_bin)], explain


def build_gopurs(work, gopurs_cmd, entry_module, extra_drv):
    gopurs_altbak = HTDOCS / "altbak.pub-gopurs"
    go_out = work / "gopurs_out"
    go_bin = work / "gopurs_bend2_16"
    cmd = [
        *gopurs_cmd,
        "--spago",
        "--sources", str(SRC_DIR / "*.purs"),
        "--main", entry_module,
        "--output", str(go_out),
        "-o", str(go_bin),
        "--explain-routing",
        "--force",
    ]
    if extra_drv is not None:
        cmd.extend(["--sources", str(extra_drv)])
    res = subprocess.run(cmd, cwd=gopurs_altbak, capture_output=True, text=True)
    if res.returncode != 0:
        raise RuntimeError(f"gopurs failed:\n{res.stdout[-2000:]}\n{res.stderr[-2000:]}")
    explain = (res.stdout or "") + "\n" + (res.stderr or "")
    return [str(go_bin)], explain


def run_trace(name, cmd, trace_env, expected_map, backend):
    env = os.environ.copy()
    for k in ("PURUST_NO_AUTO_PAR", "PURUST_NO_GPU", "PURUST_ROUTE_TRACE", "GOPURS_NO_AUTO_PAR", "GOPURS_NO_GPU", "GOPURS_ROUTE_TRACE"):
        env.pop(k, None)
    env.update(trace_env)
    res = subprocess.run(cmd, env=env, capture_output=True, text=True, timeout=600)
    if res.returncode != 0:
        raise RuntimeError(f"Trace {name} failed:\n{res.stdout[-1500:]}\n{res.stderr[-1500:]}")
    rows = parse_output(res.stdout, expected_map)
    for k, want in expected_map.items():
        if rows[k]["oracle"] != want:
            raise RuntimeError(f"Trace {name} oracle mismatch on {k}: {rows[k]['oracle']} != {want}")
    tiers, raw = parse_route_trace(res.stderr, list(expected_map.keys()), backend)
    print(f"[bend2-16] trace {name}: " + ", ".join(f"{k}={v}" for k, v in tiers.items()), flush=True)
    return tiers, raw


def measure_col(name, cmd, extra_env, expected_map, runs):
    env = os.environ.copy()
    for k in ("PURUST_NO_AUTO_PAR", "PURUST_NO_GPU", "PURUST_ROUTE_TRACE", "GOPURS_NO_AUTO_PAR", "GOPURS_NO_GPU", "GOPURS_ROUTE_TRACE"):
        env.pop(k, None)
    env.update(extra_env)
    samples = {k: [] for k in expected_map}
    for r in range(1, runs + 1):
        res = subprocess.run(cmd, env=env, stdout=subprocess.PIPE, stderr=subprocess.DEVNULL, text=True, timeout=1800)
        if res.returncode != 0:
            raise RuntimeError(f"{name} run {r} failed ({res.returncode}):\n{res.stdout[-1500:]}")
        parsed = parse_output(res.stdout, expected_map)
        for k, want in expected_map.items():
            if parsed[k]["oracle"] != want:
                raise RuntimeError(f"{name} run {r} oracle mismatch on {k}: {parsed[k]['oracle']} != {want}")
            samples[k].append(parsed[k]["us"])
        tot_ms = sum(parsed[k]["us"] for k in expected_map) / 1000.0
        print(f"[bend2-16] {name} run {r}/{runs}: total={tot_ms:.1f} ms ({len(expected_map)} rows bit-exact)", flush=True)
    return {
        k: {
            "oracle": expected_map[k],
            "median_us": statistics.median(samples[k]),
            "runs_us": samples[k],
        }
        for k in expected_map
    }


def fmt_ms(us):
    if us >= 1_000_000.0:
        return f"{us / 1_000_000.0:.2f} s"
    if us >= 1000.0:
        return f"{us / 1000.0:.2f} ms"
    return f"{us:.2f} us"


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--scale", choices=["small", "big", "both"], default="big")
    ap.add_argument("--bench", default="", help="Comma-separated subset of benchmarks (default: all 16)")
    ap.add_argument("--cols", default="c_o3,gopurs_1c,gopurs_auto,purust_1c,purust_2tier,purust_3tier,js_es")
    ap.add_argument("--runs", type=int, default=3)
    ap.add_argument("--slow-runs", type=int, default=1)
    ap.add_argument("--purust-js", default=str(HTDOCS / "purust-router/purust/bin/purust.js"))
    ap.add_argument("--gopurs-js", default=str(HTDOCS / "gopurs/gopurs/bin/gopurs.js"))
    ap.add_argument("--cargo-target-dir", default=str(ROOT / ".cache/purust-router-target"))
    ap.add_argument("--json-out", default="")
    ap.add_argument("--explain-out", default="")
    args = ap.parse_args()

    n_purs = validate_scaling_sources()
    print(f"[bend2-16] source opacity OK ({n_purs} scaling .purs files verified)", flush=True)

    benches = [b.strip() for b in args.bench.split(",") if b.strip()] if args.bench else list(ALL_BENCHMARKS)
    for b in benches:
        if b not in BENCH_MODULE:
            raise ValueError(f"Unknown benchmark: {b}")
    cols_req = [c.strip() for c in args.cols.split(",") if c.strip()]
    expected_map = expected_map_for(benches, args.scale)
    gopurs_gpu_lib = HTDOCS / "gopurs/gpu-bridge/target/release/libgopurs_gpu.dylib"

    with tempfile.TemporaryDirectory(prefix="bend2_16_") as td:
        work = Path(td)
        entry_module, extra_drv = make_custom_entry(work, benches, args.scale)

        cmds = {}
        explains = {}
        if "c_o3" in cols_req:
            print("[bend2-16] building C (-O3 -ffp-contract=off)...", flush=True)
            cmds["c_o3"] = build_c(work, benches, args.scale)
        if any(c.startswith("purust") for c in cols_req):
            print(f"[bend2-16] building purust ({entry_module})...", flush=True)
            cmds["purust"], explains["purust"] = build_purust(work, args.purust_js, entry_module, extra_drv, args.cargo_target_dir)
        if any(c.startswith("gopurs") for c in cols_req):
            print(f"[bend2-16] building gopurs ({entry_module})...", flush=True)
            gopurs_cmd = ["node", "--stack-size=65536", args.gopurs_js] if args.gopurs_js.endswith(".js") else [args.gopurs_js]
            cmds["gopurs"], explains["gopurs"] = build_gopurs(work, gopurs_cmd, entry_module, extra_drv)
        if "js_es" in cols_req:
            print(f"[bend2-16] building purs-backend-es ({entry_module})...", flush=True)
            cmds["js_es"] = build_js_es(work, entry_module, extra_drv)

        if args.explain_out:
            Path(args.explain_out).write_text(json.dumps(explains, indent=2) + "\n", encoding="utf-8")

        tiers = {}
        if "purust_3tier" in cols_req:
            tiers["purust_3tier"], _ = run_trace("purust-3tier", cmds["purust"], {"PURUST_ROUTE_TRACE": "1"}, expected_map, "purust")
        if "gopurs_auto" in cols_req:
            genv = {"GOPURS_ROUTE_TRACE": "1"}
            if gopurs_gpu_lib.is_file():
                genv["GOPURS_GPU_LIB"] = str(gopurs_gpu_lib)
            tiers["gopurs_auto"], _ = run_trace("gopurs-auto", cmds["gopurs"], genv, expected_map, "gopurs")

        go_auto_env = {"GOPURS_GPU_LIB": str(gopurs_gpu_lib)} if gopurs_gpu_lib.is_file() else {}
        col_specs = {
            "purust_3tier": (cmds.get("purust"), {}, args.runs),
            "purust_2tier": (cmds.get("purust"), {"PURUST_NO_GPU": "1"}, args.runs),
            "purust_1c":    (cmds.get("purust"), {"PURUST_NO_AUTO_PAR": "1", "PURUST_NO_GPU": "1"}, args.slow_runs),
            "gopurs_auto":  (cmds.get("gopurs"), go_auto_env, args.runs),
            "gopurs_1c":    (cmds.get("gopurs"), {"GOPURS_NO_AUTO_PAR": "1", "GOPURS_NO_GPU": "1"}, args.slow_runs),
            "c_o3":         (cmds.get("c_o3"),   {}, args.runs),
            "js_es":        (cmds.get("js_es"),  {}, args.slow_runs),
        }

        columns = {}
        for col in cols_req:
            cmd, env_extra, nruns = col_specs[col]
            columns[col] = measure_col(col, cmd, env_extra, expected_map, nruns)

        # Print summary table
        hdr = f"{'Row':<20}" + "".join(f"{c:>15}" for c in cols_req)
        if "purust_3tier" in tiers:
            hdr += f"{'purust tier':>22}"
        print("\n" + hdr)
        print("-" * len(hdr))
        for k in expected_map:
            line = f"{k:<20}" + "".join(f"{fmt_ms(columns[c][k]['median_us']):>15}" for c in cols_req)
            if "purust_3tier" in tiers:
                line += f"{tiers['purust_3tier'][k]:>22}"
            print(line)

        if args.json_out:
            payload = {
                "scale": args.scale,
                "benches": benches,
                "runs": args.runs,
                "slow_runs": args.slow_runs,
                "tiers": tiers,
                "columns": columns,
            }
            Path(args.json_out).write_text(json.dumps(payload, indent=2) + "\n", encoding="utf-8")


if __name__ == "__main__":
    main()
