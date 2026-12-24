#!/usr/bin/env python3
"""Measure multi-tier compilation times for octopurs across real polyglot projects.

Protocol: 1 warmup + 3 measured rounds (median reported), fresh .octopurs/ and GOCACHE
on every Cold round, followed by an incremental 1-file edit on src/Main.purs (testing
both Release and --dev profiles).
"""
import argparse
from datetime import datetime, timezone
import json
import os
from pathlib import Path
import shutil
import statistics
import subprocess
import sys
import tempfile
import time

sys.dont_write_bytecode = True
ROOT = Path(__file__).resolve().parents[2]
HTDOCS = ROOT.parent
OCTOPURS_HOME = HTDOCS / "octopurs"
OCTOPURS_BIN = OCTOPURS_HOME / "bin/octopurs"

PROJECTS = [
    {
        "id": "invoice-pipeline",
        "label": "invoice-pipeline (Go + PHP + JS + Rust)",
        "url": "https://github.com/0x000000000000000000001/octopurs/tree/main/examples/invoice-pipeline",
        "src_dir": OCTOPURS_HOME / "examples/invoice-pipeline",
        "edit_file": "src/Main.purs",
        "runtimes": 4,
    },
    {
        "id": "real-libs",
        "label": "real-libs (Go + PHP GD/sodium + Rust + JS)",
        "url": "https://github.com/0x000000000000000000001/octopurs/tree/main/examples/real-libs",
        "src_dir": OCTOPURS_HOME / "examples/real-libs",
        "edit_file": "src/Main.purs",
        "runtimes": 4,
    },
    {
        "id": "ecosystem-packages",
        "label": "ecosystem-packages (Cargo + Go + npm + Composer)",
        "url": "https://github.com/0x000000000000000000001/octopurs/tree/main/examples/ecosystem-packages",
        "src_dir": OCTOPURS_HOME / "examples/ecosystem-packages",
        "edit_file": "src/Main.purs",
        "runtimes": 4,
    },
    {
        "id": "fullstack-browser",
        "label": "fullstack-browser (Browser + Go + Rust)",
        "url": "https://github.com/0x000000000000000000001/octopurs/tree/main/examples/fullstack-browser",
        "src_dir": OCTOPURS_HOME / "examples/fullstack-browser",
        "edit_file": "src/Main.purs",
        "runtimes": 3,
    },
    {
        "id": "docker-deploy",
        "label": "docker-deploy (Go + Rust + JS + PHP)",
        "url": "https://github.com/0x000000000000000000001/octopurs/tree/main/examples/docker-deploy",
        "src_dir": OCTOPURS_HOME / "examples/docker-deploy",
        "edit_file": "src/Main.purs",
        "runtimes": 4,
    },
    {
        "id": "ffi-migration-rust-go",
        "label": "ffi-migration step-3 (Rust + Go)",
        "url": "https://github.com/0x000000000000000000001/octopurs/tree/main/examples/ffi-migration/step-3-polyglot-rust-go",
        "src_dir": OCTOPURS_HOME / "examples/ffi-migration/step-3-polyglot-rust-go",
        "edit_file": "src/Main.purs",
        "runtimes": 2,
    },
    {
        "id": "strangler-migration-go-php",
        "label": "strangler-migration step-2 (Go + PHP)",
        "url": "https://github.com/0x000000000000000000001/octopurs/tree/main/examples/strangler-migration/step-2-domain-in-purs",
        "src_dir": OCTOPURS_HOME / "examples/strangler-migration/step-2-domain-in-purs",
        "edit_file": "src/Main.purs",
        "runtimes": 2,
    },
]


def copy_example(src_dir: Path, dst_dir: Path) -> None:
    dst_dir.mkdir(parents=True, exist_ok=True)
    for item in src_dir.iterdir():
        if item.name in {".octopurs", "output", ".git", "target"}:
            continue
        dst = dst_dir / item.name
        if item.name in {"node_modules", "vendor", ".spago"}:
            os.symlink(item.resolve(), dst)
        elif item.is_dir():
            shutil.copytree(item, dst, symlinks=True)
        else:
            shutil.copy2(item.resolve(), dst)


