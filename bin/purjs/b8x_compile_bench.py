#!/usr/bin/env python3
"""Measure Focus on b8x (2,711 modules, Test.Main) end-to-end compilation for purjs (Release & --dev).

Matches the exact polypurs Focus on b8x protocol:
  1. Cold (fresh output/, .purjs-cache, .mu-cache)
  2. Inc 1-file entry literal (test/Main.purs string literal edit)
  3. Inc 1-file entry structural export (test/Main.purs added top-level exported helper)
  4. Inc 1-file shared utility (src/Util/Json/String.purs string literal edit, preserving signature)
1 warmup + 3 measured rounds (median reported), with fe (mu) and be (opt+codegen+emit) breakdown.
"""
from __future__ import annotations

import argparse
from datetime import datetime, timezone
import json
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
PURJS_NATIVE = HTDOCS / "purjs/bin/purjs-native"
B8X_SRC = HTDOCS / "b8x"
SPAGO_BIN = HTDOCS / "purjs/node_modules/.bin/spago"

TOTAL_RE = re.compile(r"^\[purjs\] backend total: (\d+) ms$", re.M)
MU_RE = re.compile(r"^\[purjs\] mu: (\d+) compiled, (\d+) cached \((\d+) total\)(?:.*?: (\d+) ms)?", re.M)
PHASE_RE = re.compile(r"^\[purjs\] ([a-zA-Z0-9 +_-]+): (\d+) ms$", re.M)


def clean_build(work: Path) -> None:
    for d in ["output", ".purjs-cache", ".mu-cache"]:
        p = work / d
        if p.exists():
            shutil.rmtree(p)


def run_purjs(
    work: Path,
    dev: bool,
    no_cache: bool = False,
    daemon_socket: str | None = None,
    verbose: bool = True,
) -> dict:
    cmd = [str(PURJS_NATIVE)]
    if daemon_socket is not None:
        cmd.extend(["--daemon", "--socket", daemon_socket])
    cmd.extend(["--spago-test", "--verbose" if verbose else "-q", "--main", "Test.Main"])
    if dev:
        cmd.append("--dev")
    if no_cache:
        cmd.append("--no-cache")
    t0 = time.perf_counter()
    proc = subprocess.run(cmd, cwd=work, capture_output=True, text=True, timeout=300)
    wall_ms = (time.perf_counter() - t0) * 1000.0
    if proc.returncode != 0:
        raise RuntimeError(
            f"purjs failed (dev={dev}, daemon={daemon_socket is not None}):\n"
            f"{proc.stderr[-2000:]}\n{proc.stdout[-1000:]}"
        )
    raw = proc.stderr + "\n" + proc.stdout
    phases = {k.strip(): int(v) for k, v in PHASE_RE.findall(raw)}
    m_tot = TOTAL_RE.search(raw)
    total_ms = int(m_tot.group(1)) if m_tot else int(round(wall_ms))
    # Front-end time is reported as `mu frontend` or `mu` phase in verbose output
    fe_ms = phases.get("mu frontend", phases.get("mu", 0))
    be_ms = max(0, total_ms - fe_ms)
    return {
        "wall_ms": round(wall_ms, 2),
        "total_ms": total_ms,
        "fe_ms": fe_ms,
        "be_ms": be_ms,
        "phases": phases,
    }


def prepare_workspace(work: Path) -> None:
    # Copy ONLY source & spago config files (never var/, run/, .git/, node_modules/)
    work.mkdir(parents=True, exist_ok=True)
    for d in ["src", "test"]:
        shutil.copytree(B8X_SRC / d, work / d, symlinks=True)
    for f in ["spago.yaml", "spago.lock"]:
        p = B8X_SRC / f
        if p.exists():
            shutil.copy2(p.resolve(), work / f)
    cached_spago = next((p for p in [Path("/tmp/diag-purjs-b8x/.spago"), Path("/tmp/purjs-b8x-smoke/.spago")] if p.is_dir()), None)
    if cached_spago is not None:
        shutil.copytree(cached_spago, work / ".spago", symlinks=False)
    else:
        subprocess.run([str(SPAGO_BIN), "fetch"], cwd=work, check=True, stdout=subprocess.DEVNULL, stderr=subprocess.PIPE)


