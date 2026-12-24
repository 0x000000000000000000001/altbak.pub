#!/usr/bin/env python3
"""Measure Focus on b8x (2,711 modules, Test.Main) end-to-end compilation for octopurs (Release & --dev).

Matches the exact polypurs Focus on b8x protocol across 4 active runtimes (JS + Go + Rust + PHP):
  1. Cold (fresh .octopurs/, GOCACHE, Rust target/)
  2. Inc 1-file entry literal (test/Main.purs string literal edit)
  3. Inc 1-file entry structural export (test/Main.purs added top-level exported helper)
  4. Inc 1-file shared utility (src/Util/Json/String.purs string literal edit, preserving signature)
1 warmup + 3 measured rounds (median reported), with fe (mu) and split+emit+be breakdown.
"""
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
B8X_DEMO_SRC = HTDOCS / "b8x-octopurs-demo"

FAST_RE = re.compile(
    r"\[octo-profile\] fast-path globs=(\d+)ms mu=(\d+)ms .*? split=(\d+)ms emit\+hash=(\d+)ms backends=(\d+)ms finalize=(\d+)ms total=(\d+)ms"
)
FULL_TOP_RE = re.compile(
    r"\[octo-profile\] globs=(\d+)ms mu=(\d+)ms .*? ffiDeps=(\d+)ms split=(\d+)ms"
)
FULL_BOT_RE = re.compile(
    r"\[octo-profile\] emit\+hash=(\d+)ms backends=(\d+)ms finalize=(\d+)ms total=(\d+)ms"
)


def run_octopurs(work: Path, gocache: Path, dev: bool) -> dict:
    cmd = [str(OCTOPURS_BIN), "build", str(work), "--main", "Test.Main", "--dev" if dev else "--release"]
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
            f"octopurs failed (dev={dev}):\n{proc.stderr[-2500:]}\n{proc.stdout[-1000:]}"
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
        "split_ms": split_ms,
        "emit_ms": emit_ms,
        "be_ms": be_ms,
        "finalize_ms": fin_ms,
        "non_fe_ms": max(0.0, round(wall_ms - fe_ms, 2)),
    }


def prepare_workspace(work: Path) -> None:
    work.mkdir(parents=True, exist_ok=True)
    for d in ["src", "test"]:
        shutil.copytree(B8X_DEMO_SRC / d, work / d, symlinks=True)
    for f in [
        "octopurs.toml",
        "go.mod",
        "go.sum",
        "Cargo.toml",
        "Cargo.lock",
        "package.json",
        "composer.json",
        "spago.yaml",
        "spago.lock",
    ]:
        p = B8X_DEMO_SRC / f
        if p.exists():
            shutil.copy2(p.resolve(), work / f)
    for link_name in [".spago", "node_modules", "vendor"]:
        p = B8X_DEMO_SRC / link_name
        if p.exists():
            os.symlink(p.resolve(), work / link_name)


