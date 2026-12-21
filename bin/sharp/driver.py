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
sys.path.insert(0, str(ROOT / "bin/benchmark"))
sys.path.insert(0, str(ROOT / "bin/native"))
import driver as native_common
HELPERS = runpy.run_path(str(ROOT / "bin/js/driver.py"))
from status_suite import (
    MANIFEST as CASES_MANIFEST,
    case_for,
    copy_suite_sources,
    entry_module_name,
    generate_single_test_module,
    generate_suite_module,
    suite_config,
    suite_plan,
    validate_cases_output,
)
from validate import expected_cases, validate_output


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def cases_digest():
    return digest(CASES_MANIFEST)


def options():
    parser = argparse.ArgumentParser(description=__doc__, allow_abbrev=False)
    modes = parser.add_mutually_exclusive_group()
    modes.add_argument("--ffi", action="store_true")
    modes.add_argument("--fficc", action="store_true")
    modes.add_argument("--test")
    modes.add_argument("--x", action="store_true")
    selection = parser.add_mutually_exclusive_group()
    selection.add_argument("--stable", action="store_true",
                           help="Run only the Stable benchmarks listed for F#/C# in README.md (default)")
    selection.add_argument("--wip-included", action="store_true",
                           help="Include all Stable + WIP benchmarks")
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
    if (args.wip_included or args.stable) and args.mode not in {"pure", "ffi", "fficc"}:
        parser.error("--stable / --wip-included require the pure, FFI or imperative FFI suite")
    if args.mode in {"test", "x"}:
        expected_cases(args.mode, args.test, args.expected)
    return args


def selected_plan(args):
    if args.mode in {"test", "x"}:
        cases = expected_cases(args.mode, args.test, args.expected)
        selection = "test" if args.mode == "test" else "extended"
        return {"entry": "AppX", "selection": selection, "cases": cases, "total_in_process": len(cases)}
    return suite_plan("sharp", include_wip=args.wip_included, mode=args.mode)


def snapshot(work, args, plan=None):
    suffixes = {".purs", ".fs", ".cs"}
    copy_suite_sources(work / "src", source_root=ROOT / "src", suffixes=suffixes)
    if args.mode == "test":
        case = case_for(args.test, getattr(args, "expected", None))
        (work / "src/AppX.purs").write_text(generate_single_test_module(case, module_name="AppX"))
    elif args.mode == "x":
        for source in (ROOT / "src/extended").rglob("*"):
            if source.is_file() and source.suffix in suffixes:
                target = work / "src" / source.relative_to(ROOT / "src/extended")
                target.parent.mkdir(parents=True, exist_ok=True)
                shutil.copyfile(source, target)
    else:
        resolved = plan if plan is not None else selected_plan(args)
        entry = resolved["entry"]
        (work / "src" / f"{entry}.purs").write_text(
            generate_suite_module(resolved["cases"], module_name=entry, mode=args.mode)
        )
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
    if re.search(r"(?m)^  dependencies:\n", config):
        config = suite_config(config)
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


def build(work, args, plan, env, dotnet):
    oracle_sha = cases_digest()
    snapshot(work, args, plan=plan)
    entry = plan["entry"]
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
    if oracle_sha != cases_digest():
        raise RuntimeError("Benchmark oracles changed during build; no artifact was accepted")
    manifest = {"mode": args.mode, "selection": plan["selection"], "test": args.test, "expected": args.expected,
                "entry": entry, "cases": [c["label"] for c in plan["cases"]],
                "cases_sha256": oracle_sha,
                "commands": commands, "profile": "Release; Optimize=true",
                "dotnet": subprocess.check_output([dotnet, "--version"], text=True).strip(),
                "backend_sha256": digest(backend_artifact),
                "source_sha256": {str(path.relative_to(work)): digest(path)
                                  for directory in [work / "src", work / ".spago", work / "output/Main"]
                                  for path in directory.rglob("*")
                                  if path.is_file() and path.suffix in {".purs", ".fs", ".cs", ".fsproj", ".csproj", ".yaml"}},
                "binary_sha256": {str(path.relative_to(work)): digest(path)
                                  for path in (work / "binary").rglob("*") if path.is_file()}}
    (work / "manifest.json").write_text(json.dumps(manifest, indent=2) + "\n")


def execute(work, args, plan, env, dotnet):
    manifest = json.loads((work / "manifest.json").read_text())
    for key in ["mode", "test", "expected"]:
        if manifest[key] != getattr(args, key):
            raise RuntimeError(f"Artifact {key} differs from the requested run")
    if manifest.get("selection") != plan["selection"]:
        raise RuntimeError("Artifact Stable/WIP selection differs; rebuild without --run-only")
    if manifest.get("cases") != [c["label"] for c in plan["cases"]]:
        raise RuntimeError("Benchmark case list changed; rebuild without --run-only")
    if manifest.get("cases_sha256") != cases_digest():
        raise RuntimeError("Benchmark oracles changed; rebuild without --run-only")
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
    if args.mode in {"pure", "ffi", "fficc"}:
        checked = validate_cases_output(result.stdout, plan["cases"], args.mode, selection=plan["selection"])
    else:
        checked = validate_output(result.stdout, args.mode, args.test, args.expected)
    (work / "validated.json").write_text(json.dumps(checked, indent=2) + "\n")
    print(f"Validated output: {work / 'validated.json'}", file=sys.stderr)


def main():
    args = options()
    plan = selected_plan(args)
    if args.mode in {"pure", "ffi", "fficc"} and not plan["cases"]:
        print(
            f"=== sharp: 0 {plan['selection']} benchmarks configured in README.md (Coming soon...); "
            "pass --wip-included to run WIP benchmarks ===",
            flush=True,
        )
        return
    if args.mode in {"ffi", "fficc"} and len(plan["cases"]) < plan["total_in_process"]:
        print(
            f"sharp: {args.mode} covers {len(plan['cases'])}/{plan['total_in_process']} selected benchmarks",
            flush=True,
        )
    env = os.environ.copy()
    env["PATH"] = str(ROOT / "run/bak/js/node_modules/.bin") + os.pathsep + env.get("PATH", "")
    env["DOTNET_CLI_TELEMETRY_OPTOUT"] = "1"
    env["DOTNET_SKIP_FIRST_TIME_EXPERIENCE"] = "1"
    dotnet = env.get("DOTNET") or shutil.which("dotnet") or str(Path.home() / ".dotnet/dotnet")
    store = ROOT / "run/bak/sharp/output-runs"
    store.mkdir(parents=True, exist_ok=True)
    if args.mode in {"pure", "ffi", "fficc"}:
        key = (f"{args.mode}-wip-included" if args.wip_included else
               ("stable" if args.mode == "pure" else f"{args.mode}-stable"))
    else:
        key = args.mode + ("-" + args.test if args.test else "")
    pointer = store / ("latest-" + key + ".json")
    if args.run_only:
        work = args.artifact.resolve() if args.artifact else Path(json.loads(pointer.read_text())["artifact"])
    else:
        work = Path(tempfile.mkdtemp(prefix=key + "-", dir=store))
        print(f"Artifact: {work}", flush=True)
        build(work, args, plan, env, dotnet)
        pointer.write_text(json.dumps({"artifact": str(work)}) + "\n")
    if not args.build_only:
        execute(work, args, plan, env, dotnet)


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, RuntimeError, subprocess.SubprocessError) as error:
        print(f"error: {error}", file=sys.stderr)
        raise SystemExit(1)
