#!/usr/bin/env python3
"""Expose diagnostic protocols and unified Stable/WIP suite plans through Go, JS and Rust runners."""
import argparse
from datetime import datetime, timezone
import json
import os
from pathlib import Path
import subprocess
import sys

ROOT = Path(__file__).resolve().parents[2]
sys.dont_write_bytecode = True
sys.path.insert(0, str(ROOT / "bin/benchmark"))
from status_suite import suite_plan

DIAGNOSTICS = {"ArrayIndexing": "array-indexing.py", "JsonTypedAst": "json-diagnostic.py",
               "JsonDecoding": "json-diagnostic.py"}


def diagnostic_name(arguments):
    names = []
    for index, value in enumerate(arguments):
        if value == "--test" and index + 1 < len(arguments):
            names.append(arguments[index + 1].removeprefix("Test."))
        elif value.startswith("--test="):
            names.append(value.partition("=")[2].removeprefix("Test."))
    return next((name for name in names if name in DIAGNOSTICS), None)


def options(runtime, arguments):
    parser = argparse.ArgumentParser(
        description="Run ArrayIndexing, JsonTypedAst or JsonDecoding with its recorded diagnostic protocol.",
        allow_abbrev=False)
    parser.add_argument("--test", required=True)
    parser.add_argument('-d', '--dev', action='store_true', help='Go: use the gopurs development profile')
    actions = parser.add_mutually_exclusive_group()
    actions.add_argument("--build-only", action="store_true")
    actions.add_argument("--run-only", action="store_true")
    parser.add_argument("--build-dir", type=Path, help="isolated build and campaign directory")
    parser.add_argument("--output", type=Path, help="new measurement campaign directory")
    args = parser.parse_args(arguments)
    if args.dev and runtime != 'go':
        parser.error('--dev is Go-only')
    args.test = args.test.removeprefix("Test.")
    if args.test not in DIAGNOSTICS:
        parser.error("choose exactly one diagnostic test")
    if args.build_only and args.output:
        parser.error("--output requires a measurement, not --build-only")
    suffix = '-dev' if args.dev else ''
    selected = args.build_dir or ROOT / f"run/bak/{runtime}/modes/test-{args.test}{suffix}"
    args.build_dir = selected.resolve()
    if selected.is_symlink() or args.build_dir == ROOT or args.build_dir in ROOT.parents:
        parser.error("unsafe build directory")
    if args.output:
        args.output = args.output.resolve()
        if args.output.exists():
            parser.error("--output must be a new campaign directory")
        if args.output == args.build_dir or args.output in args.build_dir.parents:
            parser.error("--output cannot contain the build directory")
    return args


def stamp():
    return datetime.now(timezone.utc).strftime("%Y%m%dT%H%M%S.%fZ") + f"-{os.getpid()}"


def run(command):
    subprocess.run([str(part) for part in command], check=True)


def json_workspace(base, runtime, run_only, suite='JsonTypedAst', dev=False):
    pointer = base / "latest-build.json"
    if not run_only:
        return base / "builds" / stamp()
    if not pointer.exists() and (base / "manifest.json").is_file():
        return base
    previous = json.loads(pointer.read_text())
    relative = Path(previous["workspace"])
    if (previous.get("runtime") != runtime or previous.get('suite', 'JsonTypedAst') != suite
            or previous.get('go_backend_profile', 'release') != ('dev' if dev else 'release')
            or len(relative.parts) != 2
            or relative.parts[0] != "builds" or relative.parts[1] in {".", ".."}):
        raise ValueError(f"Invalid JSON diagnostic build pointer: {pointer}")
    return base / relative


def execute(runtime, args):
    if args.dev:
        print('[polypurs/go] Build mode: DEV (--dev); generated Go packages use -N -l.', flush=True)
    base = args.build_dir
    script = ROOT / "bin/benchmark" / DIAGNOSTICS[args.test]
    common = [sys.executable, script]
    if args.dev:
        common.append('--dev')
    output = args.output or base / "campaigns" / stamp()
    if args.test == "ArrayIndexing":
        common += ["--runtime", runtime, "--build-dir", base]
        if not args.run_only:
            run([*common, "--build-only"])
        if not args.build_only:
            run([*common, "--run-only", "--output", output])
    else:
        work = json_workspace(base, runtime, args.run_only, args.test, args.dev)
        common += ["--runtime", runtime, "--suite", args.test, "--workspace", work]
        if not args.run_only:
            # This runner requires a new workspace; retain previous builds and
            # publish the pointer only after the replacement build succeeds.
            run([*common, "build"])
            pointer = base / "latest-build.json"
            temporary = pointer.with_suffix(".tmp")
            temporary.write_text(json.dumps({"runtime": runtime, "suite": args.test,
                "go_backend_profile": 'dev' if args.dev else 'release',
                "workspace": str(work.relative_to(base))}, indent=2) + "\n")
            temporary.replace(pointer)
        if not args.build_only:
            run([*common, "measure", "--output", output])
    if not args.build_only:
        print(f"Validated {runtime} {args.test} results: {output / 'results.json'}", flush=True)


