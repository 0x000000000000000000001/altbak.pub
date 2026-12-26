#!/usr/bin/env python3
"""Measure Focus on b8x (2,711 modules, Test.Main) end-to-end compilation for pypurs (Release, --dev & --dev --daemon)."""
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


def run_pypurs(
    work: Path,
    dev: bool,
    no_cache: bool = False,
    daemon_socket: Path | None = None,
    verbose: bool = True,
) -> dict:
    cmd = [str(PYPURS_NATIVE)]
    if daemon_socket is not None:
        cmd.extend(["--daemon", "--socket", str(daemon_socket)])
    else:
        cmd.append("--no-daemon")
    cmd.extend(["--spago-test", "--main", "Test.Main"])
    if verbose:
        cmd.append("--verbose")
    if dev:
        cmd.append("--dev")
    if no_cache:
        cmd.append("--no-cache")
    t0 = time.perf_counter()
    proc = subprocess.run(cmd, cwd=work, capture_output=True, text=True, timeout=300)
    wall_ms = (time.perf_counter() - t0) * 1000.0
    if proc.returncode != 0:
        raise RuntimeError(
            f"pypurs failed (dev={dev}, daemon={daemon_socket is not None}):\n"
            f"{proc.stderr[-2000:]}\n{proc.stdout[-1000:]}"
        )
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


def daemon_ctl(work: Path, action: str, socket_path: Path) -> None:
    proc = subprocess.run(
        [str(PYPURS_NATIVE), "daemon", action, "--socket", str(socket_path)],
        cwd=work,
        capture_output=True,
        text=True,
        timeout=30,
    )
    if action == "start" and proc.returncode != 0:
        raise RuntimeError(f"daemon start failed:\n{proc.stderr}\n{proc.stdout}")


def prepare_workspace(work: Path) -> None:
    work.mkdir(parents=True, exist_ok=True)
    for d in ["src", "test"]:
        shutil.copytree(B8X_SRC / d, work / d, symlinks=True)
    for f in ["spago.yaml", "spago.lock"]:
        p = B8X_SRC / f
        if p.exists():
            shutil.copy2(p.resolve(), work / f)
    b8x_spago = (B8X_SRC / ".spago").resolve()
    if b8x_spago.is_dir():
        (work / ".spago").symlink_to(b8x_spago)
        return
    for cached in [Path("/tmp/pypurs-b8x-smoke/.spago"), Path("/tmp/purjs-b8x-smoke/.spago")]:
        if cached.is_dir():
            shutil.copytree(cached, work / ".spago", symlinks=False)
            return
    spago_exe = shutil.which("spago") or str(SPAGO_BIN)
    subprocess.run([spago_exe, "fetch"], cwd=work, check=True, stdout=subprocess.DEVNULL, stderr=subprocess.PIPE)


