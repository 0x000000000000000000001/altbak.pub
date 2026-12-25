#!/usr/bin/env python3
"""Measure Frontend (PureScript -> CoreFn / TAST) compilation speed for mu (Rust) and bpurs,
plus the 4 Focus on b8x scenarios for standalone mu (TAST).

Protocol: 1 warmup + 3 measured rounds (median reported), fresh output/ per cold run,
warm cache preserved for incremental edits (entry literal, entry structural, shared utility).
"""
from __future__ import annotations

import argparse
from datetime import datetime, timezone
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
MU_BIN = HTDOCS / "mu-purust/bin/mu"
BPURS_BIN = Path.home() / ".local/bin/bpurs"
B8X_SRC = HTDOCS / "b8x"
PURJS_DIR = HTDOCS / "purjs"
SPAGO_BIN = PURJS_DIR / "node_modules/.bin/spago"

sys.path.insert(0, str(ROOT / "bin/benchmark"))
from status_suite import (
    all_cases,
    copy_suite_sources,
    filter_cases_for_mode,
    generate_suite_module,
    suite_config,
    suite_plan,
)


def collect_purs_files(roots: list[tuple[Path, bool]]) -> list[str]:
    seen_mods: set[str] = set()
    files: list[str] = []
    for directory, require_src in roots:
        if not directory.is_dir():
            continue
        for p in sorted(directory.rglob("*.purs")):
            if require_src and "src" not in p.relative_to(directory).parts:
                continue
            try:
                src = p.read_text()
            except OSError:
                continue
            m = re.search(r"(?m)^module\s+([A-Z][\w.]*)\b", src)
            if m and m.group(1) not in seen_mods:
                seen_mods.add(m.group(1))
                files.append(str(p.resolve()))
    return files


def source_closure(work: Path, entry: str) -> list[str]:
    modules: dict[str, Path] = {}
    for directory, require_src in [(work / "src", False), (work / ".spago/p", True)]:
        if not directory.is_dir():
            continue
        for path in sorted(directory.rglob("*.purs")):
            if require_src and "src" not in path.relative_to(directory).parts:
                continue
            source = path.read_text()
            decl = re.search(r"(?m)^module\s+([A-Z][\w.]*)\b", source)
            if decl and decl.group(1) not in modules:
                modules[decl.group(1)] = path
    selected: dict[str, Path] = {}
    pending = [entry]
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


def prepare_polypurs_workspace(work: Path, include_all: bool) -> list[str]:
    work.mkdir(parents=True, exist_ok=True)
    if include_all:
        plan = suite_plan("js", include_wip=True, mode="pure")
        cases = plan["cases"]
        entry = "AppAll"
    else:
        cases = filter_cases_for_mode(all_cases(), "scm", mode="ffi")
        cases = filter_cases_for_mode(cases, "scm", mode="pure")
        entry = "App"
    copy_suite_sources(work / "src", source_root=ROOT / "src", suffixes={".purs", ".js"})
    selected_src_mods = {c["module"] for c in cases} | {
        "Bench", "Bench.Control", "Bench.Pure", "Bench.Runner", entry,
    }
    for p in list((work / "src").rglob("*.purs")):
        if p.name.endswith("FFI.purs") or p.name.endswith("FFICheatcode.purs"):
            p.unlink()
            continue
        if not include_all:
            m = re.search(r"(?m)^module\s+([A-Z][\w.]*)\b", p.read_text())
            if m and m.group(1).startswith("Test.") and m.group(1) not in selected_src_mods:
                p.unlink()
    (work / "src" / f"{entry}.purs").write_text(
        generate_suite_module(cases, module_name=entry, mode="pure")
    )
    base = ROOT / "run/bak/js"
    shutil.copyfile(base / "spago.js.yaml", work / "spago.yaml")
    cfg = work / "spago.yaml"
    cfg.write_text(suite_config(cfg.read_text()))
    if (base / "spago.lock").is_file():
        shutil.copyfile(base / "spago.lock", work / "spago.lock")
    env = os.environ.copy()
    env["PATH"] = str(PURJS_DIR / "node_modules/.bin") + os.pathsep + env.get("PATH", "")
    subprocess.run([str(SPAGO_BIN), "fetch"], cwd=work, env=env, check=True, stdout=subprocess.DEVNULL, stderr=subprocess.PIPE)
    # Match spago build / Frontend table protocol: all .spago/p packages + workspace src/ (unpruned)
    return collect_purs_files([(work / "src", False), (work / ".spago/p", True)])


