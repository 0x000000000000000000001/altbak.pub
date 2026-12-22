#!/usr/bin/env python3
"""Build sharpurs -> F# (adapted) -> Fable 5.17.2 (patched) -> Rust benchmarks.

Supports:
  - 143 in-process benchmarks (14 core + 129 library/macro) from sharpurs output
  - Array Indexing diagnostic (Test.ArrayIndexing)
  - JSON Decoding diagnostic (Test.JsonDecoding)
  - JSON to Typed AST diagnostic (Test.JsonTypedAst)

All compiler copies, adapted F# sources, generated Rust, and Cargo target dirs
live strictly inside the worktree build directory. Neither sharpurs, Fable,
nor ~/.nuget is ever modified.
"""
from __future__ import annotations

import argparse
from collections import defaultdict
from dataclasses import dataclass
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import time
import xml.etree.ElementTree as ET

from adapt_fsharp import adapt_typed_thunk_capture, transform as adapt_local_aliases


def mask_literals(source: str) -> str:
    """Hide comments, char literals, and string content, retaining line offsets."""
    result = list(source)
    i = 0
    n = len(source)
    while i < n:
        start = i
        if source.startswith("//", i):
            i = source.find("\n", i)
            if i < 0:
                i = n
        elif source.startswith("(*", i):
            depth = 1
            i += 2
            while i < n and depth:
                if source.startswith("(*", i):
                    depth += 1
                    i += 2
                elif source.startswith("*)", i):
                    depth -= 1
                    i += 2
                else:
                    i += 1
            if depth:
                raise ValueError("Unclosed F# comment")
        elif source.startswith('@"', i) or source[i] == '"':
            verbatim = source.startswith('@"', i)
            i += 2 if verbatim else 1
            while i < n:
                if verbatim and source.startswith('""', i):
                    i += 2
                elif source[i] == '"':
                    i += 1
                    break
                elif not verbatim and source[i] == "\\":
                    i += 2
                else:
                    i += 1
        elif source[i] == "'" and i + 2 < n:
            # Handle F# char literals ('"', '\'', '\\', '\n', '\uXXXX') without confusing type vars `'a`
            if source[i + 1] == "\\":
                end_q = source.find("'", i + 3)
                if end_q != -1 and end_q - i <= 8 and "\n" not in source[i:end_q]:
                    i = end_q + 1
                else:
                    i += 1
                    continue
            elif source[i + 2] == "'" and source[i + 1] != "\n":
                i += 3
            else:
                i += 1
                continue
        else:
            i += 1
            continue
        for j in range(start, min(i, n)):
            if source[j] != "\n":
                result[j] = " "
    return "".join(result)


def tokens(source: str) -> set[str]:
    return set(re.findall(r"\b[A-Za-z_]\w*(?:\.[A-Za-z_]\w*)*", mask_literals(source).replace("``", "")))

ASSETS_DIR = Path(__file__).resolve().parent
ROOT_DIR = ASSETS_DIR.parents[1]
DEFAULT_SHARPURS_MAIN = ROOT_DIR / "run/bak/sharp/fable146-work/output/Main"
DEFAULT_SHARPURS_BIN = Path("/Users/0x1/Documents/htdocs/sharpurs/sharpurs/bin/sharpurs")
SHARPURS_PKGS_DIR = Path("/Users/0x1/Documents/htdocs/sharpurs")
GOPURS_PKGS_DIR = Path("/Users/0x1/Documents/htdocs/gopurs")
PBO_PURUST_DIR = Path("/Users/0x1/Documents/htdocs/purescript-backend-optimizer-purust")
SPAGO_CACHE_146 = ROOT_DIR / "run/bak/sharp/fable146-work/.spago/p"
SPAGO_CACHE_JTA = ROOT_DIR / "run/bak/rust/modes/test-JsonTypedAst/builds/20261209T164513.216740Z-27577/.spago/p"
DEFAULT_BUILD_ROOT = ROOT_DIR / "run/bak/sharp/fable146-build"
DEFAULT_CARGO_TARGET = ROOT_DIR / "run/bak/sharp/fable146-target"
DEFAULT_DOTNET = Path("/Users/0x1/.dotnet10/dotnet")
DEFAULT_FABLE_PKG = Path("/Users/0x1/.nuget/packages/fable/5.17.2")
DEFAULT_FABLE_SRC = Path("/Users/0x1/Documents/htdocs/Fable")
CASES_PATH = ROOT_DIR / "bin/benchmark/cases.json"

REFERENCES = (
    "Fable.AST", "Fable.Transforms", "Rust.AST", "FSharp.Core",
    "FSharp.Compiler.Service", "Fable.Core",
)
NUGET_CONFIG = "<configuration><packageSources><clear/></packageSources></configuration>\n"

CORE_CASES = [
    ("AstTree", "AST Evaluation", 3, 7),
    ("Fib", "Fibonacci", 10, 55),
    ("ListOps", "List Processing", 900, 202950),
    ("TCO", "Tail Call Optimization", 100000, 100000),
    ("Records", "Deep Record Updates", 10000, 20000),
    ("Ackermann", "Ackermann", 3, 125),
    ("Church", "Church Numerals", 10, 100000),
    ("Primes", "Prime Sieve", 500, 21536),
    ("RBTree", "Red-Black Tree", 100000, 22),
    ("Polymorphism", "Polymorphism", 10000000, 10000000),
    ("StateMonad", "State Monad", 20, 1200),
    ("LazyEvaluation", "Lazy Evaluation", 1000, 1000000),
    ("ArrayOps", "Array Processing", 900, 202950),
    ("RowToList", "RowToList", 10000, 5),
]


def core_wrapper_fs(key: str, row_to_list_dict: str) -> str:
    wrappers = {
        "AstTree": """let runAstTree (n: int) : int =
    unbox<int> (sharpurs_apply Test_AstTree_eval (sharpurs_apply Test_AstTree_buildTree (box n)))""",
        "Fib": """let runFib (n: int) : int =
    unbox<int> (sharpurs_apply Test_Fib_fib (box n))""",
        "ListOps": """let runListOps (n: int) : int =
    unbox<int> (sharpurs_apply Test_ListOps_sumEvens (box n))""",
        "TCO": """let runTCO (n: int) : int =
    unbox<int> (sharpurs_apply (sharpurs_apply Test_TCO_deepTailRec (box n)) (box 0))""",
        "Records": """let runRecords (n: int) : int =
    let updated = sharpurs_apply (sharpurs_apply Test_Records_updateRec (box n)) Test_Records_initial
    let b = Map.find "b" (unbox<Map<string, obj>> updated)
    let d = Map.find "d" (unbox<Map<string, obj>> b)
    unbox<int> (Map.find "f" (unbox<Map<string, obj>> d))""",
        "Ackermann": """let runAckermann (n: int) : int =
    unbox<int> (sharpurs_apply (sharpurs_apply Test_Ackermann_ackermann (box n)) (box 4))""",
        "Church": """let runChurch (n: int) : int =
    unbox<int> (sharpurs_apply Test_Church_toInt (sharpurs_apply Test_Church_c100k (box n)))""",
        "Primes": """let runPrimes (n: int) : int =
    unbox<int> (sharpurs_apply Test_Primes_sumList (sharpurs_apply Test_Primes_sieve (sharpurs_apply (sharpurs_apply Test_Primes_range (box 2)) (box n))))""",
        "RBTree": """let runRBTree (n: int) : int =
    unbox<int> (sharpurs_apply Test_RBTree_depth (sharpurs_apply (sharpurs_apply Test_RBTree_buildTree (box n)) Test_RBTree_E))""",
        "Polymorphism": """let runPolymorphism (n: int) : int =
    unbox<int> (sharpurs_apply (sharpurs_apply (sharpurs_apply Test_Polymorphism_polyLoop Test_Polymorphism_intMonoidish) (box n)) (box 0))""",
        "StateMonad": """let runStateMonad (n: int) : int =
    unbox<int> (sharpurs_apply (sharpurs_apply Test_StateMonad_runManyTimes (box n)) (box 0))""",
        "LazyEvaluation": """let runLazyEvaluation (n: int) : int =
    unbox<int> (sharpurs_apply (sharpurs_apply Test_LazyEvaluation_runManyTimes (box n)) (box 0))""",
        "ArrayOps": """let runArrayOps (n: int) : int =
    unbox<int> (sharpurs_apply Test_ArrayOps_sumEvens (box n))""",
        "RowToList": f"""let runRowToList (_: int) : int =
    let record = box (Map.empty<string, obj> |> Map.add "a" (box 1) |> Map.add "b" (box "two") |> Map.add "c" (box true) |> Map.add "d" (box 4.0) |> Map.add "e" (box "five"))
    unbox<int> (sharpurs_apply (sharpurs_apply (sharpurs_apply Test_RowToList_keys Prim_undefined) {row_to_list_dict}) record)""",
    }
    return wrappers[key]


def sha256_file(path: Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(1024 * 1024), b""):
            h.update(chunk)
    return h.hexdigest()


def make_env(build_root: Path, dotnet: Path, cargo_target: Path) -> dict[str, str]:
    env = os.environ.copy()
    env.update({
        "DOTNET_CLI_HOME": str(build_root / "dotnet-home"),
        "DOTNET_ROOT": str(dotnet.parent),
        "DOTNET_SKIP_FIRST_TIME_EXPERIENCE": "1",
        "DOTNET_CLI_TELEMETRY_OPTOUT": "1",
        "DOTNET_NOLOGO": "1",
        "DOTNET_GENERATE_ASPNET_CERTIFICATE": "false",
        "CARGO_TARGET_DIR": str(cargo_target),
        "PATH": str(dotnet.parent) + os.pathsep + env.get("PATH", ""),
    })
    return env


def run_cmd(label: str, cmd: list[str | Path], cwd: Path, env: dict[str, str], log_path: Path | None = None, timeout: int = 600) -> None:
    argv = [str(c) for c in cmd]
    print(f"[{label}]", flush=True)
    t0 = time.monotonic()
    if log_path is not None:
        log_path.parent.mkdir(parents=True, exist_ok=True)
        with log_path.open("wb") as log:
            res = subprocess.run(argv, cwd=cwd, env=env, stdout=log, stderr=subprocess.STDOUT, timeout=timeout)
        elapsed = time.monotonic() - t0
        if res.returncode != 0:
            tail = log_path.read_text(errors="replace")[-6000:]
            raise RuntimeError(f"{label} failed ({res.returncode}) in {elapsed:.1f}s; log: {log_path}\n{tail}")
    else:
        res = subprocess.run(argv, cwd=cwd, env=env, timeout=timeout)
        elapsed = time.monotonic() - t0
        if res.returncode != 0:
            raise RuntimeError(f"{label} failed ({res.returncode}) in {elapsed:.1f}s")
    print(f"[{label}] ok ({elapsed:.1f}s)", flush=True)


def ensure_patched_fable(build_root: Path, dotnet: Path, fable_pkg: Path, fable_src: Path, env: dict[str, str]) -> Path:
    compiler_dir = build_root / "compiler"
    tools = compiler_dir / "package" / "tools" / "net10.0" / "any"
    stamp = compiler_dir / "patch.sha256"
    patch_file = ASSETS_DIR / "fable-rust-146.patch"
    wanted_hash = "v2-lock:" + sha256_file(patch_file) + ":" + sha256_file(fable_src / "src/Fable.Transforms/Rust/Fable2Rust.fs")
    if stamp.is_file() and stamp.read_text().strip() == wanted_hash and (tools / "Fable.Transforms.Rust.dll").is_file():
        return tools

    if compiler_dir.exists():
        shutil.rmtree(compiler_dir)
    compiler_dir.mkdir(parents=True)
    src_rust = fable_src / "src/Fable.Transforms/Rust"
    for name in ("RustPrinter.fs", "Fable2Rust.fs"):
        shutil.copy2(src_rust / name, compiler_dir / name)
    # Serialize RustPrinter.print_crate and Fable2Rust.transformFile to avoid shared static Rust.AST state races across threads
    rp = compiler_dir / "RustPrinter.fs"
    rp_txt = rp.read_text()
    rp_txt = rp_txt.replace(
        "let str = print_crate (sm, krate, filename, input, ann, is_expanded, edition)",
        "let str = lock (typeof<SourceMap>) (fun () -> print_crate (sm, krate, filename, input, ann, is_expanded, edition))",
        1,
    )
    rp.write_text(rp_txt)
    shutil.copytree(fable_pkg / "tools/net10.0/any", tools)
    shutil.copytree(fable_pkg / "fable-library-rust", compiler_dir / "package/fable-library-rust")
    (compiler_dir / "NuGet.Config").write_text(NUGET_CONFIG)

    run_cmd("fable-patch", ["patch", "--batch", "--forward", "-p4", "-i", patch_file], compiler_dir, env, build_root / "logs/fable-patch.log", 30)

    f2r = compiler_dir / "Fable2Rust.fs"
    f2r_txt = f2r.read_text()
    old_tf = "    let transformFile (com: Fable.Compiler) (file: Fable.File) =\n"
    if old_tf not in f2r_txt:
        raise RuntimeError("Could not locate transformFile in Fable2Rust.fs")
    f2r_txt = f2r_txt.replace(
        old_tf,
        "    let private transformFileImpl (com: Fable.Compiler) (file: Fable.File) =\n",
        1,
    ) + "\n    let transformFile (com: Fable.Compiler) (file: Fable.File) =\n        lock (typeof<Fable.Transforms.Rust.AST.State.SourceMap>) (fun () -> transformFileImpl com file)\n"
    f2r.write_text(f2r_txt)

    project = ET.Element("Project", Sdk="Microsoft.NET.Sdk")
    pg = ET.SubElement(project, "PropertyGroup")
    for k, v in {
        "TargetFramework": "net10.0",
        "AssemblyName": "Fable.Transforms.Rust",
        "DisableImplicitFSharpCoreReference": "true",
        "EnableDefaultCompileItems": "false",
        "OtherFlags": "--nowarn:3536",
    }.items():
        ET.SubElement(pg, k).text = v
    ig = ET.SubElement(project, "ItemGroup")
    for s in ("RustPrinter.fs", "Fable2Rust.fs"):
        ET.SubElement(ig, "Compile", Include=s)
    rg = ET.SubElement(project, "ItemGroup")
    for r in REFERENCES:
        ref = ET.SubElement(rg, "Reference", Include=r)
        ET.SubElement(ref, "HintPath").text = str(tools / f"{r}.dll")
    ET.indent(project)
    fsproj = compiler_dir / "Fable.Transforms.Rust.fsproj"
    ET.ElementTree(project).write(fsproj, encoding="unicode")

    run_cmd(
        "fable-build",
        [dotnet, "build", fsproj, "--nologo", "--configuration", "Release", "--output", compiler_dir / "bin", "--configfile", compiler_dir / "NuGet.Config"],
        compiler_dir,
        env,
        build_root / "logs/fable-build.log",
        180,
    )
    shutil.copy2(compiler_dir / "bin/Fable.Transforms.Rust.dll", tools / "Fable.Transforms.Rust.dll")
    stamp.write_text(wanted_hash + "\n")
    return tools


# ---------------------------------------------------------------------------
# Improved declaration-level extractor supporting leading-space `and` groups
# ---------------------------------------------------------------------------

@dataclass
class Block:
    path: Path
    start: int
    text: str
    names: list[str]
    scope: str | None = None


def declaration_names_146(body: str, indent: str) -> list[str]:
    names = []
    modifier = r"(?:(?:rec|private|internal|inline|mutable)\s+)*"
    masked = mask_literals(body)
    if indent == "":
        pat = r"^(?:(?:let|type)\s+|[ \t]*and\s+)" + modifier + r"(\w+|``[^`]+``|\(\|[^\n]+?\|\))"
    else:
        pat = r"^" + indent + r"(?:let|type|and)\s+" + modifier + r"(\w+|``[^`]+``|\(\|[^\n]+?\|\))"
    for m in re.finditer(pat, masked, re.M):
        name = m.group(1).replace("``", "")
        if name.startswith("(|"):
            names.extend(part for part in name[2:-2].split("|") if part != "_")
        else:
            names.append(name)
    if re.search(r"^\s*type\s+", masked, re.M) or "[<AbstractClass" in body[:80]:
        names.extend(re.findall(r"^\s*\|\s*(\w+)", masked, re.M))
    if not names:
        raise ValueError("Cannot identify declaration: " + body[:120])
    return names


def starts_146(source: str, indent: str) -> list[int]:
    pattern = r"^" + indent + r"(?:let\s|type\s|module\s+\w+\s*=)"
    positions = []
    masked = mask_literals(source)
    for match in re.finditer(pattern, masked, re.M):
        start = match.start()
        while start > 0:
            previous_end = start - 1
            previous_start = source.rfind("\n", 0, previous_end) + 1
            previous = source[previous_start:previous_end]
            if previous.startswith(indent + "[<") and previous.rstrip().endswith(">]"):
                start = previous_start
            else:
                break
        positions.append(start)
    return positions


