#!/usr/bin/env python3
"""Measure cold end-to-end compilation time for purjs across JS host (Node.js V8),
Rust native host (Release), and Rust native host (--dev).

Protocol matches polypurs bin/php/compile_bench.py:
  - Fresh output/, .purjs-cache, and .mu-cache on every run (--no-cache)
  - 1 warmup + 3 interleaved measured rounds (median reported)
  - Byte-for-byte JS == Native Release output identity verified on every project
"""
from __future__ import annotations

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
PURJS_DIR = HTDOCS / "purjs"
PURJS_NATIVE = PURJS_DIR / "bin/purjs-native"
PURJS_JS = PURJS_DIR / "bin/purjs.js"
BPURS_BIN = Path.home() / ".local/bin/bpurs"
SPAGO_BIN = PURJS_DIR / "node_modules/.bin/spago"
PBO_DIR = HTDOCS / "purescript-backend-optimizer-purjs"
MU_DIR = HTDOCS / "mu-purjs"

TOTAL_RE = re.compile(r"^\[purjs\] backend total: (\d+) ms$", re.M)
PHASE_RE = re.compile(r"^\[purjs\] ([a-zA-Z0-9 +_-]+): (\d+) ms$", re.M)
MU_RE = re.compile(r"^\[purjs\] mu: (\d+) compiled, \d+ cached \((\d+) total\)", re.M)


def clean_state(cwd: Path) -> None:
    for name in ["output", ".purjs-cache", ".mu-cache"]:
        target = cwd / name
        if target.exists():
            shutil.rmtree(target)


def hash_output(out_dir: Path) -> dict[str, str]:
    result = {}
    for p in sorted(out_dir.rglob("*")):
        if p.is_file():
            rel = p.relative_to(out_dir)
            if any(part in {".purjs-cache", ".mu-cache"} for part in rel.parts):
                continue
            result[str(rel)] = hashlib.sha256(p.read_bytes()).hexdigest()
    return result


def bpurs_closure_for_project(cwd: Path, main_mod: str, spago_test: bool) -> list[str]:
    """Collect the exact reachable .purs closure (matching purjs --main pruning) for bpurs."""
    modules = {}
    search_roots = []
    # Include extraPackages from spago.yaml if present
    spago_yaml = cwd / "spago.yaml"
    if spago_yaml.is_file():
        for m in re.finditer(r'(?m)^\s*path:\s*(?:"([^"\n]+)"|\'([^\'\n]+)\'|([^\s#\n]+))', spago_yaml.read_text()):
            raw = m.group(1) or m.group(2) or m.group(3)
            p = (cwd / raw).resolve()
            if (p / "src").is_dir():
                search_roots.append((p / "src", False))
    if (cwd / "src").is_dir():
        search_roots.append((cwd / "src", False))
    if spago_test and (cwd / "test").is_dir():
        search_roots.append((cwd / "test", False))
    if (cwd / ".spago/p").is_dir():
        search_roots.append((cwd / ".spago/p", True))
    for directory, require_src in search_roots:
        for path in sorted(directory.rglob("*.purs")):
            if require_src and "src" not in path.relative_to(directory).parts:
                continue
            try:
                source = path.read_text()
            except OSError:
                continue
            decl = re.search(r"(?m)^module\s+([A-Z][\w.]*)\b", source)
            if decl and decl[1] not in modules:
                modules[decl[1]] = path
    selected = {}
    pending = [main_mod]
    while pending:
        name = pending.pop()
        if name in selected or name == "Prim" or name.startswith("Prim."):
            continue
        if name not in modules:
            continue
        path = modules[name]
        selected[name] = path
        pending.extend(re.findall(r"(?m)^import\s+([A-Z][\w.]*)\b", path.read_text()))
        js_sib = path.with_suffix(".js")
        if js_sib.is_file():
            pending.extend(re.findall(r"""['"]\.\./([A-Z][\w.]*)/index\.js['"]""", js_sib.read_text()))
    return [str(path.resolve()) for _, path in sorted(selected.items())]


