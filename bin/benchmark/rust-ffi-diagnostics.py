#!/usr/bin/env python3
"""Build, validate, and measure Rust FFI (FP & imperative) diagnostic benchmarks.

Covers the 3 diagnostic suites for both Rust FFI columns:
  - Array Indexing    (Test.ArrayIndexingFFI / Test.ArrayIndexingFFICheatcode)
  - JSON Decoding     (Test.JsonDecodingFFI  / Test.JsonDecodingFFICheatcode)
  - JSON to Typed AST (Test.JsonTypedAstFFI  / Test.JsonTypedAstFFICheatcode)

All 6 binaries are compiled through `purust` (opt-level = 3, lto = "thin", mimalloc)
using only `std` + `purust_core` and reusing `.spago` from `pure-wip-included/.spago`.
"""
import argparse
import gzip
import hashlib
import json
import os
from pathlib import Path
import shutil
import statistics
import subprocess
import sys

sys.dont_write_bytecode = True

ROOT = Path(__file__).resolve().parents[2]
PURUST = ROOT.parent / "purust/purust/bin/purust"
SPAGO_CACHE_SRC = ROOT / "run/bak/rust/modes/pure-wip-included"
DEFAULT_BUILD_DIR = ROOT / "run/bak/rust/modes/ffi-diagnostics"

ARRAY_ACCESSES = 1 << 23
ARRAY_BATCHES = 10
ARRAY_SEEDS = [5, 13, 29]
JSON_DECODING_EXTRA_SUCCESSES = {"optional-fields-missing", "optional-fields-null"}

TARGETS = [
    {
        "mode": "ffi",
        "label": "Array Indexing",
        "kind": "array",
        "module": "Test.ArrayIndexingFFI",
        "slug": "array-indexing-ffi",
        "rel_dir": "Test/ArrayIndexing",
        "stem": "ArrayIndexingFFI",
    },
    {
        "mode": "fficc",
        "label": "Array Indexing",
        "kind": "array",
        "module": "Test.ArrayIndexingFFICheatcode",
        "slug": "array-indexing-fficc",
        "rel_dir": "Test/ArrayIndexing",
        "stem": "ArrayIndexingFFICheatcode",
    },
    {
        "mode": "ffi",
        "label": "JSON Decoding",
        "kind": "json-decoding",
        "module": "Test.JsonDecodingFFI",
        "slug": "json-decoding-ffi",
        "rel_dir": "Test/JsonDecoding",
        "stem": "JsonDecodingFFI",
    },
    {
        "mode": "fficc",
        "label": "JSON Decoding",
        "kind": "json-decoding",
        "module": "Test.JsonDecodingFFICheatcode",
        "slug": "json-decoding-fficc",
        "rel_dir": "Test/JsonDecoding",
        "stem": "JsonDecodingFFICheatcode",
    },
    {
        "mode": "ffi",
        "label": "JSON to Typed AST",
        "kind": "json-typed-ast",
        "module": "Test.JsonTypedAstFFI",
        "slug": "json-typed-ast-ffi",
        "rel_dir": "Test/JsonTypedAst",
        "stem": "JsonTypedAstFFI",
    },
    {
        "mode": "fficc",
        "label": "JSON to Typed AST",
        "kind": "json-typed-ast",
        "module": "Test.JsonTypedAstFFICheatcode",
        "slug": "json-typed-ast-fficc",
        "rel_dir": "Test/JsonTypedAst",
        "stem": "JsonTypedAstFFICheatcode",
    },
]


def sha256_file(path: Path) -> str:
    return hashlib.sha256(path.read_bytes()).hexdigest()


def array_oracle(size: int, count: int, seed: int) -> int:
    values = [(i * 17 + seed * 31) % 251 + 1 for i in range(size)]
    start = seed % size
    return sum(values) * (count // size) + sum(
        values[(start + i) % size] for i in range(count % size)
    )


def clean_env() -> dict:
    env = {
        k: v
        for k, v in os.environ.items()
        if not k.startswith(("DIAG_", "PURUST_", "RUSTFLAGS", "CARGO_PROFILE_"))
        and k not in {"CARGO_TARGET_DIR", "RUSTC", "RUSTC_WRAPPER", "RUSTC_WORKSPACE_WRAPPER"}
    }
    env["CARGO_PROFILE_RELEASE_OPT_LEVEL"] = "3"
    env["CARGO_PROFILE_RELEASE_LTO"] = "thin"
    env["CARGO_PROFILE_RELEASE_DEBUG"] = "false"
    return env