def measure_mode(work: Path, tmp_root: Path, dev: bool, rounds: int) -> dict:
    main_file = work / "test/Main.purs"
    shared_file = work / "src/Util/Json/String.purs"
    orig_main = main_file.read_text()
    orig_shared = shared_file.read_text()
    assert "Aff crashed: " in orig_main, "Expected literal in b8x test/Main.purs"
    assert "Unexpected string value" in orig_shared, "Expected literal in b8x src/Util/Json/String.purs"

    scenarios = ["cold", "inc_entry_literal", "inc_entry_structural", "inc_shared_utility"]
    runs = {s: [] for s in scenarios}
    mode_tag = "dev" if dev else "rel"

    for r in range(rounds + 1):  # r=0 is warmup
        main_file.write_text(orig_main)
        shared_file.write_text(orig_shared)
        shutil.rmtree(work / ".octopurs", ignore_errors=True)
        gocache = tmp_root / f"gocache-{mode_tag}-{r}"
        shutil.rmtree(gocache, ignore_errors=True)
        gocache.mkdir(parents=True, exist_ok=True)

        # Scenario 1: Cold (fresh .octopurs/, fresh GOCACHE, fresh Rust target/)
        cold = run_octopurs(work, gocache, dev=dev)

        # Scenario 2: Inc 1-file entry literal (Test.Main)
        main_file.write_text(orig_main.replace("Aff crashed: ", f"Aff crashed ({r}): ", 1))
        inc_lit = run_octopurs(work, gocache, dev=dev)

        # Scenario 3: Inc 1-file entry structural export (Test.Main)
        main_file.write_text(orig_main + f"\nbenchMarker{r} :: Int\nbenchMarker{r} = {r}\n")
        inc_struct = run_octopurs(work, gocache, dev=dev)

        # Scenario 4: Inc 1-file shared utility (Util.Json.String)
        shared_file.write_text(
            orig_shared.replace("Unexpected string value", f"Unexpected string value ({r})", 1)
        )
        inc_shared = run_octopurs(work, gocache, dev=dev)

        # Restore originals
        main_file.write_text(orig_main)
        shared_file.write_text(orig_shared)
        shutil.rmtree(gocache, ignore_errors=True)

        tag = "warmup" if r == 0 else f"round-{r}"
        print(
            f"[octopurs b8x {mode_tag} {tag}] cold={cold['wall_ms']/1000:.2f}s "
            f"(fe={cold['fe_ms']/1000:.2f}s split={cold['split_ms']/1000:.2f}s "
            f"emit={cold['emit_ms']/1000:.2f}s be={cold['be_ms']/1000:.2f}s) | "
            f"lit={inc_lit['wall_ms']/1000:.2f}s | struct={inc_struct['wall_ms']/1000:.2f}s | "
            f"shared={inc_shared['wall_ms']/1000:.2f}s",
            flush=True,
        )
        if r > 0:
            runs["cold"].append(cold)
            runs["inc_entry_literal"].append(inc_lit)
            runs["inc_entry_structural"].append(inc_struct)
            runs["inc_shared_utility"].append(inc_shared)

    summary = {}
    for s in scenarios:
        wall_s = statistics.median(x["wall_ms"] for x in runs[s]) / 1000.0
        fe_s = statistics.median(x["fe_ms"] for x in runs[s]) / 1000.0
        split_emit_s = statistics.median(x["split_ms"] + x["emit_ms"] for x in runs[s]) / 1000.0
        be_s = statistics.median(x["be_ms"] for x in runs[s]) / 1000.0
        summary[s] = {
            "wall_s": round(wall_s, 3),
            "fe_s": round(fe_s, 3),
            "split_emit_s": round(split_emit_s, 3),
            "be_s": round(be_s, 3),
            "runs": runs[s],
        }
    return summary


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--rounds", type=int, default=3)
    parser.add_argument(
        "--output",
        type=Path,
        default=ROOT / "var/benchmark/octopurs-b8x-compile-final.json",
    )
    args = parser.parse_args()

    with tempfile.TemporaryDirectory(prefix="polypurs-b8x-octopurs-") as tmp:
        tmp_root = Path(tmp)
        work = tmp_root / "b8x"
        prepare_workspace(work)
        rel = measure_mode(work, tmp_root, dev=False, rounds=args.rounds)
        dev = measure_mode(work, tmp_root, dev=True, rounds=args.rounds)

    octo_rev = subprocess.check_output(
        ["git", "-C", str(OCTOPURS_HOME), "rev-parse", "--short", "HEAD"], text=True
    ).strip()
    archive = {
        "created_at_utc": datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
        "rounds": args.rounds,
        "octopurs_rev": octo_rev,
        "runtimes": ["js", "go", "rust", "php"],
        "release": rel,
        "dev": dev,
    }
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(archive, indent=2) + "\n")
    print(f"Wrote {args.output}", flush=True)


if __name__ == "__main__":
    main()
