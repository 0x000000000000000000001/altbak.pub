#!/usr/bin/env python3
"""Build one purjs benchmark mode and measure three validated processes via measure.py."""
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
sys.path.insert(0, str(ROOT / "bin/benchmark"))
from status_suite import suite_plan  # noqa: E402


def digest(path):
    return hashlib.sha256(Path(path).read_bytes()).hexdigest()


def stamp():
    return datetime.now(timezone.utc).strftime("%Y%m%dT%H%M%SZ")


def collect_payload(build_dir):
    payload = {}
    out_dir = build_dir / "output"
    for p in sorted(out_dir.rglob("*")):
        if p.is_file() and p.suffix in {".js", ".mjs"} and ".purjs-cache" not in p.parts:
            payload[str(p)] = digest(p)
    return payload


def toolchain():
    purjs_root = ROOT.parent / "purjs"
    native_bin = purjs_root / "bin/purjs-native"
    js_bin = purjs_root / "bin/purjs.js"
    active = native_bin if native_bin.is_file() else js_bin

    def git(*args):
        r = subprocess.run(["git", "-C", str(purjs_root), *args], capture_output=True, text=True)
        return r.stdout.strip() if r.returncode == 0 else ""

    ver = subprocess.run([str(active), "--version"], capture_output=True, text=True).stdout.strip()
    node_ver = subprocess.run(["node", "--version"], capture_output=True, text=True).stdout.strip()
    return {
        "purjs_bin": active.name,
        "purjs_bin_sha256": digest(active),
        "purjs_version": ver,
        "purjs_head": git("rev-parse", "HEAD"),
        "purjs_dirty": bool(git("status", "--porcelain")),
        "node_version": node_ver,
    }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--mode", choices=["pure", "x"], default="pure")
    parser.add_argument("--wip-included", action="store_true")
    parser.add_argument("--bundle", action="store_true")
    parser.add_argument("--campaign-dir", type=Path)
    args = parser.parse_args()

    key = "purjs-x" if args.mode == "x" else ("purjs-pure-wip" if args.wip_included else "purjs-pure-stable")
    campaign_dir = (args.campaign_dir or ROOT / "var/benchmark" / f"{key}-{stamp()}").resolve()
    if campaign_dir.exists():
        raise ValueError(f"Campaign directory already exists: {campaign_dir}")

    build_cmd = [sys.executable, "-B", str(ROOT / "bin/purjs/driver.py"), "--build-only"]
    run_flags = ["--run-only"]
    if args.mode == "x":
        build_cmd.append("--x")
        run_flags.append("--x")
        ptr_key = "x"
    else:
        sel = "--wip-included" if args.wip_included else "--stable"
        build_cmd.append(sel)
        run_flags.append(sel)
        ptr_key = "pure-wip-included" if args.wip_included else "pure"
    if args.bundle:
        build_cmd.append("--bundle")
        run_flags.append("--bundle")

    subprocess.run(build_cmd, check=True)
    pointer = ROOT / "run/bak/purjs/output-runs" / f"latest-{ptr_key}.json"
    build_dir = Path(json.loads(pointer.read_text())["artifact"]).resolve()
    manifest = build_dir / "manifest.json"

    plan_entry = {
        "key": key,
        "mode": args.mode,
        "runtime": "js",
        "include_wip": bool(args.wip_included),
        "command": [str(ROOT / "bin/purjs/run"), *run_flags, "--artifact", str(build_dir)],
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
