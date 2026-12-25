#!/usr/bin/env python3
"""Measure cold end-to-end compilation time for pypurs across JS host (Node.js V8),
Rust native host (Release), and Rust native host (--dev)."""
import argparse
from datetime import datetime, timezone
import hashlib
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
PYPURS_ROOT = HTDOCS / "pypurs"
PYPURS_DIR = PYPURS_ROOT / "pypurs"
PYPURS_NATIVE = PYPURS_DIR / "bin/pypurs-native"
PYPURS_JS = PYPURS_DIR / "bin/pypurs.js"
SPAGO_BIN = PYPURS_DIR / "node_modules/.bin/spago"

TOTAL_RE = re.compile(r"^\[pypurs\] backend total: (\d+) ms$", re.M)
PHASE_RE = re.compile(r"^\[pypurs\] ([a-zA-Z0-9 +_-]+): (\d+) ms$", re.M)
MU_RE = re.compile(r"^\[pypurs\] mu: (\d+) compiled, \d+ cached \((\d+) total\)", re.M)


def clean_state(cwd: Path) -> None:
    for name in ["output", ".pypurs-cache", ".mu-cache"]:
        target = cwd / name
        if target.exists():
            shutil.rmtree(target)


def hash_output(out_dir: Path) -> dict[str, str]:
    result = {}
    for p in sorted(out_dir.rglob("*")):
        if p.is_file():
            rel = p.relative_to(out_dir)
            if any(part in {".pypurs-cache", ".mu-cache", "__pycache__"} for part in rel.parts):
                continue
            result[str(rel)] = hashlib.sha256(p.read_bytes()).hexdigest()
    return result


def run_once(cwd: Path, main_mod: str, host: str, spago_test: bool = False):
    clean_state(cwd)
    spago_flag = "--spago-test" if spago_test else "--spago"
    if host == "js":
        cmd = ["node", "--stack-size=4096", str(PYPURS_JS), spago_flag, "--no-cache", "--verbose", "--main", main_mod]
    elif host == "native":
        cmd = [str(PYPURS_NATIVE), spago_flag, "--no-cache", "--verbose", "--main", main_mod]
    elif host == "native-dev":
        cmd = [str(PYPURS_NATIVE), spago_flag, "--no-cache", "--verbose", "--dev", "--main", main_mod]
    else:
        raise ValueError(host)
    t0 = time.perf_counter()
    proc = subprocess.run(cmd, cwd=cwd, capture_output=True, text=True, timeout=300)
    wall_ms = (time.perf_counter() - t0) * 1000.0
    if proc.returncode != 0:
        raise RuntimeError(f"{host} failed in {cwd} ({proc.returncode}):\n{proc.stderr[-1500:]}")
    raw = proc.stderr + "\n" + proc.stdout
    m = TOTAL_RE.search(raw)
    total_ms = int(m.group(1)) if m else int(round(wall_ms))
    phases = {k.strip(): int(v) for k, v in PHASE_RE.findall(raw)}
    mu_m = MU_RE.search(raw)
    modules = int(mu_m.group(2)) if mu_m else 0
    files = hash_output(cwd / "output") if host in {"js", "native"} else {}
    return total_ms, wall_ms, phases, modules, files


def copy_spago_if_needed(work: Path) -> None:
    if (work / ".spago").is_dir() and (work / "spago.lock").is_file():
        return
    if not (work / ".spago").is_dir() and (PYPURS_DIR / ".spago").is_dir():
        shutil.copytree(PYPURS_DIR / ".spago", work / ".spago", symlinks=False)
    env = os.environ.copy()
    env["PATH"] = env.get("PATH", "") + os.pathsep + str(PYPURS_DIR / "node_modules/.bin")
    spago_exe = shutil.which("spago") or str(SPAGO_BIN)
    subprocess.run([spago_exe, "fetch"], cwd=work, env=env, check=True, stdout=subprocess.DEVNULL, stderr=subprocess.PIPE)


def build_extra_packages_yaml(exclude: str = "") -> str:
    manifest = json.loads((PYPURS_DIR / "tools/libs/libraries-manifest.json").read_text())
    lines = []
    for pkg in manifest["packages"]:
        name = pkg["name"]
        if name == exclude:
            continue
        lines.append(f"    {name}:\n      path: {json.dumps(str((PYPURS_ROOT / f'pypurs-{name}').resolve()))}")
    return "\n".join(lines)


