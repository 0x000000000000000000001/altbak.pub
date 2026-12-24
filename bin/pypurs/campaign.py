#!/usr/bin/env python3
"""Build one pypurs benchmark mode and measure three validated processes via measure.py."""
import argparse
import hashlib
import json
import math
import subprocess
import sys
from datetime import datetime, timezone
from pathlib import Path

sys.dont_write_bytecode = True
ROOT = Path(__file__).resolve().parents[2]


def digest(path):
    return hashlib.sha256(Path(path).read_bytes()).hexdigest()


def stamp():
    return datetime.now(timezone.utc).strftime("%Y%m%dT%H%M%SZ")


def collect_payload(build_dir):
    payload = {}
    out_dir = build_dir / "output"
    for p in sorted(out_dir.rglob("*")):
        if p.is_file() and p.suffix == ".py" and ".pypurs-cache" not in p.parts:
            payload[str(p)] = digest(p)
    return payload


def toolchain(py_exe):
    pypurs_root = ROOT.parent / "pypurs/pypurs"
    native_bin = pypurs_root / "bin/pypurs-native"
    js_bin = pypurs_root / "bin/pypurs.js"
    active = native_bin if native_bin.is_file() else js_bin

    def git(*args):
        r = subprocess.run(["git", "-C", str(pypurs_root), *args], capture_output=True, text=True)
        return r.stdout.strip() if r.returncode == 0 else ""

    ver = subprocess.run([str(active), "--version"], capture_output=True, text=True).stdout.strip()
    py_ver = subprocess.run([py_exe, "--version"], capture_output=True, text=True).stdout.strip()
    return {
        "pypurs_bin": active.name,
        "pypurs_bin_sha256": digest(active),
        "pypurs_version": ver,
        "pypurs_head": git("rev-parse", "HEAD"),
        "pypurs_dirty": bool(git("status", "--porcelain")),
        "python_version": py_ver,
    }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--mode", choices=["pure", "ffi", "fficc", "x"], default="pure")
    parser.add_argument("--wip-included", action="store_true")
    parser.add_argument("--bundle", action="store_true")
    parser.add_argument("--python", help="Python interpreter override")
    parser.add_argument("--campaign-dir", type=Path)
    args = parser.parse_args()

    key = (
        f"pypurs-{args.mode}"
        if args.mode == "x"
        else f"pypurs-{args.mode}-{'wip' if args.wip_included else 'stable'}"
    )
    campaign_dir = (args.campaign_dir or ROOT / "var/benchmark" / f"{key}-{stamp()}").resolve()
    if campaign_dir.exists():
        raise ValueError(f"Campaign directory already exists: {campaign_dir}")

    build_cmd = [sys.executable, "-B", str(ROOT / "bin/pypurs/driver.py"), "--build-only"]
    run_flags = ["--run-only"]
    if args.mode == "x":
        build_cmd.append("--x")
        run_flags.append("--x")
        ptr_key = "x"
    else:
        if args.mode in {"ffi", "fficc"}:
            build_cmd.append(f"--{args.mode}")
            run_flags.append(f"--{args.mode}")
        sel = "--wip-included" if args.wip_included else "--stable"
        build_cmd.append(sel)
        run_flags.append(sel)
        ptr_key = f"{args.mode}-wip-included" if args.wip_included else args.mode
    if args.bundle:
        build_cmd.append("--bundle")
        run_flags.append("--bundle")
    if args.python:
        build_cmd.extend(["--python", args.python])
        run_flags.extend(["--python", args.python])

    subprocess.run(build_cmd, check=True)
    pointer = ROOT / "run/bak/pypurs/output-runs" / f"latest-{ptr_key}.json"
    build_dir = Path(json.loads(pointer.read_text())["artifact"]).resolve()
    manifest = build_dir / "manifest.json"
    py_exe = json.loads(manifest.read_text())["python"]

    plan_entry = {
        "key": key,
        "mode": args.mode,
        "runtime": "pypurs",
        "include_wip": bool(args.wip_included),
        "command": [str(ROOT / "bin/pypurs/run"), *run_flags, "--artifact", str(build_dir)],
        "cwd": str(ROOT),
        "artifact": str(build_dir),
        "manifest": str(manifest),
        "manifest_sha256": digest(manifest),
        "payload_sha256": collect_payload(build_dir),
    }
    campaign_dir.parent.mkdir(parents=True, exist_ok=True)
    plan_path = campaign_dir.with_suffix(".plan.json")
    plan_path.write_text(json.dumps([plan_entry], indent=2) + "\n")
    subprocess.run(
        [
            sys.executable,
            "-B",
            str(ROOT / "bin/benchmark/measure.py"),
            "--plan",
            str(plan_path),
            "--output",
            str(campaign_dir),
        ],
        check=True,
    )
    (campaign_dir / "toolchain.json").write_text(json.dumps(toolchain(py_exe), indent=2) + "\n")
    result = json.loads((campaign_dir / "results.json").read_text())[key]
    total = sum(result["times_us"]) / 1000.0
    assert math.isclose(total, result["total_ms"], rel_tol=1e-12, abs_tol=1e-12)
    assert len(result.get("process_runs", [])) == 3
    print(f"\n[{key}] 3-process validated total ({len(result['times_us'])} cases): {total:.3f} ms", flush=True)
    print(f"Results: {campaign_dir / 'results.json'}", flush=True)


if __name__ == "__main__":
    main()