def prepare_b8x_workspace(work: Path) -> list[str]:
    work.mkdir(parents=True, exist_ok=True)
    for d in ["src", "test"]:
        shutil.copytree(B8X_SRC / d, work / d, symlinks=True)
    for f in ["spago.yaml", "spago.lock"]:
        p = B8X_SRC / f
        if p.exists():
            shutil.copy2(p.resolve(), work / f)
    cached_spago = next(
        (p for p in [Path("/tmp/diag-purjs-b8x/.spago"), B8X_SRC / ".spago"] if p.is_dir()),
        None,
    )
    if cached_spago is not None:
        shutil.copytree(cached_spago, work / ".spago", symlinks=False)
    else:
        env = os.environ.copy()
        env["PATH"] = str(PURJS_DIR / "node_modules/.bin") + os.pathsep + env.get("PATH", "")
        subprocess.run([str(SPAGO_BIN), "fetch"], cwd=work, env=env, check=True, stdout=subprocess.DEVNULL, stderr=subprocess.PIPE)
    return collect_purs_files([(work / "src", False), (work / "test", False), (work / ".spago/p", True)])


def clean_out(work: Path) -> None:
    for d in ["output", ".mu-cache", ".bpurs-cache"]:
        p = work / d
        if p.exists():
            shutil.rmtree(p)


def time_mu(work: Path, globs: list[str]) -> float:
    cmd = [str(MU_BIN), "purs", "compile", "-o", "output", *globs]
    t0 = time.perf_counter()
    proc = subprocess.run(cmd, cwd=work, capture_output=True, text=True, timeout=300)
    elapsed = time.perf_counter() - t0
    if proc.returncode != 0:
        raise RuntimeError(f"mu failed ({proc.returncode}):\n{proc.stderr[-1500:]}\n{proc.stdout[-500:]}")
    return elapsed