def run_logged(cmd, cwd: Path, log_path: Path, env: dict):
    cmd = [str(part) for part in cmd]
    print(" ".join(cmd), flush=True)
    log_path.parent.mkdir(parents=True, exist_ok=True)
    with log_path.open("w") as out:
        res = subprocess.run(cmd, cwd=cwd, env=env, stdout=out, stderr=subprocess.STDOUT)
    if res.returncode != 0:
        tail = log_path.read_text(errors="replace")[-6000:]
        raise RuntimeError(f"Command failed ({res.returncode}): {' '.join(cmd)}\n{tail}")


def prepare_tast_corpus(build_dir: Path) -> Path:
    gz_path = ROOT / "test/fixtures/json-typed-ast/tast-corpus.json.gz"
    out_path = build_dir / "tast-corpus.json"
    raw = gzip.decompress(gz_path.read_bytes())
    if not out_path.is_file() or out_path.read_bytes() != raw:
        out_path.write_bytes(raw)
    return out_path


def validate_array_output(stdout: str, mode: str, seed: int, accesses: int, batches: int) -> dict:
    rows = [json.loads(line) for line in stdout.splitlines() if line.strip()]
    expected_sizes = {16, 1024, 16384}
    if len(rows) != 3 or {r["size"] for r in rows} != expected_sizes:
        raise ValueError(f"ArrayIndexing ({mode}): expected sizes {expected_sizes}, got {rows}")
    expected_runtime = "rust-ffi" if mode == "ffi" else "rust-fficc"
    expected_rep = "boxed" if mode == "ffi" else "native"
    by_size = {}
    for row in rows:
        want_checksum = array_oracle(row["size"], accesses, seed)
        if row["runtime"] != expected_runtime or row["representation"] != expected_rep:
            raise ValueError(f"ArrayIndexing ({mode}): unexpected metadata {row}")
        if row["accesses"] != accesses or row["seed"] != seed or row["warmups"] != 3:
            raise ValueError(f"ArrayIndexing ({mode}): unexpected protocol fields {row}")
        if row["checksum"] != want_checksum:
            raise ValueError(
                f"ArrayIndexing ({mode}) size={row['size']}: checksum {row['checksum']} != oracle {want_checksum}"
            )
        ns = row["ns_per_access"]
        if len(ns) != batches or any(not (0.0 < v < 1e9) for v in ns):
            raise ValueError(f"ArrayIndexing ({mode}): invalid ns_per_access {ns}")
        bpa = row["bytes_per_access"]
        if len(bpa) != batches or any(v != 0.0 for v in bpa) or row["probe_bytes_per_access"] != 0.0:
            raise ValueError(f"ArrayIndexing ({mode}): non-zero bytes_per_access {bpa}")
        by_size[row["size"]] = row
    min_ns_16384 = min(by_size[16384]["ns_per_access"])
    time_us = min_ns_16384 * float(accesses) / 1000.0
    return {
        "seed": seed,
        "time_us": time_us,
        "ns_per_access_16384": min_ns_16384,
        "checksums": {str(sz): by_size[sz]["checksum"] for sz in [16, 1024, 16384]},
    }