def ordinary_driver(runtime):
    return ROOT / ("bin/native/driver.py" if runtime in {"go", "rust"} else "bin/js/driver.py")


def has_flag(arguments, *flags):
    return any(arg in flags or any(arg.startswith(flag + "=") for flag in flags) for arg in arguments)


def execute_suite(runtime, arguments):
    parser = argparse.ArgumentParser(
        description="Run Stable benchmarks (default) or Stable + WIP benchmarks (--wip-included).",
        allow_abbrev=False)
    selection = parser.add_mutually_exclusive_group()
    selection.add_argument("--stable", action="store_true")
    selection.add_argument("--wip-included", action="store_true")
    modes = parser.add_mutually_exclusive_group()
    modes.add_argument("--ffi", action="store_true")
    modes.add_argument("--fficc", action="store_true")
    actions = parser.add_mutually_exclusive_group()
    actions.add_argument("--build-only", action="store_true")
    actions.add_argument("--run-only", action="store_true")
    parser.add_argument("-d", "--dev", action="store_true")
    parser.add_argument("-c", "--clean", action="store_true",
                        help="Rebuild the native backend compiler; diagnostic builds are already fresh")
    parser.add_argument("--pgo", action="store_true", help="Go: train and rebuild with PGO")
    parser.add_argument("--pgo-profile", type=Path, help="Go: use an existing PGO profile")
    parser.add_argument("--build-dir", type=Path, help="Override workspace directory for the in-process suite")
    args = parser.parse_args(arguments)
    if args.dev and runtime != "go":
        parser.error("--dev is Go-only")
    if (args.pgo or args.pgo_profile) and runtime != "go":
        parser.error("PGO options are Go-only")
    if args.clean and args.run_only:
        parser.error("--clean cannot be combined with --run-only")
    include_wip = bool(args.wip_included)
    mode = "ffi" if args.ffi else "fficc" if args.fficc else "pure"
    plan = suite_plan(runtime, include_wip=include_wip, mode=mode)
    selected_diagnostics = [] if (args.ffi or args.fficc) else plan["diagnostics"]
    selection_flag = "--wip-included" if include_wip else "--stable"
    selection_label = "Stable + WIP" if include_wip else "Stable"
    if not plan["cases"] and not selected_diagnostics:
        print(
            f"=== {runtime}: 0 {selection_label} benchmarks configured in README.md; "
            "pass --wip-included to run WIP benchmarks ===",
            flush=True,
        )
        return
    profile_args = ["--dev"] if args.dev else []
    profile_args += ["--ffi"] if args.ffi else ["--fficc"] if args.fficc else []
    extra_driver_args = []
    if args.pgo:
        extra_driver_args.append("--pgo")
    if args.pgo_profile:
        extra_driver_args += ["--pgo-profile", str(args.pgo_profile)]
    if args.build_dir:
        extra_driver_args += ["--build-dir", str(args.build_dir)]
    diag_profile_args = ["--dev"] if args.dev else []
    phases = (["--build-only"] if args.build_only else ["--run-only"] if args.run_only
              else ["--build-only", "--run-only"])
    pgo_training_run = bool(args.pgo and not args.pgo_profile and not args.build_only and not args.run_only)
    coverage = (
        f"{len(plan['cases'])}/{plan['total_in_process']} cases"
        if len(plan["cases"]) != plan["total_in_process"]
        else f"{len(plan['cases'])} cases"
    )
    for phase in phases:
        # Build the in-process workspace first, so --clean refreshes the backend
        # compiler before any diagnostic artifact records its identity.
        if plan["cases"]:
            if pgo_training_run:
                if phase == "--build-only":
                    native_args = [selection_flag, *profile_args, *extra_driver_args]
                    if args.clean:
                        native_args.append("--clean")
                    print(f"=== {runtime}: {selection_label} benchmarks ({coverage}) / pgo train+build+run ===", flush=True)
                    run([sys.executable, ordinary_driver(runtime), runtime, *native_args])
            else:
                native_args = [selection_flag, phase, *profile_args, *extra_driver_args]
                if args.clean and phase == "--build-only":
                    native_args.append("--clean")
                print(f"=== {runtime}: {selection_label} benchmarks ({coverage}) / {phase[2:]} ===", flush=True)
                run([sys.executable, ordinary_driver(runtime), runtime, *native_args])
        for name in selected_diagnostics:
            print(f"=== {runtime}: {name} ({selection_label}) / {phase[2:]} ===", flush=True)
            execute(runtime, options(runtime, ["--test", name, phase, *diag_profile_args]))


def main():
    runtime, *arguments = sys.argv[1:]
    if runtime not in {"go", "js", "rust"}:
        raise ValueError("diagnostic dispatch supports Go, JS and Rust")
    if diagnostic_name(arguments) is not None:
        execute(runtime, options(runtime, arguments))
        return
    if has_flag(arguments, "--test", "--x"):
        ordinary = ordinary_driver(runtime)
        os.execv(sys.executable, [sys.executable, str(ordinary), runtime, *arguments])
    execute_suite(runtime, arguments)


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, KeyError, subprocess.CalledProcessError) as error:
        print(f"ERROR: {error}", file=sys.stderr)
        sys.exit(1)