def time_bpurs_corefn(work: Path, globs_file: Path, no_cache: bool) -> float:
    cmd = [str(BPURS_BIN), "compile", "-g", "corefn", "-o", "output", "--source-globs-file", str(globs_file)]
    if no_cache:
        cmd.append("--no-cache")
    t0 = time.perf_counter()
    proc = subprocess.run(cmd, cwd=work, capture_output=True, text=True, timeout=300)
    elapsed = time.perf_counter() - t0
    if proc.returncode != 0:
        raise RuntimeError(f"bpurs failed ({proc.returncode}):\n{proc.stderr[-1500:]}\n{proc.stdout[-500:]}")
    return elapsed


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--rounds", type=int, default=3)
    parser.add_argument(
        "--output",
        type=Path,
        default=ROOT / "var/benchmark/frontend-mu-bpurs-p5.json",
    )
    args = parser.parse_args()

    # Warm up binary code-signing scans
    subprocess.run([str(MU_BIN), "--version"], capture_output=True)
    subprocess.run([str(BPURS_BIN), "--version"], capture_output=True)

    with tempfile.TemporaryDirectory(prefix="polypurs-fe-bench-") as tmp:
        tmp_path = Path(tmp)
        app_work = tmp_path / "app"
        appall_work = tmp_path / "appall"
        b8x_work = tmp_path / "b8x"

        app_files = prepare_polypurs_workspace(app_work, include_all=False)
        appall_files = prepare_polypurs_workspace(appall_work, include_all=True)
        b8x_files = prepare_b8x_workspace(b8x_work)

        app_globs = app_work / ".sources.txt"
        app_globs.write_text("\n".join(app_files) + "\n")
        appall_globs = appall_work / ".sources.txt"
        appall_globs.write_text("\n".join(appall_files) + "\n")
        b8x_globs = b8x_work / ".sources.txt"
        b8x_globs.write_text("\n".join(b8x_files) + "\n")

        print(f"Module counts: app={len(app_files)}, appall={len(appall_files)}, b8x={len(b8x_files)}", flush=True)

        # Check bpurs on b8x
        clean_out(b8x_work)
        bpurs_b8x_error = None
        try:
            time_bpurs_corefn(b8x_work, b8x_globs, no_cache=True)
        except RuntimeError as exc:
            non_empty = [ln.strip() for ln in str(exc).splitlines() if ln.strip()]
            bpurs_b8x_error = " | ".join(non_empty[-3:])
            print(f"[bpurs b8x corefn] FAILED as expected: {bpurs_b8x_error}", flush=True)

        # Measure mu (Rust) across all 6 scenarios (5 Frontend + b8x inc structural for Focus on b8x)
        main_file = b8x_work / "test/Main.purs"
        shared_file = b8x_work / "src/Util/Json/String.purs"
        orig_main = main_file.read_text()
        orig_shared = shared_file.read_text()
        assert "Aff crashed: " in orig_main
        assert "Unexpected string value" in orig_shared

        mu_rounds = []
        bpurs_rounds = []

        for r in range(args.rounds + 1):
            # 1. App cold
            clean_out(app_work)
            mu_app = time_mu(app_work, app_files)
            clean_out(app_work)
            bp_app = time_bpurs_corefn(app_work, app_globs, no_cache=True)

            # 2. AppAll cold
            clean_out(appall_work)
            mu_appall = time_mu(appall_work, appall_files)
            clean_out(appall_work)
            bp_appall = time_bpurs_corefn(appall_work, appall_globs, no_cache=True)

            # 3-6. b8x cold + inc entry literal + inc entry structural + inc shared utility (mu)
            main_file.write_text(orig_main)
            shared_file.write_text(orig_shared)
            clean_out(b8x_work)
            mu_b8x_cold = time_mu(b8x_work, b8x_files)

            main_file.write_text(orig_main.replace("Aff crashed: ", f"Aff crashed ({r}): ", 1))
            mu_b8x_lit = time_mu(b8x_work, b8x_files)

            main_file.write_text(orig_main + f"\nbenchMarker{r} :: Int\nbenchMarker{r} = {r}\n")
            mu_b8x_struct = time_mu(b8x_work, b8x_files)

            shared_file.write_text(
                orig_shared.replace("Unexpected string value", f"Unexpected string value ({r})", 1)
            )
            mu_b8x_shared = time_mu(b8x_work, b8x_files)

            main_file.write_text(orig_main)
            shared_file.write_text(orig_shared)

            tag = "warmup" if r == 0 else f"round-{r}"
            print(
                f"[{tag}] mu: app={mu_app:.3f}s appall={mu_appall:.3f}s b8x={mu_b8x_cold:.3f}s "
                f"lit={mu_b8x_lit:.3f}s struct={mu_b8x_struct:.3f}s shared={mu_b8x_shared:.3f}s | "
                f"bpurs: app={bp_app:.3f}s appall={bp_appall:.3f}s",
                flush=True,
            )
            if r > 0:
                mu_rounds.append({
                    "app_cold": round(mu_app, 4),
                    "appall_cold": round(mu_appall, 4),
                    "b8x_cold": round(mu_b8x_cold, 4),
                    "b8x_inc_entry_literal": round(mu_b8x_lit, 4),
                    "b8x_inc_entry_structural": round(mu_b8x_struct, 4),
                    "b8x_inc_shared": round(mu_b8x_shared, 4),
                })
                bpurs_rounds.append({
                    "app_cold": round(bp_app, 4),
                    "appall_cold": round(bp_appall, 4),
                })

    def med(rows: list[dict], key: str) -> float:
        return round(statistics.median(x[key] for x in rows), 4)

    mu_med = {
        k: med(mu_rounds, k)
        for k in ["app_cold", "appall_cold", "b8x_cold", "b8x_inc_entry_literal", "b8x_inc_entry_structural", "b8x_inc_shared"]
    }
    mu_med["frontend_total"] = round(
        mu_med["app_cold"] + mu_med["appall_cold"] + mu_med["b8x_cold"]
        + mu_med["b8x_inc_entry_literal"] + mu_med["b8x_inc_shared"],
        4,
    )
    mu_med["b8x_focus_total"] = round(
        mu_med["b8x_cold"] + mu_med["b8x_inc_entry_literal"]
        + mu_med["b8x_inc_entry_structural"] + mu_med["b8x_inc_shared"],
        4,
    )

    bp_med = {
        "app_cold": med(bpurs_rounds, "app_cold"),
        "appall_cold": med(bpurs_rounds, "appall_cold"),
    }
    bp_med["frontend_total_2of5"] = round(bp_med["app_cold"] + bp_med["appall_cold"], 4)

    out = {
        "created_at_utc": datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
        "rounds": args.rounds,
        "counts": {
            "app": len(app_files),
            "appall": len(appall_files),
            "b8x": len(b8x_files),
        },
        "mu_bin": str(MU_BIN),
        "bpurs_bin": str(BPURS_BIN),
        "bpurs_b8x_error": bpurs_b8x_error,
        "raw_rounds": {
            "mu_rust": mu_rounds,
            "bpurs": bpurs_rounds,
        },
        "medians": {
            "mu_rust": mu_med,
            "bpurs": bp_med,
        },
    }
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(out, indent=2) + "\n")
    print(f"Wrote {args.output}", flush=True)
    print("MU MEDIANS:", json.dumps(mu_med, indent=2), flush=True)
    print("BPURS MEDIANS:", json.dumps(bp_med, indent=2), flush=True)


if __name__ == "__main__":
    main()