def validate_json_decoding_output(stdout: str, mode: str) -> dict:
    corpus_path = ROOT / "test/fixtures/json-decoding/corpus.json"
    oracle = json.loads((ROOT / "test/fixtures/json-decoding/expected.json").read_text())
    corpus = json.loads(corpus_path.read_text())
    result = json.loads(stdout.strip().splitlines()[-1])

    if result["modules"] != oracle["modules"] or result["timed_cases"] != oracle["timed_cases"]:
        raise ValueError(f"JsonDecoding ({mode}): wrong module/timed counts")
    if result["names"] != oracle["names"]:
        raise ValueError(f"JsonDecoding ({mode}): corpus case names mismatch")
    if result["json_fingerprints"] != oracle["json_fingerprints"]:
        raise ValueError(f"JsonDecoding ({mode}): json_fingerprints mismatch against expected.json")

    expected_success = {
        item["name"] for item in corpus if item.get("benchmark")
    } | JSON_DECODING_EXTRA_SUCCESSES
    ok_count = 0
    err_count = 0
    for name, got, want in zip(result["names"], result["fingerprints"], oracle["fingerprints"]):
        if name in expected_success:
            if got != want:
                raise ValueError(
                    f"JsonDecoding ({mode}): SHA-256 mismatch for '{name}': got {got}, expected {want}"
                )
            ok_count += 1
        else:
            if got is not None:
                raise ValueError(
                    f"JsonDecoding ({mode}): malformed case '{name}' was accepted (got {got})"
                )
            err_count += 1
    if ok_count != 7 or err_count != 10:
        raise ValueError(f"JsonDecoding ({mode}): expected 7 valid + 10 invalid, got {ok_count}/{err_count}")

    combined = result["phases"]["combined"]
    if len(combined["samples"]) != 5 or not (combined["time_us"] > 0.0):
        raise ValueError(f"JsonDecoding ({mode}): invalid combined phase {combined}")
    return {
        "time_us": float(combined["time_us"]),
        "samples": combined["samples"],
        "validated_valid": ok_count,
        "validated_malformed": err_count,
    }


def validate_json_typed_ast_output(stdout: str, mode: str) -> dict:
    oracle = json.loads((ROOT / "test/fixtures/json-typed-ast/expected.json").read_text())
    result = json.loads(stdout.strip().splitlines()[-1])

    if result["modules"] != oracle["modules"] or result["modules"] != 12:
        raise ValueError(f"JsonTypedAst ({mode}): expected 12 modules, got {result['modules']}")
    if result["json_fingerprints"] != oracle["json_fingerprints"]:
        raise ValueError(f"JsonTypedAst ({mode}): json_fingerprints mismatch against expected.json")
    if result["fingerprints"] != oracle["fingerprints"]:
        for idx, (got, want) in enumerate(zip(result["fingerprints"], oracle["fingerprints"])):
            if got != want:
                name = result["names"][idx] if idx < len(result["names"]) else str(idx)
                raise ValueError(
                    f"JsonTypedAst ({mode}): SHA-256 mismatch on module {idx} ({name}): got {got}, expected {want}"
                )
        raise ValueError(f"JsonTypedAst ({mode}): fingerprints mismatch")

    combined = result["phases"]["combined"]
    if len(combined["samples"]) != 5 or not (combined["time_us"] > 0.0):
        raise ValueError(f"JsonTypedAst ({mode}): invalid combined phase {combined}")
    return {
        "time_us": float(combined["time_us"]),
        "samples": combined["samples"],
        "validated_modules": len(result["fingerprints"]),
    }


def run_one(target: dict, build_dir: Path, env: dict, seed: int = 5) -> dict:
    binary = build_dir / "bin" / target["slug"]
    if not binary.is_file():
        raise FileNotFoundError(f"Missing built binary {binary}; run with --build-only first")
    run_env = dict(env)
    if target["kind"] == "array":
        cmd = [
            str(binary),
            "-accesses",
            str(ARRAY_ACCESSES),
            "-batches",
            str(ARRAY_BATCHES),
            "-seed",
            str(seed),
        ]
    elif target["kind"] == "json-decoding":
        run_env["DIAG_CORPUS"] = str(ROOT / "test/fixtures/json-decoding/corpus.json")
        cmd = [str(binary)]
    elif target["kind"] == "json-typed-ast":
        run_env["DIAG_CORPUS"] = str(prepare_tast_corpus(build_dir))
        cmd = [str(binary)]
    else:
        raise ValueError(f"Unknown target kind {target['kind']}")

    proc = subprocess.run(cmd, cwd=build_dir, env=run_env, capture_output=True, text=True, timeout=300)
    if proc.returncode != 0:
        raise RuntimeError(
            f"{target['slug']} failed (rc={proc.returncode}):\nSTDOUT:\n{proc.stdout[-2000:]}\nSTDERR:\n{proc.stderr[-2000:]}"
        )
    if target["kind"] == "array":
        return validate_array_output(proc.stdout, target["mode"], seed, ARRAY_ACCESSES, ARRAY_BATCHES)
    if target["kind"] == "json-decoding":
        return validate_json_decoding_output(proc.stdout, target["mode"])
    return validate_json_typed_ast_output(proc.stdout, target["mode"])


