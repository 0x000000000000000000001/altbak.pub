#!/usr/bin/env python3
"""Measure Focus on b8x (2,711 modules, Test.Main) end-to-end compilation for pypurs (Release & --dev)."""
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
PYPURS_NATIVE = HTDOCS / "pypurs/pypurs/bin/pypurs-native"
B8X_SRC = HTDOCS / "b8x"
SPAGO_BIN = HTDOCS / "pypurs/pypurs/node_modules/.bin/spago"

TOTAL_RE = re.compile(r"^\[pypurs\] backend total: (\d+) ms$", re.M)
PHASE_RE = re.compile(r"^\[pypurs\] ([a-zA-Z0-9 +_-]+): (\d+) ms$", re.M)


def clean_build(work: Path) -> None:
    for d in ["output", ".pypurs-cache", ".mu-cache"]:
        p = work / d
        if p.exists():
            shutil.rmtree(p)


def run_pypurs(work: Path, dev: bool, no_cache: bool = False) -> dict:
    cmd = [str(PYPURS_NATIVE), "--spago-test", "--verbose", "--main", "Test.Main"]
    if dev:
        cmd.append("--dev")
    if no_cache:
        cmd.append("--no-cache")
    t0 = time.perf_counter()
    proc = subprocess.run(cmd, cwd=work, capture_output=True, text=True, timeout=300)
    wall_ms = (time.perf_counter() - t0) * 1000.0
    if proc.returncode != 0:
        raise RuntimeError(f"pypurs failed (dev={dev}):\n{proc.stderr[-2000:]}\n{proc.stdout[-1000:]}")
    raw = proc.stderr + "\n" + proc.stdout
    phases = {k.strip(): int(v) for k, v in PHASE_RE.findall(raw)}
    m_tot = TOTAL_RE.search(raw)
    total_ms = int(m_tot.group(1)) if m_tot else int(round(wall_ms))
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
    work.mkdir(parents=True, exist_ok=True)
    for d in ["src", "test"]:
        shutil.copytree(B8X_SRC / d, work / d, symlinks=True)
    for f in ["spago.yaml", "spago.lock"]:
        p = B8X_SRC / f
        if p.exists():
            shutil.copy2(p.resolve(), work / f)
    for cached in [Path("/tmp/pypurs-b8x-smoke/.spago"), Path("/tmp/purjs-b8x-smoke/.spago")]:
        if cached.is_dir():
            shutil.copytree(cached, work / ".spago", symlinks=False)
            return
    spago_exe = shutil.which("spago") or str(SPAGO_BIN)
    subprocess.run([spago_exe, "fetch"], cwd=work, check=True, stdout=subprocess.DEVNULL, stderr=subprocess.PIPE)


def measure_mode(work: Path, dev: bool, rounds: int) -> dict:
    main_file = work / "test/Main.purs"
    shared_file = work / "src/Util/Json/String.purs"
    orig_main = main_file.read_text()
    orig_shared = shared_file.read_text()
    assert "Aff crashed: " in orig_main, "Expected literal in b8x test/Main.purs"
    assert "Unexpected string value" in orig_shared, "Expected literal in b8x src/Util/Json/String.purs"

    scenarios = ["cold", "inc_entry_literal", "inc_entry_structural", "inc_shared_utility"]
    runs = {s: [] for s in scenarios}

    for r in range(rounds + 1):
        main_file.write_text(orig_main)
        shared_file.write_text(orig_shared)
        clean_build(work)
        cold = run_pypurs(work, dev=dev)

        main_file.write_text(orig_main.replace("Aff crashed: ", f"Aff crashed ({r}): ", 1))
        inc_lit = run_pypurs(work, dev=dev)

        main_file.write_text(orig_main + f"\nbenchMarker{r} :: Int\nbenchMarker{r} = {r}\n")
        inc_struct = run_pypurs(work, dev=dev)

        shared_file.write_text(
            orig_shared.replace("Unexpected string value", f"Unexpected string value ({r})", 1)
        )
        inc_shared = run_pypurs(work, dev=dev)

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
        summary[s] = {
            "wall_s": round(statistics.median(x["wall_ms"] for x in runs[s]) / 1000.0, 3),
            "total_s": round(statistics.median(x["total_ms"] for x in runs[s]) / 1000.0, 3),
            "fe_s": round(statistics.median(x["fe_ms"] for x in runs[s]) / 1000.0, 3),
            "be_s": round(statistics.median(x["be_ms"] for x in runs[s]) / 1000.0, 3),
            "runs": runs[s],
        }
    return summary


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--rounds", type=int, default=3)
    parser.add_argument(
        "--output",
        type=Path,
        default=ROOT / "var/benchmark/pypurs-b8x-compile-final.json",
    )
    args = parser.parse_args()

    with tempfile.TemporaryDirectory(prefix="polypurs-b8x-pypurs-") as tmp:
        work = Path(tmp) / "b8x"
        prepare_workspace(work)
        rel = measure_mode(work, dev=False, rounds=args.rounds)
        dev = measure_mode(work, dev=True, rounds=args.rounds)

    archive = {
        "created_at_utc": datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
        "rounds": args.rounds,
        "pypurs_version": subprocess.check_output([str(PYPURS_NATIVE), "--version"], text=True).strip(),
        "release": rel,
        "dev": dev,
    }
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(archive, indent=2) + "\n")
    print(f"Wrote {args.output}", flush=True)


if __name__ == "__main__":
    main()
