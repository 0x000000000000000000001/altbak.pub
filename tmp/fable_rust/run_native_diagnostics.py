#!/usr/bin/env python3
"""Build, validate, and measure the 3 Fable 5.17.2 (native F# -> Rust) diagnostics.

Diagnostics:
  - Array Indexing    (nativeReads & boxedReads; reports boxed @ 16384 in us)
  - JSON Decoding     (parseJson, decodePayload, decodePayloadText, fingerprintPayload)
  - JSON to Typed AST (decodeTypedAst, decodeTypedAstText, fingerprintModule)

Uses UNMODIFIED stock Fable 5.17.2 -> Rust + Cargo release (opt-level=3, lto="thin",
mimalloc, edition="2024"). All build artifacts live under
var/benchmark/fable-native-rust/diagnostics/.
"""
from __future__ import annotations

import argparse
from datetime import datetime, timezone
import gzip
import hashlib
import json
import math
import os
from pathlib import Path
import shutil
import statistics
import subprocess
import sys
import xml.etree.ElementTree as ET

sys.dont_write_bytecode = True

SCRIPT_DIR = Path(__file__).resolve().parent
ROOT = SCRIPT_DIR.parents[1]
DEFAULT_BUILD_DIR = ROOT / "var/benchmark/fable-native-rust/diagnostics"
DEFAULT_FABLE_PACKAGE = Path("/Users/0x1/.nuget/packages/fable/5.17.2")
DEFAULT_DOTNET = Path("/Users/0x1/.dotnet10/dotnet")
NUGET_CONFIG = "<configuration><packageSources><clear/></packageSources></configuration>\n"

SOURCE_FS = SCRIPT_DIR / "NativeDiagnostics.fs"
DRIVER_RS = SCRIPT_DIR / "diag_driver.rs"
DECODING_CORPUS = ROOT / "test/fixtures/json-decoding/corpus.json"
DECODING_EXPECTED = ROOT / "test/fixtures/json-decoding/expected.json"
TAST_CORPUS_GZ = ROOT / "test/fixtures/json-typed-ast/tast-corpus.json.gz"
TAST_EXPECTED = ROOT / "test/fixtures/json-typed-ast/expected.json"

PROCESS_COUNT = 3
ARRAY_SEED = 5


