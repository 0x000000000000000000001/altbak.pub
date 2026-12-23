#!/usr/bin/env python3
"""Phase 5 comparative showcase aligned 1-to-1 with Bend 2's 32-bit champions
(gameoflife, mandelbrot, merkle) plus a CPU-favorable IEEE-754 f64 witness.

Measures 7 columns sequentially on the same machine (median of N runs):
  - JS (purs-backend-es / Node V8, 1c)
  - C -O3 (verbatim Bend 2 C reference, 1c)
  - gopurs 1c (GOPURS_NO_AUTO_PAR=1)
  - gopurs auto (Phase 4C 2-tier Go)
  - purust 1c (PURUST_NO_AUTO_PAR=1 PURUST_NO_GPU=1)
  - purust 2-tier (PURUST_NO_GPU=1, 14c CPU)
  - purust 3-tier (adaptive Metal GPU via Purwgsl.Kernel)

Also enforces all Phase 5.4 mechanical guardrails:
  1. Source opacity linter (0 GPU / Purwgsl / custom FFI imports in scaling *.purs)
  2. --no-gpu zero-leak check (0 wgpu / pollster / purust_gpu in Cargo.toml)
  3. Untimed PURUST_ROUTE_TRACE=1 and GOPURS_ROUTE_TRACE=1 per-row tier detection
  4. 100% bit-exact oracle parity across all 12 rows and all 7 columns before emitting tables.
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
SCALING_ROOT = ROOT / "src/scaling"
SRC_DIR = SCALING_ROOT / "bend2"

EXPECTED_ROWS = [
    ("gameoflife/small", "2601177279"),
    ("gameoflife/mid", "2236024620"),
    ("gameoflife/big", "2016151040"),
    ("mandelbrot/small", "887240761"),
    ("mandelbrot/mid", "1375298936"),
    ("mandelbrot/big", "3101455856"),
    ("merkle/small", "524568222"),
    ("merkle/mid", "22253269"),
    ("merkle/big", "3104235417"),
    ("f64-wave/small", "59539331"),
    ("f64-wave/mid", "90813554"),
    ("f64-wave/big", "90900056"),
]
EXPECTED_MAP = dict(EXPECTED_ROWS)

FORBIDDEN_SCALING_RE = re.compile(
    r"\b(Purwgsl|Purust|WebGPU|WGSL|Metal|CUDA|OpenCL|Rayon|ParArray)\b"
)
FOREIGN_IMPORT_RE = re.compile(r"(?m)^\s*foreign\s+import\b")


def validate_scaling_sources():
    """Guardrail 5.4(3): verify 0 GPU/FFI imports, 0 sibling FFI files, 3 scales present."""
    if not SCALING_ROOT.is_dir():
        raise RuntimeError(f"Missing scaling sources directory: {SCALING_ROOT}")
    scaling_dirs = sorted(p for p in SCALING_ROOT.iterdir() if p.is_dir())
    if not scaling_dirs:
        raise RuntimeError(f"No scaling subdirectories found under {SCALING_ROOT}")
    checked_purs = 0
    for sdir in scaling_dirs:
        for f in sorted(sdir.rglob("*")):
            if not f.is_file():
                continue
            if f.suffix in (".rs", ".go", ".wgsl", ".js"):
                raise RuntimeError(f"Forbidden FFI/shader file in scaling directory: {f}")
            if f.suffix == ".purs":
                checked_purs += 1
                text = f.read_text(encoding="utf-8")
                code_lines = [
                    ln for ln in text.splitlines()
                    if not ln.lstrip().startswith("--")
                ]
                code = "\n".join(code_lines)
                m = FORBIDDEN_SCALING_RE.search(code)
                if m:
                    raise RuntimeError(f"Forbidden GPU/backend reference '{m.group(0)}' in {f}")
                if FOREIGN_IMPORT_RE.search(code):
                    raise RuntimeError(f"Forbidden foreign import in scaling benchmark {f}")
    sb_text = (SRC_DIR / "ScalingBend2.purs").read_text(encoding="utf-8")
    for fam in ("gameoflife", "mandelbrot", "merkle", "f64-wave"):
        for scale in ("small", "mid", "big"):
            token = f'"{fam}/{scale}"'
            if token not in sb_text:
                raise RuntimeError(f"Missing required 3-scale entry {token} in ScalingBend2.purs")
    return checked_purs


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
        if label in EXPECTED_MAP:
            rows[label] = {"oracle": oracle.strip(), "us": float(us_str)}
    missing = [lbl for lbl, _ in EXPECTED_ROWS if lbl not in rows]
    if missing:
        raise RuntimeError(f"Missing rows: {missing}\n--- RAW ---\n{text[-1200:]}")
    return rows


def parse_route_trace(stderr_text, backend):
    """Mechanically attribute route trace lines to each @@ROW <label>."""
    by_row = {lbl: [] for lbl, _ in EXPECTED_ROWS}
    cur = None
    for raw in stderr_text.splitlines():
        line = raw.strip()
        if line.startswith("@@ROW "):
            cur = line[len("@@ROW "):].strip()
        elif cur in by_row and (line.startswith("[purust-route]") or line.startswith("[gopurs-route]")):
            by_row[cur].append(line)

    tiers = {}
    for lbl, _ in EXPECTED_ROWS:
        lines = by_row[lbl]
        if backend == "purust":
            has_gpu = any("tier=gpu-wgsl" in l for l in lines)
            has_cpu = any("tier=cpu-par" in l for l in lines)
            if has_gpu and has_cpu:
                tiers[lbl] = "Metal GPU + CPU-par"
            elif has_gpu:
                tiers[lbl] = "Metal GPU"
            elif has_cpu:
                tiers[lbl] = "14c CPU"
            else:
                tiers[lbl] = "1c"
        elif backend == "gopurs":
            has_gpu = any("tier=gpu" in l or "gpu-wgsl" in l for l in lines)
            has_par = any("-> cpu-par" in l or "-> par" in l or "tier=par" in l or "workers=" in l for l in lines)
            if has_gpu and has_par:
                tiers[lbl] = "Metal GPU + CPU-par"
            elif has_gpu:
                tiers[lbl] = "Metal GPU"
            elif has_par:
                tiers[lbl] = "14c CPU"
            else:
                tiers[lbl] = "1c"
        else:
            tiers[lbl] = "1c"
    return tiers, by_row


def collect_purs_sources():
    pkg_dirs = [
        HTDOCS / "purwgsl-router/.spago/p",
        HTDOCS / "purust/purust/.spago/p",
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
    modules["ScalingBend2"] = SRC_DIR / "ScalingBend2.purs"
    selected = {}
    pending = ["ScalingBend2"]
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
    pbes_bin = HTDOCS / "purust/purust/node_modules/.bin/purs-backend-es"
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
    return ["node", "--input-type=module", "-e", f"import {{ main }} from '{es_out}/ScalingBend2/index.js'; main();"]


def build_c(work):
    c_bin = work / "c_bend2_ref"
    subprocess.run(
        ["clang", "-O3", "-std=c11", str(SRC_DIR / "c_reference.c"), "-o", str(c_bin)],
        check=True,
        capture_output=True,
        text=True,
    )
    return [str(c_bin)]


def build_purust(work, purust_cmd, cargo_target_dir):
    # Guardrail: verify --no-gpu emits zero GPU dependencies
    nogpu_out = work / "purust_nogpu_out"
    nogpu_rust = work / "purust_nogpu_rust"
    subprocess.run(
        [
            *purust_cmd,
            "--spago",
            "--main", "ScalingBend2",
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
    nogpu_toml = (nogpu_rust / "Cargo.toml").read_text(encoding="utf-8")
    if any(tok in nogpu_toml for tok in ("wgpu", "pollster", "purust_gpu")):
        raise RuntimeError("--no-gpu leaked GPU dependencies into Cargo.toml")
    if (nogpu_rust / "purust_gpu").exists():
        raise RuntimeError("--no-gpu emitted purust_gpu crate")

    # Full 3-tier build
    out_dir = work / "purust_3tier_out"
    rust_dir = work / "purust_3tier_rust"
    subprocess.run(
        [
            *purust_cmd,
            "--spago",
            "--main", "ScalingBend2",
            "--output", str(out_dir),
            "--out", str(rust_dir),
            "--force",
        ],
        cwd=ROOT,
        check=True,
        capture_output=True,
        text=True,
    )
    lib_rs = (rust_dir / "Purs_ScalingBend2/src/lib.rs").read_text(encoding="utf-8")
    gpu_calls = re.findall(r"purust_gpu::try_\w+\(\"([^\"]+)\"", lib_rs)
    print(f"[scaling-bend2] purust codegen OK ({len(gpu_calls)} GPU sites, unique={len(set(gpu_calls))})", flush=True)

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
    rust_bin = work / "purust_bend2"
    shutil.copy2(target_root / "release/purust_output", rust_bin)
    return [str(rust_bin)], len(gpu_calls), len(set(gpu_calls))


def build_gopurs(work, gopurs_bin):
    go_out = work / "gopurs_out"
    go_bin = work / "gopurs_bend2"
    subprocess.run(
        [
            str(gopurs_bin),
            "--spago",
            "--main", "ScalingBend2",
            "--output", str(go_out),
            "-o", str(go_bin),
            "--force",
        ],
        cwd=ROOT,
        check=True,
        capture_output=True,
        text=True,
    )
    return [str(go_bin)]


def run_trace_pass(name, cmd, trace_env, backend):
    env = os.environ.copy()
    for k in ("PURUST_NO_AUTO_PAR", "PURUST_NO_GPU", "PURUST_ROUTE_TRACE", "GOPURS_NO_AUTO_PAR", "GOPURS_NO_GPU", "GOPURS_ROUTE_TRACE"):
        env.pop(k, None)
    env.update(trace_env)
    res = subprocess.run(cmd, env=env, capture_output=True, text=True)
    if res.returncode != 0:
        raise RuntimeError(f"Trace pass {name} failed:\nSTDOUT:\n{res.stdout}\nSTDERR:\n{res.stderr}")
    rows = parse_output(res.stdout)
    for lbl, expected in EXPECTED_ROWS:
        if rows[lbl]["oracle"] != expected:
            raise RuntimeError(f"Trace pass {name} oracle mismatch on {lbl}: {rows[lbl]['oracle']} != {expected}")
    tiers, raw_by_row = parse_route_trace(res.stderr, backend)
    print(f"[scaling-bend2] trace pass {name} OK: " + ", ".join(f"{k}={v}" for k, v in tiers.items()), flush=True)
    return tiers, raw_by_row


def measure_column(name, cmd, extra_env, runs):
    env = os.environ.copy()
    for k in ("PURUST_NO_AUTO_PAR", "PURUST_NO_GPU", "PURUST_ROUTE_TRACE", "GOPURS_NO_AUTO_PAR", "GOPURS_NO_GPU", "GOPURS_ROUTE_TRACE"):
        env.pop(k, None)
    env.update(extra_env)
    samples = {lbl: [] for lbl, _ in EXPECTED_ROWS}
    oracles = {}
    for r in range(1, runs + 1):
        res = subprocess.run(cmd, env=env, stdout=subprocess.PIPE, stderr=subprocess.DEVNULL, text=True)
        if res.returncode != 0:
            raise RuntimeError(f"{name} run {r} failed ({res.returncode}):\n{res.stdout}")
        parsed = parse_output(res.stdout)
        for lbl, expected in EXPECTED_ROWS:
            actual = parsed[lbl]["oracle"]
            if actual != expected:
                raise RuntimeError(f"{name} run {r} oracle mismatch on {lbl}: {actual} != {expected}")
            if parsed[lbl]["us"] < 0.05:
                raise RuntimeError(f"{name} run {r} suspicious near-zero timing on {lbl}: {parsed[lbl]['us']} us (possible DCE/hoisting)")
            oracles[lbl] = actual
            samples[lbl].append(parsed[lbl]["us"])
        print(
            f"[scaling-bend2] {name} run {r}/{runs}: "
            f"gol/big={parsed['gameoflife/big']['us']/1000:.2f}ms, "
            f"mandel/big={parsed['mandelbrot/big']['us']/1000:.2f}ms, "
            f"merkle/big={parsed['merkle/big']['us']/1000:.2f}ms, "
            f"f64/big={parsed['f64-wave/big']['us']/1000:.2f}ms",
            flush=True,
        )
    return {
        lbl: {
            "oracle": oracles[lbl],
            "median_us": statistics.median(samples[lbl]),
            "runs_us": samples[lbl],
        }
        for lbl, _ in EXPECTED_ROWS
    }


def fmt_time(us):
    if us >= 1_000_000.0:
        return f"{us / 1_000_000.0:.2f} s"
    if us >= 1000.0:
        return f"{us / 1000.0:.2f} ms"
    return f"{us:.2f} us"


def fmt_ratio(base_us, target_us):
    if target_us <= 0:
        return "n/a"
    return f"{base_us / target_us:.2f}x"


def render_markdown(data):
    cols = data["columns"]
    p_tiers = data["tiers"]["purust_3tier"]
    g_tiers = data["tiers"]["gopurs_auto"]

    lines = [
        "### Auto-Scaling: Multi-Core CPU & GPU (Bend 2 Showcase + CPU Witness)",
        "",
        "Standard PureScript source (`Data.Array`, `Data.Int.Bits`, 0 GPU APIs, 0 custom FFI, 0 pragmas). "
        "Each workload is measured across 3 scales (`small`, `mid`, `big` matching Bend 2 official sizes and checksums) "
        "plus an exact IEEE-754 `Number` (`f64`) witness (`f64-wave`). "
        "Values are medians of sequential runs on Apple M4 Pro (14 CPU cores, Metal GPU). "
        "Tiers are detected mechanically by an untimed `PURUST_ROUTE_TRACE=1` / `GOPURS_ROUTE_TRACE=1` pass.",
        "",
        "> **Methodological note:** `C -O3 (1c)` is the official single-core Bend 2 C reference (`clang -O3`). "
        "Hand-parallelized C (OpenMP/pthreads or a manual Metal shader) would match Tier 2 and Tier 3 performance; "
        "the result demonstrated here is obtaining these speedups automatically from unmodified standard PureScript "
        "without regressing on small inputs or IEEE-754 `f64` workloads.",
        "",
        "| Benchmark | Scale | Oracle | Auto tier (`purust`) | `es` (V8 1c) | `C -O3` (1c) | `gopurs` (1c) | `gopurs` (auto) | `purust` (1c) | `purust` (2-tier) | `purust` (3-tier) | `purust` vs `C -O3` |",
        "| :--- | :--- | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |",
    ]
    for lbl, expected in EXPECTED_ROWS:
        fam, scale = lbl.split("/", 1)
        c_us = cols["c_o3"][lbl]["median_us"]
        p3_us = cols["purust_3tier"][lbl]["median_us"]
        g_auto = f"{fmt_time(cols['gopurs_auto'][lbl]['median_us'])} ({g_tiers[lbl]})"
        lines.append(
            f"| `{fam}` | `{scale}` | `{expected}` | {p_tiers[lbl]} | "
            f"{fmt_time(cols['js_es'][lbl]['median_us'])} | "
            f"{fmt_time(c_us)} | "
            f"{fmt_time(cols['gopurs_1c'][lbl]['median_us'])} | "
            f"{g_auto} | "
            f"{fmt_time(cols['purust_1c'][lbl]['median_us'])} | "
            f"{fmt_time(cols['purust_2tier'][lbl]['median_us'])} | "
            f"**{fmt_time(p3_us)}** | "
            f"**{fmt_ratio(c_us, p3_us)}** |"
        )

    lines += [
        "",
        "#### Side-by-side on Bend 2 official `big` sizes (same algorithms & bit-exact checksums)",
        "",
        "| Benchmark (`big`) | Checksum | `C -O3` (M4 Pro 1c) | `purust` 3-tier (M4 Pro Metal) | Speedup vs C | Bend 2 GPU (pinned M4) | Bend 2 GPU (pinned M4 Max) |",
        "| :--- | ---: | ---: | ---: | ---: | ---: | ---: |",
    ]
    bend2_pins = {
        "gameoflife/big": ("85 ms (81.4x vs 1T)", "63 ms (123.9x vs 1T)"),
        "mandelbrot/big": ("67 ms (66.3x vs 1T)", "57 ms (78.5x vs 1T)"),
        "merkle/big": ("80 ms (52.1x vs 1T)", "71 ms (59.5x vs 1T)"),
    }
    for lbl, (pin_m4, pin_m4max) in bend2_pins.items():
        c_us = cols["c_o3"][lbl]["median_us"]
        p3_us = cols["purust_3tier"][lbl]["median_us"]
        lines.append(
            f"| `{lbl}` | `{EXPECTED_MAP[lbl]}` | {fmt_time(c_us)} | **{fmt_time(p3_us)}** | "
            f"**{fmt_ratio(c_us, p3_us)}** | {pin_m4} | {pin_m4max} |"
        )
    return "\n".join(lines) + "\n"


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--runs", type=int, default=3, help="Sequential runs for fast/native columns")
    ap.add_argument("--slow-runs", type=int, default=1, help="Sequential runs for >60s 1c baselines (JS/gopurs-1c)")
    ap.add_argument("--purust-js", default=str(HTDOCS / "purust/purust/bin/purust.js"))
    ap.add_argument("--gopurs-bin", default=str(HTDOCS / "gopurs/gopurs/bin/gopurs-native"))
    ap.add_argument("--cargo-target-dir", default="/tmp/purust-phase3-target")
    ap.add_argument("--json", help="Write JSON results to path")
    ap.add_argument("--markdown", help="Write Markdown table to path")
    ap.add_argument("--check-only", action="store_true", help="Only run source opacity linter")
    ap.add_argument("--only-gopurs", action="store_true", help="Re-measure gopurs columns and merge into --json")
    ap.add_argument("--only-gopurs-auto", action="store_true", help="Re-measure only gopurs_auto and merge into --json")
    args = ap.parse_args()

    n_purs = validate_scaling_sources()
    print(f"[scaling-bend2] source opacity guardrail OK ({n_purs} scaling .purs files verified, 0 GPU/FFI imports)", flush=True)
    if args.check_only:
        return

    gopurs_gpu_lib = HTDOCS / "gopurs/gpu-bridge/target/release/libgopurs_gpu.dylib"
    go_auto_env = {"GOPURS_GPU_LIB": str(gopurs_gpu_lib)} if gopurs_gpu_lib.is_file() else {}

    if args.only_gopurs or args.only_gopurs_auto:
        if not args.json or not Path(args.json).is_file():
            raise RuntimeError("--only-gopurs requires an existing --json file to merge into")
        data = json.loads(Path(args.json).read_text(encoding="utf-8"))
        with tempfile.TemporaryDirectory(prefix="scaling_bend2_go_") as td:
            work = Path(td)
            gopurs_cmd_bin = build_gopurs(work, args.gopurs_bin)
            g_trace_env = {"GOPURS_ROUTE_TRACE": "1", **go_auto_env}
            g_tiers, _ = run_trace_pass("gopurs-auto", gopurs_cmd_bin, g_trace_env, "gopurs")
            for lbl, _ in EXPECTED_ROWS:
                if lbl.endswith("/small") and g_tiers[lbl] != "1c":
                    raise RuntimeError(f"Guardrail violation: {lbl} routed to {g_tiers[lbl]} on gopurs (must stay 1c)")
                if lbl.startswith("f64-wave/") and "GPU" in g_tiers[lbl]:
                    raise RuntimeError(f"Guardrail violation: f64 witness {lbl} dispatched to GPU on gopurs ({g_tiers[lbl]})")
            data["tiers"]["gopurs_auto"] = g_tiers
            data["columns"]["gopurs_auto"] = measure_column("gopurs-auto", gopurs_cmd_bin, go_auto_env, args.runs)
            if args.only_gopurs:
                data["columns"]["gopurs_1c"] = measure_column("gopurs-1c", gopurs_cmd_bin, {"GOPURS_NO_AUTO_PAR": "1", "GOPURS_NO_GPU": "1"}, args.slow_runs)
        Path(args.json).write_text(json.dumps(data, indent=2) + "\n", encoding="utf-8")
        print(f"[scaling-bend2] updated gopurs columns in {args.json}", flush=True)
        return

    purust_cmd = ["node", args.purust_js] if args.purust_js.endswith(".js") else [args.purust_js]

    with tempfile.TemporaryDirectory(prefix="scaling_bend2_") as td:
        work = Path(td)
        c_cmd = build_c(work)
        js_cmd = build_js_es(work)
        purust_cmd_bin, n_gpu_sites, n_gpu_unique = build_purust(work, purust_cmd, args.cargo_target_dir)
        gopurs_cmd_bin = build_gopurs(work, args.gopurs_bin)

        # Untimed mechanical route trace passes (Step 5.4)
        p3_tiers, p3_trace = run_trace_pass("purust-3tier", purust_cmd_bin, {"PURUST_ROUTE_TRACE": "1"}, "purust")
        g_tiers, g_trace = run_trace_pass("gopurs-auto", gopurs_cmd_bin, {"GOPURS_ROUTE_TRACE": "1", **go_auto_env}, "gopurs")

        # Mechanical tier assertions
        for lbl, _ in EXPECTED_ROWS:
            if lbl.endswith("/small"):
                if p3_tiers[lbl] != "1c":
                    raise RuntimeError(f"Guardrail violation: {lbl} routed to {p3_tiers[lbl]} on purust (must stay 1c)")
                if g_tiers[lbl] != "1c":
                    raise RuntimeError(f"Guardrail violation: {lbl} routed to {g_tiers[lbl]} on gopurs (must stay 1c)")
            if lbl.startswith("f64-wave/") and "GPU" in p3_tiers[lbl]:
                raise RuntimeError(f"Guardrail violation: f64 witness {lbl} dispatched to GPU ({p3_tiers[lbl]})")
        for big_lbl in ("gameoflife/big", "mandelbrot/big", "merkle/big"):
            if "Metal GPU" not in p3_tiers[big_lbl]:
                raise RuntimeError(f"Guardrail violation: {big_lbl} did not dispatch to Metal GPU ({p3_tiers[big_lbl]})")
        print("[scaling-bend2] mechanical tier assertions OK (small=1c, f64=CPU, Bend2 big=Metal GPU)", flush=True)

        # Sequential timed measurements (no concurrent CPU load)
        columns = {}
        columns["purust_3tier"] = measure_column("purust-3tier", purust_cmd_bin, {}, args.runs)
        columns["purust_2tier"] = measure_column("purust-2tier", purust_cmd_bin, {"PURUST_NO_GPU": "1"}, args.runs)
        columns["purust_1c"] = measure_column("purust-1c", purust_cmd_bin, {"PURUST_NO_AUTO_PAR": "1", "PURUST_NO_GPU": "1"}, args.runs)
        columns["gopurs_auto"] = measure_column("gopurs-auto", gopurs_cmd_bin, go_auto_env, args.runs)
        columns["gopurs_1c"] = measure_column("gopurs-1c", gopurs_cmd_bin, {"GOPURS_NO_AUTO_PAR": "1", "GOPURS_NO_GPU": "1"}, args.slow_runs)
        columns["c_o3"] = measure_column("c-o3", c_cmd, {}, args.runs)
        columns["js_es"] = measure_column("js-es", js_cmd, {}, args.slow_runs)

        # Final cross-column 100% oracle parity check
        for lbl, expected in EXPECTED_ROWS:
            for col_name, col_data in columns.items():
                got = col_data[lbl]["oracle"]
                if got != expected:
                    raise RuntimeError(f"Cross-column parity failed on {lbl}/{col_name}: {got} != {expected}")

        data = {
            "runs": args.runs,
            "slow_runs": args.slow_runs,
            "gpu_sites": n_gpu_sites,
            "gpu_unique_kernels": n_gpu_unique,
            "tiers": {
                "purust_3tier": p3_tiers,
                "gopurs_auto": g_tiers,
            },
            "columns": columns,
        }
        md = render_markdown(data)
        if args.json:
            Path(args.json).write_text(json.dumps(data, indent=2) + "\n", encoding="utf-8")
        if args.markdown:
            Path(args.markdown).write_text(md, encoding="utf-8")
        print("\n" + md)


if __name__ == "__main__":
    main()