class Extractor146:
    def __init__(self, source: Path):
        self.source = source
        self.blocks: list[Block] = []
        self.symbols: dict[str, list[int]] = defaultdict(list)
        self.headers: dict[str, str] = {}
        self.module_headers: dict[tuple[str, str], str] = {}
        self.order = [n.attrib["Include"] for n in ET.parse(source / "Program.fsproj").getroot().iter("Compile")]
        for filename in self.order:
            path = source / filename
            if path.suffix != ".fs" or not path.is_file():
                continue
            text = path.read_text()
            bounds = starts_146(text, "")
            if not bounds:
                continue
            self.headers[filename] = text[:bounds[0]]
            bounds.append(len(text))
            for a, b in zip(bounds, bounds[1:]):
                body = text[a:b]
                module = re.match(r"module (\w+)\s*=", body)
                if module:
                    scope = module.group(1)
                    members = starts_146(body, "    ")
                    if not members:
                        continue
                    self.module_headers[(filename, scope)] = body[:members[0]]
                    members.append(len(body))
                    for x, y in zip(members, members[1:]):
                        self.add(Block(path, a + x, body[x:y], declaration_names_146(body[x:y], "    "), scope))
                else:
                    self.add(Block(path, a, body, declaration_names_146(body, "")))

    def add(self, block: Block) -> None:
        index = len(self.blocks)
        self.blocks.append(block)
        for name in set(block.names):
            qualified = block.scope + "." + name if block.scope else name
            self.symbols[qualified].append(index)

    def resolve(self, body: str, scope: str | None = None) -> tuple[set[int], set[str]]:
        found, missing = set(), set()
        for token in tokens(body):
            scoped = scope + "." + token if scope else token
            name = scoped if scoped in self.symbols else token
            if name in self.symbols:
                found.update(self.symbols[name])
            elif re.match(r"^(?:Data|Control|Test|Type|Record|Prim|Effect|Unsafe|Partial|Bench|Foreign|PureScript)_", token):
                missing.add(token)
        return found, missing

    def closure(self, wrappers: str, extra_ignore_missing: set[str] | None = None) -> set[int]:
        stack, missing = self.resolve(wrappers)
        seen: set[int] = set()
        while stack:
            index = stack.pop()
            if index in seen:
                continue
            seen.add(index)
            block = self.blocks[index]
            dependencies, unknown = self.resolve(block.text, block.scope)
            missing.update(unknown)
            stack.update(dependencies - seen)
        if extra_ignore_missing:
            missing -= extra_ignore_missing
        if missing:
            raise ValueError("Unresolved generated references: " + ", ".join(sorted(missing)))
        return seen

    def emit(self, chosen: set[int], target: Path) -> list[str]:
        files = []
        for filename in self.order:
            selected = sorted((self.blocks[i] for i in chosen if self.blocks[i].path.name == filename), key=lambda b: b.start)
            if not selected:
                continue
            emitted = self.headers[filename]
            current_scope = None
            for block in selected:
                if block.scope and block.scope != current_scope:
                    emitted += self.module_headers[(filename, block.scope)]
                current_scope = block.scope
                emitted += block.text
            (target / filename).write_text(emitted)
            files.append(filename)
        return files


# ---------------------------------------------------------------------------
# Fable-Rust FFI adaptations (strictly boundary FFI modules + 4 C# FFI ports)
# ---------------------------------------------------------------------------

