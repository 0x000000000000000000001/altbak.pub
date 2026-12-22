#!/usr/bin/env python3
"""Build and measure 3-process validated 148/148 campaigns for Arista (es-pure),
FP-style JS FFI (js-ffi), and Imperative JS FFI (js-fficc) via measure.py."""
import argparse
import hashlib
import json
import math
from pathlib import Path
import subprocess
import sys

sys.dont_write_bytecode = True
ROOT = Path(__file__).resolve().parents[2]


def digest(path):
    return hashlib.sha256(Path(path).read_bytes()).hexdigest()


def collect_payload(build_dir, out_sub):
    payload = {}
    for p in sorted((build_dir / out_sub).rglob("*")):
        if p.is_file() and p.suffix in {".js", ".mjs"}:
            payload[str(p)] = digest(p)
    return payload


def build_entry(key, backend, mode, extra_flags, ptr_name, out_sub):
    driver = ROOT / "bin/js/driver.py"
    subprocess.run(
        [sys.executable, "-B", str(driver), backend, *extra_flags, "--wip-included", "--build-only"],
        check=True,
    )
    pointer = ROOT / "run/bak" / backend / "output-runs" / f"latest-{ptr_name}.json"
    build_dir = Path(json.loads(pointer.read_text())["artifact"]).resolve()
    manifest = build_dir / "manifest.json"
    run_cmd = [
        sys.executable,
        "-B",
        str(driver),
        backend,
        *extra_flags,
        "--wip-included",
        "--run-only",
        "--artifact",
        str(build_dir),
    ]
    return {
        "key": key,
        "mode": mode,
        "runtime": "js",
        "include_wip": True,
        "command": run_cmd,
        "cwd": str(ROOT),
        "artifact": str(build_dir),
        "manifest": str(manifest),
        "manifest_sha256": digest(manifest),
        "payload_sha256": collect_payload(build_dir, out_sub),
    }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--campaign-dir", type=Path, required=True)
    args = parser.parse_args()
    campaign_dir = args.campaign_dir.resolve()
    if campaign_dir.exists():
        raise ValueError(f"Campaign directory already exists: {campaign_dir}")

    plan = [
        build_entry("es-pure", "es", "pure", [], "pure-wip-included", "es-output"),
        build_entry("js-ffi", "js", "ffi", ["--ffi"], "ffi-wip-included", "output"),
        build_entry("js-fficc", "js", "fficc", ["--fficc"], "fficc-wip-included", "output"),
    ]
    campaign_dir.parent.mkdir(parents=True, exist_ok=True)
    plan_path = campaign_dir.with_suffix(".plan.json")
    plan_path.write_text(json.dumps(plan, indent=2) + "\n")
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
    results = json.loads((campaign_dir / "results.json").read_text())
    for key in ["es-pure", "js-ffi", "js-fficc"]:
        res = results[key]
        total = sum(res["times_us"]) / 1000.0
        assert len(res["times_us"]) == 148, f"{key}: expected 148 cases, got {len(res['times_us'])}"
        assert math.isclose(total, res["total_ms"], rel_tol=1e-12, abs_tol=1e-12)
        assert len(res.get("process_runs", [])) == 3
        print(f"[{key}] 3-process validated total (148 cases): {total:.3f} ms", flush=True)


if __name__ == "__main__":
    main()

