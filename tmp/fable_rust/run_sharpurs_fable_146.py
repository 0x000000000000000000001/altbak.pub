#!/usr/bin/env python3
"""Unified build, oracle validation, and 3-process benchmark runner for ALL 146/146
Col 1 benchmarks: Hand-written PureScript -> sharpurs -> F# (adapted) -> Fable 5.17.2 (patched) -> Rust.

Covers:
  - 143 in-process benchmarks (14 core + 89 library + 40 macro)
  - Array Indexing diagnostic (sizes 16, 1024, 16384; accesses=8388608, seed=5; boxed@16384 in us)
  - JSON Decoding diagnostic (17/17 BIT-FOR-BIT SHA-256; 2 warmups + 5 samples; combined min in us)
  - JSON to Typed AST diagnostic (12/12 BIT-FOR-BIT SHA-256; 2 warmups + 5 samples; combined min in us)
"""
from __future__ import annotations

import argparse
from datetime import datetime, timezone
import json
import math
from pathlib import Path
import statistics
import subprocess
import sys
import time

import build_sharpurs_fable_146 as builder


ASSETS_DIR = Path(__file__).resolve().parent
ROOT_DIR = ASSETS_DIR.parents[1]
DEFAULT_OUTPUT = ROOT_DIR / "var/benchmark/fable-rust/sharpurs-fable-146.json"
DIAG_LABELS = ["Array Indexing", "JSON to Typed AST", "JSON Decoding"]


def expected_all_labels() -> list[str]:
    all_cases = json.loads(builder.CASES_PATH.read_text())
    labels = [c["label"] for c in all_cases] + DIAG_LABELS
    assert len(labels) == len(set(labels)), f"Duplicate labels found in {len(labels)} labels"
    return labels


def binary_paths(cargo_target: Path) -> dict[str, Path]:
    rel = cargo_target / "release"
    return {
        "bench143": rel / "polypurs-fable-143",
        "array_indexing": rel / "polypurs-fable-array-indexing",
        "json_decoding": rel / "polypurs-fable-json-decoding",
        "json_typed_ast": rel / "polypurs-fable-json-typed-ast",
    }


def run_check_and_verify(label: str, binary: Path, expected_marker: str, cwd: Path, env: dict[str, str], timeout: int = 300) -> None:
    print(f"[verify:{label}] running {binary.name} --check-only ...", flush=True)
    t0 = time.monotonic()
    res = subprocess.run([str(binary), "--check-only"], cwd=cwd, env=env, capture_output=True, text=True, timeout=timeout)
    elapsed = time.monotonic() - t0
    if res.returncode != 0:
        raise RuntimeError(
            f"{label} oracle verification failed (rc={res.returncode}) in {elapsed:.1f}s:\n"
            f"STDOUT:\n{res.stdout[-4000:]}\nSTDERR:\n{res.stderr[-4000:]}"
        )
    if expected_marker not in res.stdout:
        raise RuntimeError(
            f"{label} missing expected oracle marker {expected_marker!r} in stdout:\n{res.stdout[-4000:]}"
        )
    print(f"[verify:{label}] PASS ({expected_marker}) in {elapsed:.1f}s", flush=True)


def build_and_verify_all(
    source_dir: Path,
    build_root: Path,
    cargo_target: Path,
    dotnet: Path,
    fable_pkg: Path,
    fable_src: Path,
) -> dict[str, Path]:
    build_root.mkdir(parents=True, exist_ok=True)
    cargo_target.mkdir(parents=True, exist_ok=True)
    env = builder.make_env(build_root, dotnet, cargo_target)
    tools = builder.ensure_patched_fable(build_root, dotnet, fable_pkg, fable_src, env)

    bins: dict[str, Path] = {}
    bins["bench143"] = builder.build_bench143(source_dir, build_root, tools, env)
    bins["array_indexing"] = builder.build_array_indexing(source_dir, build_root, tools, env)
    bins["json_decoding"] = builder.build_json_decoding(build_root, tools, env)
    bins["json_typed_ast"] = builder.build_json_typed_ast(build_root, tools, env)

    in_proc_count = len(json.loads(builder.CASES_PATH.read_text()))
    run_check_and_verify("bench143", bins["bench143"], f"VERIFIED {in_proc_count}/{in_proc_count}", build_root, env, timeout=300)
    run_check_and_verify("array_indexing", bins["array_indexing"], "VERIFIED Array Indexing 3/3 sizes", build_root, env, timeout=300)
    run_check_and_verify("json_decoding", bins["json_decoding"], "VERIFIED JSON Decoding 17/17 BIT-FOR-BIT SHA-256", build_root, env, timeout=300)
    run_check_and_verify("json_typed_ast", bins["json_typed_ast"], "VERIFIED JSON to Typed AST 12/12 BIT-FOR-BIT SHA-256", build_root, env, timeout=300)

    print(f"ALL {in_proc_count + len(DIAG_LABELS)}/{in_proc_count + len(DIAG_LABELS)} BENCHMARKS BUILT AND ORACLE-VERIFIED ({in_proc_count} in-process + 3 diagnostics).", flush=True)
    return bins


def run_json_cmd(label: str, cmd: list[str | Path], cwd: Path, timeout: int = 1800) -> dict:
    t0 = time.monotonic()
    res = subprocess.run([str(c) for c in cmd], cwd=cwd, capture_output=True, text=True, timeout=timeout)
    elapsed = time.monotonic() - t0
    if res.returncode != 0:
        raise RuntimeError(
            f"{label} failed (rc={res.returncode}) in {elapsed:.1f}s:\n"
            f"STDOUT:\n{res.stdout[-4000:]}\nSTDERR:\n{res.stderr[-4000:]}"
        )
    lines = [ln.strip() for ln in res.stdout.splitlines() if ln.strip()]
    if not lines:
        raise RuntimeError(f"{label} produced empty stdout")
    data = json.loads(lines[-1])
    print(f"[run:{label}] ok ({elapsed:.1f}s)", flush=True)
    return data