FFI_MODULE_OVERRIDES: dict[str, tuple[str, str]] = {
    "Bench.fs": (
        "Bench_FFI",
        """module Bench_FFI =
    let opaque (a: obj) : obj = box (fun (_: obj) -> a)
""",
    ),
    "Control.Bind.fs": (
        "Control_Bind_FFI",
        """module Control_Bind_FFI =
    let arrayBind =
        fun (xs: obj) -> fun (f: obj) ->
            let arr = unbox<obj[]> xs
            let result = ResizeArray<obj>()
            for x in arr do
                let res = unbox<obj[]> (sharpurs_apply f x)
                for y in res do
                    result.Add(y)
            box (result.ToArray())
""",
    ),
    "Effect.fs": (
        "Effect_FFI",
        """module Effect_FFI =
    let pureE = box (fun (a: obj) -> box (fun (_: obj) -> a))
    let bindE = box (fun (a: obj) -> box (fun (f: obj) -> box (fun (_: obj) ->
        let a_res = sharpurs_apply a unitObj
        let f_res = sharpurs_apply f a_res
        sharpurs_apply f_res unitObj
    )))
    let untilE = box (fun (f: obj) -> box (fun (_: obj) ->
        let mutable condition = false
        while not condition do
            condition <- unbox<bool> (sharpurs_apply f unitObj)
        unitObj
    ))
    let whileE = box (fun (f: obj) -> box (fun (a: obj) -> box (fun (_: obj) ->
        let mutable condition = unbox<bool> (sharpurs_apply f unitObj)
        while condition do
            sharpurs_apply a unitObj |> ignore
            condition <- unbox<bool> (sharpurs_apply f unitObj)
        unitObj
    )))
    let forE = box (fun (lo: obj) -> box (fun (hi: obj) -> box (fun (f: obj) -> box (fun (_: obj) ->
        let l = unbox<int> lo
        let h = unbox<int> hi
        for i = l to h - 1 do
            let step = sharpurs_apply f (box i)
            sharpurs_apply step unitObj |> ignore
        unitObj
    ))))
    let foreachE = box (fun (asObj: obj) -> box (fun (f: obj) -> box (fun (_: obj) ->
        let arr = unbox<obj[]> asObj
        for item in arr do
            let step = sharpurs_apply f item
            sharpurs_apply step unitObj |> ignore
        unitObj
    )))
""",
    ),
    "Control.Monad.ST.Internal.fs": (
        "Control_Monad_ST_Internal_FFI",
        """module Control_Monad_ST_Internal_FFI =
    let map_ =
        fun (f: obj) -> fun (a: obj) ->
            box (fun () -> sharpurs_apply f (sharpurs_apply a unitObj))
    let bind_ =
        fun (a: obj) -> fun (f: obj) ->
            box (fun () ->
                let res = sharpurs_apply f (sharpurs_apply a unitObj)
                sharpurs_apply res unitObj)
    let pure_ =
        fun (a: obj) -> box (fun () -> a)
    let run =
        fun (f: obj) -> sharpurs_apply f unitObj
    let ``while`` =
        fun (cond: obj) -> fun (a: obj) ->
            box (fun () ->
                while unbox<bool> (sharpurs_apply cond unitObj) do
                    sharpurs_apply a unitObj |> ignore
                unitObj)
    let ``for`` =
        fun (lo: obj) -> fun (hi: obj) -> fun (f: obj) ->
            box (fun () ->
                let l = unbox<int> lo
                let h = unbox<int> hi
                for i = l to h - 1 do
                    let step = sharpurs_apply f (box i)
                    sharpurs_apply step unitObj |> ignore
                unitObj)
    let foreach =
        fun (asObj: obj) -> fun (f: obj) ->
            box (fun () ->
                let arr = unbox<obj[]> asObj
                for item in arr do
                    let step = sharpurs_apply f item
                    sharpurs_apply step unitObj |> ignore
                unitObj)
    let ``new`` =
        fun (v: obj) -> box (fun () -> box { contents = v })
    let read =
        fun (r: obj) -> box (fun () -> (unbox<SharpursRef> r).contents)
    let modifyImpl =
        fun (f: obj) -> fun (r: obj) ->
            box (fun () ->
                let rRef = unbox<SharpursRef> r
                let res = unbox<Map<string, obj>> (sharpurs_apply f rRef.contents)
                rRef.contents <- Map.find "state" res
                Map.find "value" res)
    let write =
        fun (a: obj) -> fun (r: obj) ->
            box (fun () ->
                let rRef = unbox<SharpursRef> r
                rRef.contents <- a
                a)
""",
    ),
    "Effect.Ref.fs": (
        "Effect_Ref_FFI",
        """module Effect_Ref_FFI =
    let _new (s: obj) = fun (_: obj) -> box { contents = s }
    let newWithSelf (f: obj) =
        fun (_: obj) ->
            let r = { contents = undefined }
            let s = sharpurs_apply f (box r)
            r.contents <- s
            box r
    let read (r: obj) =
        fun (_: obj) -> (unbox<SharpursRef> r).contents
    let write (s: obj) (r: obj) =
        fun (_: obj) ->
            let rRef = unbox<SharpursRef> r
            rRef.contents <- s
            unitObj
    let modifyImpl (f: obj) (r: obj) =
        fun (_: obj) ->
            let rRef = unbox<SharpursRef> r
            let result = unbox<Map<string, obj>> (sharpurs_apply f rRef.contents)
            rRef.contents <- Map.find "state" result
            Map.find "value" result
""",
    ),
    "Effect.Exception.fs": (
        "Effect_Exception_FFI",
        """module Effect_Exception_FFI =
    let showErrorImpl =
        fun (errVal: obj) ->
            let err = unbox<System.Exception> errVal
            box ("Error: " + err.Message)
    let error =
        fun (msgVal: obj) ->
            let msg = unbox<string> msgVal
            box (System.Exception(msg))
    let errorWithCause =
        fun (msgVal: obj) -> fun (_causeVal: obj) ->
            let msg = unbox<string> msgVal
            box (System.Exception(msg))
    let errorWithName =
        fun (_nameVal: obj) -> fun (msgVal: obj) ->
            let msg = unbox<string> msgVal
            box (System.Exception(msg))
    let message =
        fun (eVal: obj) ->
            let e = unbox<System.Exception> eVal
            box e.Message
    let name =
        fun (_eVal: obj) -> box "Error"
    let stackImpl =
        fun (_just: obj) -> fun (nothing: obj) -> fun (_eVal: obj) -> nothing
    let throwException =
        fun (eVal: obj) ->
            fun (_dummy: obj) ->
                let e = unbox<System.Exception> eVal
                raise e
                unitObj
    let catchException =
        fun (cVal: obj) -> fun (tVal: obj) ->
            fun (_dummy: obj) ->
                try
                    sharpurs_apply tVal unitObj
                with ex ->
                    let c1 = sharpurs_apply cVal (box ex)
                    sharpurs_apply c1 unitObj
""",
    ),
    "Data.Array.fs": (
        "Data_Array_FFI",
        """module Data_Array_FFI =
    open System
    open System.Collections.Generic

    let rangeImpl =
        fun (startVal: obj) -> fun (endVal: obj) ->
            let start = unbox<int> startVal
            let endV = unbox<int> endVal
            let step = if start > endV then -1 else 1
            let size = (endV - start) * step + 1
            let result = Array.zeroCreate<obj> size
            let mutable i = start
            let mutable n = 0
            while i <> endV do
                result.[n] <- box i
                n <- n + 1
                i <- i + step
            result.[n] <- box i
            box result

    let replicateImpl =
        fun (countVal: obj) -> fun (value: obj) ->
            let count = unbox<int> countVal
            if count < 1 then box (Array.empty<obj>)
            else
                let result = Array.zeroCreate<obj> count
                for i = 0 to count - 1 do
                    result.[i] <- value
                box result

    let length =
        fun (xs: obj) ->
            let arr = unbox<obj[]> xs
            box arr.Length

    let unconsImpl =
        fun (empty: obj) -> fun (next: obj) -> fun (xs: obj) ->
            let arr = unbox<obj[]> xs
            if arr.Length = 0 then
                sharpurs_apply empty unitObj
            else
                let head = arr.[0]
                let tail = Array.zeroCreate<obj> (arr.Length - 1)
                Array.Copy(arr, 1, tail, 0, arr.Length - 1)
                sharpurs_apply (sharpurs_apply next head) (box tail)

    let indexImpl =
        fun (just: obj) -> fun (nothing: obj) -> fun (xs: obj) -> fun (iVal: obj) ->
            let arr = unbox<obj[]> xs
            let i = unbox<int> iVal
            if i < 0 || i >= arr.Length then nothing
            else sharpurs_apply just arr.[i]

    let _updateAt =
        fun (just: obj) -> fun (nothing: obj) -> fun (iVal: obj) -> fun (a: obj) -> fun (xs: obj) ->
            let arr = unbox<obj[]> xs
            let i = unbox<int> iVal
            if i < 0 || i >= arr.Length then nothing
            else
                let l1 = Array.zeroCreate<obj> arr.Length
                Array.Copy(arr, 0, l1, 0, arr.Length)
                l1.[i] <- a
                sharpurs_apply just (box l1)

    let _insertAt =
        fun (just: obj) -> fun (nothing: obj) -> fun (iVal: obj) -> fun (a: obj) -> fun (xs: obj) ->
            let arr = unbox<obj[]> xs
            let i = unbox<int> iVal
            if i < 0 || i > arr.Length then nothing
            else
                let l1 = Array.zeroCreate<obj> (arr.Length + 1)
                Array.Copy(arr, 0, l1, 0, i)
                l1.[i] <- a
                Array.Copy(arr, i, l1, i + 1, arr.Length - i)
                sharpurs_apply just (box l1)

    let _deleteAt =
        fun (just: obj) -> fun (nothing: obj) -> fun (iVal: obj) -> fun (xs: obj) ->
            let arr = unbox<obj[]> xs
            let i = unbox<int> iVal
            if i < 0 || i >= arr.Length then nothing
            else
                let l1 = Array.zeroCreate<obj> (arr.Length - 1)
                Array.Copy(arr, 0, l1, 0, i)
                Array.Copy(arr, i + 1, l1, i, arr.Length - i - 1)
                sharpurs_apply just (box l1)

    let reverse =
        fun (xs: obj) ->
            let arr = unbox<obj[]> xs
            let l1 = Array.zeroCreate<obj> arr.Length
            for i = 0 to arr.Length - 1 do
                l1.[i] <- arr.[arr.Length - 1 - i]
            box l1

    let concat =
        fun (xss: obj) ->
            let arrs = unbox<obj[]> xss
            let mutable totalLength = 0
            for xs in arrs do
                totalLength <- totalLength + (unbox<obj[]> xs).Length
            let result = Array.zeroCreate<obj> totalLength
            let mutable current = 0
            for xs in arrs do
                let xsArr = unbox<obj[]> xs
                Array.Copy(xsArr, 0, result, current, xsArr.Length)
                current <- current + xsArr.Length
            box result

    let filterImpl =
        fun (f: obj) -> fun (xs: obj) ->
            let arr = unbox<obj[]> xs
            let res = ResizeArray<obj>()
            for x in arr do
                if unbox<bool> (sharpurs_apply f x) then res.Add(x)
            box (res.ToArray())

    let sliceImpl =
        fun (sVal: obj) -> fun (eVal: obj) -> fun (lVal: obj) ->
            let mutable s = unbox<int> sVal
            let mutable e = unbox<int> eVal
            let l = unbox<obj[]> lVal
            if s < 0 then s <- l.Length + s
            if e < 0 then e <- l.Length + e
            if s < 0 then s <- 0
            if e > l.Length then e <- l.Length
            if s > e then s <- e
            let res = Array.zeroCreate<obj> (e - s)
            Array.Copy(l, s, res, 0, e - s)
            box res

    let zipWithImpl =
        fun (f: obj) -> fun (xs: obj) -> fun (ys: obj) ->
            let arrX = unbox<obj[]> xs
            let arrY = unbox<obj[]> ys
            let len = if arrX.Length < arrY.Length then arrX.Length else arrY.Length
            let result = Array.zeroCreate<obj> len
            for i = 0 to len - 1 do
                let step1 = sharpurs_apply f arrX.[i]
                result.[i] <- sharpurs_apply step1 arrY.[i]
            box result

    let unsafeIndexImpl =
        fun (xs: obj) -> fun (n: obj) ->
            let arr = unbox<obj[]> xs
            let i = unbox<int> n
            arr.[i]

    let sortByImpl =
        fun (compare: obj) -> fun (fromOrdering: obj) -> fun (xs: obj) ->
            let arr = unbox<obj[]> xs
            if arr.Length < 2 then box arr
            else
                let sorted =
                    Array.sortWith
                        (fun a b ->
                            let step1 = sharpurs_apply compare a
                            let ord = sharpurs_apply step1 b
                            unbox<int> (sharpurs_apply fromOrdering ord))
                        arr
                box sorted

    let scanrImpl =
        fun (f: obj) -> fun (b: obj) -> fun (xs: obj) ->
            let arr = unbox<obj[]> xs
            let outArr = Array.zeroCreate<obj> arr.Length
            let mutable acc = b
            for i = arr.Length - 1 downto 0 do
                let step1 = sharpurs_apply f arr.[i]
                acc <- sharpurs_apply step1 acc
                outArr.[i] <- acc
            box outArr

    let scanlImpl =
        fun (f: obj) -> fun (b: obj) -> fun (xs: obj) ->
            let arr = unbox<obj[]> xs
            let outArr = Array.zeroCreate<obj> arr.Length
            let mutable acc = b
            for i = 0 to arr.Length - 1 do
                let step1 = sharpurs_apply f acc
                acc <- sharpurs_apply step1 arr.[i]
                outArr.[i] <- acc
            box outArr

    let partitionImpl =
        fun (f: obj) -> fun (xs: obj) ->
            let arr = unbox<obj[]> xs
            let yes = ResizeArray<obj>()
            let no = ResizeArray<obj>()
            for x in arr do
                if unbox<bool> (sharpurs_apply f x) then yes.Add(x)
                else no.Add(x)
            let res = Map.empty<string, obj> |> Map.add "yes" (box (yes.ToArray())) |> Map.add "no" (box (no.ToArray()))
            box res

    type ConsList =
        | Cons of obj * ConsList
        | EmptyList

    let fromFoldableImpl =
        fun (foldr: obj) -> fun (xsVal: obj) ->
            let cons = fun (head: obj) -> box (fun (tail: obj) -> box (Cons(head, unbox<ConsList> tail)))
            let listObj = sharpurs_apply (sharpurs_apply (sharpurs_apply foldr (box cons)) (box EmptyList)) xsVal
            let list = unbox<ConsList> listObj
            let rec countElements (l: ConsList) (acc: int) =
                match l with
                | EmptyList -> acc
                | Cons(_, tail) -> countElements tail (acc + 1)
            let size = countElements list 0
            let result = Array.zeroCreate<obj> size
            let rec fillArray (l: ConsList) (i: int) =
                match l with
                | EmptyList -> ()
                | Cons(head, tail) ->
                    result.[i] <- head
                    fillArray tail (i + 1)
            fillArray list 0
            box result

    let findMapImpl =
        fun (nothing: obj) -> fun (isJust: obj) -> fun (f: obj) -> fun (xs: obj) ->
            let arr = unbox<obj[]> xs
            let mutable result = nothing
            let mutable found = false
            let mutable i = 0
            while i < arr.Length && not found do
                let res = sharpurs_apply f arr.[i]
                if unbox<bool> (sharpurs_apply isJust res) then
                    result <- res
                    found <- true
                i <- i + 1
            result

    let findLastIndexImpl =
        fun (just: obj) -> fun (nothing: obj) -> fun (f: obj) -> fun (xs: obj) ->
            let arr = unbox<obj[]> xs
            let mutable result = nothing
            let mutable found = false
            let mutable i = arr.Length - 1
            while i >= 0 && not found do
                if unbox<bool> (sharpurs_apply f arr.[i]) then
                    result <- sharpurs_apply just (box i)
                    found <- true
                i <- i - 1
            result

    let findIndexImpl =
        fun (just: obj) -> fun (nothing: obj) -> fun (f: obj) -> fun (xs: obj) ->
            let arr = unbox<obj[]> xs
            let mutable result = nothing
            let mutable found = false
            let mutable i = 0
            while i < arr.Length && not found do
                if unbox<bool> (sharpurs_apply f arr.[i]) then
                    result <- sharpurs_apply just (box i)
                    found <- true
                i <- i + 1
            result

    let anyImpl =
        fun (p: obj) -> fun (xs: obj) ->
            let arr = unbox<obj[]> xs
            let mutable result = false
            let mutable i = 0
            while i < arr.Length && not result do
                if unbox<bool> (sharpurs_apply p arr.[i]) then result <- true
                i <- i + 1
            box result

    let allImpl =
        fun (p: obj) -> fun (xs: obj) ->
            let arr = unbox<obj[]> xs
            let mutable result = true
            let mutable i = 0
            while i < arr.Length && result do
                if not (unbox<bool> (sharpurs_apply p arr.[i])) then result <- false
                i <- i + 1
            box result
""",
    ),
    "Data.Array.ST.fs": (
        "Data_Array_ST_FFI",
        """module Data_Array_ST_FFI =
    open System
    open System.Collections.Generic

    let ``new`` = box (fun () -> box (ResizeArray<obj>()))

    let peekImpl =
        fun (just: obj) -> fun (nothing: obj) -> fun (iVal: obj) -> fun (xs: obj) ->
            box (fun () ->
                let arr = unbox<ResizeArray<obj>> xs
                let i = unbox<int> iVal
                if i >= 0 && i < arr.Count then
                    sharpurs_apply just arr.[i]
                else
                    nothing)

    let pokeImpl =
        fun (iVal: obj) -> fun (a: obj) -> fun (xs: obj) ->
            box (fun () ->
                let arr = unbox<ResizeArray<obj>> xs
                let i = unbox<int> iVal
                let ret = i >= 0 && i < arr.Count
                if ret then arr.[i] <- a
                box ret)

    let lengthImpl =
        fun (xs: obj) ->
            box (fun () ->
                let arr = unbox<ResizeArray<obj>> xs
                box arr.Count)

    let popImpl =
        fun (just: obj) -> fun (nothing: obj) -> fun (xs: obj) ->
            box (fun () ->
                let arr = unbox<ResizeArray<obj>> xs
                if arr.Count > 0 then
                    let el = arr.[arr.Count - 1]
                    arr.RemoveAt(arr.Count - 1)
                    sharpurs_apply just el
                else
                    nothing)

    let pushAllImpl =
        fun (asVal: obj) -> fun (xs: obj) ->
            box (fun () ->
                let arr = unbox<ResizeArray<obj>> xs
                let as' = unbox<obj[]> asVal
                for item in as' do
                    arr.Add(item)
                box arr.Count)

    let shiftImpl =
        fun (just: obj) -> fun (nothing: obj) -> fun (xs: obj) ->
            box (fun () ->
                let arr = unbox<ResizeArray<obj>> xs
                if arr.Count > 0 then
                    let el = arr.[0]
                    arr.RemoveAt(0)
                    sharpurs_apply just el
                else
                    nothing)

    let unshiftAllImpl =
        fun (asVal: obj) -> fun (xs: obj) ->
            box (fun () ->
                let arr = unbox<ResizeArray<obj>> xs
                let as' = unbox<obj[]> asVal
                let prev = arr.ToArray()
                arr.Clear()
                for item in as' do arr.Add(item)
                for item in prev do arr.Add(item)
                box arr.Count)

    let spliceImpl =
        fun (iVal: obj) -> fun (howManyVal: obj) -> fun (bsVal: obj) -> fun (xs: obj) ->
            box (fun () ->
                let arr = unbox<ResizeArray<obj>> xs
                let requestedIndex = unbox<int> iVal
                let i = if requestedIndex < 0 then max 0 (arr.Count + requestedIndex) else min arr.Count requestedIndex
                let howMany = min (arr.Count - i) (max 0 (unbox<int> howManyVal))
                let bs = unbox<obj[]> bsVal
                let old = arr.ToArray()
                let removed = Array.zeroCreate<obj> howMany
                for k = 0 to howMany - 1 do
                    removed.[k] <- old.[i + k]
                arr.Clear()
                for k = 0 to i - 1 do arr.Add(old.[k])
                for item in bs do arr.Add(item)
                for k = i + howMany to old.Length - 1 do arr.Add(old.[k])
                box removed)

    let unsafeFreezeImpl =
        fun (xs: obj) ->
            box (fun () ->
                let arr = unbox<ResizeArray<obj>> xs
                box (arr.ToArray()))

    let unsafeThawImpl =
        fun (xs: obj) ->
            box (fun () ->
                let src = unbox<obj[]> xs
                let res = ResizeArray<obj>(src.Length)
                for item in src do res.Add(item)
                box res)

    let freezeImpl =
        fun (xs: obj) ->
            box (fun () ->
                let arr = unbox<ResizeArray<obj>> xs
                box (arr.ToArray()))

    let thawImpl =
        fun (xs: obj) ->
            box (fun () ->
                let src = unbox<obj[]> xs
                let res = ResizeArray<obj>(src.Length)
                for item in src do res.Add(item)
                box res)

    let cloneImpl =
        fun (xs: obj) ->
            box (fun () ->
                let arr = unbox<ResizeArray<obj>> xs
                let res = ResizeArray<obj>(arr.Count)
                for k = 0 to arr.Count - 1 do res.Add(arr.[k])
                box res)

    let sortByImpl =
        fun (compare: obj) -> fun (fromOrdering: obj) -> fun (xs: obj) ->
            box (fun () ->
                let arr = unbox<ResizeArray<obj>> xs
                if arr.Count < 2 then xs
                else
                    let sorted =
                        Array.sortWith
                            (fun a b ->
                                let step1 = sharpurs_apply compare a
                                let ord = sharpurs_apply step1 b
                                unbox<int> (sharpurs_apply fromOrdering ord))
                            (arr.ToArray())
                    arr.Clear()
                    for item in sorted do arr.Add(item)
                    xs)

    let toAssocArrayImpl =
        fun (xs: obj) ->
            box (fun () ->
                let arr = unbox<ResizeArray<obj>> xs
                let result = Array.zeroCreate<obj> arr.Count
                for i = 0 to arr.Count - 1 do
                    let map = Map.empty<string, obj> |> Map.add "value" arr.[i] |> Map.add "index" (box i)
                    result.[i] <- box map
                box result)

    let pushImpl =
        fun (a: obj) -> fun (xs: obj) ->
            box (fun () ->
                let arr = unbox<ResizeArray<obj>> xs
                arr.Add(a)
                box arr.Count)
""",
    ),
    "Data.Unfoldable.fs": (
        "Data_Unfoldable_FFI",
        """module Data_Unfoldable_FFI =
    let unfoldrArrayImpl =
        fun (isNothing: obj) -> fun (fromJust: obj) -> fun (fst: obj) -> fun (snd: obj) -> fun (f: obj) -> fun (b: obj) ->
            let result = ResizeArray<obj>()
            let mutable value = b
            let mutable looping = true
            while looping do
                let maybe = sharpurs_apply f value
                if unbox<bool> (sharpurs_apply isNothing maybe) then
                    looping <- false
                else
                    let tuple = sharpurs_apply fromJust maybe
                    result.Add(sharpurs_apply fst tuple)
                    value <- sharpurs_apply snd tuple
            box (result.ToArray())
""",
    ),
    "Data.Unfoldable1.fs": (
        "Data_Unfoldable1_FFI",
        """module Data_Unfoldable1_FFI =
    let unfoldr1ArrayImpl =
        fun (isNothing: obj) -> fun (fromJust: obj) -> fun (fst: obj) -> fun (snd: obj) -> fun (f: obj) -> fun (b: obj) ->
            let result = ResizeArray<obj>()
            let mutable value = b
            let mutable looping = true
            while looping do
                let tuple = sharpurs_apply f value
                result.Add(sharpurs_apply fst tuple)
                let maybe = sharpurs_apply snd tuple
                if unbox<bool> (sharpurs_apply isNothing maybe) then
                    looping <- false
                else
                    value <- sharpurs_apply fromJust maybe
            box (result.ToArray())
""",
    ),
    "Data.Int.fs": (
        "Data_Int_FFI",
        """module Data_Int_FFI =
    let fromNumberImpl =
        fun (just: obj) -> fun (nothing: obj) -> fun (nVal: obj) ->
            let n = unbox<float> nVal
            if not (System.Double.IsNaN n) && not (System.Double.IsInfinity n) && n >= -2147483648.0 && n <= 2147483647.0 && n = float (int n) then
                sharpurs_apply just (box (int n))
            else
                nothing

    let toNumber =
        fun (n: obj) -> box (float (unbox<int> n))

    let private parseIntRadix (s: string) (radix: int) : int option =
        let chars = s.ToCharArray()
        let len = chars.Length
        if len = 0 || radix < 2 || radix > 36 then None
        else
            let mutable i = 0
            let mutable neg = false
            if chars.[0] = '-' then
                neg <- true
                i <- 1
            elif chars.[0] = '+' then
                i <- 1
            if i >= len then None
            else
                let mutable acc = 0L
                let mutable ok = true
                let limit = if neg then 2147483648L else 2147483647L
                while i < len && ok do
                    let c = chars.[i]
                    let d =
                        if c >= '0' && c <= '9' then int c - int '0'
                        elif c >= 'a' && c <= 'z' then int c - int 'a' + 10
                        elif c >= 'A' && c <= 'Z' then int c - int 'A' + 10
                        else -1
                    if d < 0 || d >= radix then
                        ok <- false
                    else
                        acc <- acc * int64 radix + int64 d
                        if acc > limit then ok <- false
                    i <- i + 1
                if not ok then None
                else
                    let signed = if neg then -acc else acc
                    Some (int signed)

    let fromStringAsImpl =
        fun (just: obj) -> fun (nothing: obj) -> fun (radixVal: obj) ->
            let radix = unbox<int> radixVal
            box (fun (sVal: obj) ->
                let s = unbox<string> sVal
                match parseIntRadix s radix with
                | Some i -> sharpurs_apply just (box i)
                | None -> nothing)

    let toStringAs =
        fun (radixVal: obj) -> fun (iVal: obj) ->
            let radix = unbox<int> radixVal
            let i = unbox<int> iVal
            if radix = 10 then box (string i)
            elif radix = 2 || radix = 8 || radix = 16 then
                if i < 0 then box ("-" + System.Convert.ToString(-(int64 i), radix))
                else box (System.Convert.ToString(i, radix))
            else
                let alphabet = "0123456789abcdefghijklmnopqrstuvwxyz".ToCharArray()
                if i = 0 then box "0"
                else
                    let neg = i < 0
                    let mutable v = if neg then -(int64 i) else int64 i
                    let buf = ResizeArray<char>()
                    while v > 0L do
                        buf.Add(alphabet.[int (v % int64 radix)])
                        v <- v / int64 radix
                    if neg then buf.Add('-')
                    let arr = buf.ToArray()
                    Array.Reverse(arr)
                    box (new System.String(arr))

    let quot =
        fun (xVal: obj) -> fun (yVal: obj) -> box (unbox<int> xVal / unbox<int> yVal)

    let rem =
        fun (xVal: obj) -> fun (yVal: obj) -> box (unbox<int> xVal % unbox<int> yVal)

    let pow =
        fun (xVal: obj) -> fun (yVal: obj) ->
            box (int (System.Math.Pow(float (unbox<int> xVal), float (unbox<int> yVal))))
""",
    ),
    "Data.Number.fs": (
        "Data_Number_FFI",
        """module Data_Number_FFI =
    let nan = box System.Double.NaN
    let isNaN = fun (x: obj) -> box (System.Double.IsNaN(unbox<float> x))
    let infinity = box System.Double.PositiveInfinity
    let isFinite = fun (x: obj) -> box (not (System.Double.IsInfinity(unbox<float> x)) && not (System.Double.IsNaN(unbox<float> x)))

    let fromStringImpl =
        fun (strVal: obj) -> fun (isFiniteFn: obj) -> fun (just: obj) -> fun (nothing: obj) ->
            let str = unbox<string> strVal
            if System.String.IsNullOrWhiteSpace(str) then nothing
            else
                let mutable num = 0.0
                if System.Double.TryParse(str, &num) then
                    if unbox<bool> (sharpurs_apply isFiniteFn (box num)) then
                        sharpurs_apply just (box num)
                    else
                        nothing
                else
                    nothing

    let abs = fun (x: obj) -> box (System.Math.Abs(unbox<float> x))
    let acos = fun (x: obj) -> box (System.Math.Acos(unbox<float> x))
    let asin = fun (x: obj) -> box (System.Math.Asin(unbox<float> x))
    let atan = fun (x: obj) -> box (System.Math.Atan(unbox<float> x))
    let atan2 = fun (y: obj) -> fun (x: obj) -> box (System.Math.Atan2(unbox<float> y, unbox<float> x))
    let ceil = fun (x: obj) -> box (System.Math.Ceiling(unbox<float> x))
    let cos = fun (x: obj) -> box (System.Math.Cos(unbox<float> x))
    let exp = fun (x: obj) -> box (System.Math.Exp(unbox<float> x))
    let floor = fun (x: obj) -> box (System.Math.Floor(unbox<float> x))
    let log = fun (x: obj) -> box (System.Math.Log(unbox<float> x))
    let max = fun (n1: obj) -> fun (n2: obj) -> box (System.Math.Max(unbox<float> n1, unbox<float> n2))
    let min = fun (n1: obj) -> fun (n2: obj) -> box (System.Math.Min(unbox<float> n1, unbox<float> n2))
    let pow = fun (n: obj) -> fun (p: obj) -> box (System.Math.Pow(unbox<float> n, unbox<float> p))
    let remainder = fun (n: obj) -> fun (m: obj) -> box ((unbox<float> n) % (unbox<float> m))
    let round = fun (x: obj) -> box (System.Math.Round(unbox<float> x))
    let sign = fun (x: obj) -> box (float (System.Math.Sign(unbox<float> x)))
    let sin = fun (x: obj) -> box (System.Math.Sin(unbox<float> x))
    let sqrt = fun (x: obj) -> box (System.Math.Sqrt(unbox<float> x))
    let tan = fun (x: obj) -> box (System.Math.Tan(unbox<float> x))
    let trunc = fun (x: obj) -> box (System.Math.Truncate(unbox<float> x))
""",
    ),
    "Data.Show.fs": (
        "Data_Show_FFI",
        r"""module Data_Show_FFI =
    let showIntImpl (x: obj) : obj = box (string (unbox<int> x))

    let jsNumberToString (n: float) : string =
        if System.Double.IsNaN n then "NaN"
        elif System.Double.IsPositiveInfinity n then "Infinity"
        elif System.Double.IsNegativeInfinity n then "-Infinity"
        elif n = 0.0 then "0"
        else
            let r = string n
            let sign, body = if r.StartsWith("-") then "-", r.Substring(1) else "", r
            let idxE = body.IndexOfAny([| 'E'; 'e' |])
            let mantissa, expPart =
                if idxE >= 0 then body.Substring(0, idxE), body.Substring(idxE + 1)
                else body, "0"
            let e = System.Int32.Parse(expPart)
            let pointIdx =
                let idx = mantissa.IndexOf('.')
                if idx >= 0 then idx else mantissa.Length
            let allDigits = mantissa.Replace(".", "")
            let chars = allDigits.ToCharArray()
            let mutable firstNonZero = 0
            while firstNonZero < chars.Length && chars.[firstNonZero] = '0' do
                firstNonZero <- firstNonZero + 1
            let stripped =
                if firstNonZero >= chars.Length then ""
                else allDigits.Substring(firstNonZero).TrimEnd('0')
            let digits = if stripped = "" then "0" else stripped
            let k = digits.Length
            let nPos = (pointIdx - firstNonZero) + e
            let rendered =
                if k <= nPos && nPos <= 21 then
                    digits + String.replicate (nPos - k) "0"
                elif 0 < nPos && nPos <= 21 then
                    digits.Substring(0, nPos) + "." + digits.Substring(nPos)
                elif -6 < nPos && nPos <= 0 then
                    "0." + String.replicate (-nPos) "0" + digits
                else
                    let mant = if k = 1 then digits else digits.Substring(0, 1) + "." + digits.Substring(1)
                    let exp = nPos - 1
                    let expText = if exp >= 0 then "+" + string exp else string exp
                    mant + "e" + expText
            sign + rendered

    let showNumberImpl (x: obj) : obj =
        let str = jsNumberToString (unbox<float> x)
        if str = "NaN" || str = "Infinity" || str = "-Infinity" || str.Contains(".") || str.Contains("e") || str.Contains("E") then
            box str
        else
            box (str + ".0")

    let showCharImpl (x: obj) : obj =
        let c = unbox<char> x
        let code = int c
        let body =
            if code < 0x20 || code = 0x7F then
                match c with
                | '\a' -> "\\a"
                | '\b' -> "\\b"
                | '\f' -> "\\f"
                | '\n' -> "\\n"
                | '\r' -> "\\r"
                | '\t' -> "\\t"
                | '\v' -> "\\v"
                | _ -> "\\" + string code
            elif c = '\'' || c = '\\' then "\\" + string c
            else string c
        box ("'" + body + "'")

    let showStringImpl (x: obj) : obj =
        let s = unbox<string> x
        let chars = s.ToCharArray()
        let sb = System.Text.StringBuilder()
        sb.Append('"') |> ignore
        let mutable i = 0
        while i < chars.Length do
            let c = chars.[i]
            let code = int c
            if code < 0x20 || code = 0x7F || c = '"' || c = '\\' then
                match c with
                | '"' | '\\' -> sb.Append('\\').Append(c) |> ignore
                | '\a' -> sb.Append("\\a") |> ignore
                | '\b' -> sb.Append("\\b") |> ignore
                | '\f' -> sb.Append("\\f") |> ignore
                | '\n' -> sb.Append("\\n") |> ignore
                | '\r' -> sb.Append("\\r") |> ignore
                | '\t' -> sb.Append("\\t") |> ignore
                | '\v' -> sb.Append("\\v") |> ignore
                | _ ->
                    sb.Append('\\').Append(string code) |> ignore
                    let next = i + 1
                    if next < chars.Length && chars.[next] >= '0' && chars.[next] <= '9' then
                        sb.Append("\\&") |> ignore
            else
                sb.Append(c) |> ignore
            i <- i + 1
        sb.Append('"') |> ignore
        box (sb.ToString())

    let showArrayImpl (f: obj) (xs: obj) =
        let xs' = unbox<obj[]> xs
        let sb = System.Text.StringBuilder()
        sb.Append('[') |> ignore
        for i = 0 to xs'.Length - 1 do
            if i > 0 then sb.Append(',') |> ignore
            sb.Append(unbox<string> (sharpurs_apply f xs'.[i])) |> ignore
        sb.Append(']') |> ignore
        box (sb.ToString())
""",
    ),
    "Data.Show.Generic.fs": (
        "Data_Show_Generic_FFI",
        """module Data_Show_Generic_FFI =
    let intercalate (separator: obj) (values: obj) : obj =
        let parts = unbox<obj[]> values |> Array.map unbox<string>
        box (String.concat (unbox<string> separator) parts)
""",
    ),
    "Data.String.CodeUnits.fs": (
        "Data_String_CodeUnits_FFI",
        """module Data_String_CodeUnits_FFI =
    open System

    let private utf16Length (s: string) : int =
        let mutable count = 0
        String.iter (fun c -> count <- count + (if int c > 0xFFFF then 2 else 1)) s
        count

    let private utf16OffsetToCharIndex (chars: char[]) (targetCu: int) : int =
        let mutable cu = 0
        let mutable ci = 0
        while ci < chars.Length && cu < targetCu do
            cu <- cu + (if int chars.[ci] > 0xFFFF then 2 else 1)
            ci <- ci + 1
        ci

    let private charIndexToUtf16Offset (s: string) (charIdx: int) : int =
        let prefix = if charIdx <= 0 then "" else s.Substring(0, charIdx)
        utf16Length prefix

    let fromCharArray = fun (a: obj) ->
        let arr = unbox<obj[]> a
        let chars = Array.zeroCreate<char> arr.Length
        for i = 0 to arr.Length - 1 do
            chars.[i] <- unbox<char> arr.[i]
        box (new String(chars))

    let toCharArray = fun (str: obj) ->
        let chars = (unbox<string> str).ToCharArray()
        let arr = Array.zeroCreate<obj> chars.Length
        for i = 0 to chars.Length - 1 do
            arr.[i] <- box chars.[i]
        box arr

    let singleton = fun (c: obj) ->
        box (string (unbox<char> c))

    let _charAt = fun (just: obj) -> fun (nothing: obj) -> fun (idx: obj) -> fun (str: obj) ->
        let i = unbox<int> idx
        let s = unbox<string> str
        if i >= 0 && i < s.Length then
            sharpurs_apply just (box s.[i])
        else
            nothing

    let _toChar = fun (just: obj) -> fun (nothing: obj) -> fun (str: obj) ->
        let s = unbox<string> str
        if s.Length = 1 && int s.[0] <= 0xFFFF then
            sharpurs_apply just (box s.[0])
        else
            nothing

    let length = fun (str: obj) ->
        box (utf16Length (unbox<string> str))

    let countPrefix = fun (p: obj) -> fun (str: obj) ->
        let chars = (unbox<string> str).ToCharArray()
        let mutable i = 0
        let mutable cu = 0
        while i < chars.Length && unbox<bool> (sharpurs_apply p (box chars.[i])) do
            cu <- cu + (if int chars.[i] > 0xFFFF then 2 else 1)
            i <- i + 1
        box cu

    let _indexOf = fun (just: obj) -> fun (nothing: obj) -> fun (x: obj) -> fun (s: obj) ->
        let str = unbox<string> s
        let sub = unbox<string> x
        let idx = str.IndexOf(sub)
        if idx = -1 then nothing
        else sharpurs_apply just (box (charIndexToUtf16Offset str idx))

    let _indexOfStartingAt = fun (just: obj) -> fun (nothing: obj) -> fun (x: obj) -> fun (startIdx: obj) -> fun (str: obj) ->
        let s = unbox<string> str
        let sub = unbox<string> x
        let start = unbox<int> startIdx
        let cuLen = utf16Length s
        if start < 0 || start > cuLen then nothing
        else
            let startChar =
                if cuLen = s.Length then start
                else utf16OffsetToCharIndex (s.ToCharArray()) start
            let idx = s.IndexOf(sub, startChar)
            if idx = -1 then nothing
            else sharpurs_apply just (box (charIndexToUtf16Offset s idx))

    let _lastIndexOf = fun (just: obj) -> fun (nothing: obj) -> fun (x: obj) -> fun (s: obj) ->
        let str = unbox<string> s
        let sub = unbox<string> x
        let idx = str.LastIndexOf(sub)
        if idx = -1 then nothing
        else sharpurs_apply just (box (charIndexToUtf16Offset str idx))

    let _lastIndexOfStartingAt = fun (just: obj) -> fun (nothing: obj) -> fun (x: obj) -> fun (startIdx: obj) -> fun (str: obj) ->
        let s = unbox<string> str
        let sub = unbox<string> x
        let start = unbox<int> startIdx
        let safeStart = max 0 (min s.Length start)
        let endIdx = min s.Length (safeStart + sub.Length)
        let idx = s.Substring(0, endIdx).LastIndexOf(sub)
        if idx = -1 then nothing
        else sharpurs_apply just (box (charIndexToUtf16Offset s idx))

    let take = fun (idx: obj) -> fun (str: obj) ->
        let i = unbox<int> idx
        let s = unbox<string> str
        if i <= 0 then box ""
        else
            let cuLen = utf16Length s
            if i >= cuLen then str
            elif cuLen = s.Length then box (s.Substring(0, i))
            else
                let ci = utf16OffsetToCharIndex (s.ToCharArray()) i
                box (s.Substring(0, ci))

    let drop = fun (idx: obj) -> fun (str: obj) ->
        let i = unbox<int> idx
        let s = unbox<string> str
        if i <= 0 then str
        else
            let cuLen = utf16Length s
            if i >= cuLen then box ""
            elif cuLen = s.Length then box (s.Substring(i))
            else
                let ci = utf16OffsetToCharIndex (s.ToCharArray()) i
                box (s.Substring(ci))

    let slice = fun (start: obj) -> fun (end_: obj) -> fun (str: obj) ->
        let s = unbox<string> str
        let cuLen = utf16Length s
        let mutable st = unbox<int> start
        let mutable en = unbox<int> end_
        if st < 0 then st <- cuLen + st
        if en < 0 then en <- cuLen + en
        st <- max 0 (min cuLen st)
        en <- max 0 (min cuLen en)
        if st >= en then box ""
        elif cuLen = s.Length then box (s.Substring(st, en - st))
        else
            let chars = s.ToCharArray()
            let ciSt = utf16OffsetToCharIndex chars st
            let ciEn = utf16OffsetToCharIndex chars en
            box (s.Substring(ciSt, ciEn - ciSt))

    let splitAt = fun (idx: obj) -> fun (str: obj) ->
        let s = unbox<string> str
        let i = unbox<int> idx
        let cuLen = utf16Length s
        let safeI = max 0 (min cuLen i)
        let ci =
            if cuLen = s.Length then safeI
            else utf16OffsetToCharIndex (s.ToCharArray()) safeI
        box (Map.empty<string, obj> |> Map.add "before" (box (s.Substring(0, ci))) |> Map.add "after" (box (s.Substring(ci))))
""",
    ),
    "Data.String.Regex.fs": (
        "Data_String_Regex_FFI",
        """module Data_String_Regex_FFI =
    open System
    open System.Text.RegularExpressions

    [<NoEquality; NoComparison>]
    type RegexWrapper =
        { Regex: Regex
          Source: string
          Global: bool
          IgnoreCase: bool
          Multiline: bool
          DotAll: bool
          Sticky: bool
          Unicode: bool
          Flags: string }

    let private makeRegexWrapper (source: string) (flags: string) : RegexWrapper =
        let mutable options = RegexOptions.None
        let mutable globalFlag = false
        let mutable ignoreCase = false
        let mutable multiline = false
        let mutable dotAll = false
        let mutable sticky = false
        let mutable unicode = false
        for c in flags.ToCharArray() do
            match c with
            | 'i' ->
                options <- options ||| RegexOptions.IgnoreCase
                ignoreCase <- true
            | 'm' ->
                options <- options ||| RegexOptions.Multiline
                multiline <- true
            | 'g' ->
                globalFlag <- true
            | 's' ->
                options <- options ||| RegexOptions.Singleline
                dotAll <- true
            | 'y' -> sticky <- true
            | 'u' -> unicode <- true
            | _ -> ()
        let compiled = new Regex(source, options)
        { Regex = compiled
          Source = source
          Global = globalFlag
          IgnoreCase = ignoreCase
          Multiline = multiline
          DotAll = dotAll
          Sticky = sticky
          Unicode = unicode
          Flags = flags }

    let regexImpl = fun (left: obj) -> fun (right: obj) -> fun (s1: obj) -> fun (s2: obj) ->
        let source = unbox<string> s1
        let flags = unbox<string> s2
        try
            let wrapper = makeRegexWrapper source flags
            sharpurs_apply right (box wrapper)
        with e ->
            sharpurs_apply left (box e.Message)

    let showRegexImpl = fun (r: obj) ->
        let wrapper = unbox<RegexWrapper> r
        box ("/" + wrapper.Source + "/" + wrapper.Flags)

    let source = fun (r: obj) ->
        let wrapper = unbox<RegexWrapper> r
        box wrapper.Source

    let flagsImpl = fun (r: obj) ->
        let wrapper = unbox<RegexWrapper> r
        let m =
            Map.empty<string, obj>
            |> Map.add "global" (box wrapper.Global)
            |> Map.add "ignoreCase" (box wrapper.IgnoreCase)
            |> Map.add "multiline" (box wrapper.Multiline)
            |> Map.add "dotAll" (box wrapper.DotAll)
            |> Map.add "sticky" (box wrapper.Sticky)
            |> Map.add "unicode" (box wrapper.Unicode)
        box m

    let test = fun (r: obj) -> fun (s: obj) ->
        let wrapper = unbox<RegexWrapper> r
        let str = unbox<string> s
        box (wrapper.Regex.IsMatch(str))

    let _match = fun (just: obj) -> fun (nothing: obj) -> fun (r: obj) -> fun (s: obj) ->
        let wrapper = unbox<RegexWrapper> r
        let str = unbox<string> s
        if wrapper.Global then
            let matches = wrapper.Regex.Matches(str)
            if matches.Count = 0 then nothing
            else
                let arr = Array.zeroCreate<obj> matches.Count
                for i = 0 to matches.Count - 1 do
                    arr.[i] <- sharpurs_apply just (box matches.[i].Value)
                sharpurs_apply just (box arr)
        else
            let m = wrapper.Regex.Match(str)
            if not m.Success then nothing
            else
                let arr = Array.zeroCreate<obj> m.Groups.Count
                for i = 0 to m.Groups.Count - 1 do
                    if m.Groups.[i].Success then
                        arr.[i] <- sharpurs_apply just (box m.Groups.[i].Value)
                    else
                        arr.[i] <- nothing
                sharpurs_apply just (box arr)

    let replace = fun (r: obj) -> fun (s1: obj) -> fun (s2: obj) ->
        let wrapper = unbox<RegexWrapper> r
        let replacement = unbox<string> s1
        let str = unbox<string> s2
        if wrapper.Global then
            box (wrapper.Regex.Replace(str, replacement))
        else
            box (wrapper.Regex.Replace(str, replacement, 1))

    let _replaceBy = fun (just: obj) -> fun (nothing: obj) -> fun (r: obj) -> fun (f: obj) -> fun (s: obj) ->
        let wrapper = unbox<RegexWrapper> r
        let str = unbox<string> s
        let evaluator (m: Match) =
            let res1 = sharpurs_apply f (box m.Groups.[0].Value)
            let groupsArr = Array.zeroCreate<obj> (m.Groups.Count - 1)
            for i = 1 to m.Groups.Count - 1 do
                if m.Groups.[i].Success then
                    groupsArr.[i - 1] <- sharpurs_apply just (box m.Groups.[i].Value)
                else
                    groupsArr.[i - 1] <- nothing
            unbox<string> (sharpurs_apply res1 (box groupsArr))
        if wrapper.Global then
            box (wrapper.Regex.Replace(str, MatchEvaluator(evaluator)))
        else
            box (wrapper.Regex.Replace(str, MatchEvaluator(evaluator), 1))

    let _search = fun (just: obj) -> fun (nothing: obj) -> fun (r: obj) -> fun (s: obj) ->
        let wrapper = unbox<RegexWrapper> r
        let str = unbox<string> s
        let m = wrapper.Regex.Match(str)
        if not m.Success then nothing
        else sharpurs_apply just (box m.Index)

    let split = fun (r: obj) -> fun (s: obj) ->
        let wrapper = unbox<RegexWrapper> r
        let str = unbox<string> s
        if str = "" && wrapper.Source = "" then
            box (Array.zeroCreate<obj> 0)
        else
            let parts = wrapper.Regex.Split(str)
            let arr = Array.zeroCreate<obj> parts.Length
            for i = 0 to parts.Length - 1 do
                arr.[i] <- box parts.[i]
            box arr
""",
    ),
    "Data.Function.Uncurried.fs": (
        "Data_Function_Uncurried_FFI",
        """module Data_Function_Uncurried_FFI =
    let mkFn0 = fun (fn: obj) -> box (fun () -> sharpurs_apply fn unitObj)
    let mkFn1 = fun (fn: obj) -> fn
    let mkFn2 = fun (fn: obj) -> fn
    let mkFn3 = fun (fn: obj) -> fn
    let mkFn4 = fun (fn: obj) -> fn
    let mkFn5 = fun (fn: obj) -> fn
    let mkFn6 = fun (fn: obj) -> fn
    let mkFn7 = fun (fn: obj) -> fn
    let mkFn8 = fun (fn: obj) -> fn
    let mkFn9 = fun (fn: obj) -> fn
    let mkFn10 = fun (fn: obj) -> fn
    let runFn0 = fun (fn: obj) -> sharpurs_apply fn unitObj
    let runFn1 = fun (fn: obj) -> fn
    let runFn2 = fun (fn: obj) -> fn
    let runFn3 = fun (fn: obj) -> fn
    let runFn4 = fun (fn: obj) -> fn
    let runFn5 = fun (fn: obj) -> fn
    let runFn6 = fun (fn: obj) -> fn
    let runFn7 = fun (fn: obj) -> fn
    let runFn8 = fun (fn: obj) -> fn
    let runFn9 = fun (fn: obj) -> fn
    let runFn10 = fun (fn: obj) -> fn
""",
    ),
    "Foreign.Object.fs": (
        "Foreign_Object_FFI",
        """module Foreign_Object_FFI =
    open System
    open System.Collections.Generic

    let _copyST = fun (m: obj) ->
        box (fun () ->
            let dict = unbox<Map<string, obj>> m
            let res = Dictionary<string, obj>()
            Map.iter (fun k v -> res.[k] <- v) dict
            box res)

    let empty = box (Map.empty<string, obj>)

    let runST = fun (f: obj) ->
        let dict = unbox<Dictionary<string, obj>> (sharpurs_apply f unitObj)
        let mutable res = Map.empty<string, obj>
        for kvp in dict do
            res <- Map.add kvp.Key kvp.Value res
        box res

    let _fmapObject = fun (m: obj) -> fun (f: obj) ->
        let dict = unbox<Map<string, obj>> m
        box (Map.map (fun _ v -> sharpurs_apply f v) dict)

    let _mapWithKey = fun (m: obj) -> fun (f: obj) ->
        let dict = unbox<Map<string, obj>> m
        box (Map.map (fun k v -> sharpurs_apply (sharpurs_apply f (box k)) v) dict)

    let _foldM = fun (bind: obj) -> fun (f: obj) -> fun (mz: obj) -> fun (m: obj) ->
        let dict = unbox<Map<string, obj>> m
        let mutable acc = mz
        Map.iter
            (fun k v ->
                let step = box (fun (z: obj) -> sharpurs_apply (sharpurs_apply (sharpurs_apply f z) (box k)) v)
                acc <- sharpurs_apply (sharpurs_apply bind acc) step)
            dict
        acc

    let _foldSCObject = fun (m: obj) -> fun (z: obj) -> fun (f: obj) -> fun (fromMaybe: obj) ->
        let dict = unbox<Map<string, obj>> m
        let mutable acc = z
        let mutable continueLoop = true
        Map.iter
            (fun k v ->
                if continueLoop then
                    let maybeR = sharpurs_apply (sharpurs_apply (sharpurs_apply f acc) (box k)) v
                    let r = sharpurs_apply (sharpurs_apply fromMaybe undefined) maybeR
                    if isNull r then continueLoop <- false
                    else acc <- r)
            dict
        acc

    let all = fun (f: obj) -> fun (m: obj) ->
        let dict = unbox<Map<string, obj>> m
        let mutable res = true
        Map.iter
            (fun k v ->
                if res then
                    res <- unbox<bool> (sharpurs_apply (sharpurs_apply f (box k)) v))
            dict
        box res

    let size = fun (m: obj) ->
        let dict = unbox<Map<string, obj>> m
        box dict.Count

    let _lookup = fun (no: obj) -> fun (yes: obj) -> fun (k: obj) -> fun (m: obj) ->
        let dict = unbox<Map<string, obj>> m
        let key = unbox<string> k
        match Map.tryFind key dict with
        | Some v -> sharpurs_apply yes v
        | None -> no

    let _lookupST = fun (no: obj) -> fun (yes: obj) -> fun (k: obj) -> fun (m: obj) ->
        box (fun () ->
            let dict = unbox<Dictionary<string, obj>> m
            let key = unbox<string> k
            let mutable v = undefined
            if dict.TryGetValue(key, &v) then sharpurs_apply yes v
            else no)

    let toArrayWithKey = fun (f: obj) -> fun (m: obj) ->
        let dict = unbox<Map<string, obj>> m
        let res = Array.zeroCreate<obj> dict.Count
        let mutable i = 0
        Map.iter
            (fun k v ->
                res.[i] <- sharpurs_apply (sharpurs_apply f (box k)) v
                i <- i + 1)
            dict
        box res

    let keys = fun (m: obj) ->
        let dict = unbox<Map<string, obj>> m
        let res = Array.zeroCreate<obj> dict.Count
        let mutable i = 0
        Map.iter
            (fun k _ ->
                res.[i] <- box k
                i <- i + 1)
            dict
        box res
""",
    ),
    "Foreign.Object.ST.fs": (
        "Foreign_Object_ST_FFI",
        """module Foreign_Object_ST_FFI =
    open System.Collections.Generic

    let ``new`` = box (fun () -> box (Dictionary<string, obj>()))

    let peekImpl = fun (just: obj) -> fun (nothing: obj) -> fun (k: obj) -> fun (m: obj) ->
        box (fun () ->
            let dict = unbox<Dictionary<string, obj>> m
            let key = unbox<string> k
            let mutable v = undefined
            if dict.TryGetValue(key, &v) then sharpurs_apply just v
            else nothing)

    let poke = fun (k: obj) -> fun (v: obj) -> fun (m: obj) ->
        box (fun () ->
            let dict = unbox<Dictionary<string, obj>> m
            let key = unbox<string> k
            dict.[key] <- v
            m)

    let ``delete`` = fun (k: obj) -> fun (m: obj) ->
        box (fun () ->
            let dict = unbox<Dictionary<string, obj>> m
            let key = unbox<string> k
            dict.Remove(key) |> ignore
            m)
""",
    ),
    "Record.Unsafe.Union.fs": (
        "Record_Unsafe_Union_FFI",
        """module Record_Unsafe_Union_FFI =
    let unsafeUnionFn = fun (r1: obj) -> fun (r2: obj) ->
        let m1 = unbox<Map<string, obj>> r1
        let m2 = unbox<Map<string, obj>> r2
        let mutable res = m2
        Map.iter (fun k v -> res <- Map.add k v res) m1
        box res
""",
    ),
}