def measure_mode(work: Path, dev: bool, rounds: int, daemon: bool = False) -> dict:
    main_file = work / "test/Main.purs"
    shared_file = work / "src/Util/Json/String.purs"
    orig_main = main_file.read_text()
    orig_shared = shared_file.read_text()
    assert "Aff crashed: " in orig_main, "Expected literal in b8x test/Main.purs"
    assert "Unexpected string value" in orig_shared, "Expected literal in b8x src/Util/Json/String.purs"

    scenarios = ["cold", "inc_entry_literal", "inc_entry_structural", "inc_shared_utility"]
    runs = {s: [] for s in scenarios}
    noop_runs = []
    mode_label = "dev+daemon" if (dev and daemon) else ("dev" if dev else "rel")

    for r in range(rounds + 1):
        sock = work.parent / f"b8x-{mode_label}-{r}.sock" if daemon else None
        try:
            main_file.write_text(orig_main)
            shared_file.write_text(orig_shared)
            clean_build(work)
            if sock is not None:
                daemon_ctl(work, "start", sock)

            cold = run_pypurs(work, dev=dev, daemon_socket=sock)

            main_file.write_text(orig_main.replace("Aff crashed: ", f"Aff crashed ({r}): ", 1))
            inc_lit = run_pypurs(work, dev=dev, daemon_socket=sock)

            main_file.write_text(orig_main + f"\nbenchMarker{r} :: Int\nbenchMarker{r} = {r}\n")
            inc_struct = run_pypurs(work, dev=dev, daemon_socket=sock)

            shared_file.write_text(
                orig_shared.replace("Unexpected string value", f"Unexpected string value ({r})", 1)
            )
            inc_shared = run_pypurs(work, dev=dev, daemon_socket=sock)

            noop_ms = []
            if dev:
                # Prime no-op snapshot (quiet/default mode) then measure 7 warm no-ops
                run_pypurs(work, dev=dev, daemon_socket=sock, verbose=False)
                for _ in range(7):
                    noop_ms.append(
                        run_pypurs(work, dev=dev, daemon_socket=sock, verbose=False)["wall_ms"]
                    )

            main_file.write_text(orig_main)
            shared_file.write_text(orig_shared)

            tag = "warmup" if r == 0 else f"round-{r}"
            noop_str = f" | noop={statistics.median(noop_ms):.1f}ms" if noop_ms else ""
            print(
                f"[b8x {mode_label} {tag}] cold={cold['wall_ms']/1000:.2f}s "
                f"(fe={cold['fe_ms']/1000:.2f}s be={cold['be_ms']/1000:.2f}s) | "
                f"lit={inc_lit['wall_ms']/1000:.2f}s ({inc_lit['fe_ms']}ms+{inc_lit['be_ms']}ms) | "
                f"struct={inc_struct['wall_ms']/1000:.2f}s ({inc_struct['fe_ms']}ms+{inc_struct['be_ms']}ms) | "
                f"shared={inc_shared['wall_ms']/1000:.2f}s ({inc_shared['fe_ms']}ms+{inc_shared['be_ms']}ms)"
                f"{noop_str}",
                flush=True,
            )
            if r > 0:
                runs["cold"].append(cold)
                runs["inc_entry_literal"].append(inc_lit)
                runs["inc_entry_structural"].append(inc_struct)
                runs["inc_shared_utility"].append(inc_shared)
                if noop_ms:
                    noop_runs.append(round(statistics.median(noop_ms), 2))
        finally:
            if sock is not None:
                daemon_ctl(work, "stop", sock)

    summary = {}
    for s in scenarios:
        summary[s] = {
            "wall_s": round(statistics.median(x["wall_ms"] for x in runs[s]) / 1000.0, 3),
            "total_s": round(statistics.median(x["total_ms"] for x in runs[s]) / 1000.0, 3),
            "fe_s": round(statistics.median(x["fe_ms"] for x in runs[s]) / 1000.0, 3),
            "be_s": round(statistics.median(x["be_ms"] for x in runs[s]) / 1000.0, 3),
            "runs": runs[s],
        }
    if noop_runs:
        summary["noop_ms"] = round(statistics.median(noop_runs), 2)
        summary["noop_rounds_ms"] = noop_runs
    return summary


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--rounds", type=int, default=3)
    parser.add_argument(
        "--modes",
        default="release,dev,dev_daemon",
        help="Comma-separated modes from: release, dev, dev_daemon",
    )
    parser.add_argument(
        "--output",
        type=Path,
        default=ROOT / "var/benchmark/pypurs-b8x-compile-final.json",
    )
    args = parser.parse_args()
    modes = [m.strip() for m in args.modes.split(",") if m.strip()]

    archive = {
        "created_at_utc": datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
        "rounds": args.rounds,
        "pypurs_version": subprocess.check_output([str(PYPURS_NATIVE), "--version"], text=True).strip(),
    }
    with tempfile.TemporaryDirectory(prefix="polypurs-b8x-pypurs-") as tmp:
        work = Path(tmp) / "b8x"
        prepare_workspace(work)
        if "release" in modes:
            archive["release"] = measure_mode(work, dev=False, rounds=args.rounds, daemon=False)
        if "dev" in modes:
            archive["dev"] = measure_mode(work, dev=True, rounds=args.rounds, daemon=False)
        if "dev_daemon" in modes:
            archive["dev_daemon"] = measure_mode(work, dev=True, rounds=args.rounds, daemon=True)

    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(archive, indent=2) + "\n")
    print(f"Wrote {args.output}", flush=True)


if __name__ == "__main__":
    main()