def run_once(cwd: Path, main_mod: str, host: str, spago_test: bool = False, bpurs_globs: Path | None = None) -> tuple[int, float, dict[str, int], int, dict[str, str]]:
    clean_state(cwd)
    spago_flag = "--spago-test" if spago_test else "--spago"
    if host == "js":
        cmd = ["node", "--stack-size=4096", str(PURJS_JS), spago_flag, "--no-cache", "--verbose", "--main", main_mod]
    elif host == "native":
        cmd = [str(PURJS_NATIVE), spago_flag, "--no-cache", "--verbose", "--main", main_mod]
    elif host == "native-dev":
        cmd = [str(PURJS_NATIVE), spago_flag, "--no-cache", "--verbose", "--dev", "--main", main_mod]
    elif host == "bpurs-release":
        cmd = [str(BPURS_BIN), "compile", "--release", "--no-cache", "-g", "js", "-o", "output", "--source-globs-file", str(bpurs_globs)]
    elif host == "bpurs-dev":
        cmd = [str(BPURS_BIN), "compile", "--dev", "--no-cache", "-g", "js", "-o", "output", "--source-globs-file", str(bpurs_globs)]
    else:
        raise ValueError(host)
    t0 = time.perf_counter()
    proc = subprocess.run(cmd, cwd=cwd, capture_output=True, text=True, timeout=300)
    wall_ms = (time.perf_counter() - t0) * 1000.0
    if proc.returncode != 0:
        raise RuntimeError(f"{host} failed in {cwd} ({proc.returncode}):\n{proc.stderr[-1500:]}\n{proc.stdout[-500:]}")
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
    if not (work / ".spago").is_dir() and (PURJS_DIR / ".spago").is_dir():
        shutil.copytree(PURJS_DIR / ".spago", work / ".spago", symlinks=False)
    env = os.environ.copy()
    env["PATH"] = str(PURJS_DIR / "node_modules/.bin") + os.pathsep + env.get("PATH", "")
    subprocess.run([str(SPAGO_BIN), "fetch"], cwd=work, env=env, check=True, stdout=subprocess.DEVNULL, stderr=subprocess.PIPE)


def prepare_project(spec: dict, work: Path) -> None:
    kind = spec["kind"]
    if kind == "copy":
        src = Path(spec["src"])
        if spec["name"] == "b8x":
            work.mkdir(parents=True, exist_ok=True)
            for d in ["src", "test"]:
                shutil.copytree(src / d, work / d, symlinks=True)
            for f in ["spago.yaml", "spago.lock"]:
                p = src / f
                if p.exists():
                    shutil.copy2(p.resolve(), work / f)
            for cached in [Path("/tmp/diag-purjs-b8x/.spago"), Path("/tmp/purjs-b8x-smoke/.spago")]:
                if cached.is_dir():
                    shutil.copytree(cached, work / ".spago", symlinks=False)
                    break
            copy_spago_if_needed(work)
            return
        shutil.copytree(
            src,
            work,
            symlinks=True,
            ignore=shutil.ignore_patterns(".git", "output", ".purjs-cache", ".mu-cache", "node_modules", ".purmeta", "bin", "rust-build", "var", "examples"),
        )
        # Rewrite relative extraPackages paths in spago.yaml to absolute paths
        spago_yaml = work / "spago.yaml"
        if spago_yaml.is_file():
            text = spago_yaml.read_text()
            text = re.sub(
                r'(?m)^(\s*path:\s*)(?:"([^"\n]+)"|\'([^\'\n]+)\'|([^\s#\n]+))',
                lambda m: m.group(1) + json.dumps(str((src / (m.group(2) or m.group(3) or m.group(4))).resolve())),
                text,
            )
            if "workspace:" not in text:
                text = text.rstrip() + "\nworkspace:\n  packageSet:\n    registry: 77.10.1\n"
            spago_yaml.write_text(text)
        if spec["name"] == "b8x":
            cached = Path("/tmp/purjs-b8x-smoke/.spago")
            if cached.is_dir() and not (work / ".spago").is_dir():
                shutil.copytree(cached, work / ".spago", symlinks=False)
        copy_spago_if_needed(work)
    elif kind == "json_diag":
        suite = spec["suite"]
        (work / f"src/Test/{suite}").mkdir(parents=True, exist_ok=True)
        for ext in [".purs", ".js"]:
            s = ROOT / f"src/core/Test/{suite}/{suite}{ext}"
            if s.is_file():
                shutil.copy2(s, work / f"src/Test/{suite}/{suite}{ext}")
        deps = [
            "argonaut-core", "argonaut-codecs", "arrays", "console", "effect", "either",
            "integers", "maybe", "ordered-collections", "partial", "prelude", "strings", "tuples",
        ]
        if suite == "JsonTypedAst":
            deps.append("backend-optimizer")
        yaml = "package:\n  name: json-diag\n  dependencies:\n" + "".join(f"    - {d}\n" for d in sorted(deps))
        yaml += "workspace:\n  packageSet:\n    registry: 77.10.1\n  extraPackages:\n"
        yaml += f"    argonaut-codecs:\n      path: {json.dumps(str(HTDOCS / 'gopurs/gopurs-argonaut-codecs'))}\n"
        if suite == "JsonTypedAst":
            yaml += f"    backend-optimizer:\n      path: {json.dumps(str(PBO_DIR))}\n"
        (work / "spago.yaml").write_text(yaml)
        copy_spago_if_needed(work)
    elif kind == "registry_suite":
        # Extract the exact 36-package Registry suite spago.yaml + Test.Main via Node (handles JS template escapes cleanly)
        src_script = (PURJS_DIR / "tools/test/run-library-tests.mjs").read_text()
        pkgs_m = re.search(r"const REGISTRY_PACKAGES = \[([^\]]+)\];", src_script, re.S)
        main_m = re.search(r"(const TEST_SUITE_SOURCE = `[\s\S]*?`;)\n\nfunction", src_script)
        assert pkgs_m and main_m, "Could not extract Registry suite sources"
        pkgs = re.findall(r"'([^']+)'", pkgs_m.group(1))
        main_src = subprocess.check_output(
            ["node", "-e", main_m.group(1) + "\nprocess.stdout.write(TEST_SUITE_SOURCE);"],
            text=True,
        )
        yaml = "package:\n  name: registry-suite\n  dependencies:\n" + "".join(f"    - {p}\n" for p in pkgs)
        yaml += "workspace:\n  packageSet:\n    registry: 77.10.1\n"
        (work / "src/Test").mkdir(parents=True, exist_ok=True)
        (work / "spago.yaml").write_text(yaml)
        (work / "src/Test/Main.purs").write_text(main_src)
        copy_spago_if_needed(work)
    else:
        raise ValueError(kind)