def prepare_project(spec: dict, work: Path) -> None:
    kind = spec["kind"]
    if kind == "b8x":
        src = HTDOCS / "b8x"
        work.mkdir(parents=True, exist_ok=True)
        for d in ["src", "test"]:
            shutil.copytree(src / d, work / d, symlinks=True)
        for f in ["spago.yaml", "spago.lock"]:
            p = src / f
            if p.exists():
                shutil.copy2(p.resolve(), work / f)
        for cached in [Path("/tmp/pypurs-b8x-smoke/.spago"), Path("/tmp/purjs-b8x-smoke/.spago")]:
            if cached.is_dir():
                shutil.copytree(cached, work / ".spago", symlinks=False)
                break
        copy_spago_if_needed(work)
    elif kind == "example":
        src = PYPURS_DIR / spec["rel"]
        shutil.copytree(src, work, symlinks=True, ignore=shutil.ignore_patterns("output", ".spago", ".pypurs-cache", ".mu-cache"))
        yaml_p = work / "spago.yaml"
        text = yaml_p.read_text()
        text = re.sub(
            r'(?m)^(\s*path:\s*)(?:"([^"\n]+)"|\'([^\'\n]+)\'|([^\s#\n]+))',
            lambda m: m.group(1) + json.dumps(str((src / (m.group(2) or m.group(3) or m.group(4))).resolve())),
            text,
        )
        yaml_p.write_text(text)
        copy_spago_if_needed(work)
    elif kind == "lib":
        pkg_name = spec["pkg"]
        src = PYPURS_ROOT / f"pypurs-{pkg_name}"
        work.mkdir(parents=True, exist_ok=True)
        shutil.copytree(src / "src", work / "src")
        shutil.copytree(src / "test", work / "test")
        raw_yaml = (src / "spago.yaml").read_text()
        out_lines = []
        skipping = False
        for line in raw_yaml.splitlines():
            if re.match(r"^workspace:", line):
                skipping = True
                continue
            if skipping and re.match(r"^[a-zA-Z0-9_-]+:", line):
                skipping = False
            if not skipping:
                out_lines.append(line)
        pkg_section = "\n".join(out_lines).strip()
        extra = build_extra_packages_yaml(exclude=pkg_name)
        (work / "spago.yaml").write_text(
            f"{pkg_section}\n\nworkspace:\n  packageSet:\n    registry: 77.10.1\n  extraPackages:\n{extra}\n"
        )
        copy_spago_if_needed(work)
    elif kind == "polypurs_core":
        sys.path.insert(0, str(ROOT / "bin/benchmark"))
        from status_suite import all_cases, copy_suite_sources, generate_suite_module, suite_config
        work.mkdir(parents=True, exist_ok=True)
        copy_suite_sources(work / "src", source_root=ROOT / "src", suffixes={".purs", ".py"})
        (work / "src/AppWip.purs").write_text(generate_suite_module(all_cases(), module_name="AppWip", mode="pure"))
        base = ROOT / "run/bak/pypurs"
        yaml_text = (base / "spago.pypurs.yaml").read_text().replace("../pypurs/", f"{PYPURS_ROOT.resolve()}/")
        (work / "spago.yaml").write_text(suite_config(yaml_text))
        if (base / "spago.lock").is_file():
            shutil.copyfile(base / "spago.lock", work / "spago.lock")
        if (base / ".spago").is_dir():
            shutil.copytree(base / ".spago", work / ".spago", symlinks=False)
        copy_spago_if_needed(work)


PROJECTS = [
    {"name": "hello-world", "kind": "example", "rel": "examples/hello-world", "main": "Main", "test": False},
    {"name": "task-list-api", "kind": "example", "rel": "examples/task-list-api", "main": "Main", "test": False},
    {"name": "pypurs-arrays", "kind": "lib", "pkg": "arrays", "main": "Test.Main", "test": True},
    {"name": "pypurs-strings", "kind": "lib", "pkg": "strings", "main": "Test.Main", "test": True},
    {"name": "pypurs-ordered-collections", "kind": "lib", "pkg": "ordered-collections", "main": "Test.Main", "test": True},
    {"name": "pypurs-aff", "kind": "lib", "pkg": "aff", "main": "Test.Main", "test": True},
    {"name": "pypurs-spec", "kind": "lib", "pkg": "spec", "main": "Test.Main", "test": True},
    {"name": "pypurs-node-http", "kind": "lib", "pkg": "node-http", "main": "Test.Main", "test": True},
    {"name": "polypurs-core (150)", "kind": "polypurs_core", "main": "AppWip", "test": False},
    {"name": "b8x (Test.Main)", "kind": "b8x", "main": "Test.Main", "test": True},
]


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--rounds", type=int, default=3)
    parser.add_argument("--output", type=Path, default=ROOT / "var/benchmark/pypurs-compile-final.json")
    args = parser.parse_args()

    results = []
    with tempfile.TemporaryDirectory(prefix="polypurs-pypurs-compile-") as tmp:
        for spec in PROJECTS:
            work = Path(tmp) / spec["name"].replace(" ", "_").replace("(", "").replace(")", "")
            prepare_project(spec, work)
            runs = {"js": [], "native": [], "native-dev": []}
            modules = 0
            for r in range(args.rounds + 1):
                res = {}
                for host in ("js", "native", "native-dev"):
                    tot, wall, phases, mods, files = run_once(work, spec["main"], host, spago_test=spec["test"])
                    res[host] = {"total_ms": tot, "wall_ms": round(wall, 2), "phases": phases}
                    if mods:
                        modules = mods
                    if host == "js":
                        js_files = files
                    elif host == "native":
                        assert js_files == files, f"JS != Native output mismatch on {spec['name']}!"
                if r > 0:
                    for host in runs:
                        runs[host].append(res[host])
            row = {
                "name": spec["name"],
                "modules": modules,
                "js_ms": round(statistics.median(x["wall_ms"] for x in runs["js"]), 1),
                "native_ms": round(statistics.median(x["wall_ms"] for x in runs["native"]), 1),
                "native_dev_ms": round(statistics.median(x["wall_ms"] for x in runs["native-dev"]), 1),
                "runs": runs,
            }
            print(
                f"{row['name']:28s} ({modules:4d} mods) | JS={row['js_ms']:8.1f}ms | "
                f"Native={row['native_ms']:7.1f}ms ({row['native_ms']/row['js_ms']:.2f}x) | "
                f"Native --dev={row['native_dev_ms']:7.1f}ms ({row['native_dev_ms']/row['js_ms']:.2f}x)",
                flush=True,
            )
            results.append(row)

    archive = {
        "created_at_utc": datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
        "rounds": args.rounds,
        "pypurs_version": subprocess.check_output([str(PYPURS_NATIVE), "--version"], text=True).strip(),
        "projects": results,
    }
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(archive, indent=2) + "\n")
    print(f"Wrote {args.output}", flush=True)


if __name__ == "__main__":
    main()