def source_hashes() -> dict:
    hashes = {}
    for t in TARGETS:
        for ext in (".purs", ".rs"):
            p = ROOT / "src/core" / t["rel_dir"] / (t["stem"] + ext)
            if not p.is_file():
                raise FileNotFoundError(f"Missing diagnostic source: {p}")
            hashes[str(p.relative_to(ROOT))] = sha256_file(p)
    hashes[str(Path(__file__).resolve().relative_to(ROOT))] = sha256_file(Path(__file__).resolve())
    for p in [PURUST, PURUST.parent / "purust-native", PURUST.with_suffix(".js")]:
        if p.is_file():
            hashes[str(p)] = sha256_file(p)
    return hashes


def build_all(build_dir: Path, env: dict):
    if not PURUST.is_file():
        raise FileNotFoundError(f"purust binary not found at {PURUST}")
    spago_src = SPAGO_CACHE_SRC / ".spago"
    if not spago_src.is_dir():
        raise FileNotFoundError(f"Cached .spago not found at {spago_src}")

    build_dir.mkdir(parents=True, exist_ok=True)
    marker = build_dir / ".ffi-diagnostics-workspace"
    if marker.exists() and marker.read_text().strip() != str(ROOT):
        raise ValueError(f"Build directory belongs to another checkout: {build_dir}")
    marker.write_text(str(ROOT) + "\n")
    (build_dir / "manifest.json").unlink(missing_ok=True)

    # Reuse .spago, spago.yaml, and spago.lock from pure-wip-included (zero network access).
    target_spago = build_dir / ".spago"
    if not target_spago.exists():
        shutil.copytree(spago_src, target_spago)
    shutil.copy2(SPAGO_CACHE_SRC / "spago.yaml", build_dir / "spago.yaml")
    shutil.copy2(SPAGO_CACHE_SRC / "spago.lock", build_dir / "spago.lock")

    # Stage only our 6 diagnostic PureScript + Rust FFI source pairs.
    src_dir = build_dir / "src"
    if src_dir.exists():
        shutil.rmtree(src_dir)
    for t in TARGETS:
        for ext in (".purs", ".rs"):
            src = ROOT / "src/core" / t["rel_dir"] / (t["stem"] + ext)
            dst = src_dir / t["rel_dir"] / (t["stem"] + ext)
            dst.parent.mkdir(parents=True, exist_ok=True)
            shutil.copy2(src, dst)

    bin_dir = build_dir / "bin"
    bin_dir.mkdir(exist_ok=True)
    logs_dir = build_dir / "logs"
    logs_dir.mkdir(exist_ok=True)
    cargo_target = build_dir / "target"

    before_sources = source_hashes()
    built_bins = {}

    for t in TARGETS:
        slug = t["slug"]
        out_crate_dir = build_dir / "output" / slug
        if out_crate_dir.exists():
            shutil.rmtree(out_crate_dir)
        print(f"=== Building {t['module']} ({slug}) ===", flush=True)
        run_logged(
            [
                PURUST,
                "--spago",
                "--main",
                t["module"],
                "--source",
                "output",
                "--out",
                str(out_crate_dir),
            ],
            build_dir,
            logs_dir / f"{slug}-purust.log",
            env,
        )
        cargo_toml = out_crate_dir / "Cargo.toml"
        if not cargo_toml.is_file():
            raise RuntimeError(f"purust did not generate {cargo_toml}")
        run_logged(
            [
                "cargo",
                "build",
                "--release",
                "--manifest-path",
                str(cargo_toml),
                "--target-dir",
                str(cargo_target),
                "--bin",
                "purust_output",
            ],
            out_crate_dir,
            logs_dir / f"{slug}-cargo.log",
            env,
        )
        built_bin = cargo_target / "release/purust_output"
        dst_bin = bin_dir / slug
        shutil.copy2(built_bin, dst_bin)
        built_bins[slug] = sha256_file(dst_bin)

    prepare_tast_corpus(build_dir)

    # Validation pass during --build-only: assert 100% exact checksums and SHA-256 fingerprints.
    print("=== Running validation pass across all 6 binaries ===", flush=True)
    validation = {}
    for t in TARGETS:
        res = run_one(t, build_dir, env, seed=5)
        validation[t["slug"]] = res
        print(
            f"  [OK] {t['slug']:24s} ({t['label']}): {res['time_us']:.2f} μs",
            flush=True,
        )

    if source_hashes() != before_sources:
        raise RuntimeError("Sources changed during build")

    rustc_ver = subprocess.check_output(["rustc", "--version"], env=env, text=True).strip()
    manifest = {
        "schema": 1,
        "rustc": rustc_ver,
        "profile": {
            "opt_level": "3",
            "lto": "thin",
            "debug": "false",
            "allocator": "mimalloc",
        },
        "sources": before_sources,
        "binaries": built_bins,
        "validation": validation,
    }
    (build_dir / "manifest.json").write_text(json.dumps(manifest, indent=2) + "\n")
    print(f"Built and validated all 6 Rust FFI diagnostics in {build_dir}", flush=True)