def sha256_file(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as stream:
        for chunk in iter(lambda: stream.read(1024 * 1024), b""):
            digest.update(chunk)
    return digest.hexdigest()


def write_json_atomic(path: Path, data: object) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    tmp = path.with_suffix(path.suffix + ".tmp")
    tmp.write_text(json.dumps(data, indent=2, allow_nan=False) + "\n", encoding="utf-8")
    tmp.replace(path)


def prepare_tast_corpus(build_dir: Path) -> Path:
    build_dir.mkdir(parents=True, exist_ok=True)
    out_path = build_dir / "tast-corpus.json"
    raw = gzip.decompress(TAST_CORPUS_GZ.read_bytes())
    if not out_path.is_file() or out_path.read_bytes() != raw:
        out_path.write_bytes(raw)
    return out_path


def resolve_dotnet(explicit: Path | None) -> Path:
    if explicit is not None:
        return explicit.expanduser().resolve()
    env_dotnet = os.environ.get("FABLE_DOTNET")
    if env_dotnet:
        return Path(env_dotnet).expanduser().resolve()
    if DEFAULT_DOTNET.is_file():
        return DEFAULT_DOTNET
    found = shutil.which("dotnet")
    if found:
        return Path(found).resolve()
    raise FileNotFoundError("Could not find .NET 10 executable; pass --dotnet or set FABLE_DOTNET")


def make_build_env(build_dir: Path, dotnet: Path) -> dict[str, str]:
    env = {
        k: v
        for k, v in os.environ.items()
        if not k.startswith(("RUSTFLAGS", "CARGO_PROFILE_"))
        and k not in {"CARGO_TARGET_DIR", "RUSTC", "RUSTC_WRAPPER", "RUSTC_WORKSPACE_WRAPPER"}
    }
    env.update(
        {
            "DOTNET_CLI_HOME": str(build_dir / "dotnet-home"),
            "DOTNET_ROOT": str(dotnet.parent),
            "DOTNET_SKIP_FIRST_TIME_EXPERIENCE": "1",
            "DOTNET_CLI_TELEMETRY_OPTOUT": "1",
            "DOTNET_NOLOGO": "1",
            "DOTNET_GENERATE_ASPNET_CERTIFICATE": "false",
            "CARGO_TARGET_DIR": str(build_dir / "target"),
            "PATH": str(dotnet.parent) + os.pathsep + env.get("PATH", ""),
        }
    )
    return env


def run_logged(phase: str, cmd: list[str | Path], cwd: Path, env: dict[str, str], log_dir: Path, timeout: int) -> None:
    argv = [str(part) for part in cmd]
    log_dir.mkdir(parents=True, exist_ok=True)
    log_path = log_dir / f"{phase}.log"
    print(f"[{phase}] {' '.join(argv)}", flush=True)
    with log_path.open("wb") as log:
        res = subprocess.run(argv, cwd=cwd, env=env, stdout=log, stderr=subprocess.STDOUT, timeout=timeout)
    if res.returncode != 0:
        tail = log_path.read_text(errors="replace")[-6000:]
        raise RuntimeError(f"{phase} failed (rc={res.returncode}); log={log_path}\n{tail}")


def driver_args(tast_corpus: Path, check_only: bool, seed: int = ARRAY_SEED) -> list[str]:
    args = [
        "--seed",
        str(seed),
        "--decoding-corpus",
        str(DECODING_CORPUS),
        "--decoding-expected",
        str(DECODING_EXPECTED),
        "--tast-corpus",
        str(tast_corpus),
        "--tast-expected",
        str(TAST_EXPECTED),
    ]
    if check_only:
        args.append("--check-only")
    return args


def build_diagnostics(build_dir: Path, dotnet: Path, fable_package: Path) -> Path:
    package_tools = fable_package / "tools/net10.0/any"
    fable_dll = package_tools / "fable.dll"
    fsharp_core_dll = package_tools / "FSharp.Core.dll"
    for required in (dotnet, fable_dll, fsharp_core_dll, SOURCE_FS, DRIVER_RS, DECODING_CORPUS, DECODING_EXPECTED, TAST_CORPUS_GZ, TAST_EXPECTED):
        if not required.is_file():
            raise FileNotFoundError(f"Required file not found: {required}")
    for tool in ("cargo", "rustc"):
        if shutil.which(tool) is None:
            raise FileNotFoundError(f"Required executable not on PATH: {tool}")

    build_dir.mkdir(parents=True, exist_ok=True)
    fsharp_dir = build_dir / "fsharp"
    rust_dir = build_dir / "rust"
    logs_dir = build_dir / "logs"

    if fsharp_dir.exists():
        shutil.rmtree(fsharp_dir)
    if rust_dir.exists():
        shutil.rmtree(rust_dir)
    fsharp_dir.mkdir(parents=True)

    shutil.copy2(SOURCE_FS, fsharp_dir / "NativeDiagnostics.fs")
    (fsharp_dir / "NuGet.Config").write_text(NUGET_CONFIG, encoding="utf-8")

    project = ET.Element("Project", Sdk="Microsoft.NET.Sdk")
    props = ET.SubElement(project, "PropertyGroup")
    for key, value in {
        "TargetFramework": "net10.0",
        "EnableDefaultCompileItems": "false",
        "DisableImplicitFSharpCoreReference": "true",
    }.items():
        ET.SubElement(props, key).text = value
    items = ET.SubElement(project, "ItemGroup")
    ET.SubElement(items, "Compile", Include="NativeDiagnostics.fs")
    ref = ET.SubElement(items, "Reference", Include="FSharp.Core")
    ET.SubElement(ref, "HintPath").text = str(fsharp_core_dll)
    ET.indent(project)
    fsproj = fsharp_dir / "NativeDiagnostics.fsproj"
    ET.ElementTree(project).write(fsproj, encoding="unicode")

    env = make_build_env(build_dir, dotnet)

    run_logged(
        "01-fable-rust",
        [dotnet, fable_dll, fsproj, "--noCache", "--lang", "Rust", "--outDir", rust_dir],
        build_dir,
        env,
        logs_dir,
        timeout=240,
    )

    generated = (rust_dir / "NativeDiagnostics.rs").read_text(encoding="utf-8")
    harness = DRIVER_RS.read_text(encoding="utf-8")
    allocator = "#[global_allocator]\nstatic FABLE_BENCH_ALLOCATOR: mimalloc::MiMalloc = mimalloc::MiMalloc;\n"
    (rust_dir / "main.rs").write_text(
        generated.rstrip() + "\n\n" + allocator + "\n" + harness,
        encoding="utf-8",
    )

    (build_dir / "Cargo.toml").write_text(
        '''[package]
name = "polypurs-fable-diagnostics"
version = "0.1.0"
edition = "2024"

[[bin]]
name = "polypurs-fable-diagnostics"
path = "rust/main.rs"

[dependencies]
fable_library_rust = { path = "rust/fable_modules/fable-library-rust", default-features = false }
mimalloc = "0.1.32"

[profile.release]
opt-level = 3
debug = false
lto = "thin"
''',
        encoding="utf-8",
    )

    run_logged(
        "02-cargo-release",
        ["cargo", "build", "--offline", "--release", "--manifest-path", build_dir / "Cargo.toml"],
        build_dir,
        env,
        logs_dir,
        timeout=600,
    )

    binary = build_dir / "target/release/polypurs-fable-diagnostics"
    if not binary.is_file():
        raise RuntimeError(f"Expected built binary missing: {binary}")

    tast_corpus = prepare_tast_corpus(build_dir)
    print("[03-check-only] Running full oracle verification...", flush=True)
    check_proc = subprocess.run(
        [str(binary), *driver_args(tast_corpus, check_only=True)],
        cwd=build_dir,
        capture_output=True,
        text=True,
        timeout=180,
    )
    if check_proc.stderr:
        print(check_proc.stderr.rstrip(), flush=True)
    if check_proc.returncode != 0:
        raise RuntimeError(
            f"--check-only failed (rc={check_proc.returncode}):\nSTDOUT:\n{check_proc.stdout[-2000:]}\nSTDERR:\n{check_proc.stderr[-2000:]}"
        )
    check_payload = json.loads(check_proc.stdout.strip().splitlines()[-1])
    if (
        check_payload.get("check_only") is not True
        or check_payload["json_decoding"]["valid"] != 7
        or check_payload["json_decoding"]["malformed"] != 10
        or check_payload["json_typed_ast"]["modules"] != 12
    ):
        raise RuntimeError(f"Unexpected --check-only payload: {check_payload}")

    manifest = {
        "status": "built_and_verified",
        "built_at_utc": datetime.now(timezone.utc).isoformat(),
        "pipeline": "hand-written F# -> unmodified stock Fable 5.17.2 -> Rust (opt-level=3, lto=thin, mimalloc)",
        "fable_package": str(fable_package),
        "dotnet": str(dotnet),
        "binary": str(binary),
        "binary_sha256": sha256_file(binary),
        "source_fs_sha256": sha256_file(SOURCE_FS),
        "driver_rs_sha256": sha256_file(DRIVER_RS),
        "generated_rs_sha256": sha256_file(rust_dir / "NativeDiagnostics.rs"),
        "verified": {
            "array_indexing_checksums": 6,
            "json_decoding_valid": 7,
            "json_decoding_malformed": 10,
            "json_typed_ast_modules": 12,
        },
    }
    write_json_atomic(build_dir / "manifest.json", manifest)
    print(f"[build] Verified binary ready: {binary}", flush=True)
    return binary


def run_diagnostics(build_dir: Path, output_path: Path | None) -> dict:
    binary = build_dir / "target/release/polypurs-fable-diagnostics"
    if not binary.is_file():
        raise FileNotFoundError(f"Missing built binary: {binary}; run without --run-only or with --build-only first")

    manifest_path = build_dir / "manifest.json"
    if manifest_path.is_file():
        manifest = json.loads(manifest_path.read_text(encoding="utf-8"))
        if manifest.get("binary_sha256") != sha256_file(binary):
            raise RuntimeError("Built binary hash does not match manifest.json")

    tast_corpus = prepare_tast_corpus(build_dir)
    processes = []
    for run_idx in range(1, PROCESS_COUNT + 1):
        print(f"[run {run_idx}/{PROCESS_COUNT}] Executing {binary.name}...", flush=True)
        proc = subprocess.run(
            [str(binary), *driver_args(tast_corpus, check_only=False)],
            cwd=build_dir,
            capture_output=True,
            text=True,
            timeout=300,
        )
        if proc.stderr:
            print(proc.stderr.rstrip(), flush=True)
        if proc.returncode != 0:
            raise RuntimeError(
                f"Process {run_idx} failed (rc={proc.returncode}):\nSTDOUT:\n{proc.stdout[-2000:]}\nSTDERR:\n{proc.stderr[-2000:]}"
            )
        payload = json.loads(proc.stdout.strip().splitlines()[-1])
        if (
            payload["json_decoding"]["valid"] != 7
            or payload["json_decoding"]["malformed"] != 10
            or payload["json_typed_ast"]["modules"] != 12
        ):
            raise RuntimeError(f"Process {run_idx} oracle counts invalid: {payload}")
        for key in ("Array Indexing", "JSON to Typed AST", "JSON Decoding"):
            val = payload[key]
            if not isinstance(val, (int, float)) or not math.isfinite(val) or val <= 0.0:
                raise RuntimeError(f"Process {run_idx} invalid timing for {key}: {val}")
        processes.append(payload)

    summary = {
        "Array Indexing": statistics.median(p["Array Indexing"] for p in processes),
        "JSON to Typed AST": statistics.median(p["JSON to Typed AST"] for p in processes),
        "JSON Decoding": statistics.median(p["JSON Decoding"] for p in processes),
        "processes": processes,
    }

    target_output = output_path if output_path is not None else (build_dir / "results.json")
    write_json_atomic(target_output, summary)
    print(
        json.dumps(
            {
                "Array Indexing": round(summary["Array Indexing"], 3),
                "JSON to Typed AST": round(summary["JSON to Typed AST"], 3),
                "JSON Decoding": round(summary["JSON Decoding"], 3),
                "output": str(target_output),
            },
            indent=2,
        ),
        flush=True,
    )
    return summary


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument("--build-only", action="store_true", help="Compile and run --check-only oracle verification")
    mode.add_argument("--run-only", action="store_true", help="Run 3 sequential measurement processes using existing binary")
    parser.add_argument("--output", type=Path, help="Output path for aggregated median JSON")
    parser.add_argument("--build-dir", type=Path, default=DEFAULT_BUILD_DIR, help="Build artifact directory")
    parser.add_argument("--dotnet", type=Path, default=None, help="Path to .NET 10 dotnet executable")
    parser.add_argument("--fable-package", type=Path, default=DEFAULT_FABLE_PACKAGE, help="Stock Fable 5.17.2 package directory")
    args = parser.parse_args()

    build_dir = args.build_dir.expanduser().resolve()
    fable_package = args.fable_package.expanduser().resolve()
    output_path = args.output.expanduser().resolve() if args.output else None

    if not args.run_only:
        dotnet = resolve_dotnet(args.dotnet)
        build_diagnostics(build_dir, dotnet, fable_package)
    if not args.build_only:
        run_diagnostics(build_dir, output_path)
    return 0


if __name__ == "__main__":
    try:
        sys.exit(main())
    except Exception as exc:
        print(f"ERROR: {exc}", file=sys.stderr)
        sys.exit(1)
