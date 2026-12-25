#!/usr/bin/env python3
"""Build one bpurs benchmark mode and measure three validated processes via measure.py."""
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
        if p.is_file() and p.suffix in {".js", ".mjs"}:
            payload[str(p)] = digest(p)
    return payload


def toolchain():
    bpurs_bin = Path.home() / ".local/bin/bpurs"
    ver = subprocess.run([str(bpurs_bin), "--version"], capture_output=True, text=True).stdout.strip()
    node_ver = subprocess.run(["node", "--version"], capture_output=True, text=True).stdout.strip()
    return {
        "bpurs_bin": str(bpurs_bin),
        "bpurs_bin_sha256": digest(bpurs_bin),
        "bpurs_version": ver,
        "node_version": node_ver,
    }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--mode", choices=["pure", "x"], default="pure")
    parser.add_argument("--wip-included", action="store_true")
    parser.add_argument("--tier2", action="store_true")
    parser.add_argument("--campaign-dir", type=Path)
    args = parser.parse_args()

    suffix = "-tier2" if args.tier2 else ""
    key = (
        f"bpurs-x{suffix}"
        if args.mode == "x"
        else (f"bpurs-pure-wip{suffix}" if args.wip_included else f"bpurs-pure-stable{suffix}")
    )
    campaign_dir = (args.campaign_dir or ROOT / "var/benchmark" / f"{key}-{stamp()}").resolve()
    if campaign_dir.exists():
        raise ValueError(f"Campaign directory already exists: {campaign_dir}")

    build_cmd = [sys.executable, "-B", str(ROOT / "bin/bpurs/driver.py"), "--build-only"]
    run_flags = ["--run-only"]
    if args.tier2:
        build_cmd.append("--tier2")
        run_flags.append("--tier2")
    if args.mode == "x":
        build_cmd.append("--x")
        run_flags.append("--x")
        ptr_key = "x"
    else:
        sel = "--wip-included" if args.wip_included else "--stable"
        build_cmd.append(sel)
        run_flags.append(sel)
        ptr_key = "pure-wip-included" if args.wip_included else "pure"

    subprocess.run(build_cmd, check=True)
    pointer = ROOT / "run/bak/bpurs/output-runs" / f"latest-{ptr_key}.json"
    build_dir = Path(json.loads(pointer.read_text())["artifact"]).resolve()
    manifest = build_dir / "manifest.json"

    plan_entry = {
        "key": key,
        "mode": args.mode,
        "runtime": "js",
        "include_wip": bool(args.wip_included),
        "command": [str(ROOT / "bin/bpurs/run"), *run_flags, "--artifact", str(build_dir)],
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
        [sys.executable, "-B", str(ROOT / "bin/benchmark/measure.py"),
         "--plan", str(plan_path), "--output", str(campaign_dir)],
        check=True,
    )
    (campaign_dir / "toolchain.json").write_text(json.dumps(toolchain(), indent=2) + "\n")
    result = json.loads((campaign_dir / "results.json").read_text())[key]
    total = sum(result["times_us"]) / 1000.0
    assert math.isclose(total, result["total_ms"], rel_tol=1e-12, abs_tol=1e-12)
    assert len(result.get("process_runs", [])) == 3
    print(f"\n[{key}] 3-process validated total ({len(result['times_us'])} cases): {total:.3f} ms", flush=True)
    print(f"Results: {campaign_dir / 'results.json'}", flush=True)


if __name__ == "__main__":
    main()

