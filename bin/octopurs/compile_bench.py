#!/usr/bin/env python3
"""Measure multi-tier compilation times for octopurs across real polyglot projects.

Protocol: 1 warmup + 3 measured rounds (median reported), fresh .octopurs/ and GOCACHE
on every Cold round, followed by an incremental 1-file edit on src/Main.purs (testing
both Release and --dev profiles). Captures per-slice module counts and fe + split/emit +
backends phase breakdown via OCTO_PROFILE=1.
"""
from __future__ import annotations

import argparse
from datetime import datetime, timezone
import json
import os
from pathlib import Path
import re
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

FAST_RE = re.compile(
    r"\[octo-profile\] fast-path globs=(\d+)ms mu=(\d+)ms .*? split=(\d+)ms emit\+hash=(\d+)ms backends=(\d+)ms finalize=(\d+)ms total=(\d+)ms"
)
FULL_TOP_RE = re.compile(
    r"\[octo-profile\] globs=(\d+)ms mu=(\d+)ms .*? ffiDeps=(\d+)ms split=(\d+)ms"
)
FULL_BOT_RE = re.compile(
    r"\[octo-profile\] emit\+hash=(\d+)ms backends=(\d+)ms finalize=(\d+)ms total=(\d+)ms"
)
SLICE_RE = re.compile(r"^\s+([a-z0-9_-]+):\s+(\d+)\s+modules", re.MULTILINE)