def run_build(work: Path, gocache: Path, dev: bool) -> float:
    cmd = [str(OCTOPURS_BIN), "build", str(work), "--dev" if dev else "--release", "-q"]
    env = os.environ.copy()
    env["OCTOPURS_HOME"] = str(OCTOPURS_HOME)
    env["OCTOPURS_HTDOCS"] = str(HTDOCS)
    env["GOCACHE"] = str(gocache)
    t0 = time.perf_counter()
    proc = subprocess.run(cmd, cwd=work, env=env, capture_output=True, text=True, timeout=300)
    wall_ms = (time.perf_counter() - t0) * 1000.0
    if proc.returncode != 0:
        raise RuntimeError(
            f"octopurs build failed for {work} (dev={dev}):\n{proc.stderr[-2000:]}\n{proc.stdout[-1000:]}"
        )
    return round(wall_ms, 2)


def measure_project(proj: dict, tmp_root: Path, rounds: int) -> dict:
    work = tmp_root / proj["id"]
    copy_example(proj["src_dir"], work)
    edit_path = work / proj["edit_file"]
    orig_src = edit_path.read_text()

    res = {}
    for mode_key, dev in [("release", False), ("dev", True)]:
        cold_runs = []
        inc_runs = []
        for r in range(rounds + 1):  # r=0 is warmup
            edit_path.write_text(orig_src)
            shutil.rmtree(work / ".octopurs", ignore_errors=True)
            gocache = tmp_root / f"gocache-{proj['id']}-{mode_key}-{r}"
            shutil.rmtree(gocache, ignore_errors=True)
            gocache.mkdir(parents=True, exist_ok=True)

            cold_ms = run_build(work, gocache, dev=dev)
            edit_path.write_text(orig_src + f"\n__octoBenchMarker{r} :: Int\n__octoBenchMarker{r} = {r}\n")
            inc_ms = run_build(work, gocache, dev=dev)

            edit_path.write_text(orig_src)
            shutil.rmtree(gocache, ignore_errors=True)

            tag = "warmup" if r == 0 else f"round-{r}"
            print(
                f"[{proj['id']} {mode_key} {tag}] cold={cold_ms:.1f}ms | inc={inc_ms:.1f}ms",
                flush=True,
            )
            if r > 0:
                cold_runs.append(cold_ms)
                inc_runs.append(inc_ms)
        res[mode_key] = {
            "cold_ms": round(statistics.median(cold_runs), 2),
            "inc_ms": round(statistics.median(inc_runs), 2),
            "cold_runs_ms": cold_runs,
            "inc_runs_ms": inc_runs,
        }
    return {
        "id": proj["id"],
        "label": proj["label"],
        "url": proj["url"],
        "runtimes": proj["runtimes"],
        **res,
    }


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--rounds", type=int, default=3)
    parser.add_argument(
        "--output",
        type=Path,
        default=ROOT / "var/benchmark/octopurs-compile-final.json",
    )
    args = parser.parse_args()

    results = []
    with tempfile.TemporaryDirectory(prefix="polypurs-octopurs-compile-") as tmp:
        tmp_root = Path(tmp)
        for proj in PROJECTS:
            results.append(measure_project(proj, tmp_root, rounds=args.rounds))

    octo_rev = subprocess.check_output(
        ["git", "-C", str(OCTOPURS_HOME), "rev-parse", "--short", "HEAD"], text=True
    ).strip()
    archive = {
        "created_at_utc": datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
        "rounds": args.rounds,
        "octopurs_rev": octo_rev,
        "projects": results,
    }
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(archive, indent=2) + "\n")
    print(f"Wrote {args.output}", flush=True)


if __name__ == "__main__":
    main()