def measure_project(spec: dict, rounds: int) -> dict:
    with tempfile.TemporaryDirectory(prefix=f"purjs-cbench-{spec['slug']}-") as tmp:
        work = Path(tmp) / spec["slug"]
        prepare_project(spec, work)
        main_mod = spec["main"]
        spago_test = bool(spec.get("spago_test", False))

        # Warmup + byte-exact JS == Native Release identity verification
        _, _, _, modules, js_files = run_once(work, main_mod, "js", spago_test)
        _, _, _, _, native_files = run_once(work, main_mod, "native", spago_test)
        if js_files != native_files:
            diff_keys = sorted(set(js_files) ^ set(native_files))
            changed = sorted(k for k in set(js_files) & set(native_files) if js_files[k] != native_files[k])
            raise RuntimeError(f"{spec['name']}: JS vs Native output mismatch: diff={diff_keys[:5]}, changed={changed[:5]}")
        run_once(work, main_mod, "native-dev", spago_test)

        # Check bpurs compatibility on this project
        bpurs_globs = work / ".bpurs-sources.txt"
        bpurs_sources = bpurs_closure_for_project(work, main_mod, spago_test)
        bpurs_globs.write_text("\n".join(bpurs_sources) + "\n")
        bpurs_error = None
        active_hosts = ["js", "native", "native-dev"]
        if BPURS_BIN.is_file():
            try:
                run_once(work, main_mod, "bpurs-release", spago_test, bpurs_globs)
                run_once(work, main_mod, "bpurs-dev", spago_test, bpurs_globs)
                active_hosts.extend(["bpurs-release", "bpurs-dev"])
            except Exception as exc:
                bpurs_error = str(exc).splitlines()[:6]
                print(f"  [bpurs skipped on {spec['name']}]: {' | '.join(bpurs_error[:2])}", flush=True)

        samples = {h: [] for h in active_hosts}
        walls = {h: [] for h in active_hosts}
        phase_runs = {h: [] for h in active_hosts}
        for r in range(rounds):
            order = active_hosts[r % len(active_hosts):] + active_hosts[:r % len(active_hosts)]
            for host in order:
                ms, wall, phases, _, _ = run_once(work, main_mod, host, spago_test, bpurs_globs)
                samples[host].append(ms)
                walls[host].append(wall)
                phase_runs[host].append(phases)

        summary = {}
        for host in active_hosts:
            summary[host] = {
                "samples_ms": samples[host],
                "median_ms": float(statistics.median(samples[host])),
                "wall_samples_ms": [round(w, 1) for w in walls[host]],
                "wall_median_ms": round(float(statistics.median(walls[host])), 1),
                "min_ms": min(samples[host]),
                "max_ms": max(samples[host]),
                "phases_median_ms": {
                    k: float(statistics.median(p[k] for p in phase_runs[host] if k in p))
                    for k in phase_runs[host][0]
                },
            }
        bp_str = (
            f" | bpurs-rel={summary['bpurs-release']['wall_median_ms']:6.0f}ms | bpurs-dev={summary['bpurs-dev']['wall_median_ms']:6.0f}ms"
            if "bpurs-release" in summary
            else " | bpurs=FAIL"
        )
        print(
            f"{spec['name']:30s} ({modules:4d} mods, {len(js_files):4d} files exact): "
            f"JS={summary['js']['wall_median_ms']:7.0f}ms | "
            f"Native={summary['native']['wall_median_ms']:6.0f}ms ({summary['native']['wall_median_ms']/summary['js']['wall_median_ms']:.2f}x) | "
            f"Dev={summary['native-dev']['wall_median_ms']:6.0f}ms ({summary['native-dev']['wall_median_ms']/summary['js']['wall_median_ms']:.2f}x){bp_str}",
            flush=True,
        )
        return {
            "name": spec["name"],
            "url": spec["url"],
            "main": main_mod,
            "modules": modules,
            "bpurs_modules": len(bpurs_sources),
            "bpurs_error": bpurs_error,
            "identical_files": len(js_files),
            "hosts": summary,
        }


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--rounds", type=int, default=3)
    parser.add_argument("--only", default="", help="Comma-separated project slugs to run")
    parser.add_argument("--output", type=Path, default=ROOT / "var/benchmark/purjs-compile-final.json")
    args = parser.parse_args()

    # Ensure polypurs AppWip and Extended build dirs exist
    ptr_wip = ROOT / "run/bak/purjs/output-runs/latest-pure-wip-included.json"
    if not ptr_wip.is_file():
        subprocess.run([sys.executable, "-B", str(ROOT / "bin/purjs/driver.py"), "--wip-included", "--build-only"], check=True)
    app_wip_dir = Path(json.loads(ptr_wip.read_text())["artifact"]).resolve()

    ptr_x = ROOT / "run/bak/purjs/output-runs/latest-x.json"
    if not ptr_x.is_file():
        subprocess.run([sys.executable, "-B", str(ROOT / "bin/purjs/driver.py"), "--x", "--build-only"], check=True)
    app_x_dir = Path(json.loads(ptr_x.read_text())["artifact"]).resolve()

    projects = [
        {"name": "b8x", "slug": "b8x", "url": "https://github.com/0x000000000000000000001/b8x.pub", "kind": "copy", "src": str(HTDOCS / "b8x"), "main": "Test.Main", "spago_test": True},
        {"name": "purjs (self-hosted)", "slug": "purjs", "url": "https://github.com/0x000000000000000000001/purjs", "kind": "copy", "src": str(PURJS_DIR), "main": "Main", "spago_test": False},
        {"name": "polypurs AppWip (148)", "slug": "appwip", "url": "https://github.com/0x000000000000000000001/polypurs", "kind": "copy", "src": str(app_wip_dir), "main": "AppWip", "spago_test": False},
        {"name": "polypurs Extended (5)", "slug": "appx", "url": "https://github.com/0x000000000000000000001/polypurs", "kind": "copy", "src": str(app_x_dir), "main": "AppX", "spago_test": False},
        {"name": "polypurs JsonTypedAst", "slug": "jsontypedast", "url": "https://github.com/0x000000000000000000001/polypurs", "kind": "json_diag", "suite": "JsonTypedAst", "main": "Test.JsonTypedAst"},
        {"name": "polypurs JsonDecoding", "slug": "jsondecoding", "url": "https://github.com/0x000000000000000000001/polypurs", "kind": "json_diag", "suite": "JsonDecoding", "main": "Test.JsonDecoding"},
        {"name": "Registry 36-pkg suite", "slug": "registry36", "url": "https://github.com/0x000000000000000000001/purjs", "kind": "registry_suite", "main": "Test.Main"},
        {"name": "task-list-api", "slug": "tasklistapi", "url": "https://github.com/0x000000000000000000001/purjs/tree/main/examples/task-list-api", "kind": "copy", "src": str(PURJS_DIR / "examples/task-list-api"), "main": "Main", "spago_test": False},
    ]

    if args.only:
        want = set(args.only.split(","))
        projects = [p for p in projects if p["slug"] in want]
    results = [measure_project(spec, args.rounds) for spec in projects]
    archive = {
        "created_at_utc": datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
        "rounds": args.rounds,
        "protocol": "Cold end-to-end (mu frontend + PBO + JS codegen + emit), fresh output/.purjs-cache/.mu-cache per run, 1 warmup + interleaved rounds, byte-exact JS == Native Release verified per project.",
        "purjs_version": subprocess.check_output([str(PURJS_NATIVE), "--version"], text=True).strip(),
        "node_version": subprocess.check_output(["node", "--version"], text=True).strip(),
        "results": results,
    }
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(archive, indent=2) + "\n")
    print(f"Wrote {args.output}", flush=True)


if __name__ == "__main__":
    main()