# Replacements for the 4 C# FFI classes (inlined as F# helper modules inside their corresponding .fs files)
CSHARP_FFI_SHIMS: dict[str, tuple[str, str]] = {
    "Data.Enum.fs": (
        "Data.Enum.FFI.",
        """module private Data_Enum_CS_FFI =
    let FromCharCode (c: int) : char = char c
    let ToCharCode (c: char) : int = int c

""",
    ),
    "Data.String.CodePoints.fs": (
        "Data.String.CodePoints.FFI.",
        """module private Data_String_CodePoints_CS_FFI =
    let _unsafeCodePointAt0 (_fallback: obj, strObj: obj) : obj =
        let s = unbox<string> strObj
        box (int s.[0])

    let _codePointAt (_fallback: obj, just: obj, nothing: obj, _unsafeCodePointAt0: obj, indexObj: obj, strObj: obj) : obj =
        let idx = unbox<int> indexObj
        let s = unbox<string> strObj
        if idx < 0 || idx >= s.Length then nothing
        else sharpurs_apply just (box (int s.[idx]))

    let _countPrefix (_fallback: obj, _unsafeCodePointAt0: obj, pred: obj, strObj: obj) : obj =
        let chars = (unbox<string> strObj).ToCharArray()
        let mutable i = 0
        while i < chars.Length && unbox<bool> (sharpurs_apply pred (box (int chars.[i]))) do
            i <- i + 1
        box i

    let _fromCodePointArray (_singleton: obj, cpsObj: obj) : obj =
        let cps = unbox<obj[]> cpsObj
        let chars = Array.zeroCreate<char> cps.Length
        for i = 0 to cps.Length - 1 do
            chars.[i] <- char (unbox<int> cps.[i])
        box (new System.String(chars))

    let _singleton (_fallback: obj, cObj: obj) : obj =
        box (System.Char.ConvertFromUtf32(unbox<int> cObj))

    let _take (_fallback: obj, nObj: obj, strObj: obj) : obj =
        let n = unbox<int> nObj
        let s = unbox<string> strObj
        if n <= 0 then box ""
        elif n >= s.Length then strObj
        else box (s.Substring(0, n))

    let _toCodePointArray (_fallback: obj, _unsafeCodePointAt0: obj, strObj: obj) : obj =
        let chars = (unbox<string> strObj).ToCharArray()
        let arr = Array.zeroCreate<obj> chars.Length
        for i = 0 to chars.Length - 1 do
            arr.[i] <- box (int chars.[i])
        box arr

""",
    ),
    "Data.String.Common.fs": (
        "Data.String.Common.FFI.",
        """module private Data_String_Common_CS_FFI =
    let _LocaleCompare (lt: obj, eq: obj, gt: obj, s1: obj, s2: obj) : obj =
        let a = unbox<string> s1
        let b = unbox<string> s2
        let c = compare a b
        if c < 0 then lt elif c > 0 then gt else eq

    let Replace (arg1: obj, arg2: obj, arg3: obj) : obj =
        let search = unbox<string> arg1
        let repl = unbox<string> arg2
        let target = unbox<string> arg3
        if search = "" then box (repl + target)
        else
            let pos = target.IndexOf(search)
            if pos < 0 then arg3
            else box (target.Substring(0, pos) + repl + target.Substring(pos + search.Length))

    let ReplaceAll (arg1: obj, arg2: obj, arg3: obj) : obj =
        let search = unbox<string> arg1
        let repl = unbox<string> arg2
        let target = unbox<string> arg3
        box (target.Replace(search, repl))

    let Split (arg1: obj, arg2: obj) : obj =
        let sep = unbox<string> arg1
        let s = unbox<string> arg2
        if System.String.IsNullOrEmpty(sep) then
            if System.String.IsNullOrEmpty(s) then box (Array.empty<obj>)
            else
                let chars = s.ToCharArray()
                let arr = Array.zeroCreate<obj> chars.Length
                for i = 0 to chars.Length - 1 do
                    arr.[i] <- box (string chars.[i])
                box arr
        else
            let parts = s.Split([| sep |], System.StringSplitOptions.None)
            let arr = Array.zeroCreate<obj> parts.Length
            for i = 0 to parts.Length - 1 do
                arr.[i] <- box parts.[i]
            box arr

    let ToLower (arg1: obj) : obj =
        box ((unbox<string> arg1).ToLowerInvariant())

    let ToUpper (arg1: obj) : obj =
        box ((unbox<string> arg1).ToUpperInvariant())

    let Trim (arg1: obj) : obj =
        box ((unbox<string> arg1).Trim())

    let JoinWith (arg1: obj, arg2: obj) : obj =
        let sep = unbox<string> arg1
        let parts = unbox<obj[]> arg2 |> Array.map unbox<string>
        box (String.concat sep parts)

""",
    ),
    "Data.String.Unsafe.fs": (
        "Data.String.Unsafe.FFI.",
        """module private Data_String_Unsafe_CS_FFI =
    let CharAt (iObj: obj) : obj =
        let i = unbox<int> iObj
        box (fun (sObj: obj) ->
            let s = unbox<string> sObj
            if i >= 0 && i < s.Length then box s.[i]
            else failwith "Data.String.Unsafe.charAt: Invalid index.")

    let Char (sObj: obj) : obj =
        let s = unbox<string> sObj
        if s.Length = 1 then box s.[0]
        else failwith "Data.String.Unsafe.char: Expected string of length 1."

""",
    ),
}

