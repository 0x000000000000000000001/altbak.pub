#!/usr/bin/env python3
"""Build and validate pypurs benchmarks in independent workspaces."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[2]
sys.dont_write_bytecode = True
sys.path.insert(0, str(ROOT / "bin/benchmark"))
from status_suite import (
    MANIFEST as CASES_MANIFEST,
    all_cases,
    case_for,
    copy_suite_sources,
    filter_cases_for_mode,
    generate_single_test_module,
    generate_suite_module,
    suite_config,
    suite_plan,
    validate_cases_output,
)
from validate import expected_cases, validate_output


def detect_python(preferred=None):
    candidates = []
    if preferred:
        candidates.append(preferred)
    env_py = os.environ.get("PYPURS_PYTHON")
    if env_py:
        candidates.append(env_py)
    candidates.extend(["python3.13", "python3.12", "python3"])
    for exe in candidates:
        found = shutil.which(exe)
        if found:
            return found
    return sys.executable


def options():
    parser = argparse.ArgumentParser(description=__doc__, allow_abbrev=False)
    modes = parser.add_mutually_exclusive_group()
    modes.add_argument("--ffi", action="store_true")
    modes.add_argument("--fficc", action="store_true")
    modes.add_argument("--test", metavar="MODULE")
    modes.add_argument("--x", action="store_true")
    selection = parser.add_mutually_exclusive_group()
    selection.add_argument("--stable", action="store_true")
    selection.add_argument("--wip-included", action="store_true")
    actions = parser.add_mutually_exclusive_group()
    actions.add_argument("--build-only", action="store_true")
    actions.add_argument("--run-only", action="store_true")
    parser.add_argument("--dev", action="store_true")
    parser.add_argument("--bundle", action="store_true")
    parser.add_argument("--js-host", action="store_true", help="Force bin/pypurs.js host")
    parser.add_argument("--python", help="Python interpreter to execute generated code")
    parser.add_argument("--artifact", type=Path)
    parser.add_argument("--expected")
    parser.add_argument("-c", "--clean", action="store_true")
    args = parser.parse_args()
    if args.artifact and not args.run_only:
        parser.error("--artifact requires --run-only")
    if args.clean and args.run_only:
        parser.error("--clean cannot be combined with --run-only")
    if args.expected is not None and args.test is None:
        parser.error("--expected requires --test")
    if args.test and not re.fullmatch(r"[A-Z][A-Za-z0-9_]*(?:\.[A-Z][A-Za-z0-9_]*)*", args.test):
        parser.error("--test expects a PureScript module name")
    args.mode = "test" if args.test else "x" if args.x else "ffi" if args.ffi else "fficc" if args.fficc else "pure"
    args.test = args.test.removeprefix("Test.") if args.test else None
    return args


def selected_plan(args):
    if args.mode in {"test", "x"}:
        cases = expected_cases(args.mode, args.test, args.expected)
        selection = "test" if args.mode == "test" else "extended"
        return {"entry": "AppX", "selection": selection, "cases": cases, "total_in_process": len(cases)}
    try:
        return suite_plan("pypurs", include_wip=args.wip_included, mode=args.mode)
    except ValueError:
        # Before #### Python is added to README.md, fall back to full cases.json inventory.
        raw_cases = all_cases()
        filtered = filter_cases_for_mode(raw_cases, "pypurs", mode=args.mode)
        return {
            "runtime": "pypurs",
            "include_wip": bool(args.wip_included),
            "selection": "wip-included" if args.wip_included else "stable",
            "entry": "AppWip" if args.wip_included else "AppStable",
            "mode": args.mode,
            "cases": filtered,
            "total_in_process": len(raw_cases),
            "diagnostics": [],
        }


def pypurs_command(args):
    pypurs_root = Path(os.environ.get("PYPURS_ROOT", str(ROOT.parent / "pypurs/pypurs")))
    if args.js_host or os.environ.get("PYPURS_JS") == "1":
        return ["node", "--stack-size=4096", str(pypurs_root / "bin/pypurs.js")]
    native = pypurs_root / "bin/pypurs-native"
    if native.is_file() and os.access(native, os.X_OK):
        return [str(native)]
    return ["node", "--stack-size=4096", str(pypurs_root / "bin/pypurs.js")]


def environment():
    env = os.environ.copy()
    candidates = [
        ROOT.parent / "pypurs/pypurs/node_modules/.bin",
        ROOT / "run/bak/js/node_modules/.bin",
    ]
    paths = [str(p) for p in candidates if p.is_dir()]
    if paths:
        env["PATH"] = env.get("PATH", "") + os.pathsep + os.pathsep.join(paths)
    return env


def command(argv, work, env, name, commands):
    commands.append(argv)
    print(f"[{name}] {' '.join(argv)}", flush=True)
    with (work / (name + ".log")).open("w") as log:
        result = subprocess.run(argv, cwd=work, env=env, stdout=log, stderr=subprocess.STDOUT)
    if result.returncode:
        print((work / (name + ".log")).read_text()[-16000:], file=sys.stderr)
        raise RuntimeError(f"{name} failed ({result.returncode}); log: {work / (name + '.log')}")


def snapshot_sources(work, args, plan):
    suffixes = {".purs", ".py"}
    copy_suite_sources(work / "src", source_root=ROOT / "src", suffixes=suffixes)
    if args.mode == "test":
        case = case_for(args.test, getattr(args, "expected", None))
        (work / "src/AppX.purs").write_text(generate_single_test_module(case, module_name="AppX"))
    elif args.mode == "x":
        ext_root = ROOT / "src/extended"
        for source in ext_root.rglob("*"):
            if source.is_file() and source.suffix in suffixes:
                target = work / "src" / source.relative_to(ext_root)
                target.parent.mkdir(parents=True, exist_ok=True)
                shutil.copyfile(source, target)
    else:
        entry = plan["entry"]
        (work / "src" / f"{entry}.purs").write_text(
            generate_suite_module(plan["cases"], module_name=entry, mode=args.mode)
        )


def cases_digest():
    return hashlib.sha256(CASES_MANIFEST.read_bytes()).hexdigest()


def rewrite_extra_paths(yaml_text):
    pypurs_parent = (ROOT.parent / "pypurs").resolve()
    return yaml_text.replace("../pypurs/", f"{pypurs_parent}/")


def build(args, plan, store, pointer, key):
    work = Path(tempfile.mkdtemp(prefix=key + "-", dir=store))
    print(f"Build directory: {work}", flush=True)
    oracle_sha = cases_digest()
    snapshot_sources(work, args, plan)
    base = ROOT / "run/bak/pypurs"
    yaml_text = rewrite_extra_paths((base / "spago.pypurs.yaml").read_text())
    (work / "spago.yaml").write_text(suite_config(yaml_text))
    if (base / "spago.lock").is_file():
        shutil.copyfile(base / "spago.lock", work / "spago.lock")
    env = environment()
    commands = []
    cached_spago = None
    for candidate in [
        base / ".spago",
        ROOT.parent / "pypurs/pypurs/.spago",
    ]:
        if candidate.is_dir():
            cached_spago = candidate
            break
    if cached_spago is not None:
        shutil.copytree(cached_spago, work / ".spago", symlinks=False)
    command(["spago", "fetch"], work, env, "dependencies", commands)
    # Cache spago.lock and .spago on first run for faster subsequent builds
    if not (base / "spago.lock").is_file() and (work / "spago.lock").is_file():
        shutil.copyfile(work / "spago.lock", base / "spago.lock")
    if not (base / ".spago").is_dir() and (work / ".spago").is_dir():
        shutil.copytree(work / ".spago", base / ".spago", symlinks=False)

    entry = plan["entry"]
    pypurs_argv = pypurs_command(args) + ["--main", entry, "--verbose"]
    if args.dev:
        pypurs_argv.append("--dev")
    if args.bundle:
        pypurs_argv.append("--bundle-only")
    command(pypurs_argv, work, env, "pypurs", commands)
    target_script = f"./output/{entry}/main.bundle.py" if args.bundle else f"./output/{entry}/main.py"
    py_exe = detect_python(args.python)
    run = [py_exe, target_script]
    if oracle_sha != cases_digest():
        raise RuntimeError("Benchmark oracles changed during build")
    manifest = {
        "backend": "pypurs",
        "mode": args.mode,
        "selection": plan["selection"],
        "test": args.test,
        "expected": args.expected,
        "entry": entry,
        "cases": [c["label"] for c in plan["cases"]],
        "cases_sha256": oracle_sha,
        "python": py_exe,
        "run": run,
        "commands": commands,
    }
    (work / "manifest.json").write_text(json.dumps(manifest, indent=2) + "\n")
    pointer.write_text(json.dumps({"artifact": str(work)}) + "\n")
    print(f"Artifact: {work}\nCommand: {' '.join(run)}", flush=True)
    return work


def execute(args, plan, work):
    manifest = json.loads((work / "manifest.json").read_text())
    if args.mode == "x":
        (work / "var").mkdir(exist_ok=True)
    run_cmd = list(manifest["run"])
    if args.python:
        run_cmd[0] = detect_python(args.python)
    result = subprocess.run(run_cmd, cwd=work, env=environment(), text=True, capture_output=True)
    (work / "run.stdout").write_text(result.stdout)
    (work / "run.stderr").write_text(result.stderr)
    print(result.stdout, end="", flush=True)
    if result.stderr:
        print(result.stderr, end="", file=sys.stderr)
    if result.returncode:
        raise RuntimeError(f"Generated Python program failed ({result.returncode})")
    if args.mode in {"pure", "ffi", "fficc"}:
        checked = validate_cases_output(result.stdout, plan["cases"], args.mode, selection=plan["selection"])
    else:
        checked = validate_output(result.stdout, args.mode, args.test, args.expected)
    (work / "validated.json").write_text(json.dumps(checked, indent=2) + "\n")
    print(f"Validated output: {work / 'validated.json'}", file=sys.stderr)


def main():
    args = options()
    plan = selected_plan(args)
    store = ROOT / "run/bak/pypurs/output-runs"
    store.mkdir(parents=True, exist_ok=True)
    key = f"{args.mode}-wip-included" if args.wip_included else (args.mode + ("-" + args.test if args.test else ""))
    pointer = store / ("latest-" + key + ".json")
    work = (
        (args.artifact.resolve() if args.artifact else Path(json.loads(pointer.read_text())["artifact"]))
        if args.run_only
        else build(args, plan, store, pointer, key)
    )
    if not args.build_only:
        execute(args, plan, work)


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, RuntimeError, subprocess.SubprocessError) as error:
        print(f"error: {error}", file=sys.stderr)
        raise SystemExit(1)
