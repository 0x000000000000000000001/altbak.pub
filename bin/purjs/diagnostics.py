#!/usr/bin/env python3
"""Measure the 3 separate JS diagnostics (Array Indexing, JSON to Typed AST, JSON Decoding)
for purjs and purescript-iris using the exact polypurs protocol (3 processes, frozen oracles)."""
from __future__ import annotations

import argparse
import gzip
import json
import os
from pathlib import Path
import re
import shutil
import statistics
import subprocess
import sys
import tempfile

sys.dont_write_bytecode = True
ROOT = Path(__file__).resolve().parents[2]
HTDOCS = ROOT.parent
PURJS_NATIVE = HTDOCS / "purjs/bin/purjs-native"
IRIS_BIN = HTDOCS / "purescript-iris/target/release/iris"
BPURS_BIN = Path.home() / ".local/bin/bpurs"
PBO_DIR = HTDOCS / "purescript-backend-optimizer-purjs"


def bpurs_sources_closure(work: Path, entry: str, extra_dirs: list[Path] | None = None) -> list[str]:
    modules = {}
    dirs = [*(extra_dirs or []), work / "src", work / ".spago/p"]
    for directory in dirs:
        if not directory.is_dir():
            continue
        for path in sorted(directory.rglob("*.purs")):
            if directory.name == "p" and "src" not in path.relative_to(directory).parts:
                continue
            source = path.read_text()
            decl = re.search(r"(?m)^module\s+([A-Z][\w.]*)\b", source)
            if not decl:
                continue
            name = decl[1]
            if name not in modules:
                modules[name] = path
    selected = {}
    pending = [entry]
    while pending:
        name = pending.pop()
        if name in selected or name == "Prim" or name.startswith("Prim."):
            continue
        if name not in modules:
            raise RuntimeError(f"Missing dependency {name} for bpurs")
        path = modules[name]
        selected[name] = path
        pending.extend(re.findall(r"(?m)^import\s+([A-Z][\w.]*)\b", path.read_text()))
        js_sib = path.with_suffix(".js")
        if js_sib.is_file():
            pending.extend(re.findall(r"""['"]\.\./([A-Z][\w.]*)/index\.js['"]""", js_sib.read_text()))
    return [str(path.resolve()) for _, path in sorted(selected.items())]


def env_with_spago():
    env = os.environ.copy()
    env["PATH"] = str(HTDOCS / "purjs/node_modules/.bin") + os.pathsep + env.get("PATH", "")
    return env


def copy_spago_cache(work: Path):
    for cand in [
        HTDOCS / "purjs/.spago",
        ROOT / "run/bak/js/.spago",
        HTDOCS / "polypurs/run/bak/js/spago",
    ]:
        if cand.is_dir():
            shutil.copytree(cand, work / ".spago", symlinks=False)
            return


def build_array_indexing(work: Path, compiler: str):
    (work / "src/Test/ArrayIndexing").mkdir(parents=True, exist_ok=True)
    shutil.copy2(ROOT / "src/core/Test/ArrayIndexing/ArrayIndexing.purs", work / "src/Test/ArrayIndexing/ArrayIndexing.purs")
    (work / "src/ArrayIndexingMain.purs").write_text(
        "module ArrayIndexingMain (main) where\n"
        "import Prelude (pure)\n"
        "import Effect (Effect)\n"
        "import Test.ArrayIndexing (BoxedArray, nativeReads, boxedReads)\n"
        "main :: Effect { nativeReads :: Array Int -> Int -> Int -> Int -> Int, boxedReads :: BoxedArray -> Int -> Int -> Int -> Int }\n"
        "main = pure { nativeReads, boxedReads }\n"
    )
    (work / "spago.yaml").write_text(
        "package:\n  name: array-idx-diag\n  dependencies:\n    - prelude\n    - effect\n    - arrays\n    - partial\n    - st\n    - unsafe-coerce\nworkspace:\n  packageSet:\n    registry: 77.10.1\n"
    )
    copy_spago_cache(work)
    env = env_with_spago()
    subprocess.run(["spago", "fetch"], cwd=work, env=env, check=True, stdout=subprocess.DEVNULL, stderr=subprocess.PIPE)
    if compiler == "purjs":
        subprocess.run([str(PURJS_NATIVE), "--main", "ArrayIndexingMain", "-q"], cwd=work, env=env, check=True)
    elif compiler == "bpurs":
        globs = work / "bpurs-sources.txt"
        globs.write_text("\n".join(bpurs_sources_closure(work, "ArrayIndexingMain")) + "\n")
        subprocess.run(
            [str(BPURS_BIN), "compile", "--release", "--no-cache", "-g", "js", "-o", "output", "--source-globs-file", str(globs)],
            cwd=work, env=env, check=True, stdout=subprocess.DEVNULL,
        )
        (work / "output/package.json").write_text('{"type":"module"}\n')
    else:
        subprocess.run([str(IRIS_BIN), "build", "--output", "output"], cwd=work, env=env, check=True, stdout=subprocess.DEVNULL)
    shutil.copy2(ROOT / "bin/benchmark/array-indexing/driver.mjs", work / "driver.mjs")