CSHARP_FFI_PREFIX_MAP = {
    "Data.Enum.FFI.": "Data_Enum_CS_FFI.",
    "Data.String.CodePoints.FFI.": "Data_String_CodePoints_CS_FFI.",
    "Data.String.Common.FFI.": "Data_String_Common_CS_FFI.",
    "Data.String.Unsafe.FFI.": "Data_String_Unsafe_CS_FFI.",
}


def replace_ffi_module(text: str, module_name: str, replacement: str) -> str:
    """Replace only the `module <module_name> =` block, leaving all PureScript code intact."""
    pattern = re.compile(
        r"^module " + re.escape(module_name) + r" =.*?(?=^(?:let|type|module|\[<)|\Z)",
        re.M | re.S,
    )
    new_text, count = pattern.subn(lambda _: replacement.rstrip() + "\n\n", text, count=1)
    if count != 1:
        raise ValueError(f"Expected 1 FFI module {module_name}, found {count}")
    return new_text


def flatten_single_subclass_adts(text: str) -> str:
    """Flatten sharpurs' single-subclass [<AbstractClass; AllowNullLiteral>] reuse classes for Fable Rust."""
    pat = re.compile(
        r"^\[<AbstractClass; AllowNullLiteral>\]\n"
        r"type (?P<base>\w+)\(\) = class end\n"
        r"type (?P<sub>\w+)\((?P<args>[^\n]+)\) =\n"
        r"    inherit (?P=base)\(\)\n",
        re.M,
    )
    matches = list(pat.finditer(text))
    if not matches:
        return text
    for m in reversed(matches):
        base, sub, args = m.group("base"), m.group("sub"), m.group("args")
        replacement = f"[<AllowNullLiteral>]\ntype {base}({args}) =\n"
        text = text[:m.start()] + replacement + text[m.end():]
        text = re.sub(r"\b" + re.escape(sub) + r"\(", base + "(", text)
        text = re.sub(r"\s*:\?>\s*" + re.escape(sub) + r"\b", "", text)
        text = re.sub(
            r"match (\w+) with\n    \| :\? " + re.escape(sub) + r" as (\w+) ->",
            r"match \1 with\n    | \2 when not (isNull \2) ->",
            text,
        )
    return text


def _emit_curried_fn_def(indent: str, fname: str, params: list[str]) -> str:
    """Emit a local function binding without exceeding Fable Rust's Func12 arity limit."""
    if len(params) <= 8:
        sig = " ".join(f"({p}: obj)" for p in params)
        call = f"{fname}_ref.contents"
        for p in params:
            call = f"(sharpurs_apply {call} {p})"
        return f"{indent}let {fname} {sig} : obj = {call} in"
    # Split into chunks of <= 6 parameters with an intermediate `let step_i = ... in`
    # so Fable's uncurrier does not merge them into > Func12 (same F# call syntax!).
    chunks = [params[i:i + 6] for i in range(0, len(params), 6)]
    head_sig = " ".join(f"({p}: obj)" for p in chunks[0])

    def build_step(chunk_idx: int, acc_var: str) -> str:
        call = acc_var
        for p in chunks[chunk_idx]:
            call = f"(sharpurs_apply {call} {p})"
        if chunk_idx == len(chunks) - 1:
            return call
        next_var = f"{fname}_step_{chunk_idx}"
        next_sig = " ".join(f"({p}: obj)" for p in chunks[chunk_idx + 1])
        rest = build_step(chunk_idx + 1, next_var)
        return f"(let {next_var} = {call} in fun {next_sig} -> {rest})"

    body = build_step(0, f"{fname}_ref.contents")
    return f"{indent}let {fname} {head_sig} = {body} in"


def adapt_local_recursive_bindings(text: str) -> str:
    """Lower local recursive bindings incompatible with Fable Rust via SharpursRef cells.

    Handles:
      1. Local mutual `let rec f1 ... and f2 ...` groups (forward reference in Fable Rust).
      2. Single local `let rec f (p1: obj) ... : obj = body` when `body` contains a nested
         `fun (` lambda that may capture `f` (Fable's `fixN` self-arg is non-'static) or
         has > 8 parameters (Fable's `FuncN` stops at `Func12`).
      3. Local recursive values `let rec x : obj = expr`.
    """
    # 1. Local mutual `let rec f1 ... \n and f2 ... \n in`
    mutual_pat = re.compile(
        r"^(?P<indent>[ \t]+)let rec (?P<first>[^\n]+)\n"
        r"(?P<rest>(?:[ \t]+and [^\n]+\n)+)"
        r"(?P<in_line>[ \t]+in\b)",
        re.M,
    )

    def rewrite_mutual_verbose(m: re.Match) -> str:
        indent = m.group("indent")
        raw_defs = [m.group("first")] + [
            re.sub(r"^[ \t]+and\s+", "", line)
            for line in m.group("rest").splitlines()
            if line.strip()
        ]
        parsed = []
        for d in raw_defs:
            dm = re.match(r"^(\w+)\s+((?:\(\w+:\s*obj\)\s*)+):\s*obj\s*=\s*(.+)$", d.strip())
            if not dm:
                return m.group(0)
            fname = dm.group(1)
            params = re.findall(r"\((\w+):\s*obj\)", dm.group(2))
            body = dm.group(3)
            parsed.append((fname, params, body))

        parts = []
        for fname, _params, _body in parsed:
            parts.append(f"{indent}let {fname}_ref = {{ contents = undefined }} in")
        for fname, params, _body in parsed:
            parts.append(_emit_curried_fn_def(indent, fname, params))
        for fname, params, body in parsed:
            lam = body
            for p in reversed(params):
                lam = f"(box (fun ({p}: obj) -> {lam}))"
            parts.append(f"{indent}let _ = ({fname}_ref.contents <- {lam}) in")
        return "\n".join(parts)

    text = mutual_pat.sub(rewrite_mutual_verbose, text)

    # 2. Single local `let rec f (p1: obj) ... : obj = body\n in` when body has nested `fun (` or > 8 params
    single_fn_pat = re.compile(
        r"^(?P<indent>[ \t]+)let rec (?P<fname>\w+)\s+(?P<params>(?:\(\w+:\s*obj\)\s*)+):\s*obj\s*=\s*(?P<body>[^\n]+)\n(?P<in_line>[ \t]+in\b)",
        re.M,
    )

    def _fname_captured_in_lambda(body: str, fname: str) -> bool:
        fname_re = re.compile(r"\b" + re.escape(fname) + r"\b")
        masked_body = mask_literals(body)
        idx = 0
        n = len(masked_body)
        while True:
            pos = masked_body.find("fun (", idx)
            if pos < 0:
                return False
            # Sharpurs wraps lambdas in `(fun (x: obj) -> ...)`. Find matching closing paren if present.
            if pos > 0 and masked_body[pos - 1] == "(":
                depth = 1
                j = pos
                while j < n and depth > 0:
                    ch = masked_body[j]
                    if ch == "(":
                        depth += 1
                    elif ch == ")":
                        depth -= 1
                    j += 1
                sub = masked_body[pos:j]
                if fname_re.search(sub):
                    return True
                idx = j
            else:
                if fname_re.search(masked_body[pos:]):
                    return True
                return False

    def rewrite_single_fn(m: re.Match) -> str:
        indent = m.group("indent")
        fname = m.group("fname")
        params = re.findall(r"\((\w+):\s*obj\)", m.group("params"))
        body = m.group("body")
        # Only rewrite if fname is captured inside a nested `fun (` lambda (can cause E0521
        # escaping borrowed `fixN` self) or has > 8 parameters (Fable's `FuncN` stops at `Func12`).
        if len(params) <= 8 and not _fname_captured_in_lambda(body, fname):
            return m.group(0)
        lam = body
        for p in reversed(params):
            lam = f"(box (fun ({p}: obj) -> {lam}))"
        return "\n".join([
            f"{indent}let {fname}_ref = {{ contents = undefined }} in",
            _emit_curried_fn_def(indent, fname, params),
            f"{indent}let _ = ({fname}_ref.contents <- {lam}) in",
        ])

    text = single_fn_pat.sub(rewrite_single_fn, text)

    # 3. Local recursive value: `<indent>let rec <name> : obj = <expr>\n<indent>in`
    val_pat = re.compile(
        r"^(?P<indent>[ \t]+)let rec (?P<name>\w+)\s*:\s*obj\s*=\s*(?P<expr>[^\n]+)\n(?P<in_line>[ \t]+in\b)",
        re.M,
    )

    def rewrite_rec_val(m: re.Match) -> str:
        indent = m.group("indent")
        name = m.group("name")
        expr = m.group("expr").strip()
        cell = f"{name}_rec_ref"
        rewritten_expr = re.sub(r"\b" + re.escape(name) + r"\b", f"{cell}.contents", expr)
        return (
            f"{indent}let {cell} = {{ contents = undefined }} in\n"
            f"{indent}let {name} : obj = {rewritten_expr} in\n"
            f"{indent}let _ = ({cell}.contents <- {name}) in"
        )

    text = val_pat.sub(rewrite_rec_val, text)
    return text


def rename_rust_self_ident(text: str) -> str:
    """Rename bare PureScript variable `self` outside literals/comments/FFI to `self_ps`.

    Rust forbids `r#self` as a raw identifier; Fable leaves a non-method parameter named
    `self` unescaped, causing E0424.
    """
    masked = mask_literals(text)
    if not re.search(r"\bself\b", masked):
        return text
    # Avoid touching FFI modules or class member `self.` declarations
    out = []
    last = 0
    for m in re.finditer(r"\bself\b", masked):
        start, end = m.span()
        # Only rename if the original text at [start:end] is also `self` (not masked)
        if text[start:end] == "self":
            # Skip `member self.` or `self.` property definitions
            prefix = text[max(0, start - 10):start]
            if not prefix.endswith("member ") and (end >= len(text) or text[end] != "."):
                out.append(text[last:start])
                out.append("self_ps")
                last = end
    out.append(text[last:])
    return "".join(out)


