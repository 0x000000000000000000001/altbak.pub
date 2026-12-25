#!/usr/bin/env python3
"""Build and validate bpurs JS benchmarks in independent workspaces."""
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
    case_for,
    copy_suite_sources,
    generate_single_test_module,
    generate_suite_module,
    suite_config,
    suite_plan,
    validate_cases_output,
)
from validate import expected_cases, validate_output


def options():
    parser = argparse.ArgumentParser(description=__doc__, allow_abbrev=False)
    modes = parser.add_mutually_exclusive_group()
    modes.add_argument("--test", metavar="MODULE")
    modes.add_argument("--x", action="store_true")
    selection = parser.add_mutually_exclusive_group()
    selection.add_argument("--stable", action="store_true")
    selection.add_argument("--wip-included", action="store_true")
    actions = parser.add_mutually_exclusive_group()
    actions.add_argument("--build-only", action="store_true")
    actions.add_argument("--run-only", action="store_true")
    parser.add_argument("--dev", action="store_true")
    parser.add_argument("--tier2", action="store_true")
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
    args.mode = "test" if args.test else "x" if args.x else "pure"
    args.test = args.test.removeprefix("Test.") if args.test else None
    return args


def selected_plan(args):
    if args.mode in {"test", "x"}:
        cases = expected_cases(args.mode, args.test, args.expected)
        selection = "test" if args.mode == "test" else "extended"
        return {"entry": "AppX", "selection": selection, "cases": cases, "total_in_process": len(cases)}
    return suite_plan("js", include_wip=args.wip_included, mode="pure")


def bpurs_bin():
    env_bin = os.environ.get("BPURS_BIN")
    if env_bin:
        return Path(env_bin)
    candidate = Path.home() / ".local/bin/bpurs"
    if candidate.is_file() and os.access(candidate, os.X_OK):
        return candidate
    raise RuntimeError(f"bpurs binary not found: {candidate}")


def environment():
    env = os.environ.copy()
    candidates = [ROOT / "run/bak/js/node_modules/.bin", ROOT.parent / "purjs/node_modules/.bin"]
    paths = [str(p) for p in candidates if p.is_dir()]
    env["PATH"] = os.pathsep.join(paths) + os.pathsep + env.get("PATH", "")
    return env


def command(argv, work, env, name, commands):
    commands.append(argv)
    display = argv if len(argv) <= 12 else argv[:6] + [f"... ({len(argv) - 6} args)"]
    print(f"[{name}] {' '.join(display)}", flush=True)
    with (work / (name + ".log")).open("w") as log:
        result = subprocess.run(argv, cwd=work, env=env, stdout=log, stderr=subprocess.STDOUT)
    if result.returncode:
        print((work / (name + ".log")).read_text()[-16000:], file=sys.stderr)
        raise RuntimeError(f"{name} failed ({result.returncode}); log: {work / (name + '.log')}")


def snapshot_sources(work, args, plan):
    suffixes = {".purs", ".js"}
    copy_suite_sources(work / "src", source_root=ROOT / "src", suffixes=suffixes)
    for p in list((work / "src").rglob("*.purs")):
        if p.name.endswith("FFI.purs") or p.name.endswith("FFICheatcode.purs"):
            p.unlink()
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
        entry = plan["entry"]
        (work / "src" / f"{entry}.purs").write_text(
            generate_suite_module(plan["cases"], module_name=entry, mode="pure")
        )