def array_oracle(size: int, count: int, seed: int) -> int:
    values = [(i * 17 + seed * 31) % 251 + 1 for i in range(size)]
    start = seed % size
    return sum(values) * (count // size) + sum(values[(start + i) % size] for i in range(count % size))


def measure_array_indexing(compiler: str) -> dict:
    accesses = 1 << 23
    batches = 10
    seeds = [5, 13, 29]
    with tempfile.TemporaryDirectory(prefix=f"diag-arr-{compiler}-") as tmp:
        work = Path(tmp)
        build_array_indexing(work, compiler)
        all_rows = []
        for seed in seeds:
            out = subprocess.check_output(
                ["node", "driver.mjs", str(accesses), str(batches), str(seed)], cwd=work, text=True
            )
            rows = [json.loads(line) for line in out.strip().splitlines() if line.strip()]
            assert len(rows) == 6, f"Expected 6 rows, got {len(rows)}"
            for r in rows:
                assert r["checksum"] == array_oracle(r["size"], accesses, seed), f"Checksum mismatch: {r}"
                assert len(r["ns_per_access"]) == batches
            all_rows.append({"seed": seed, "rows": rows})

        def mode_us(mode: str, size: int) -> float:
            minima_ns = [
                min(r["ns_per_access"])
                for proc in all_rows
                for r in proc["rows"]
                if r["representation"] == mode and r["size"] == size
            ]
            assert len(minima_ns) == 3
            return statistics.median(minima_ns) * accesses / 1000.0

        return {
            "compiler": compiler,
            "suite": "ArrayIndexing",
            "native_16384_us": mode_us("native", 16384),
            "boxed_16384_us": mode_us("boxed", 16384),
            "native_1024_us": mode_us("native", 1024),
            "boxed_1024_us": mode_us("boxed", 1024),
            "native_16_us": mode_us("native", 16),
            "boxed_16_us": mode_us("boxed", 16),
            "processes": all_rows,
        }


def build_json_diag(work: Path, compiler: str, suite: str) -> str:
    (work / f"src/Test/{suite}").mkdir(parents=True, exist_ok=True)
    for ext in [".purs", ".js"]:
        src = ROOT / f"src/core/Test/{suite}/{suite}{ext}"
        if src.is_file():
            shutil.copy2(src, work / f"src/Test/{suite}/{suite}{ext}")
    deps = [
        "argonaut-core", "argonaut-codecs", "arrays", "console", "effect", "either",
        "integers", "maybe", "ordered-collections", "partial", "prelude", "strings", "tuples",
    ]
    if suite == "JsonTypedAst":
        deps.append("backend-optimizer")
    yaml = "package:\n  name: json-diag\n  dependencies:\n"
    for d in sorted(deps):
        yaml += f"    - {d}\n"
    yaml += "workspace:\n  packageSet:\n    registry: 77.10.1\n  extraPackages:\n"
    yaml += f"    argonaut-codecs:\n      path: {json.dumps(str(HTDOCS / 'gopurs/gopurs-argonaut-codecs'))}\n"
    if suite == "JsonTypedAst":
        yaml += f"    backend-optimizer:\n      path: {json.dumps(str(PBO_DIR))}\n"
    (work / "spago.yaml").write_text(yaml)
    copy_spago_cache(work)
    env = env_with_spago()
    subprocess.run(["spago", "fetch"], cwd=work, env=env, check=True, stdout=subprocess.DEVNULL, stderr=subprocess.PIPE)
    if compiler == "purjs":
        subprocess.run([str(PURJS_NATIVE), "--main", f"Test.{suite}", "-q"], cwd=work, env=env, check=True)
        return f"./output/Test.{suite}/main.mjs"
    if compiler == "bpurs":
        extra = [HTDOCS / "gopurs/gopurs-argonaut-codecs/src"]
        if suite == "JsonTypedAst":
            extra.append(PBO_DIR / "src")
        globs = work / "bpurs-sources.txt"
        globs.write_text("\n".join(bpurs_sources_closure(work, f"Test.{suite}", extra)) + "\n")
        subprocess.run(
            [str(BPURS_BIN), "compile", "--release", "--no-cache", "-g", "js", "-o", "output", "--source-globs-file", str(globs)],
            cwd=work, env=env, check=True, stdout=subprocess.DEVNULL,
        )
        (work / "output/package.json").write_text('{"type":"module"}\n')
        (work / "run-entry.mjs").write_text(f'import {{ main }} from "./output/Test.{suite}/index.js";\nmain();\n')
        return "./run-entry.mjs"
    subprocess.run([str(IRIS_BIN), "build", "--output", "output"], cwd=work, env=env, check=True, stdout=subprocess.DEVNULL)
    (work / "run-entry.mjs").write_text(f'import {{ main }} from "./output/Test.{suite}/index.js";\nmain();\n')
    return "./run-entry.mjs"


def measure_json_diag(compiler: str, suite: str, processes: int = 3) -> dict:
    with tempfile.TemporaryDirectory(prefix=f"diag-{suite}-{compiler}-") as tmp:
        work = Path(tmp)
        entry = build_json_diag(work, compiler, suite)
        if suite == "JsonTypedAst":
            fix_dir = ROOT / "test/fixtures/json-typed-ast"
            corpus_bytes = gzip.decompress((fix_dir / "tast-corpus.json.gz").read_bytes())
        else:
            fix_dir = ROOT / "test/fixtures/json-decoding"
            corpus_bytes = (fix_dir / "corpus.json").read_bytes()
        oracle = json.loads((fix_dir / "expected.json").read_text())
        corpus_file = work / "corpus.json"
        corpus_file.write_bytes(corpus_bytes)

        runs = []
        for _ in range(processes):
            env = os.environ.copy()
            env["DIAG_CORPUS"] = str(corpus_file)
            out = subprocess.check_output(["node", "--stack-size=4096", entry], cwd=work, env=env, text=True)
            res = json.loads(out)
            assert res["modules"] == oracle["modules"], f"Wrong modules count in {suite}"
            assert res["fingerprints"] == oracle["fingerprints"], f"Fingerprint mismatch vs expected.json in {suite}"
            assert res["json_fingerprints"] == oracle["json_fingerprints"], f"JSON fingerprint mismatch vs expected.json in {suite}"
            runs.append(res)

        medians = {
            phase: statistics.median(run["phases"][phase]["time_us"] for run in runs)
            for phase in ["parse", "decode", "combined"]
        }
        return {
            "compiler": compiler,
            "suite": suite,
            **medians,
            "process_runs": [r["phases"] for r in runs],
        }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--compilers", default="purjs,iris")
    parser.add_argument("--output", type=Path)
    args = parser.parse_args()
    compilers = [c.strip() for c in args.compilers.split(",") if c.strip()]
    results = {}
    for comp in compilers:
        ai = measure_array_indexing(comp)
        jta = measure_json_diag(comp, "JsonTypedAst")
        jd = measure_json_diag(comp, "JsonDecoding")
        results[comp] = {
            "ArrayIndexing": ai,
            "JsonTypedAst": jta,
            "JsonDecoding": jd,
        }
        print(
            f"[{comp}] ArrayIndexing boxed={ai['boxed_16384_us']:.2f} us (native={ai['native_16384_us']:.2f} us) | "
            f"JsonTypedAst combined={jta['combined']:.2f} us | JsonDecoding combined={jd['combined']:.2f} us",
            flush=True,
        )
    if args.output:
        args.output.parent.mkdir(parents=True, exist_ok=True)
        args.output.write_text(json.dumps(results, indent=2) + "\n")
        print(f"Wrote {args.output}", flush=True)


if __name__ == "__main__":
    main()