def adapt_generated_fs_file(path: Path) -> None:
    name = path.name
    text = path.read_text()

    # 1. Replace FFI module block if overridden
    if name in FFI_MODULE_OVERRIDES:
        mod_name, replacement = FFI_MODULE_OVERRIDES[name]
        if f"module {mod_name} =" in text:
            text = replace_ffi_module(text, mod_name, replacement)

    # 2. Inline C# FFI shims if referenced
    if name in CSHARP_FFI_SHIMS:
        cs_prefix, shim_module = CSHARP_FFI_SHIMS[name]
        if cs_prefix in text:
            fsharp_prefix = CSHARP_FFI_PREFIX_MAP[cs_prefix]
            text = text.replace(cs_prefix, fsharp_prefix)
            # Insert shim module right after `open System.Collections.Generic`
            anchor = "open System.Collections.Generic\n"
            idx = text.find(anchor)
            if idx < 0:
                raise ValueError(f"Missing open anchor in {name}")
            insert_at = idx + len(anchor)
            text = text[:insert_at] + "\n" + shim_module + text[insert_at:]

    # 3. Strip unused `open System.Linq`
    text = re.sub(r"^[ \t]*open System\.Linq[ \t]*(?:\n|$)", "", text, flags=re.M)

    # 4. Replace TargetInvocationException re-wrapping in forwarding adapters with `raise ex`
    text = re.sub(
        r"with ex -> raise \(System\.Reflection\.TargetInvocationException\([^\n]+\)\)",
        "with ex -> raise ex",
        text,
    )

    # 5. Lower array pattern matches `| [| v1; v2; ... |] ->` on obj[] (avoids Fable Array_::equals on dyn Any)
    def _rewrite_array_pattern(m: re.Match) -> str:
        inner = m.group(1).strip()
        if not inner:
            return "| sharpurs_arr_pat when Array.length sharpurs_arr_pat = 0 ->"
        elems = [e.strip() for e in inner.split(";")]
        if not all(re.fullmatch(r"[A-Za-z_]\w*", e) for e in elems):
            return m.group(0)
        binds = "".join(
            f" let {e} = sharpurs_arr_pat.[{i}] in"
            for i, e in enumerate(elems)
            if e != "_"
        )
        return f"| sharpurs_arr_pat when Array.length sharpurs_arr_pat = {len(elems)} ->{binds}"

    text = re.sub(r"\|\s*\[\|([^|\n]*)\|\]\s*->", _rewrite_array_pattern, text)

    # 6. Rename bare PureScript local variable `self` (invalid Rust identifier outside methods)
    text = rename_rust_self_ident(text)

    # 7. Flatten single-subclass abstract-base reuse classes (RBTree, PerceusRBTreeCk2000)
    text = flatten_single_subclass_adts(text)

    # 8. Lower local recursive value bindings & local recursive closures via SharpursRef
    text = adapt_local_recursive_bindings(text)

    # 9. Apply audited LazyEvaluation thunk factory adaptation if applicable
    text, _ = adapt_typed_thunk_capture(text)

    # 10. Apply unused local alias removal if applicable (only when no verbatim/block comment)
    if "(*" not in text and '@"' not in text:
        try:
            text, _ = adapt_local_aliases(text, False)
        except ValueError:
            pass

    path.write_text(text)


def write_fable_fsproj(path: Path, files: list[str], fsharp_core_dll: Path) -> None:
    project = ET.Element("Project", Sdk="Microsoft.NET.Sdk")
    pg = ET.SubElement(project, "PropertyGroup")
    for k, v in {
        "TargetFramework": "net10.0",
        "OutputType": "Library",
        "GenerateAssemblyInfo": "false",
        "DisableImplicitFSharpCoreReference": "true",
        "EnableDefaultCompileItems": "false",
        "OtherFlags": "--nowarn:3536 --nowarn:25 --nowarn:40 --nowarn:46 --nowarn:66 --nowarn:67 --nowarn:3370",
    }.items():
        ET.SubElement(pg, k).text = v
    ig = ET.SubElement(project, "ItemGroup")
    for f in files:
        ET.SubElement(ig, "Compile", Include=f)
    rg = ET.SubElement(project, "ItemGroup")
    ref = ET.SubElement(rg, "Reference", Include="FSharp.Core")
    ET.SubElement(ref, "HintPath").text = str(fsharp_core_dll)
    ET.indent(project)
    ET.ElementTree(project).write(path, encoding="unicode")


def detect_row_to_list_dict(source_dir: Path) -> str:
    txt = (source_dir / "Test.RowToList.fs").read_text()
    if "Test_RowToList_keysCons1" in txt:
        return "Test_RowToList_keysCons1"
    m = re.search(r"let (Test_RowToList_usd_cse_\d+)\s*=\s*\(sharpurs_apply \(box \(\(box Test_RowToList_keysCons", txt)
    if m:
        return m.group(1)
    raise ValueError("Cannot locate 5-field RowToList dictionary in Test.RowToList.fs")


def build_bench143(
    source_dir: Path,
    build_root: Path,
    tools: Path,
    env: dict[str, str],
    subset: list[str] | None = None,
) -> Path:
    core_labels = {label for _, label, _, _ in CORE_CASES}
    lib_cases = [c for c in json.loads(CASES_PATH.read_text()) if c["label"] not in core_labels]
    row_dict = detect_row_to_list_dict(source_dir)

    selected_core = CORE_CASES
    selected_lib = lib_cases
    if subset is not None:
        subset_set = set(subset)
        selected_core = [c for c in CORE_CASES if c[0] in subset_set or c[1] in subset_set]
        selected_lib = [c for c in lib_cases if c["module"] in subset_set or c["label"] in subset_set or c["module"].removeprefix("Test.") in subset_set]
        if not selected_core and not selected_lib:
            raise ValueError(f"Subset matched 0 benchmarks: {subset}")

    wrapper_lines = ["module BenchFable146", ""]
    for key, _label, _inp, _exp in selected_core:
        wrapper_lines.append(core_wrapper_fs(key, row_dict))
        wrapper_lines.append("")
    for case in selected_lib:
        key = case["module"].removeprefix("Test.")
        sym = case["module"].replace(".", "_") + "_" + case["prepare"]
        wrapper_lines.append(
            f"let prepare_{key} () : (int -> int) =\n"
            f"    let action = sharpurs_apply {sym} unitObj\n"
            f"    fun (_: int) -> unbox<int> (sharpurs_apply action unitObj)"
        )
        wrapper_lines.append("")
    wrapper_src = "\n".join(wrapper_lines)

    extractor = Extractor146(source_dir)
    chosen = extractor.closure(wrapper_src)

    proj_dir = build_root / "bench143"
    if proj_dir.exists():
        shutil.rmtree(proj_dir)
    fsharp_dir = proj_dir / "fsharp"
    rust_dir = proj_dir / "rust"
    fsharp_dir.mkdir(parents=True)

    emitted_files = extractor.emit(chosen, fsharp_dir)
    shutil.copy2(ASSETS_DIR / "runtime_146.fs", fsharp_dir / "Sharpurs_Prelude.fs")
    for fname in emitted_files:
        if fname != "Sharpurs_Prelude.fs":
            adapt_generated_fs_file(fsharp_dir / fname)

    (fsharp_dir / "BenchFable146.fs").write_text(wrapper_src)
    (fsharp_dir / "NuGet.Config").write_text(NUGET_CONFIG)
    fsproj = fsharp_dir / "Bench146.fsproj"
    write_fable_fsproj(fsproj, emitted_files + ["BenchFable146.fs"], tools / "FSharp.Core.dll")

    print(
        f"[bench143] Extracted {len(emitted_files)} F# files for "
        f"{len(selected_core)} core + {len(selected_lib)} library/macro cases",
        flush=True,
    )

    run_cmd(
        "bench143-fable",
        [DEFAULT_DOTNET, tools / "fable.dll", fsproj, "--noCache", "--lang", "Rust", "--outDir", rust_dir],
        proj_dir,
        env,
        build_root / "logs/bench143-fable.log",
        timeout=600,
    )

    # Generate Rust case table + append harness
    core_entries = []
    for key, label, inp, exp in selected_core:
        core_entries.append(
            f'        CoreCase {{ key: {json.dumps(key)}, label: {json.dumps(label)}, '
            f'act: BenchFable146::run{key}, input: {inp}, expected: {exp} }},'
        )
    lib_entries = []
    for case in selected_lib:
        key = case["module"].removeprefix("Test.")
        label = case["label"]
        exp = case["expected"]
        lib_entries.append(
            f'        LibCase {{ key: {json.dumps(key)}, label: {json.dumps(label)}, '
            f'prepare: BenchFable146::prepare_{key}, expected: {exp} }},'
        )

    cases_mod = (
        "mod generated_cases {\n"
        "    use super::BenchFable146;\n"
        "    use super::polypurs_fable_146_benchmark::{CoreCase, LibCase};\n"
        f"    pub const CORE_CASES: &[CoreCase] = &[\n"
        + "\n".join(core_entries)
        + "\n    ];\n"
        f"    pub const LIB_CASES: &[LibCase] = &[\n"
        + "\n".join(lib_entries)
        + "\n    ];\n"
        "}\n"
    )

    generated_root = (rust_dir / "BenchFable146.rs").read_text()
    harness = (ASSETS_DIR / "bench_sharpurs_fable_146.rs").read_text()
    (rust_dir / "main.rs").write_text(generated_root.rstrip() + "\n\n" + cases_mod + "\n" + harness)

    fable_lib_path = (build_root / "compiler/package/fable-library-rust").resolve()
    fable_modules_dir = rust_dir / "fable_modules"
    if fable_modules_dir.exists():
        shutil.rmtree(fable_modules_dir)

    (proj_dir / "Cargo.toml").write_text(f"""[package]
name = "polypurs-fable-143"
version = "0.1.0"
edition = "2024"

[[bin]]
name = "polypurs-fable-143"
path = "rust/main.rs"

[dependencies]
fable_library_rust = {{ path = {json.dumps(str(fable_lib_path))}, default-features = false, features = ["regexp"] }}
mimalloc = "0.1.32"

[profile.release]
opt-level = 3
debug = false
lto = "thin"
""")

    run_cmd(
        "bench143-cargo",
        ["cargo", "build", "--offline", "--release", "--manifest-path", proj_dir / "Cargo.toml"],
        proj_dir,
        env,
        build_root / "logs/bench143-cargo.log",
        timeout=900,
    )

    binary = Path(env["CARGO_TARGET_DIR"]) / "release" / "polypurs-fable-143"
    if not binary.is_file():
        raise RuntimeError(f"Expected binary not found: {binary}")
    return binary


def build_array_indexing(
    source_dir: Path,
    build_root: Path,
    tools: Path,
    env: dict[str, str],
) -> Path:
    wrapper_src = """module DiagArrayIndexing

let makeBoxedArray (size: int) (seed: int) : obj =
    let arr = Array.zeroCreate<obj> size
    for k = 0 to size - 1 do
        arr.[k] <- box ((k * 17 + seed * 31) % 251 + 1)
    box arr

let runBoxedReads (boxed: obj) (size: int) (count: int) (start: int) : int =
    let r = sharpurs_apply (sharpurs_apply (sharpurs_apply (sharpurs_apply Test_ArrayIndexing_boxedReads boxed) (box size)) (box count)) (box start)
    unbox<int> r

let runNativeReads (boxed: obj) (size: int) (count: int) (start: int) : int =
    let r = sharpurs_apply (sharpurs_apply (sharpurs_apply (sharpurs_apply Test_ArrayIndexing_nativeReads boxed) (box size)) (box count)) (box start)
    unbox<int> r
"""
    extractor = Extractor146(source_dir)
    chosen = extractor.closure(wrapper_src)

    proj_dir = build_root / "diag-array-indexing"
    if proj_dir.exists():
        shutil.rmtree(proj_dir)
    fsharp_dir = proj_dir / "fsharp"
    rust_dir = proj_dir / "rust"
    fsharp_dir.mkdir(parents=True)

    emitted_files = extractor.emit(chosen, fsharp_dir)
    shutil.copy2(ASSETS_DIR / "runtime_146.fs", fsharp_dir / "Sharpurs_Prelude.fs")
    for fname in emitted_files:
        if fname != "Sharpurs_Prelude.fs":
            adapt_generated_fs_file(fsharp_dir / fname)

    (fsharp_dir / "DiagArrayIndexing.fs").write_text(wrapper_src)
    (fsharp_dir / "NuGet.Config").write_text(NUGET_CONFIG)
    fsproj = fsharp_dir / "DiagArrayIndexing.fsproj"
    write_fable_fsproj(fsproj, emitted_files + ["DiagArrayIndexing.fs"], tools / "FSharp.Core.dll")

    print(f"[array-indexing] Extracted {len(emitted_files)} F# files", flush=True)

    run_cmd(
        "array-indexing-fable",
        [DEFAULT_DOTNET, tools / "fable.dll", fsproj, "--noCache", "--lang", "Rust", "--outDir", rust_dir],
        proj_dir,
        env,
        build_root / "logs/array-indexing-fable.log",
        timeout=300,
    )

    fable_lib_path = (build_root / "compiler/package/fable-library-rust").resolve()
    fable_modules_dir = rust_dir / "fable_modules"
    if fable_modules_dir.exists():
        shutil.rmtree(fable_modules_dir)

    generated_root = (rust_dir / "DiagArrayIndexing.rs").read_text()
    harness = (ASSETS_DIR / "diag_array_indexing.rs").read_text()
    (rust_dir / "main.rs").write_text(generated_root.rstrip() + "\n\n" + harness)

    (proj_dir / "Cargo.toml").write_text(f"""[package]
name = "polypurs-fable-array-indexing"
version = "0.1.0"
edition = "2024"

[[bin]]
name = "polypurs-fable-array-indexing"
path = "rust/main.rs"

[dependencies]
fable_library_rust = {{ path = {json.dumps(str(fable_lib_path))}, default-features = false, features = ["regexp"] }}
mimalloc = "0.1.32"

[profile.release]
opt-level = 3
debug = false
lto = "thin"
""")

    run_cmd(
        "array-indexing-cargo",
        ["cargo", "build", "--offline", "--release", "--manifest-path", proj_dir / "Cargo.toml"],
        proj_dir,
        env,
        build_root / "logs/array-indexing-cargo.log",
        timeout=600,
    )

    binary = Path(env["CARGO_TARGET_DIR"]) / "release" / "polypurs-fable-array-indexing"
    if not binary.is_file():
        raise RuntimeError(f"Expected binary not found: {binary}")
    return binary


