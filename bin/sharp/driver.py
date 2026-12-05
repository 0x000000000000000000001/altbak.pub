#!/usr/bin/env python3
"""Build and validate F# benchmarks without modifying the shared workspace."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[2]
sys.dont_write_bytecode = True
sys.path.insert(0, str(ROOT / "bin/native"))
import driver as native_common
HELPERS = runpy.run_path(str(ROOT / "bin/js/driver.py"))
VALIDATOR = runpy.run_path(str(ROOT / "bin/benchmark/validate.py"))
from library_suite import is_library_source, library_cases, library_config, library_inputs


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def options():
    parser = argparse.ArgumentParser(description=__doc__, allow_abbrev=False)
    modes = parser.add_mutually_exclusive_group()
    modes.add_argument("--ffi", action="store_true")
    modes.add_argument("--fficc", action="store_true")
    modes.add_argument("--test")
    modes.add_argument("--x", action="store_true")
    parser.add_argument("--wip-included", action="store_true",
                        help="Include WIP library cases after the core benchmarks")
    actions = parser.add_mutually_exclusive_group()
    actions.add_argument("--build-only", action="store_true")
    actions.add_argument("--run-only", action="store_true")
    parser.add_argument("--artifact", type=Path)
    parser.add_argument("--expected")
    parser.add_argument("-c", "--clean", action="store_true",
                        help="Rebuild sharpurs compiler (all builds already use a fresh directory)")
    args = parser.parse_args()
    if args.clean and args.run_only:
        parser.error("--clean conflicts with --run-only")
    if args.artifact and not args.run_only:
        parser.error("--artifact requires --run-only")
    args.test = args.test.removeprefix("Test.") if args.test else None
    args.mode = "test" if args.test else "x" if args.x else "ffi" if args.ffi else "fficc" if args.fficc else "pure"
    args.include_library = args.wip_included
    if args.include_library and args.mode not in {"pure", "ffi", "fficc"}:
        parser.error("--wip-included requires the core, FFI or imperative FFI suite")
    if args.include_library:
        library_cases()
    VALIDATOR["expected_cases"](args.mode, args.test, args.expected)
    return args


def snapshot(work, args):
    HELPERS["snapshot_sources"](work, args)
    directories = ["src", "srx"] if args.mode == "x" else ["src"]
    for directory in directories:
        for source in (ROOT / directory).rglob("*"):
            if source.is_file() and source.suffix in {".fs", ".cs"}:
                if directory == "src" and is_library_source(source.relative_to(ROOT / directory)):
                    continue
                target = work / "src" / source.relative_to(ROOT / directory)
                target.parent.mkdir(parents=True, exist_ok=True)
                shutil.copyfile(source, target)
    dependencies = work / ".spago/p"
    shutil.copytree(ROOT / "run/bak/sharp/spago/p", dependencies)
    config = (ROOT / "run/bak/sharp/spago.sharp.yaml").read_text()
    providers = re.findall(r'(?m)^    ([a-z0-9-]+):\n      path: "([^"\n]+)"', config)
    local_targets = {}
    for name, relative in providers:
        original = (ROOT / relative).resolve()
        target = dependencies / ("local-" + name)
        shutil.copytree(original / "src", target / "src")
        # A cache miss makes Spago resolve local package dependencies again.
        # Preserve their package declarations without importing sibling workspace
        # overrides: the private root config owns those paths and package versions.
        package_config = (original / "spago.yaml").read_text()
        package_config = re.split(r"(?m)^workspace:\s*$", package_config, maxsplit=1)[0]
        (target / "spago.yaml").write_text(package_config)
        rel_target = str(target.relative_to(work))
        local_targets[name] = rel_target
        config = config.replace('path: "' + relative + '"',
                                'path: "' + rel_target + '"')
    if args.include_library:
        config = library_config(config)
    (work / "spago.yaml").write_text(config)
    source_lock = ROOT / "run/bak/sharp/spago.lock"
    if source_lock.is_file():
        lock = json.loads(source_lock.read_text())
        workspace = lock.get("workspace") or {}
        for name, entry in (workspace.get("extra_packages") or {}).items():
            if isinstance(entry, dict) and isinstance(entry.get("path"), str):
                entry["path"] = local_targets.get(name, str((ROOT / entry["path"]).resolve()))
        for name, entry in (lock.get("packages") or {}).items():
            if isinstance(entry, dict) and entry.get("type") == "local" and isinstance(entry.get("path"), str):
                entry["path"] = local_targets.get(name, str((ROOT / entry["path"]).resolve()))
        (work / "spago.lock").write_text(json.dumps(lock, indent=2) + "\n")


def build(work, args, env, dotnet):
    library_fingerprint = library_inputs(args.mode) if args.include_library else None
    snapshot(work, args)
    entry = {"pure": "App", "ffi": "AppFFI", "fficc": "AppFFICheatcode",
             "test": "AppX", "x": "AppX"}[args.mode]
    if args.include_library:
        entry = "AppAll"
    commands = []
    if args.clean:
        backend_directory = ROOT.parent / "sharpurs/sharpurs"
        if env.get("SHARPURS_JS") == "1":
            commands.append(native_common.logged(["npm", "run", "build", "--silent"], backend_directory,
                                                 work / "compiler-build.log", env))
        elif (backend_directory / "tools/build-native.sh").is_file():
            commands.append(native_common.logged(["bash", "tools/build-native.sh"], backend_directory,
                                                 work / "compiler-build.log",
                                                 native_common.compiler_build_env("sharpurs", env)))
    command = HELPERS["command"]
    backend = ROOT.parent / "sharpurs/sharpurs/bin/sharpurs"
    use_legacy_purs = (env.get("PURS_IRIS") == "1"
                       or env.get("SHARPURS_LEGACY_PURS") == "1"
                       or env.get("SHARPURS_LEGACY_SPAGO") == "1"
                       or env.get("SHARPURS_JS") == "1")
    if use_legacy_purs:
        sources = HELPERS["source_closure"](work, entry, "sharp")
        command(["purs", "compile", "--codegen", "corefn", *sources], work, env, "purs", commands)
        typed = json.loads((work / "output" / entry / "corefn.json").read_text())
        if "dataDecls" not in typed or "classDecls" not in typed:
            raise RuntimeError("Sharpurs requires the fork's typed CoreFn; ordinary CoreFn was generated")
        command([str(backend), "--main", entry], work, env, "sharpurs", commands)
    else:
        if not native_common.spago_cache_ready(work):
            (work / "spago.lock").unlink(missing_ok=True)
            command(["spago", "fetch"], work, env, "spago-fetch", commands)
        command([str(backend), "--spago", "--main", entry], work, env, "sharpurs", commands)
    project = work / "output/Main/Program.fsproj"
    if not project.is_file():
        raise RuntimeError("Sharpurs did not generate Program.fsproj")
    command([dotnet, "build", str(project), "-c", "Release", "-p:Optimize=true",
             "-p:NuGetAudit=false", "--ignore-failed-sources", "-o", str(work / "binary")],
            work, env, "dotnet", commands)
    program = work / "binary/Program.dll"
    if not program.is_file():
        raise RuntimeError("No compiled Program.dll")
    backend_artifact = backend.with_name("sharpurs-native")
    if env.get("SHARPURS_JS") == "1" or not backend_artifact.is_file():
        backend_artifact = backend.with_suffix(".js")
    manifest = {"mode": args.mode, "test": args.test, "expected": args.expected,
                "include_library": args.include_library,
                "entry": entry, "commands": commands, "profile": "Release; Optimize=true",
                "dotnet": subprocess.check_output([dotnet, "--version"], text=True).strip(),
                "backend_sha256": digest(backend_artifact),
                "source_sha256": {str(path.relative_to(work)): digest(path)
                                  for directory in [work / "src", work / ".spago", work / "output/Main"]
                                  for path in directory.rglob("*")
                                  if path.is_file() and path.suffix in {".purs", ".fs", ".cs", ".fsproj", ".csproj", ".yaml"}},
                "binary_sha256": {str(path.relative_to(work)): digest(path)
                                  for path in (work / "binary").rglob("*") if path.is_file()}}
    if args.include_library:
        if library_fingerprint != library_inputs(args.mode):
            raise RuntimeError("Library sources or oracles changed during build; no artifact was accepted")
        manifest["library_inputs"] = library_fingerprint
    (work / "manifest.json").write_text(json.dumps(manifest, indent=2) + "\n")


def execute(work, args, env, dotnet):
    manifest = json.loads((work / "manifest.json").read_text())
    for key in ["mode", "test", "expected"]:
        if manifest[key] != getattr(args, key):
            raise RuntimeError(f"Artifact {key} differs from the requested run")
    if manifest.get("include_library", False) != args.include_library:
        raise RuntimeError("Artifact WIP selection differs; rebuild without --run-only")
    if args.include_library and manifest.get("library_inputs") != library_inputs(args.mode):
        raise RuntimeError("Library sources or oracles changed; rebuild without --run-only")
    if manifest["dotnet"] != subprocess.check_output([dotnet, "--version"], text=True).strip():
        raise RuntimeError("dotnet version changed since build")
    for path, expected in manifest["binary_sha256"].items():
        if digest(work / path) != expected:
            raise RuntimeError(f"Compiled artifact changed: {path}")
    result = subprocess.run([dotnet, str(work / "binary/Program.dll")], cwd=work,
                            env=env, text=True, capture_output=True)
    (work / "run.stdout").write_text(result.stdout)
    (work / "run.stderr").write_text(result.stderr)
    print(result.stdout, end="", flush=True)
    if result.stderr:
        print(result.stderr, end="", file=sys.stderr)
    if result.returncode:
        raise RuntimeError(f"F# benchmark exited {result.returncode}")
    checked = VALIDATOR["validate_output"](result.stdout, args.mode, args.test, args.expected,
                                           include_library=args.include_library)
    (work / "validated.json").write_text(json.dumps(checked, indent=2) + "\n")
    print(f"Validated output: {work / 'validated.json'}", file=sys.stderr)


def main():
    args = options()
    env = os.environ.copy()
    env["PATH"] = str(ROOT / "run/bak/js/node_modules/.bin") + os.pathsep + env.get("PATH", "")
    env["DOTNET_CLI_TELEMETRY_OPTOUT"] = "1"
    env["DOTNET_SKIP_FIRST_TIME_EXPERIENCE"] = "1"
    dotnet = env.get("DOTNET") or shutil.which("dotnet") or str(Path.home() / ".dotnet/dotnet")
    store = ROOT / "run/bak/sharp/output-runs"
    store.mkdir(parents=True, exist_ok=True)
    key = args.mode + ("-" + args.test if args.test else "")
    if args.include_library:
        key += "-wip-included"
    pointer = store / ("latest-" + key + ".json")
    if args.run_only:
        work = args.artifact.resolve() if args.artifact else Path(json.loads(pointer.read_text())["artifact"])
    else:
        work = Path(tempfile.mkdtemp(prefix=key + "-", dir=store))
        print(f"Artifact: {work}", flush=True)
        build(work, args, env, dotnet)
        pointer.write_text(json.dumps({"artifact": str(work)}) + "\n")
    if not args.build_only:
        execute(work, args, env, dotnet)


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, RuntimeError, subprocess.SubprocessError) as error:
        print(f"error: {error}", file=sys.stderr)
        raise SystemExit(1)