def measure_mode(work: Path, dev: bool, rounds: int) -> dict:
    main_file = work / "test/Main.purs"
    shared_file = work / "src/Util/Json/String.purs"
    orig_main = main_file.read_text()
    orig_shared = shared_file.read_text()
    assert "Aff crashed: " in orig_main, "Expected literal in b8x test/Main.purs"
    assert "Unexpected string value" in orig_shared, "Expected literal in b8x src/Util/Json/String.purs"

    scenarios = ["cold", "inc_entry_literal", "inc_entry_structural", "inc_shared_utility"]
    runs = {s: [] for s in scenarios}

    for r in range(rounds + 1):  # r=0 is warmup
        # Ensure original files before cold
        main_file.write_text(orig_main)
        shared_file.write_text(orig_shared)
        clean_build(work)
        cold = run_purjs(work, dev=dev)

        # Scenario 2: entry literal edit
        main_file.write_text(orig_main.replace("Aff crashed: ", f"Aff crashed ({r}): ", 1))
        inc_lit = run_purjs(work, dev=dev)

        # Scenario 3: entry structural export edit
        main_file.write_text(orig_main + f"\nbenchMarker{r} :: Int\nbenchMarker{r} = {r}\n")
        inc_struct = run_purjs(work, dev=dev)

        # Restore Test.Main to settle cache? No, restore before shared edit, rebuild once to clean Test.Main?
        # Keep Test.Main as-is (already compiled in cache!), edit ONLY Util.Json.String!
        shared_file.write_text(
            orig_shared.replace("Unexpected string value", f"Unexpected string value ({r})", 1)
        )
        inc_shared = run_purjs(work, dev=dev)

        # Restore originals
        main_file.write_text(orig_main)
        shared_file.write_text(orig_shared)

        tag = "warmup" if r == 0 else f"round-{r}"
        print(
            f"[b8x {'dev' if dev else 'rel'} {tag}] cold={cold['wall_ms']/1000:.2f}s "
            f"(fe={cold['fe_ms']/1000:.2f}s be={cold['be_ms']/1000:.2f}s) | "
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
        total_s = statistics.median(x["total_ms"] for x in runs[s]) / 1000.0
        fe_s = statistics.median(x["fe_ms"] for x in runs[s]) / 1000.0
        be_s = statistics.median(x["be_ms"] for x in runs[s]) / 1000.0
        summary[s] = {
            "wall_s": round(wall_s, 3),
            "total_s": round(total_s, 3),
            "fe_s": round(fe_s, 3),
            "be_s": round(be_s, 3),
            "runs": runs[s],
        }
    return summary


def measure_daemon_dev(work: Path, rounds: int) -> dict:
    main_file = work / "test/Main.purs"
    shared_file = work / "src/Util/Json/String.purs"
    orig_main = main_file.read_text()
    orig_shared = shared_file.read_text()
    assert "Aff crashed: " in orig_main, "Expected literal in b8x test/Main.purs"
    assert "Unexpected string value" in orig_shared, "Expected literal in b8x src/Util/Json/String.purs"

    scenarios = ["cold", "noop", "inc_entry_literal", "inc_entry_structural", "inc_shared_utility"]
    runs = {s: [] for s in scenarios}

    for r in range(rounds + 1):  # r=0 is warmup
        sock = str(work.parent / f"b8x-daemon-{r}.sock")
        main_file.write_text(orig_main)
        shared_file.write_text(orig_shared)
        clean_build(work)
        subprocess.run(
            [str(PURJS_NATIVE), "daemon", "start", "--socket", sock],
            cwd=work,
            check=True,
            capture_output=True,
            text=True,
            timeout=30,
        )
        try:
            # Scenario 1: Cold (daemon running, fresh output/ and caches)
            cold = run_purjs(work, dev=True, daemon_socket=sock)

            # Warm no-op (without --verbose so daemon takes its O(stat) no-op fast path)
            noop_samples = [
                run_purjs(work, dev=True, daemon_socket=sock, verbose=False) for _ in range(5)
            ]
            noop = sorted(noop_samples, key=lambda x: x["wall_ms"])[2]

            # Scenario 2: entry literal edit
            main_file.write_text(orig_main.replace("Aff crashed: ", f"Aff crashed ({r}): ", 1))
            inc_lit = run_purjs(work, dev=True, daemon_socket=sock)

            # Scenario 3: entry structural export edit
            main_file.write_text(orig_main + f"\nbenchMarker{r} :: Int\nbenchMarker{r} = {r}\n")
            inc_struct = run_purjs(work, dev=True, daemon_socket=sock)

            # Scenario 4: shared utility edit
            shared_file.write_text(
                orig_shared.replace("Unexpected string value", f"Unexpected string value ({r})", 1)
            )
            inc_shared = run_purjs(work, dev=True, daemon_socket=sock)
        finally:
            subprocess.run(
                [str(PURJS_NATIVE), "daemon", "stop", "--socket", sock],
                cwd=work,
                capture_output=True,
                text=True,
                timeout=30,
            )
            main_file.write_text(orig_main)
            shared_file.write_text(orig_shared)

        tag = "warmup" if r == 0 else f"round-{r}"
        print(
            f"[b8x dev-daemon {tag}] cold={cold['wall_ms']/1000:.3f}s "
            f"(fe={cold['fe_ms']/1000:.2f}s be={cold['be_ms']/1000:.2f}s) | "
            f"noop={noop['wall_ms']:.2f}ms | lit={inc_lit['wall_ms']:.1f}ms | "
            f"struct={inc_struct['wall_ms']:.1f}ms | shared={inc_shared['wall_ms']:.1f}ms",
            flush=True,
        )
        if r > 0:
            runs["cold"].append(cold)
            runs["noop"].append(noop)
            runs["inc_entry_literal"].append(inc_lit)
            runs["inc_entry_structural"].append(inc_struct)
            runs["inc_shared_utility"].append(inc_shared)

    summary = {}
    for s in scenarios:
        wall_ms = statistics.median(x["wall_ms"] for x in runs[s])
        total_s = statistics.median(x["total_ms"] for x in runs[s]) / 1000.0
        fe_s = statistics.median(x["fe_ms"] for x in runs[s]) / 1000.0
        be_s = statistics.median(x["be_ms"] for x in runs[s]) / 1000.0
        summary[s] = {
            "wall_ms": round(wall_ms, 2),
            "wall_s": round(wall_ms / 1000.0, 4),
            "total_s": round(total_s, 4),
            "fe_s": round(fe_s, 4),
            "be_s": round(be_s, 4),
            "runs": runs[s],
        }
    return summary


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--rounds", type=int, default=3)
    parser.add_argument(
        "--output",
        type=Path,
        default=ROOT / "var/benchmark/purjs-b8x-compile-final.json",
    )
    args = parser.parse_args()

    with tempfile.TemporaryDirectory(prefix="polypurs-b8x-purjs-") as tmp:
        work = Path(tmp) / "b8x"
        prepare_workspace(work)
        rel = measure_mode(work, dev=False, rounds=args.rounds)
        dev = measure_mode(work, dev=True, rounds=args.rounds)
        dev_daemon = measure_daemon_dev(work, rounds=args.rounds)

    archive = {
        "created_at_utc": datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
        "rounds": args.rounds,
        "purjs_version": subprocess.check_output([str(PURJS_NATIVE), "--version"], text=True).strip(),
        "release": rel,
        "dev": dev,
        "dev_daemon": dev_daemon,
    }
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(archive, indent=2) + "\n")
    print(f"Wrote {args.output}", flush=True)


if __name__ == "__main__":
    main()