PROJECTS = [
    {
        "id": "invoice-pipeline",
        "label": "invoice-pipeline (Go + PHP + JS + Rust)",
        "url": "https://github.com/0x000000000000000000001/octopurs/tree/main/examples/invoice-pipeline",
        "src_dir": OCTOPURS_HOME / "examples/invoice-pipeline",
        "edit_file": "src/Main.purs",
    },
    {
        "id": "real-libs",
        "label": "real-libs (Go + PHP GD/sodium + Rust + JS)",
        "url": "https://github.com/0x000000000000000000001/octopurs/tree/main/examples/real-libs",
        "src_dir": OCTOPURS_HOME / "examples/real-libs",
        "edit_file": "src/Main.purs",
    },
    {
        "id": "ecosystem-packages",
        "label": "ecosystem-packages (Cargo + Go + npm + Composer)",
        "url": "https://github.com/0x000000000000000000001/octopurs/tree/main/examples/ecosystem-packages",
        "src_dir": OCTOPURS_HOME / "examples/ecosystem-packages",
        "edit_file": "src/Main.purs",
    },
    {
        "id": "fullstack-browser",
        "label": "fullstack-browser (Browser + Go + Rust)",
        "url": "https://github.com/0x000000000000000000001/octopurs/tree/main/examples/fullstack-browser",
        "src_dir": OCTOPURS_HOME / "examples/fullstack-browser",
        "edit_file": "src/Main.purs",
    },
    {
        "id": "docker-deploy",
        "label": "docker-deploy (Go + Rust + PHP)",
        "url": "https://github.com/0x000000000000000000001/octopurs/tree/main/examples/docker-deploy",
        "src_dir": OCTOPURS_HOME / "examples/docker-deploy",
        "edit_file": "src/Main.purs",
    },
    {
        "id": "ffi-migration-rust-go",
        "label": "ffi-migration step-3 (Rust + Go)",
        "url": "https://github.com/0x000000000000000000001/octopurs/tree/main/examples/ffi-migration/step-3-polyglot-rust-go",
        "src_dir": OCTOPURS_HOME / "examples/ffi-migration/step-3-polyglot-rust-go",
        "edit_file": "src/Main.purs",
    },
    {
        "id": "strangler-migration-go-php",
        "label": "strangler-migration step-2 (Go + PHP)",
        "url": "https://github.com/0x000000000000000000001/octopurs/tree/main/examples/strangler-migration/step-2-domain-in-purs",
        "src_dir": OCTOPURS_HOME / "examples/strangler-migration/step-2-domain-in-purs",
        "edit_file": "src/Main.purs",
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


def inspect_slices(work: Path) -> dict:
    env = os.environ.copy()
    env["OCTOPURS_HOME"] = str(OCTOPURS_HOME)
    env["OCTOPURS_HTDOCS"] = str(HTDOCS)
    proc = subprocess.run(
        [str(OCTOPURS_BIN), "inspect", str(work)],
        cwd=work,
        env=env,
        capture_output=True,
        text=True,
        timeout=120,
    )
    if proc.returncode != 0:
        raise RuntimeError(f"octopurs inspect failed for {work}:\n{proc.stderr}\n{proc.stdout}")
    return {m.group(1): int(m.group(2)) for m in SLICE_RE.finditer(proc.stdout + "\n" + proc.stderr)}


def run_build(work: Path, gocache: Path, dev: bool) -> dict:
    cmd = [str(OCTOPURS_BIN), "build", str(work), "--dev" if dev else "--release"]
    env = os.environ.copy()
    env["OCTOPURS_HOME"] = str(OCTOPURS_HOME)
    env["OCTOPURS_HTDOCS"] = str(HTDOCS)
    env["OCTO_PROFILE"] = "1"
    env["GOCACHE"] = str(gocache)
    t0 = time.perf_counter()
    proc = subprocess.run(cmd, cwd=work, env=env, capture_output=True, text=True, timeout=300)
    wall_ms = (time.perf_counter() - t0) * 1000.0
    if proc.returncode != 0:
        raise RuntimeError(
            f"octopurs build failed for {work} (dev={dev}):\n{proc.stderr[-2000:]}\n{proc.stdout[-1000:]}"
        )
    raw = proc.stderr + "\n" + proc.stdout
    fe_ms = 0
    split_ms = 0
    emit_ms = 0
    be_ms = 0
    fin_ms = 0
    m_fast = FAST_RE.search(raw)
    if m_fast:
        fe_ms = int(m_fast.group(1)) + int(m_fast.group(2))
        split_ms = int(m_fast.group(3))
        emit_ms = int(m_fast.group(4))
        be_ms = int(m_fast.group(5))
        fin_ms = int(m_fast.group(6))
    else:
        m_top = FULL_TOP_RE.search(raw)
        m_bot = FULL_BOT_RE.search(raw)
        if m_top:
            fe_ms = int(m_top.group(1)) + int(m_top.group(2))
            split_ms = int(m_top.group(3)) + int(m_top.group(4))
        if m_bot:
            emit_ms = int(m_bot.group(1))
            be_ms = int(m_bot.group(2))
            fin_ms = int(m_bot.group(3))
    return {
        "wall_ms": round(wall_ms, 2),
        "fe_ms": fe_ms,
        "split_emit_ms": split_ms + emit_ms,
        "be_ms": be_ms,
        "finalize_ms": fin_ms,
    }


def summarize_runs(runs: list[dict]) -> dict:
    return {
        "wall_ms": round(statistics.median(x["wall_ms"] for x in runs), 2),
        "fe_ms": round(statistics.median(x["fe_ms"] for x in runs), 2),
        "split_emit_ms": round(statistics.median(x["split_emit_ms"] for x in runs), 2),
        "be_ms": round(statistics.median(x["be_ms"] for x in runs), 2),
        "runs": runs,
    }


def measure_project(proj: dict, tmp_root: Path, rounds: int) -> dict:
    work = tmp_root / proj["id"]
    copy_example(proj["src_dir"], work)
    slices = inspect_slices(work)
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

            cold = run_build(work, gocache, dev=dev)
            edit_path.write_text(orig_src + f"\n__octoBenchMarker{r} :: Int\n__octoBenchMarker{r} = {r}\n")
            inc = run_build(work, gocache, dev=dev)

            edit_path.write_text(orig_src)
            shutil.rmtree(gocache, ignore_errors=True)

            tag = "warmup" if r == 0 else f"round-{r}"
            print(
                f"[{proj['id']} {mode_key} {tag}] cold={cold['wall_ms']:.1f}ms "
                f"(fe={cold['fe_ms']} se={cold['split_emit_ms']} be={cold['be_ms']}) | "
                f"inc={inc['wall_ms']:.1f}ms (fe={inc['fe_ms']} se={inc['split_emit_ms']} be={inc['be_ms']})",
                flush=True,
            )
            if r > 0:
                cold_runs.append(cold)
                inc_runs.append(inc)
        cold_sum = summarize_runs(cold_runs)
        inc_sum = summarize_runs(inc_runs)
        res[mode_key] = {
            "cold_ms": cold_sum["wall_ms"],
            "inc_ms": inc_sum["wall_ms"],
            "cold": cold_sum,
            "inc": inc_sum,
        }
    return {
        "id": proj["id"],
        "label": proj["label"],
        "url": proj["url"],
        "runtimes": len(slices),
        "slices": slices,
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
