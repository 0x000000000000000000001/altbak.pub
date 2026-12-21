#!/usr/bin/env python3
"""Phase 13.1 real-world showcase: verbatim 0-FFI Crypto.SHA3 (Harry Pray IV, commit f4b2af4).

Compiles Crypto.SHA3 verbatim without modification and measures:
  1. Sequential 64 KiB and 1 MiB SHA3-256 stream (direct equivalent of Harry's published table)
  2. Batched `map sha3_256` across small (16), mid (512), big (8192) 64-byte messages

Also captures --explain-routing output and untimed PURUST_ROUTE_TRACE / GOPURS_ROUTE_TRACE
to diagnose exact routing behavior and verify 100% NIST & oracle parity.
"""
import argparse
import hashlib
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
SRC_DIR = ROOT / "src/scaling/showcase-sha3"

EXPECTED_SHA3_PURS_SHA256 = "0eecf087c5e7dafd38ee4bdb9f174bf8886c6c1fbbd742eacc4094bbd12e9ecc"

EXPECTED_ROWS = [
    ("stream/64k", "dfd5ba9d055ef3e64ef4c513fdb36a3c6c02440c5bdb774475385f357eb9bb57"),
    ("stream/1m", "182a2ddefaf0b39d482375d233fa5d73c7cd45b1e15a2762d95fdb7b7409123a"),
    ("batch/small", "-418660014"),
    ("batch/mid", "-470147941"),
    ("batch/big", "-509052480"),
]
EXPECTED_MAP = dict(EXPECTED_ROWS)
ROW_BYTES = {
    "stream/64k": 65536,
    "stream/1m": 1048576,
    "batch/small": 16 * 64,
    "batch/mid": 512 * 64,
    "batch/big": 8192 * 64,
}


def verify_verbatim_sha3():
    sha3_path = SRC_DIR / "SHA3.purs"
    digest = hashlib.sha256(sha3_path.read_bytes()).hexdigest()
    if digest != EXPECTED_SHA3_PURS_SHA256:
        raise RuntimeError(
            f"SHA3.purs was modified! sha256={digest} != expected {EXPECTED_SHA3_PURS_SHA256}"
        )


def parse_output(text):
    rows = {}
    nist_ok = False
    for line in text.splitlines():
        line = line.strip()
        if "|" not in line:
            continue
        parts = line.split("|")
        if len(parts) != 3:
            continue
        label, oracle, us_str = parts
        if label == "nist":
            nist_ok = oracle.strip() == "PASS"
        elif label in EXPECTED_MAP:
            rows[label] = {"oracle": oracle.strip(), "us": float(us_str)}
    if not nist_ok:
        raise RuntimeError(f"NIST vectors failed!\n--- RAW ---\n{text[-1200:]}")
    missing = [lbl for lbl, _ in EXPECTED_ROWS if lbl not in rows]
    if missing:
        raise RuntimeError(f"Missing rows: {missing}\n--- RAW ---\n{text[-1200:]}")
    return rows


def parse_route_trace(stderr_text, backend):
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
            has_par = any("-> par" in l or "tier=par" in l or "workers=" in l for l in lines)
            if has_gpu:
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
    modules["Crypto.SHA3"] = SRC_DIR / "SHA3.purs"
    modules["ShowcaseSha3"] = SRC_DIR / "ShowcaseSha3.purs"
    selected = {}
    pending = ["ShowcaseSha3"]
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
    return ["node", "--input-type=module", "-e", f"import {{ main }} from '{es_out}/ShowcaseSha3/index.js'; main();"]


