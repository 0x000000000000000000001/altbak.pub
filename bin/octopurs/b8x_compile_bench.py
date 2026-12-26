#!/usr/bin/env python3
"""Measure Focus on b8x (2,711 modules, Test.Main) multi-tier compilation for octopurs (Release & --dev).

Measures 8 scenarios across 4 active runtimes (JS + Go + Rust + PHP), verifying per-target
slicing and 0ms early cutoff empirically on every incremental edit:
  1. Cold (fresh .octopurs/, GOCACHE, Rust target/) -> JS + Go + Rust + PHP
  2. Inc 1-file: JS entry literal (Test.Main)       -> JS only (Go/Rust/PHP 0ms)
  3. Inc 1-file: JS entry structural (Test.Main)    -> JS only (Go/Rust/PHP 0ms)
  4. Inc 1-file: JS shared utility (Util.Json.String) -> JS only (Go/Rust/PHP 0ms)
  5. Inc 1-file: PHP worker FFI                     -> PHP only (JS/Go/Rust 0ms)
  6. Inc 1-file: Go worker FFI                      -> Go only (JS/Rust/PHP 0ms)
  7. Inc 1-file: Rust worker FFI                    -> Rust only (JS/Go/PHP 0ms)
  8. Inc 1-file: JS <-> Rust call boundary          -> JS + Rust (Go/PHP 0ms)

Protocol: 1 warmup + 3 measured rounds (median reported), with fe (mu), split+emit,
and parallel backends breakdown. Within each round, incremental edits accumulate without
intermediate reverts so each step strictly mutates only its own target(s).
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
COMPILING_RE = re.compile(r"\[octopurs\] compiling ([^.]+?) in parallel\.\.\.")
HIT_RE = re.compile(r"\[octopurs\] slice cache hit: ([a-z0-9_-]+) \(0ms\)")
SLICE_RE = re.compile(r"^\s+([a-z0-9_-]+):\s+(\d+)\s+modules", re.MULTILINE)


def inspect_slices(work: Path) -> dict:
    env = os.environ.copy()
    env["OCTOPURS_HOME"] = str(OCTOPURS_HOME)
    env["OCTOPURS_HTDOCS"] = str(HTDOCS)
    proc = subprocess.run(
        [str(OCTOPURS_BIN), "inspect", str(work), "--main", "Test.Main"],
        cwd=work,
        env=env,
        capture_output=True,
        text=True,
        timeout=120,
    )
    if proc.returncode != 0:
        raise RuntimeError(f"octopurs inspect failed:\n{proc.stderr}\n{proc.stdout}")
    return {m.group(1): int(m.group(2)) for m in SLICE_RE.finditer(proc.stdout + "\n" + proc.stderr)}


def run_octopurs(work: Path, gocache: Path, dev: bool, expected_recompiled: set[str] | None = None) -> dict:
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
    fast_path = False
    m_fast = FAST_RE.search(raw)
    if m_fast:
        fast_path = True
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

    m_comp = COMPILING_RE.search(raw)
    recompiled = [t.strip() for t in m_comp.group(1).split(",")] if m_comp else []
    cached = HIT_RE.findall(raw)
    if expected_recompiled is not None and set(recompiled) != expected_recompiled:
        raise RuntimeError(
            f"Unexpected recompiled targets: got {sorted(recompiled)} (cached={sorted(cached)}), "
            f"expected {sorted(expected_recompiled)}\nOutput:\n{raw[-1500:]}"
        )

    return {
        "wall_ms": round(wall_ms, 2),
        "fe_ms": fe_ms,
        "split_ms": split_ms,
        "emit_ms": emit_ms,
        "be_ms": be_ms,
        "finalize_ms": fin_ms,
        "non_fe_ms": max(0.0, round(wall_ms - fe_ms, 2)),
        "fast_path": fast_path,
        "recompiled": sorted(recompiled),
        "cached": sorted(cached),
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
    php_ffi = work / "src/Util/Type/UuidPhp/UuidPhp.php"
    go_ffi = work / "src/Util/Type/Ulid.go"
    rs_ffi = work / "src/Util/Crypto/HashRust.rs"
    boundary_file = work / "src/Util/Crypto/Hash.purs"

    originals = {
        main_file: main_file.read_text(),
        shared_file: shared_file.read_text(),
        php_ffi: php_ffi.read_text(),
        go_ffi: go_ffi.read_text(),
        rs_ffi: rs_ffi.read_text(),
        boundary_file: boundary_file.read_text(),
    }
    assert "Aff crashed: " in originals[main_file], "Expected literal in b8x test/Main.purs"
    assert "Unexpected string value" in originals[shared_file], "Expected literal in b8x src/Util/Json/String.purs"
    assert "HashRust._xxhash64 str" in originals[boundary_file], "Expected Rust call in src/Util/Crypto/Hash.purs"

    scenarios = [
        "cold",
        "inc_entry_literal",
        "inc_entry_structural",
        "inc_shared_utility",
        "inc_php_ffi",
        "inc_go_ffi",
        "inc_rust_ffi",
        "inc_js_rust_boundary",
    ]
    runs = {s: [] for s in scenarios}
    mode_tag = "dev" if dev else "rel"

    for r in range(rounds + 1):  # r=0 is warmup
        for path, content in originals.items():
            path.write_text(content)
        shutil.rmtree(work / ".octopurs", ignore_errors=True)
        gocache = tmp_root / f"gocache-{mode_tag}-{r}"
        shutil.rmtree(gocache, ignore_errors=True)
        gocache.mkdir(parents=True, exist_ok=True)

        # 1. Cold (fresh .octopurs/, fresh GOCACHE, fresh Rust target/)
        cold = run_octopurs(work, gocache, dev=dev, expected_recompiled={"js", "go", "rust", "php"})

        # 2. Inc 1-file: JS entry literal (Test.Main)
        main_file.write_text(originals[main_file].replace("Aff crashed: ", f"Aff crashed ({r}): ", 1))
        inc_lit = run_octopurs(work, gocache, dev=dev, expected_recompiled={"js"})

        # 3. Inc 1-file: JS entry structural export (Test.Main)
        main_file.write_text(
            main_file.read_text() + f"\nbenchMarker{r} :: Int\nbenchMarker{r} = {r}\n"
        )
        inc_struct = run_octopurs(work, gocache, dev=dev, expected_recompiled={"js"})

        # 4. Inc 1-file: JS shared utility (Util.Json.String)
        shared_file.write_text(
            originals[shared_file].replace(
                "Unexpected string value", f"Unexpected string value ({r})", 1
            )
        )
        inc_shared = run_octopurs(work, gocache, dev=dev, expected_recompiled={"js"})

        # 5. Inc 1-file: JS <-> Rust call block edit (re-runs Octo.Split; JS + Rust recompile; Go/PHP 0ms)
        # Run before FFI-only fast-path edits so Go/PHP slice hashes match Cold and both hit 0ms cache.
        boundary_file.write_text(
            originals[boundary_file].replace(
                "xxhash64 str = callAff @Rust (pure (HashRust._xxhash64 str))",
                f'xxhash64 str = callAff @Rust (pure (HashRust._xxhash64 (str <> "b{r}")))',
                1,
            )
        )
        inc_bnd = run_octopurs(work, gocache, dev=dev, expected_recompiled={"js", "rust"})

        # 6. Inc 1-file: PHP worker FFI (only PHP recompiles; JS/Go/Rust 0ms)
        php_ffi.write_text(originals[php_ffi] + f"\n// bench php {r}\n")
        inc_php = run_octopurs(work, gocache, dev=dev, expected_recompiled={"php"})

        # 7. Inc 1-file: Go worker FFI (only Go recompiles; JS/Rust/PHP 0ms)
        go_ffi.write_text(originals[go_ffi] + f"\n// bench go {r}\n")
        inc_go = run_octopurs(work, gocache, dev=dev, expected_recompiled={"go"})

        # 8. Inc 1-file: Rust worker FFI (only Rust recompiles; JS/Go/PHP 0ms)
        rs_ffi.write_text(originals[rs_ffi] + f"\n// bench rust {r}\n")
        inc_rust = run_octopurs(work, gocache, dev=dev, expected_recompiled={"rust"})

        # Restore originals at end of round
        for path, content in originals.items():
            path.write_text(content)
        shutil.rmtree(gocache, ignore_errors=True)

        tag = "warmup" if r == 0 else f"round-{r}"
        print(
            f"[octopurs b8x {mode_tag} {tag}] "
            f"cold={cold['wall_ms']/1000:.2f}s "
            f"js-lit={inc_lit['wall_ms']:.0f}ms "
            f"js-str={inc_struct['wall_ms']:.0f}ms "
            f"js-sh={inc_shared['wall_ms']/1000:.2f}s "
            f"php={inc_php['wall_ms']:.0f}ms "
            f"go={inc_go['wall_ms']:.0f}ms "
            f"rust={inc_rust['wall_ms']/1000:.2f}s "
            f"bnd={inc_bnd['wall_ms']/1000:.2f}s",
            flush=True,
        )
        if r > 0:
            runs["cold"].append(cold)
            runs["inc_entry_literal"].append(inc_lit)
            runs["inc_entry_structural"].append(inc_struct)
            runs["inc_shared_utility"].append(inc_shared)
            runs["inc_php_ffi"].append(inc_php)
            runs["inc_go_ffi"].append(inc_go)
            runs["inc_rust_ffi"].append(inc_rust)
            runs["inc_js_rust_boundary"].append(inc_bnd)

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
            "recompiled": runs[s][0]["recompiled"],
            "cached": runs[s][0]["cached"],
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
        slices = inspect_slices(work)
        print(f"Slices: {slices}", flush=True)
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
        "slices": slices,
        "release": rel,
        "dev": dev,
    }
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(archive, indent=2) + "\n")
    print(f"Wrote {args.output}", flush=True)


if __name__ == "__main__":
    main()