def source_closure(work, entry):
    modules = {}
    for directory in [work / ".spago/p", work / "src"]:
        for path in sorted(directory.rglob("*.purs")):
            if directory.name != "src" and "src" not in path.relative_to(directory).parts:
                continue
            source = path.read_text()
            declaration = re.search(r"(?m)^module\s+([A-Z][\w.]*)\b", source)
            if not declaration:
                continue
            name = declaration[1]
            if name in modules and modules[name].read_text() != source:
                continue
            modules[name] = path
    selected = {}
    pending = [entry]
    while pending:
        name = pending.pop()
        if name in selected or name == "Prim" or name.startswith("Prim."):
            continue
        if name not in modules:
            raise RuntimeError(f"Missing dependency {name} in isolated snapshot")
        path = modules[name]
        selected[name] = path
        pending.extend(re.findall(r"(?m)^import\s+([A-Z][\w.]*)\b", path.read_text()))
    return [str(path.relative_to(work)) for _, path in sorted(selected.items())]


def cases_digest():
    return hashlib.sha256(CASES_MANIFEST.read_bytes()).hexdigest()


def build(args, plan, store, pointer, key):
    work = Path(tempfile.mkdtemp(prefix=key + "-", dir=store))
    print(f"Build directory: {work}", flush=True)
    oracle_sha = cases_digest()
    snapshot_sources(work, args, plan)
    base = ROOT / "run/bak/js"
    shutil.copyfile(base / "spago.js.yaml", work / "spago.yaml")
    config = work / "spago.yaml"
    config.write_text(suite_config(config.read_text()))
    if (base / "spago.lock").is_file():
        shutil.copyfile(base / "spago.lock", work / "spago.lock")
    env = environment()
    commands = []
    cached_spago = None
    for candidate in [
        base / "spago",
        base / ".spago",
        ROOT.parent / "polypurs/run/bak/js/spago",
        ROOT.parent / "polypurs/run/bak/js/.spago",
    ]:
        if candidate.is_dir():
            cached_spago = candidate
            break
    if cached_spago is not None:
        shutil.copytree(cached_spago, work / ".spago", symlinks=False)
    command(["spago", "fetch"], work, env, "dependencies", commands)
    entry = plan["entry"]
    sources = source_closure(work, entry)
    globs_file = work / "bpurs-sources.txt"
    globs_file.write_text("\n".join(sources) + "\n")
    bpurs_argv = [str(bpurs_bin()), "compile", "--no-cache", "-g", "js", "-o", "output", "--source-globs-file", str(globs_file)]
    if args.dev:
        bpurs_argv.append("--dev")
    else:
        bpurs_argv.append("--release")
        if args.tier2:
            bpurs_argv.append("--tier2")
    command(bpurs_argv, work, env, "bpurs", commands)
    (work / "output/package.json").write_text('{"type":"module"}\n')
    (work / "run-entry.mjs").write_text(f'import {{ main }} from "./output/{entry}/index.js";\nmain();\n')
    run = ["node", "--stack-size=4096", "./run-entry.mjs"]
    if oracle_sha != cases_digest():
        raise RuntimeError("Benchmark oracles changed during build")
    manifest = {
        "backend": "bpurs",
        "mode": args.mode,
        "selection": plan["selection"],
        "test": args.test,
        "expected": args.expected,
        "entry": entry,
        "cases": [c["label"] for c in plan["cases"]],
        "cases_sha256": oracle_sha,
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
    result = subprocess.run(manifest["run"], cwd=work, env=environment(), text=True, capture_output=True)
    (work / "run.stdout").write_text(result.stdout)
    (work / "run.stderr").write_text(result.stderr)
    print(result.stdout, end="", flush=True)
    if result.stderr:
        print(result.stderr, end="", file=sys.stderr)
    if result.returncode:
        raise RuntimeError(f"Generated bpurs JS program failed ({result.returncode})")
    if args.mode == "pure":
        checked = validate_cases_output(result.stdout, plan["cases"], "pure", selection=plan["selection"])
    else:
        checked = validate_output(result.stdout, args.mode, args.test, args.expected)
    (work / "validated.json").write_text(json.dumps(checked, indent=2) + "\n")
    print(f"Validated output: {work / 'validated.json'}", file=sys.stderr)


def main():
    args = options()
    plan = selected_plan(args)
    store = ROOT / "run/bak/bpurs/output-runs"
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