def run_benchmarks(
    bins: dict[str, Path],
    processes: int,
    output_path: Path,
    cwd: Path,
) -> dict:
    for name, path in bins.items():
        if not path.is_file():
            raise FileNotFoundError(f"Missing binary for {name}: {path} (run with --build-only first)")

    all_labels = expected_all_labels()
    in_proc_count = len(all_labels) - len(DIAG_LABELS)
    raw_by_label: dict[str, list[float]] = {label: [] for label in all_labels}
    iterations_runs: list[dict[str, int]] = []
    diag_runs: dict[str, list[dict]] = {
        "Array Indexing": [],
        "JSON Decoding": [],
        "JSON to Typed AST": [],
    }

    for proc_idx in range(1, processes + 1):
        print(f"=== Process {proc_idx}/{processes} ===", flush=True)
        b143 = run_json_cmd(f"p{proc_idx}/bench143", [bins["bench143"], "--json"], cwd, timeout=3600)
        b_map = b143["benchmarks"]
        if len(b_map) != in_proc_count:
            raise RuntimeError(f"Expected {in_proc_count} benchmark entries, got {len(b_map)}")
        for lbl, val in b_map.items():
            fval = float(val)
            if not math.isfinite(fval) or fval <= 0.0:
                raise RuntimeError(f"Invalid timing for {lbl}: {val}")
            raw_by_label[lbl].append(fval)
        iterations_runs.append(b143.get("iterations", {}))

        ai = run_json_cmd(f"p{proc_idx}/array_indexing", [bins["array_indexing"], "--json"], cwd, timeout=1800)
        raw_by_label["Array Indexing"].append(float(ai["time_us"]))
        diag_runs["Array Indexing"].append(ai)

        jd = run_json_cmd(f"p{proc_idx}/json_decoding", [bins["json_decoding"], "--json"], cwd, timeout=1800)
        raw_by_label["JSON Decoding"].append(float(jd["time_us"]))
        diag_runs["JSON Decoding"].append(jd)

        jta = run_json_cmd(f"p{proc_idx}/json_typed_ast", [bins["json_typed_ast"], "--json"], cwd, timeout=1800)
        raw_by_label["JSON to Typed AST"].append(float(jta["time_us"]))
        diag_runs["JSON to Typed AST"].append(jta)

    medians: dict[str, float] = {}
    for lbl in all_labels:
        vals = raw_by_label[lbl]
        if len(vals) != processes:
            raise RuntimeError(f"Missing runs for {lbl}: got {len(vals)}, expected {processes}")
        medians[lbl] = round(float(statistics.median(vals)), 6)

    payload = {
        "metadata": {
            "pipeline": "PureScript -> sharpurs -> F# (adapted) -> Fable 5.17.2 (patched) -> Rust",
            "profile": "opt-level=3, lto=thin, mimalloc, 1GiB stack",
            "benchmark_count": len(medians),
            "processes": processes,
            "timestamp_utc": datetime.now(timezone.utc).isoformat(),
            "binaries": {k: str(v) for k, v in bins.items()},
        },
        "medians_us": medians,
        "raw_processes_us": raw_by_label,
        "iterations": iterations_runs,
        "diagnostics": diag_runs,
    }

    output_path.parent.mkdir(parents=True, exist_ok=True)
    output_path.write_text(json.dumps(payload, indent=2) + "\n")
    print(f"Wrote {len(medians)} benchmark medians ({processes} processes) to {output_path}", flush=True)
    return payload


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument("--build-only", action="store_true", help="Build all 146 benchmarks and validate 100% of oracles")
    mode.add_argument("--run-only", action="store_true", help="Run 3 independent processes for all 146 benchmarks")
    parser.add_argument("--output", type=Path, default=DEFAULT_OUTPUT, help="Output JSON path for --run-only / full run")
    parser.add_argument("--processes", type=int, default=3, help="Number of independent processes per benchmark (default: 3)")
    parser.add_argument("--source", type=Path, default=builder.DEFAULT_SHARPURS_MAIN)
    parser.add_argument("--build-root", type=Path, default=builder.DEFAULT_BUILD_ROOT)
    parser.add_argument("--cargo-target", type=Path, default=builder.DEFAULT_CARGO_TARGET)
    parser.add_argument("--dotnet", type=Path, default=builder.DEFAULT_DOTNET)
    parser.add_argument("--fable-package", type=Path, default=builder.DEFAULT_FABLE_PKG)
    parser.add_argument("--fable-source", type=Path, default=builder.DEFAULT_FABLE_SRC)
    args = parser.parse_args()

    if args.run_only:
        bins = binary_paths(args.cargo_target)
        run_benchmarks(bins, args.processes, args.output, ROOT_DIR)
        return

    bins = build_and_verify_all(
        args.source,
        args.build_root,
        args.cargo_target,
        args.dotnet,
        args.fable_package,
        args.fable_source,
    )
    if not args.build_only:
        run_benchmarks(bins, args.processes, args.output, ROOT_DIR)


if __name__ == "__main__":
    try:
        main()
    except Exception as exc:
        print(f"ERROR: {exc}", file=sys.stderr)
        sys.exit(1)