ARGONAUT_FFI_FILES: dict[str, str] = {
    "src/Data/Argonaut/Core.fs": """module Data_Argonaut_Core_FFI

open System
open System.Collections.Generic

[<NoEquality; NoComparison>]
type JsonVal =
    | JNull
    | JBool of bool
    | JNum of float
    | JStr of string
    | JArr of obj[]
    | JObj of Map<string, obj>

let jsonNull = box JNull
let fromBoolean = fun (b: obj) -> box (JBool (unbox<bool> b))
let fromNumber = fun (n: obj) -> box (JNum (unbox<float> n))
let fromString = fun (s: obj) -> box (JStr (unbox<string> s))
let fromArray = fun (a: obj) -> box (JArr (unbox<obj[]> a))
let fromObject = fun (o: obj) -> box (JObj (unbox<Map<string, obj>> o))

let caseJsonImpl =
    fun (onNull: obj) ->
        box (fun (onBool: obj) ->
            box (fun (onNum: obj) ->
                box (fun (onStr: obj) ->
                    box (fun (onArr: obj) ->
                        box (fun (onObj: obj) ->
                            box (fun (j: obj) ->
                                match unbox<JsonVal> j with
                                | JNull -> sharpurs_apply onNull unitObj
                                | JBool b -> sharpurs_apply onBool (box b)
                                | JNum n -> sharpurs_apply onNum (box n)
                                | JStr s -> sharpurs_apply onStr (box s)
                                | JArr a -> sharpurs_apply onArr (box a)
                                | JObj m -> sharpurs_apply onObj (box m)))))))

let _caseJsonNull = fun (d: obj) -> fun (f: obj) -> fun (j: obj) ->
    match unbox<JsonVal> j with
    | JNull -> sharpurs_apply f unitObj
    | _ -> d

let _caseJsonBoolean = fun (d: obj) -> fun (f: obj) -> fun (j: obj) ->
    match unbox<JsonVal> j with
    | JBool b -> sharpurs_apply f (box b)
    | _ -> d

let _caseJsonNumber = fun (d: obj) -> fun (f: obj) -> fun (j: obj) ->
    match unbox<JsonVal> j with
    | JNum n -> sharpurs_apply f (box n)
    | _ -> d

let _caseJsonString = fun (d: obj) -> fun (f: obj) -> fun (j: obj) ->
    match unbox<JsonVal> j with
    | JStr s -> sharpurs_apply f (box s)
    | _ -> d

let _caseJsonArray = fun (d: obj) -> fun (f: obj) -> fun (j: obj) ->
    match unbox<JsonVal> j with
    | JArr a -> sharpurs_apply f (box a)
    | _ -> d

let _caseJsonObject = fun (d: obj) -> fun (f: obj) -> fun (j: obj) ->
    match unbox<JsonVal> j with
    | JObj m -> sharpurs_apply f (box m)
    | _ -> d

let private hexDigit (n: int) : string =
    match n &&& 0xF with
    | 0 -> "0" | 1 -> "1" | 2 -> "2" | 3 -> "3"
    | 4 -> "4" | 5 -> "5" | 6 -> "6" | 7 -> "7"
    | 8 -> "8" | 9 -> "9" | 10 -> "a" | 11 -> "b"
    | 12 -> "c" | 13 -> "d" | 14 -> "e" | _ -> "f"

let private appendEscapedString (buf: ResizeArray<string>) (s: string) =
    buf.Add("\\\"")
    let chars = s.ToCharArray()
    let mutable start = 0
    for i = 0 to chars.Length - 1 do
        let c = chars.[i]
        let code = int c
        if c = '"' || c = '\\\\' || code < 0x20 then
            if i > start then
                buf.Add(new System.String(chars, start, i - start))
            if c = '"' then buf.Add("\\\\\\\"")
            elif c = '\\\\' then buf.Add("\\\\\\\\")
            elif code = 8 then buf.Add("\\\\b")
            elif code = 9 then buf.Add("\\\\t")
            elif code = 10 then buf.Add("\\\\n")
            elif code = 12 then buf.Add("\\\\f")
            elif code = 13 then buf.Add("\\\\r")
            else buf.Add("\\\\u00" + hexDigit (code >>> 4) + hexDigit code)
            start <- i + 1
    if start = 0 then
        buf.Add(s)
    elif start < chars.Length then
        buf.Add(new System.String(chars, start, chars.Length - start))
    buf.Add("\\\"")

let rec private writeJsonValue (buf: ResizeArray<string>) (v: JsonVal) =
    match v with
    | JNull -> buf.Add("null")
    | JBool b -> buf.Add(if b then "true" else "false")
    | JNum n ->
        if System.Double.IsNaN n || System.Double.IsInfinity n then
            buf.Add("null")
        elif n = 0.0 then
            buf.Add("0")
        else
            buf.Add(string n)
    | JStr s -> appendEscapedString buf s
    | JArr arr ->
        buf.Add("[")
        for i = 0 to arr.Length - 1 do
            if i > 0 then buf.Add(",")
            writeJsonValue buf (unbox<JsonVal> arr.[i])
        buf.Add("]")
    | JObj m ->
        buf.Add("{")
        let mutable first = true
        Map.iter
            (fun k vObj ->
                if not first then buf.Add(",")
                first <- false
                appendEscapedString buf k
                buf.Add(":")
                writeJsonValue buf (unbox<JsonVal> vObj))
            m
        buf.Add("}")

let stringify = fun (j: obj) ->
    let buf = ResizeArray<string>()
    writeJsonValue buf (unbox<JsonVal> j)
    box (String.concat "" (buf.ToArray()))

let stringifyWithIndent = fun (_indent: obj) -> fun (j: obj) ->
    let buf = ResizeArray<string>()
    writeJsonValue buf (unbox<JsonVal> j)
    box (String.concat "" (buf.ToArray()))

let private jsonRank (v: JsonVal) : int =
    match v with
    | JNull -> 0
    | JBool _ -> 1
    | JNum _ -> 2
    | JStr _ -> 3
    | JArr _ -> 4
    | JObj _ -> 5

let rec private cmpJsonInt (a: JsonVal) (b: JsonVal) : int =
    let ra = jsonRank a
    let rb = jsonRank b
    if ra < rb then -1
    elif ra > rb then 1
    else
        match a, b with
        | JNull, JNull -> 0
        | JBool x, JBool y -> if x = y then 0 elif not x then -1 else 1
        | JNum x, JNum y -> if x = y then 0 elif x < y then -1 else 1
        | JStr x, JStr y ->
            let c = compare x y
            if c < 0 then -1 elif c > 0 then 1 else 0
        | JArr x, JArr y ->
            let n = min x.Length y.Length
            let mutable i = 0
            let mutable res = 0
            while i < n && res = 0 do
                res <- cmpJsonInt (unbox<JsonVal> x.[i]) (unbox<JsonVal> y.[i])
                i <- i + 1
            if res <> 0 then res
            elif x.Length < y.Length then -1
            elif x.Length > y.Length then 1
            else 0
        | JObj x, JObj y ->
            if x.Count < y.Count then -1
            elif x.Count > y.Count then 1
            else
                let ka = ResizeArray<string>(x.Count)
                Map.iter (fun k _ -> ka.Add(k)) x
                let kb = ResizeArray<string>(y.Count)
                Map.iter (fun k _ -> kb.Add(k)) y
                let mutable i = 0
                let mutable res = 0
                while i < ka.Count && res = 0 do
                    let kc = compare ka.[i] kb.[i]
                    if kc < 0 then res <- 1
                    elif kc > 0 then res <- -1
                    else res <- cmpJsonInt (unbox<JsonVal> (Map.find ka.[i] x)) (unbox<JsonVal> (Map.find kb.[i] y))
                    i <- i + 1
                res
        | _ -> 0

let _compare =
    fun (eqVal: obj) ->
        box (fun (gtVal: obj) ->
            box (fun (ltVal: obj) ->
                box (fun (a: obj) ->
                    box (fun (b: obj) ->
                        let c = cmpJsonInt (unbox<JsonVal> a) (unbox<JsonVal> b)
                        if c = 0 then eqVal elif c < 0 then ltVal else gtVal))))
""",
    "src/Data/Argonaut/Parser.fs": r"""module Data_Argonaut_Parser_FFI

open System
open System.Collections.Generic

let private hexVal (c: char) : int =
    if c >= '0' && c <= '9' then int c - int '0'
    elif c >= 'a' && c <= 'f' then int c - int 'a' + 10
    elif c >= 'A' && c <= 'F' then int c - int 'A' + 10
    else -1

let private parseHex4 (chars: char[]) (pos: int) : int =
    if pos + 4 > chars.Length then -1
    else
        let h0 = hexVal chars.[pos]
        let h1 = hexVal chars.[pos + 1]
        let h2 = hexVal chars.[pos + 2]
        let h3 = hexVal chars.[pos + 3]
        if h0 < 0 || h1 < 0 || h2 < 0 || h3 < 0 then -1
        else (h0 <<< 12) ||| (h1 <<< 8) ||| (h2 <<< 4) ||| h3

let private skipWs (chars: char[]) (len: int) (pos: int) : int =
    let mutable p = pos
    while p < len && (chars.[p] = ' ' || chars.[p] = '\n' || chars.[p] = '\r' || chars.[p] = '\t') do
        p <- p + 1
    p

let private parseString (chars: char[]) (len: int) (startPos: int) : Result<string * int, string> =
    // chars.[startPos] is '"'
    let mutable p = startPos + 1
    let contentStart = p
    let mutable hasEscape = false
    let mutable bad = false
    while p < len && not hasEscape && not bad && chars.[p] <> '"' do
        let c = chars.[p]
        if c = '\\' then
            hasEscape <- true
        elif int c < 0x20 then
            bad <- true
        else
            p <- p + 1
    if bad then
        Error "Unescaped control character in string"
    elif not hasEscape then
        if p >= len then Error "Unterminated string"
        else Ok (new System.String(chars, contentStart, p - contentStart), p + 1)
    else
        let buf = ResizeArray<char>(p - contentStart + 16)
        for k = contentStart to p - 1 do
            buf.Add(chars.[k])
        let mutable doneStr = false
        let mutable err = ""
        while p < len && not doneStr && err = "" do
            let c = chars.[p]
            if c = '"' then
                p <- p + 1
                doneStr <- true
            elif int c < 0x20 then
                err <- "Unescaped control character in string"
            elif c = '\\' then
                p <- p + 1
                if p >= len then
                    err <- "Unterminated escape sequence"
                else
                    let esc = chars.[p]
                    p <- p + 1
                    if esc = '"' then buf.Add('"')
                    elif esc = '\\' then buf.Add('\\')
                    elif esc = '/' then buf.Add('/')
                    elif esc = 'b' then buf.Add(char 8)
                    elif esc = 'f' then buf.Add(char 12)
                    elif esc = 'n' then buf.Add('\n')
                    elif esc = 'r' then buf.Add('\r')
                    elif esc = 't' then buf.Add('\t')
                    elif esc = 'u' then
                        let code = parseHex4 chars p
                        if code < 0 then
                            err <- "Invalid unicode escape"
                        else
                            p <- p + 4
                            if code >= 0xD800 && code <= 0xDBFF then
                                if p + 6 <= len && chars.[p] = '\\' && chars.[p + 1] = 'u' then
                                    let lo = parseHex4 chars (p + 2)
                                    if lo >= 0xDC00 && lo <= 0xDFFF then
                                        p <- p + 6
                                        let cp = 0x10000 + ((code - 0xD800) <<< 10) + (lo - 0xDC00)
                                        let s = System.Char.ConvertFromUtf32(cp)
                                        for ch in s.ToCharArray() do
                                            buf.Add(ch)
                                    else
                                        err <- "Invalid surrogate pair"
                                else
                                    err <- "Lone high surrogate"
                            elif code >= 0xDC00 && code <= 0xDFFF then
                                err <- "Lone low surrogate"
                            else
                                buf.Add(char code)
                    else
                        err <- "Invalid escape character"
            else
                buf.Add(c)
                p <- p + 1
        if err <> "" then Error err
        elif not doneStr then Error "Unterminated string"
        else Ok (new System.String(buf.ToArray()), p)

let private parseNumber (chars: char[]) (len: int) (startPos: int) : Result<float * int, string> =
    let mutable p = startPos
    let mutable neg = false
    if p < len && chars.[p] = '-' then
        neg <- true
        p <- p + 1
    if p >= len then
        Error "Unexpected end of number"
    else
        let mutable intAcc = 0L
        let mutable digits = 0
        let mutable valid = true
        if chars.[p] = '0' then
            p <- p + 1
            digits <- 1
        elif chars.[p] >= '1' && chars.[p] <= '9' then
            while p < len && chars.[p] >= '0' && chars.[p] <= '9' do
                if digits < 15 then
                    intAcc <- intAcc * 10L + int64 (int chars.[p] - int '0')
                digits <- digits + 1
                p <- p + 1
        else
            valid <- false
        if not valid then
            Error "Invalid number"
        else
            let mutable isFloat = false
            if p < len && chars.[p] = '.' then
                isFloat <- true
                p <- p + 1
                let fracStart = p
                while p < len && chars.[p] >= '0' && chars.[p] <= '9' do
                    p <- p + 1
                if p = fracStart then valid <- false
            if valid && p < len && (chars.[p] = 'e' || chars.[p] = 'E') then
                isFloat <- true
                p <- p + 1
                if p < len && (chars.[p] = '+' || chars.[p] = '-') then
                    p <- p + 1
                let expStart = p
                while p < len && chars.[p] >= '0' && chars.[p] <= '9' do
                    p <- p + 1
                if p = expStart then valid <- false
            if not valid then
                Error "Invalid number"
            elif not isFloat && digits <= 15 then
                let v = float intAcc
                Ok ((if neg then -v else v), p)
            else
                let sub = new System.String(chars, startPos, p - startPos)
                let mutable num = 0.0
                if System.Double.TryParse(sub, &num) && not (System.Double.IsNaN num) && not (System.Double.IsInfinity num) then
                    Ok (num, p)
                else
                    Error "Number out of range"

let rec private parseValue (chars: char[]) (len: int) (pos: int) : Result<obj * int, string> =
    let p = skipWs chars len pos
    if p >= len then
        Error "Unexpected end of JSON input"
    else
        let c = chars.[p]
        if c = '"' then
            match parseString chars len p with
            | Ok (s, next) -> Ok (box (Data_Argonaut_Core_FFI.JStr s), next)
            | Error e -> Error e
        elif c = '{' then
            let mutable cur = skipWs chars len (p + 1)
            if cur < len && chars.[cur] = '}' then
                Ok (box (Data_Argonaut_Core_FFI.JObj Map.empty<string, obj>), cur + 1)
            else
                let mutable m = Map.empty<string, obj>
                let mutable doneObj = false
                let mutable err = ""
                while not doneObj && err = "" do
                    if cur >= len || chars.[cur] <> '"' then
                        err <- "Expected object key string"
                    else
                        match parseString chars len cur with
                        | Error e -> err <- e
                        | Ok (k, afterKey) ->
                            let colonPos = skipWs chars len afterKey
                            if colonPos >= len || chars.[colonPos] <> ':' then
                                err <- "Expected ':' after object key"
                            else
                                match parseValue chars len (colonPos + 1) with
                                | Error e -> err <- e
                                | Ok (v, afterVal) ->
                                    m <- Map.add k v m
                                    let sepPos = skipWs chars len afterVal
                                    if sepPos >= len then
                                        err <- "Unterminated object"
                                    elif chars.[sepPos] = ',' then
                                        cur <- skipWs chars len (sepPos + 1)
                                    elif chars.[sepPos] = '}' then
                                        cur <- sepPos + 1
                                        doneObj <- true
                                    else
                                        err <- "Expected ',' or '}' in object"
                if err <> "" then Error err
                else Ok (box (Data_Argonaut_Core_FFI.JObj m), cur)
        elif c = '[' then
            let mutable cur = skipWs chars len (p + 1)
            if cur < len && chars.[cur] = ']' then
                Ok (box (Data_Argonaut_Core_FFI.JArr (Array.empty<obj>)), cur + 1)
            else
                let items = ResizeArray<obj>()
                let mutable doneArr = false
                let mutable err = ""
                while not doneArr && err = "" do
                    match parseValue chars len cur with
                    | Error e -> err <- e
                    | Ok (v, afterVal) ->
                        items.Add(v)
                        let sepPos = skipWs chars len afterVal
                        if sepPos >= len then
                            err <- "Unterminated array"
                        elif chars.[sepPos] = ',' then
                            cur <- sepPos + 1
                        elif chars.[sepPos] = ']' then
                            cur <- sepPos + 1
                            doneArr <- true
                        else
                            err <- "Expected ',' or ']' in array"
                if err <> "" then Error err
                else Ok (box (Data_Argonaut_Core_FFI.JArr (items.ToArray())), cur)
        elif c = 't' then
            if p + 4 <= len && chars.[p + 1] = 'r' && chars.[p + 2] = 'u' && chars.[p + 3] = 'e' then
                Ok (box (Data_Argonaut_Core_FFI.JBool true), p + 4)
            else
                Error "Invalid literal"
        elif c = 'f' then
            if p + 5 <= len && chars.[p + 1] = 'a' && chars.[p + 2] = 'l' && chars.[p + 3] = 's' && chars.[p + 4] = 'e' then
                Ok (box (Data_Argonaut_Core_FFI.JBool false), p + 5)
            else
                Error "Invalid literal"
        elif c = 'n' then
            if p + 4 <= len && chars.[p + 1] = 'u' && chars.[p + 2] = 'l' && chars.[p + 3] = 'l' then
                Ok (box Data_Argonaut_Core_FFI.JNull, p + 4)
            else
                Error "Invalid literal"
        elif c = '-' || (c >= '0' && c <= '9') then
            match parseNumber chars len p with
            | Ok (n, next) -> Ok (box (Data_Argonaut_Core_FFI.JNum n), next)
            | Error e -> Error e
        else
            Error "Unexpected token in JSON"

let _jsonParser =
    fun (left: obj) ->
        fun (right: obj) ->
            fun (strObj: obj) ->
                let s = unbox<string> strObj
                let chars = s.ToCharArray()
                let len = chars.Length
                match parseValue chars len 0 with
                | Error e -> sharpurs_apply left (box e)
                | Ok (v, next) ->
                    let tail = skipWs chars len next
                    if tail <> len then sharpurs_apply left (box "Unexpected trailing characters in JSON")
                    else sharpurs_apply right v
""",
    "src/Data/Argonaut/Decode/Parser.fs": """module Data_Argonaut_Decode_Parser_FFI

let textDecoderABI1 = box 1
let streamDecoderABI1 = box 1
let streamDecoderABI2 = box 1
let decodeJsonStringImpl = fun (_abi: obj) -> fun (fallback: obj) -> fun (_decoder: obj) -> fallback
""",
    "src/Data/Argonaut/Decode/Internal/Record.fs": """module Data_Argonaut_Decode_Internal_Record_FFI

let schemaDecoderABI1 = box 1

let recordNilImpl =
    fun (_left: obj) ->
        fun (_support: obj) ->
            fun (right: obj) ->
                fun (_object: obj) ->
                    fun (_proxy: obj) ->
                        sharpurs_apply right (box (Map.empty<string, obj>))

let recordConsImpl =
    fun (_reflect: obj) ->
        box (fun (_step: obj) ->
            box (fun (_tail: obj) ->
                box (fun (fallback: obj) ->
                    box (fun (_isRight: obj) ->
                        box (fun (_rightValue: obj) ->
                            box (fun (_right: obj) ->
                                box (fun (_left: obj) ->
                                    box (fun (_support: obj) ->
                                        box (fun (_nothing: obj) ->
                                            box (fun (_just: obj) -> fallback))))))))))

let typedInt = fun (_s: obj) -> fun (d: obj) -> d
let typedJson = fun (_s: obj) -> fun (d: obj) -> d
let typedNumber = fun (_s: obj) -> fun (d: obj) -> d
let typedString = fun (_s: obj) -> fun (d: obj) -> d
let typedBoolean = fun (_s: obj) -> fun (d: obj) -> d
let typedMaybe = fun (_s: obj) -> fun (_i: obj) -> fun (d: obj) -> d
let typedArray = fun (_s: obj) -> fun (_i: obj) -> fun (d: obj) -> d
let typedRecord = fun (_s: obj) -> fun (_r: obj) -> fun (d: obj) -> d
let typedObject = fun (_i: obj) -> fun (d: obj) -> fun (_r: obj) -> d
let borrowObject = fun (d: obj) -> fun (j: obj) -> sharpurs_apply d j
let typedFieldId = fun (_i: obj) -> fun (impl: obj) -> impl
let typedFieldMaybe = fun (_i: obj) -> fun (impl: obj) -> impl
let fieldStep = fun (_f: obj) -> fun (step: obj) -> step
let decodeFieldFast = fun (d: obj) -> fun (j: obj) -> sharpurs_apply d j
let getFieldImpl = fun (fallback: obj) -> fallback
let getFieldOptionalImpl = fun (fallback: obj) -> fallback
let getFieldOptionalNullableImpl = fun (fallback: obj) -> fallback
""",
}

SHARPURS_BASE_PACKAGES = [
    "prelude", "effect", "exceptions", "foldable-traversable", "st", "refs",
    "unsafe-coerce", "functions", "partial", "arrays", "strings", "integers",
    "enums", "foreign-object", "numbers", "record", "lazy", "control",
    "unfoldable", "ordered-collections",
]