def build_purust(work, purust_cmd, cargo_target_dir, keep_rust=None):
    out_dir = work / "purust_out"
    rust_dir = Path(keep_rust) if keep_rust else (work / "purust_rust")
    if rust_dir.exists():
        shutil.rmtree(rust_dir)
    rust_dir.parent.mkdir(parents=True, exist_ok=True)
    res = subprocess.run(
        [
            *purust_cmd,
            "--spago",
            "--main", "ShowcaseSha3",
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
        raise RuntimeError(f"purust failed:\nSTDOUT:\n{res.stdout}\nSTDERR:\n{res.stderr}")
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
    rust_bin = work / "purust_sha3"
    shutil.copy2(target_root / "release/purust_output", rust_bin)
    return [str(rust_bin)], explain, rust_dir


def build_gopurs(work, gopurs_cmd, keep_go=None):
    gopurs_altbak = HTDOCS / "altbak.pub-gopurs"
    go_out = Path(keep_go) if keep_go else (work / "gopurs_out")
    if go_out.exists():
        shutil.rmtree(go_out)
    go_out.parent.mkdir(parents=True, exist_ok=True)
    go_bin = work / "gopurs_sha3"
    res = subprocess.run(
        [
            *gopurs_cmd,
            "--spago",
            "--sources", str(SRC_DIR / "*.purs"),
            "--main", "ShowcaseSha3",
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
        raise RuntimeError(f"gopurs failed:\nSTDOUT:\n{res.stdout}\nSTDERR:\n{res.stderr}")
    explain = (res.stdout or "") + "\n" + (res.stderr or "")
    return [str(go_bin)], explain, go_out


def run_trace_pass(name, cmd, trace_env, backend):
    env = os.environ.copy()
    for k in ("PURUST_NO_AUTO_PAR", "PURUST_NO_GPU", "PURUST_ROUTE_TRACE", "GOPURS_NO_AUTO_PAR", "GOPURS_NO_GPU", "GOPURS_ROUTE_TRACE"):
        env.pop(k, None)
    env.update(trace_env)
    res = subprocess.run(cmd, env=env, capture_output=True, text=True, timeout=120)
    if res.returncode != 0:
        raise RuntimeError(f"Trace pass {name} failed:\nSTDOUT:\n{res.stdout}\nSTDERR:\n{res.stderr}")
    rows = parse_output(res.stdout)
    for lbl, expected in EXPECTED_ROWS:
        if rows[lbl]["oracle"] != expected:
            raise RuntimeError(f"Trace pass {name} mismatch on {lbl}: {rows[lbl]['oracle']} != {expected}")
    tiers, raw_by_row = parse_route_trace(res.stderr, backend)
    print(f"[showcase-sha3] trace {name}: " + ", ".join(f"{k}={v}" for k, v in tiers.items()), flush=True)
    return tiers, raw_by_row


def measure_column(name, cmd, extra_env, runs):
    env = os.environ.copy()
    for k in ("PURUST_NO_AUTO_PAR", "PURUST_NO_GPU", "PURUST_ROUTE_TRACE", "GOPURS_NO_AUTO_PAR", "GOPURS_NO_GPU", "GOPURS_ROUTE_TRACE"):
        env.pop(k, None)
    env.update(extra_env)
    samples = {lbl: [] for lbl, _ in EXPECTED_ROWS}
    for r in range(1, runs + 1):
        res = subprocess.run(cmd, env=env, stdout=subprocess.PIPE, stderr=subprocess.DEVNULL, text=True, timeout=120)
        if res.returncode != 0:
            raise RuntimeError(f"{name} run {r} failed ({res.returncode}):\n{res.stdout}")
        parsed = parse_output(res.stdout)
        for lbl, expected in EXPECTED_ROWS:
            actual = parsed[lbl]["oracle"]
            if actual != expected:
                raise RuntimeError(f"{name} run {r} mismatch on {lbl}: {actual} != {expected}")
            if parsed[lbl]["us"] < 5.0:
                raise RuntimeError(f"{name} run {r} suspicious near-zero timing on {lbl}: {parsed[lbl]['us']} us (possible strict eval outside timer)")
            samples[lbl].append(parsed[lbl]["us"])
        mbs_1m = (1.0) / (parsed["stream/1m"]["us"] / 1e6)
        mbs_big = (ROW_BYTES["batch/big"] / 1048576.0) / (parsed["batch/big"]["us"] / 1e6)
        print(
            f"[showcase-sha3] {name} run {r}/{runs}: "
            f"stream/1m={parsed['stream/1m']['us']/1000:.2f}ms ({mbs_1m:.2f} MB/s), "
            f"batch/mid={parsed['batch/mid']['us']/1000:.2f}ms, "
            f"batch/big={parsed['batch/big']['us']/1000:.2f}ms ({mbs_big:.2f} MB/s)",
            flush=True,
        )
    out = {}
    for lbl, expected in EXPECTED_ROWS:
        med = statistics.median(samples[lbl])
        mbs = (ROW_BYTES[lbl] / 1048576.0) / (med / 1e6)
        out[lbl] = {
            "oracle": expected,
            "median_us": med,
            "mbs": mbs,
            "runs_us": samples[lbl],
        }
    return out


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--runs", type=int, default=3)
    ap.add_argument("--js-runs", type=int, default=3)
    ap.add_argument("--skip-js", action="store_true")
    ap.add_argument("--keep-dir", default="")
    ap.add_argument("--json-out", default="")
    args = ap.parse_args()

    verify_verbatim_sha3()
    print("[showcase-sha3] Verbatim SHA3.purs SHA256 OK", flush=True)

    purust_js = HTDOCS / "purust-router/purust/bin/purust.js"
    gopurs_js = HTDOCS / "gopurs/gopurs/bin/gopurs.js"
    cargo_target = HTDOCS / "altbak.pub-router/.cache/purust-router-target"

    with tempfile.TemporaryDirectory(prefix="showcase_sha3_") as td:
        work = Path(td)
        keep_rust = Path(args.keep_dir) / "rust" if args.keep_dir else None
        keep_go = Path(args.keep_dir) / "go" if args.keep_dir else None

        print("[showcase-sha3] Building purust...", flush=True)
        purust_cmd, purust_explain, _ = build_purust(work, ["node", str(purust_js)], cargo_target, keep_rust)
        print("=== PURUST --explain-routing (ShowcaseSha3 / Crypto.SHA3) ===")
        for ln in purust_explain.splitlines():
            if "ShowcaseSha3" in ln or "SHA3" in ln or "explain" in ln.lower() or "route" in ln.lower():
                print("  " + ln)

        print("[showcase-sha3] Building gopurs...", flush=True)
        gopurs_cmd, gopurs_explain, _ = build_gopurs(work, ["node", str(gopurs_js)], keep_go)
        print("=== GOPURS --explain-routing (ShowcaseSha3 / Crypto.SHA3) ===")
        for ln in gopurs_explain.splitlines():
            if "ShowcaseSha3" in ln or "SHA3" in ln or "explain" in ln.lower() or "route" in ln.lower():
                print("  " + ln)

        js_cmd = None
        if not args.skip_js:
            print("[showcase-sha3] Building purs-backend-es (JS V8)...", flush=True)
            js_cmd = build_js_es(work)

        # Trace passes
        purust_tiers, _ = run_trace_pass("purust-auto", purust_cmd, {"PURUST_ROUTE_TRACE": "1"}, "purust")
        gopurs_tiers, _ = run_trace_pass("gopurs-auto", gopurs_cmd, {"GOPURS_ROUTE_TRACE": "1"}, "gopurs")

        results = {"tiers": {"purust": purust_tiers, "gopurs": gopurs_tiers}, "columns": {}}
        if js_cmd:
            results["columns"]["js_es"] = measure_column("js_es", js_cmd, {}, args.js_runs)
        results["columns"]["gopurs_1c"] = measure_column("gopurs_1c", gopurs_cmd, {"GOPURS_NO_AUTO_PAR": "1", "GOPURS_NO_GPU": "1"}, args.runs)
        results["columns"]["gopurs_auto"] = measure_column("gopurs_auto", gopurs_cmd, {}, args.runs)
        results["columns"]["purust_1c"] = measure_column("purust_1c", purust_cmd, {"PURUST_NO_AUTO_PAR": "1", "PURUST_NO_GPU": "1"}, args.runs)
        results["columns"]["purust_auto"] = measure_column("purust_auto", purust_cmd, {}, args.runs)

        print("\n=== SUMMARY (median of runs) ===")
        cols = list(results["columns"].keys())
        header = f"{'Row':<14}" + "".join(f"{c:>22}" for c in cols)
        print(header)
        print("-" * len(header))
        for lbl, _ in EXPECTED_ROWS:
            line = f"{lbl:<14}"
            for c in cols:
                d = results["columns"][c][lbl]
                line += f"{d['median_us']/1000:10.2f}ms ({d['mbs']:5.2f}MB/s)"
            print(line)

        if args.json_out:
            Path(args.json_out).write_text(json.dumps(results, indent=2), encoding="utf-8")


if __name__ == "__main__":
    main()