def check_frozen(build_dir: Path):
    manifest_path = build_dir / "manifest.json"
    if not manifest_path.is_file():
        raise FileNotFoundError(f"Missing {manifest_path}; run with --build-only first")
    manifest = json.loads(manifest_path.read_text())
    if manifest["sources"] != source_hashes():
        raise ValueError("Diagnostic sources changed since build; rebuild with --build-only")
    for slug, expected_sha in manifest["binaries"].items():
        binary = build_dir / "bin" / slug
        if not binary.is_file() or sha256_file(binary) != expected_sha:
            raise ValueError(f"Stale or missing binary: {binary}")
    return manifest


def run_all(build_dir: Path, env: dict, num_processes: int, output_path: Path):
    check_frozen(build_dir)
    prepare_tast_corpus(build_dir)

    processes = {"ffi": {}, "fficc": {}}
    summary = {"ffi": {}, "fficc": {}}

    for t in TARGETS:
        mode = t["mode"]
        label = t["label"]
        runs = []
        for proc_idx in range(num_processes):
            seed = ARRAY_SEEDS[proc_idx % len(ARRAY_SEEDS)] if t["kind"] == "array" else 5
            res = run_one(t, build_dir, env, seed=seed)
            runs.append({"process": proc_idx + 1, **res})
            print(
                f"  [{mode:5s}] {label:18s} proc {proc_idx + 1}/{num_processes}: {res['time_us']:.2f} μs",
                flush=True,
            )
        median_us = statistics.median(r["time_us"] for r in runs)
        processes[mode][label] = runs
        summary[mode][label] = round(median_us, 6)

    # Re-verify binaries remained frozen throughout measurement.
    check_frozen(build_dir)

    report = {
        "ffi": {
            "Array Indexing": summary["ffi"]["Array Indexing"],
            "JSON to Typed AST": summary["ffi"]["JSON to Typed AST"],
            "JSON Decoding": summary["ffi"]["JSON Decoding"],
        },
        "fficc": {
            "Array Indexing": summary["fficc"]["Array Indexing"],
            "JSON to Typed AST": summary["fficc"]["JSON to Typed AST"],
            "JSON Decoding": summary["fficc"]["JSON Decoding"],
        },
        "processes": processes,
    }
    output_path.parent.mkdir(parents=True, exist_ok=True)
    output_path.write_text(json.dumps(report, indent=2) + "\n")
    print(json.dumps({"ffi": report["ffi"], "fficc": report["fficc"]}, indent=2), flush=True)
    print(f"Wrote results to {output_path}", flush=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    actions = parser.add_mutually_exclusive_group()
    actions.add_argument("--build-only", action="store_true", help="Build and validate all 6 binaries")
    actions.add_argument("--run-only", action="store_true", help="Measure 3 processes per frozen binary")
    parser.add_argument("--build-dir", type=Path, default=DEFAULT_BUILD_DIR)
    parser.add_argument("--output", type=Path, help="Path to write JSON results")
    parser.add_argument("--processes", type=int, default=3, help="Independent processes per binary (default: 3)")
    args = parser.parse_args()

    build_dir = args.build_dir.resolve()
    if build_dir == ROOT or build_dir in ROOT.parents:
        parser.error("Unsafe build directory")
    output_path = (args.output.resolve() if args.output else build_dir / "results.json")
    env = clean_env()

    if args.build_only:
        build_all(build_dir, env)
    elif args.run_only:
        run_all(build_dir, env, args.processes, output_path)
    else:
        build_all(build_dir, env)
        run_all(build_dir, env, args.processes, output_path)


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, RuntimeError, KeyError, subprocess.SubprocessError) as err:
        print(f"ERROR: {err}", file=sys.stderr)
        sys.exit(1)