def run_sharpurs_sources(
    label: str,
    main_module: str,
    work_dir: Path,
    ffi_files: dict[str, str],
    extra_sources: list[Path | str],
    env: dict[str, str],
    log_path: Path,
    spago_roots: list[Path] | None = None,
) -> Path:
    if work_dir.exists():
        shutil.rmtree(work_dir)
    ffi_dir = work_dir / "ffi"
    out_dir = work_dir / "output"
    ffi_dir.mkdir(parents=True)
    for rel, content in ffi_files.items():
        target = ffi_dir / rel
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_text(content)

    cmd: list[str | Path] = [
        DEFAULT_SHARPURS_BIN,
        "--main", main_module,
        "--output", out_dir,
        "--ffi", "ffi",
    ]
    for pkg in SHARPURS_BASE_PACKAGES:
        cmd += ["--sources", str(SHARPURS_PKGS_DIR / f"sharpurs-{pkg}/src/**/*.purs")]

    seen_pkgs = set(SHARPURS_BASE_PACKAGES)
    for spago_root in (spago_roots or [SPAGO_CACHE_146]):
        for d in sorted(spago_root.iterdir()):
            base = d.name.rsplit("-", 1)[0]
            if base in seen_pkgs:
                continue
            seen_pkgs.add(base)
            cmd += ["--sources", str(d / "src/**/*.purs")]

    for src in extra_sources:
        cmd += ["--sources", str(src)]

    run_cmd(label, cmd, work_dir, env, log_path, timeout=300)
    return out_dir / "Main"


def build_json_decoding(
    build_root: Path,
    tools: Path,
    env: dict[str, str],
) -> Path:
    ffi_files = dict(ARGONAUT_FFI_FILES)
    ffi_files["src/Test/JsonDecoding.fs"] = """module Test_JsonDecoding_FFI
let drive = fun (_p: obj) -> fun (_d: obj) -> fun (_dt: obj) -> fun (_e: obj) -> fun (_f: obj) -> box (fun () -> unitObj)
"""
    sharpurs_work = build_root / "diag-json-decoding-sharpurs"
    source_dir = run_sharpurs_sources(
        "json-decoding-sharpurs",
        "Test.JsonDecoding",
        sharpurs_work,
        ffi_files,
        [
            GOPURS_PKGS_DIR / "gopurs-argonaut-core/src/Data/Argonaut/Core.purs",
            GOPURS_PKGS_DIR / "gopurs-argonaut-core/src/Data/Argonaut/Parser.purs",
            GOPURS_PKGS_DIR / "gopurs-argonaut-codecs/src/**/*.purs",
            ROOT_DIR / "src/Test/JsonDecoding/JsonDecoding.purs",
        ],
        env,
        build_root / "logs/json-decoding-sharpurs.log",
    )

    wrapper_src = """module DiagJsonDecoding

let parse (text: string) : obj =
    sharpurs_apply Test_JsonDecoding_parse (box text)

let decode (json: obj) : obj =
    sharpurs_apply Test_JsonDecoding_decode json

let decodeText (text: string) : obj =
    sharpurs_apply Test_JsonDecoding_decodeText (box text)

let stringify (json: obj) : string =
    unbox<string> (sharpurs_apply Data_Argonaut_Core_stringify json)

let fingerprint (res: obj) : string =
    unbox<string> (sharpurs_apply Test_JsonDecoding_fingerprint res)
"""

    extractor = Extractor146(source_dir)
    chosen = extractor.closure(wrapper_src)

    proj_dir = build_root / "diag-json-decoding"
    if proj_dir.exists():
        shutil.rmtree(proj_dir)
    fsharp_dir = proj_dir / "fsharp"
    rust_dir = proj_dir / "rust"
    fsharp_dir.mkdir(parents=True)

    emitted_files = extractor.emit(chosen, fsharp_dir)
    shutil.copy2(ASSETS_DIR / "runtime_146.fs", fsharp_dir / "Sharpurs_Prelude.fs")
    for fname in emitted_files:
        if fname != "Sharpurs_Prelude.fs":
            adapt_generated_fs_file(fsharp_dir / fname)

    (fsharp_dir / "DiagJsonDecoding.fs").write_text(wrapper_src)
    (fsharp_dir / "NuGet.Config").write_text(NUGET_CONFIG)
    fsproj = fsharp_dir / "DiagJsonDecoding.fsproj"
    write_fable_fsproj(fsproj, emitted_files + ["DiagJsonDecoding.fs"], tools / "FSharp.Core.dll")

    print(f"[json-decoding] Extracted {len(emitted_files)} F# files", flush=True)

    run_cmd(
        "json-decoding-fable",
        [DEFAULT_DOTNET, tools / "fable.dll", fsproj, "--noCache", "--lang", "Rust", "--outDir", rust_dir],
        proj_dir,
        env,
        build_root / "logs/json-decoding-fable.log",
        timeout=300,
    )

    fable_lib_path = (build_root / "compiler/package/fable-library-rust").resolve()
    fable_modules_dir = rust_dir / "fable_modules"
    if fable_modules_dir.exists():
        shutil.rmtree(fable_modules_dir)

    generated_root = (rust_dir / "DiagJsonDecoding.rs").read_text()
    harness = (ASSETS_DIR / "diag_json_decoding.rs").read_text()
    (rust_dir / "main.rs").write_text(generated_root.rstrip() + "\n\n" + harness)

    (proj_dir / "Cargo.toml").write_text(f"""[package]
name = "polypurs-fable-json-decoding"
version = "0.1.0"
edition = "2024"

[[bin]]
name = "polypurs-fable-json-decoding"
path = "rust/main.rs"

[dependencies]
fable_library_rust = {{ path = {json.dumps(str(fable_lib_path))}, default-features = false, features = ["regexp"] }}
mimalloc = "0.1.32"
ryu-js = "1.0.3"
serde_json = "1.0.145"

[profile.release]
opt-level = 3
debug = false
lto = "thin"
""")

    run_cmd(
        "json-decoding-cargo",
        ["cargo", "build", "--offline", "--release", "--manifest-path", proj_dir / "Cargo.toml"],
        proj_dir,
        env,
        build_root / "logs/json-decoding-cargo.log",
        timeout=600,
    )

    binary = Path(env["CARGO_TARGET_DIR"]) / "release" / "polypurs-fable-json-decoding"
    if not binary.is_file():
        raise RuntimeError(f"Expected binary not found: {binary}")
    return binary


COREFN_FFI_FILES: dict[str, str] = {
    "src/PureScript/Backend/Optimizer/CoreFn.fs": """module PureScript_Backend_Optimizer_CoreFn_FFI

let compareQualifiedIdentImpl = fun (reference: obj) -> fun (a: obj) -> fun (b: obj) ->
    sharpurs_apply (sharpurs_apply reference a) b

let eqQualifiedIdentImpl = fun (reference: obj) -> fun (a: obj) -> fun (b: obj) ->
    sharpurs_apply (sharpurs_apply reference a) b
""",
    "src/PureScript/Backend/Optimizer/CoreFn/Json.fs": """module PureScript_Backend_Optimizer_CoreFn_Json_FFI

let isNonNegativeInteger = fun (vObj: obj) ->
    let v = unbox<float> vObj
    let ok = not (System.Double.IsNaN v) && not (System.Double.IsInfinity v) && v >= 0.0 && System.Math.Floor v = v
    box ok

let decodeTypeTableImpl = fun (typeTableJson: obj) ->
    sharpurs_apply PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeTypeTablePS typeTableJson

let decodeArrayImpl = fun (fallback: obj) -> fun (decoder: obj) -> fun (arr: obj) ->
    sharpurs_apply (sharpurs_apply fallback decoder) arr

let decodeAnnWithUsageImpl =
    fun (fallback: obj) ->
        fun (moduleName: obj) ->
            fun (typeTable: obj) ->
                fun (path: obj) ->
                    fun (json: obj) ->
                        sharpurs_apply (sharpurs_apply (sharpurs_apply (sharpurs_apply fallback moduleName) typeTable) path) json

let decodeModuleImpl = fun (fallback: obj) -> fun (_validate: obj) -> fun (json: obj) ->
    sharpurs_apply fallback json
""",
    "src/PureScript/Backend/Optimizer/CoreFn/Json/Text.fs": """module PureScript_Backend_Optimizer_CoreFn_Json_Text_FFI

let parseModuleTextImpl =
    fun (fallback: obj) ->
        fun (_validate: obj) ->
            fun (_printError: obj) ->
                fun (text: obj) ->
                    sharpurs_apply fallback text
""",
    "src/PureScript/Backend/Optimizer/CoreFn/Usage.fs": """module PureScript_Backend_Optimizer_CoreFn_Usage_FFI

let validateSourceUsageModuleImpl = fun (fallback: obj) -> fun (modVal: obj) ->
    sharpurs_apply fallback modVal
""",
    "src/PureScript/Backend/Optimizer/FfiSupport.fs": """module PureScript_Backend_Optimizer_FfiSupport_FFI

let compareStringImpl = fun (lt: obj) -> fun (eq: obj) -> fun (gt: obj) -> fun (x: obj) -> fun (y: obj) ->
    let c = compare (unbox<string> x) (unbox<string> y)
    if c < 0 then lt elif c > 0 then gt else eq

let compareIntImpl = fun (lt: obj) -> fun (eq: obj) -> fun (gt: obj) -> fun (x: obj) -> fun (y: obj) ->
    let a = unbox<int> x
    let b = unbox<int> y
    if a < b then lt elif a > b then gt else eq

let hashString = fun (s: obj) -> s

let findFfiFileImpl =
    fun (_ext: obj) ->
        fun (_extra: obj) ->
            fun (_ffi: obj) ->
                fun (_mod: obj) ->
                    fun (_path: obj) ->
                        box (fun () -> unitObj)
""",
}


def build_json_typed_ast(
    build_root: Path,
    tools: Path,
    env: dict[str, str],
) -> Path:
    ffi_files = dict(ARGONAUT_FFI_FILES)
    ffi_files.update(COREFN_FFI_FILES)
    ffi_files["src/Test/JsonTypedAst.fs"] = """module Test_JsonTypedAst_FFI
let drive = fun (_p: obj) -> fun (_d: obj) -> fun (_dt: obj) -> fun (_e: obj) -> fun (_f: obj) -> box (fun () -> unitObj)
"""
    sharpurs_work = build_root / "diag-json-typed-ast-sharpurs"
    source_dir = run_sharpurs_sources(
        "json-typed-ast-sharpurs",
        "Test.JsonTypedAst",
        sharpurs_work,
        ffi_files,
        [
            SHARPURS_PKGS_DIR / "sharpurs-nullable/src/**/*.purs",
            SPAGO_CACHE_JTA / "profunctor-lenses-8.0.0/src/**/*.purs",
            SPAGO_CACHE_JTA / "argonaut-traversals-10.0.0/src/**/*.purs",
            SPAGO_CACHE_JTA / "argonaut-9.0.0/src/**/*.purs",
            GOPURS_PKGS_DIR / "gopurs-argonaut-core/src/Data/Argonaut/Core.purs",
            GOPURS_PKGS_DIR / "gopurs-argonaut-core/src/Data/Argonaut/Parser.purs",
            GOPURS_PKGS_DIR / "gopurs-argonaut-codecs/src/**/*.purs",
            PBO_PURUST_DIR / "src/PureScript/Backend/Optimizer/FfiSupport.purs",
            PBO_PURUST_DIR / "src/PureScript/Backend/Optimizer/CoreFn.purs",
            PBO_PURUST_DIR / "src/PureScript/Backend/Optimizer/CoreFn/TypeTable.purs",
            PBO_PURUST_DIR / "src/PureScript/Backend/Optimizer/CoreFn/Usage.purs",
            PBO_PURUST_DIR / "src/PureScript/Backend/Optimizer/CoreFn/Json.purs",
            PBO_PURUST_DIR / "src/PureScript/Backend/Optimizer/CoreFn/Json/Text.purs",
            ROOT_DIR / "src/Test/JsonTypedAst/JsonTypedAst.purs",
        ],
        env,
        build_root / "logs/json-typed-ast-sharpurs.log",
        spago_roots=[SPAGO_CACHE_146],
    )

    wrapper_src = """module DiagJsonTypedAst

let parse (text: string) : obj =
    sharpurs_apply Test_JsonTypedAst_parse (box text)

let decode (json: obj) : obj =
    sharpurs_apply Test_JsonTypedAst_decode json

let decodeText (text: string) : obj =
    sharpurs_apply Test_JsonTypedAst_decodeText (box text)

let stringify (json: obj) : string =
    unbox<string> (sharpurs_apply Data_Argonaut_Core_stringify json)

let fingerprint (res: obj) : string =
    unbox<string> (sharpurs_apply Test_JsonTypedAst_fingerprint res)
"""

    extractor = Extractor146(source_dir)
    chosen = extractor.closure(wrapper_src)

    proj_dir = build_root / "diag-json-typed-ast"
    if proj_dir.exists():
        shutil.rmtree(proj_dir)
    fsharp_dir = proj_dir / "fsharp"
    rust_dir = proj_dir / "rust"
    fsharp_dir.mkdir(parents=True)

    emitted_files = extractor.emit(chosen, fsharp_dir)
    # Ensure TypeTable.fs precedes CoreFn.Json.fs (since Json.purs calls TypeTable via FFI)
    tt_name = "PureScript.Backend.Optimizer.CoreFn.TypeTable.fs"
    js_name = "PureScript.Backend.Optimizer.CoreFn.Json.fs"
    if tt_name in emitted_files and js_name in emitted_files:
        tt_idx = emitted_files.index(tt_name)
        js_idx = emitted_files.index(js_name)
        if tt_idx > js_idx:
            emitted_files.pop(tt_idx)
            emitted_files.insert(js_idx, tt_name)

    shutil.copy2(ASSETS_DIR / "runtime_146.fs", fsharp_dir / "Sharpurs_Prelude.fs")
    for fname in emitted_files:
        if fname != "Sharpurs_Prelude.fs":
            adapt_generated_fs_file(fsharp_dir / fname)

    (fsharp_dir / "DiagJsonTypedAst.fs").write_text(wrapper_src)
    (fsharp_dir / "NuGet.Config").write_text(NUGET_CONFIG)
    fsproj = fsharp_dir / "DiagJsonTypedAst.fsproj"
    write_fable_fsproj(fsproj, emitted_files + ["DiagJsonTypedAst.fs"], tools / "FSharp.Core.dll")

    print(f"[json-typed-ast] Extracted {len(emitted_files)} F# files", flush=True)

    run_cmd(
        "json-typed-ast-fable",
        [DEFAULT_DOTNET, tools / "fable.dll", fsproj, "--noCache", "--lang", "Rust", "--outDir", rust_dir],
        proj_dir,
        env,
        build_root / "logs/json-typed-ast-fable.log",
        timeout=300,
    )

    fable_lib_path = (build_root / "compiler/package/fable-library-rust").resolve()
    fable_modules_dir = rust_dir / "fable_modules"
    if fable_modules_dir.exists():
        shutil.rmtree(fable_modules_dir)

    generated_root = (rust_dir / "DiagJsonTypedAst.rs").read_text()
    harness = (ASSETS_DIR / "diag_json_typed_ast.rs").read_text()
    (rust_dir / "main.rs").write_text(generated_root.rstrip() + "\n\n" + harness)

    (proj_dir / "Cargo.toml").write_text(f"""[package]
name = "polypurs-fable-json-typed-ast"
version = "0.1.0"
edition = "2024"

[[bin]]
name = "polypurs-fable-json-typed-ast"
path = "rust/main.rs"

[dependencies]
fable_library_rust = {{ path = {json.dumps(str(fable_lib_path))}, default-features = false, features = ["regexp"] }}
flate2 = "1.1.9"
mimalloc = "0.1.32"
ryu-js = "1.0.3"
serde_json = "1.0.145"

[profile.release]
opt-level = 3
debug = false
lto = "thin"
""")

    run_cmd(
        "json-typed-ast-cargo",
        ["cargo", "build", "--offline", "--release", "--manifest-path", proj_dir / "Cargo.toml"],
        proj_dir,
        env,
        build_root / "logs/json-typed-ast-cargo.log",
        timeout=600,
    )

    binary = Path(env["CARGO_TARGET_DIR"]) / "release" / "polypurs-fable-json-typed-ast"
    if not binary.is_file():
        raise RuntimeError(f"Expected binary not found: {binary}")
    return binary


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", type=Path, default=DEFAULT_SHARPURS_MAIN)
    parser.add_argument("--build-root", type=Path, default=DEFAULT_BUILD_ROOT)
    parser.add_argument("--cargo-target", type=Path, default=DEFAULT_CARGO_TARGET)
    parser.add_argument("--dotnet", type=Path, default=DEFAULT_DOTNET)
    parser.add_argument("--fable-package", type=Path, default=DEFAULT_FABLE_PKG)
    parser.add_argument("--fable-source", type=Path, default=DEFAULT_FABLE_SRC)
    parser.add_argument("--target", choices=["all", "bench143", "array-indexing", "json-decoding", "json-typed-ast"], default="all")
    parser.add_argument("--subset", nargs="*", help="Optional subset of benchmark keys/labels for smoke tests")
    parser.add_argument("--check", action="store_true", help="Run --check-only after building")
    args = parser.parse_args()

    args.build_root.mkdir(parents=True, exist_ok=True)
    args.cargo_target.mkdir(parents=True, exist_ok=True)
    env = make_env(args.build_root, args.dotnet, args.cargo_target)
    tools = ensure_patched_fable(args.build_root, args.dotnet, args.fable_package, args.fable_source, env)
    if args.target in ("all", "bench143"):
        binary = build_bench143(args.source, args.build_root, tools, env, args.subset)
        print(f"Built {binary}", flush=True)
        if args.check:
            run_cmd("bench143-check", [binary, "--check-only"], args.build_root, env, timeout=300)
    if args.target in ("all", "array-indexing"):
        binary = build_array_indexing(args.source, args.build_root, tools, env)
        print(f"Built {binary}", flush=True)
        if args.check:
            run_cmd("array-indexing-check", [binary, "--check-only"], args.build_root, env, timeout=300)
    if args.target in ("all", "json-decoding"):
        binary = build_json_decoding(args.build_root, tools, env)
        print(f"Built {binary}", flush=True)
        if args.check:
            run_cmd("json-decoding-check", [binary, "--check-only"], args.build_root, env, timeout=300)
    if args.target in ("all", "json-typed-ast"):
        binary = build_json_typed_ast(args.build_root, tools, env)
        print(f"Built {binary}", flush=True)
        if args.check:
            run_cmd("json-typed-ast-check", [binary, "--check-only"], args.build_root, env, timeout=300)


if __name__ == "__main__":
    try:
        main()
    except Exception as exc:
        print(f"Build failed: {exc}", file=sys.stderr)
        sys.exit(1)
