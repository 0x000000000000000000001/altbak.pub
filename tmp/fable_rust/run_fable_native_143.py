#!/usr/bin/env python3
"""Build and measure all 143 hand-written F# benchmarks through unmodified stock Fable 5.17.2 -> Rust.

Combines:
  - NativeBench.fs   (14 core benchmarks)
  - NativeLibA.fs    (45 library benchmarks, indices 0..44)
  - NativeLibB.fs    (44 library benchmarks, indices 45..88)
  - NativeMacroA.fs  (20 macro benchmarks, indices 89..108)
  - NativeMacroB.fs  (20 macro benchmarks, indices 109..128)
"""
from __future__ import annotations

import argparse
import json
import os
from pathlib import Path
import shutil
import statistics
import subprocess
import sys
import xml.etree.ElementTree as ET

ROOT = Path(__file__).resolve().parents[2]
ASSETS = Path(__file__).resolve().parent
BUILD_ROOT = ROOT / "var/benchmark/fable-native-rust/suite143"

CORE_CASES = [
    ("AST Evaluation", "NativeBench", "runAstTree", 3, 7),
    ("Fibonacci", "NativeBench", "runFib", 10, 55),
    ("List Processing", "NativeBench", "runListOps", 900, 202950),
    ("Tail Call Optimization", "NativeBench", "runTCO", 100000, 100000),
    ("Deep Record Updates", "NativeBench", "runRecords", 10000, 20000),
    ("Ackermann", "NativeBench", "runAckermann", 3, 125),
    ("Church Numerals", "NativeBench", "runChurch", 10, 100000),
    ("Prime Sieve", "NativeBench", "runPrimes", 500, 21536),
    ("Red-Black Tree", "NativeBench", "runRBTree", 100000, 22),
    ("Polymorphism", "NativeBench", "runPolymorphism", 10000000, 10000000),
    ("State Monad", "NativeBench", "runStateMonad", 20, 1200),
    ("Lazy Evaluation", "NativeBench", "runLazyEvaluation", 1000, 1000000),
    ("Array Processing", "NativeBench", "runArrayOps", 900, 202950),
    ("RowToList", "NativeBench", "runRowToList", 10000, 5),
]

INPUT_N = {
    "ArrayMap10000": 10000, "ArrayFilter10000": 10000, "ArrayFoldlSum10000": 10000,
    "ArraySortDescending10000": 10000, "ArrayEqNeqLast10000": 10000, "ArrayAppend1000": 1000,
    "TraverseMaybe1000": 1000, "TraverseMaybeFailFirst1000": 1000, "TraverseMaybeFailLast1000": 1000,
    "StringCodeUnitsLengthUnicode1000": 1000, "StringCodePointsLengthUnicode1000": 1000,
    "StringIndexOfHit10000": 10000, "StringIndexOfMiss10000": 10000,
    "StringTakeCodePointsUnicode1500": 1000, "StringSplit1000": 1000, "StringConcat1000": 1000,
    "RecordSetSmall1000": 1000, "RecordSetMedium1000": 1000, "RecordSetLarge1000": 1000,
    "STRefWrite10000": 10000, "STRefModify10000": 10000,
    "EffectRefWrite10000": 10000, "EffectRefModify10000": 10000,
    "PurePatternMatch10000": 10000, "PureMutualRec1000": 1000, "PureAckermannCps33": 3,
    "PureListCons100000": 100000, "ArrayMapMaybe10000": 10000, "ArrayConcat100x100": 100,
    "ArrayZipUnzip10000": 10000, "ArraySTPush10000": 10000, "STArrayPeekPoke10000": 10000,
    "ForeignObjectFromFoldable1000": 1000, "ForeignObjectLookupLoop1000": 1000,
    "ForeignObjectUnion1000": 1000, "ForeignObjectMapFilter1000": 1000,
    "StringUnconsCountPrefix1k": 40, "StringReplaceAll1k": 100, "StringToLower1k": 40,
    "StringShowEscapes1k": 50, "StringRegexTokenize1k": 25,
    "FoldableTraverseEffect1000": 1000, "FoldableFoldMapString100": 100,
    "UnfoldableUnfoldrRange10000": 10000, "ExceptionsTryLoop100": 100,
    "ExceptionsThrowCatchLoop100": 100, "IntFromStringLoop1000": 1000,
    "NumberMathChain10000": 10000, "RecordMergeShow1000": 1000,
    "MapOrderedOps1000": 1000, "AstRewrite10000": 10000, "EnumFromTo10000": 10000,
    "FunctionsCurried5Loop10000": 10000, "FunctionsUncurriedFn5Loop10000": 10000,
    "NumberFromStringLoop1000": 1000, "NumberShowLoop1000": 1000,
    "FoldableFindLast10000": 10000, "FoldableTraverseWithIndex10000": 10000,
    "ArrayNub1000": 1000, "StringSort100": 100, "StringFromCodePointArray1k": 333,
    "LazyChain100": 100, "TransformersStateExceptEval1000": 1000,
    "TransformersReaderStateEffect1000": 1000, "TransformersWriterTell1000": 9,
    "EitherTraverse1000": 1000, "TailRecMEither10000": 10000,
    "TailRecMEffect10000": 10000, "MapStringKeys1000": 1000, "MapCompositeKey1000": 1000,
    "SetOps1000": 1000, "ParserCombinatorExpr100": 100, "GraphBfsTopo500": 500,
    "ListPipeline10000": 10000, "ListSortGroupBy2000": 2000,
    "ArraySortWithRecords2000": 2000, "ArrayPartitionSpan5000": 5000,
    "ArraySTSpliceSort5000": 5000, "TypeclassGeneric2000": 2000,
    "TypeclassPolyDispatch10000": 2500, "RecordBuilderRowOps1000": 1000,
    "IntBitsHash10000": 10000, "StringCharEnumFold2000": 63,
    "StringRegexReplaceFn500": 500, "FoldableFoldMEffect5000": 2500,
    "ClosuresComposeChain5000": 500, "MapUnionWithAsymmetric2000": 2000,
    "AstTraverseState2000": 2000, "ListSortGuardStruct1000": 1000,
    "PerceusRBTreeCk2000": 2000, "PerceusDeriv6": 6, "PerceusCFold12": 12,
    "PerceusNQueens9": 9, "PerceusQuicksortST4000": 4000, "VmStackMachine5000": 250,
    "VmBrainfuckInterp": 1, "DslExprEval500": 500, "DslRegexDeriv500": 500,
    "DslFreeRun2000": 2000, "DpEditDistance80": 80, "DpMatrixChain40": 40,
    "DpWildcardMatch100": 100, "SimGameOfLife32": 32, "GameSudokuSolver": 3,
    "GraphGridDijkstra24": 24, "GraphKruskalUf1000": 1000, "GraphHuffmanTree1000": 1000,
    "GraphWordLadderBfs": 1, "GeomRectSweep500": 500,
    "CacheLru2000": 2000, "CacheLfu2000": 2000, "TriePrefixScores1000": 1000,
    "BitsBloomFilter5000": 2500, "AlgoSlidingWindow5000": 5000,
    "NumDotProduct5000": 5000, "NumNBody50": 25, "NumKMeans200": 200,
    "NumImageBlur32": 32, "NumMatMul24": 24, "TextJsonPrinter500": 100,
    "TextJsonDiff200": 200, "TextCsvReport500": 500, "TextMarkdownRender200": 200,
    "TextLz77Rle1000": 1000, "AppInventoryReducer2000": 2000,
    "AppOrderBook1000": 1000, "AppBankLedger2000": 2000,
    "AppSalesJoin1000": 1000, "AppSpreadsheetEval200": 200,
    "OpticsProfunctor2000": 2000, "MtlTaglessAppM2000": 2000,
    "RowToListCodec2000": 2000, "VariantDispatch2000": 2000,
    "FoldStream2000": 2000,
}

FS_MODULES = ["NativeBench", "NativeLibA", "NativeLibB", "NativeMacroA", "NativeMacroB", "NativeAdv"]


def module_for_index(idx: int) -> str:
    if idx < 45:
        return "NativeLibA"
    if idx < 89:
        return "NativeLibB"
    if idx < 109:
        return "NativeMacroA"
    if idx < 129:
        return "NativeMacroB"
    return "NativeAdv"


def generate_main_rs(lib_cases: list[dict]) -> str:
    lines = [
        "#![allow(warnings)]",
        "#[global_allocator]",
        "static FABLE_BENCH_ALLOCATOR: mimalloc::MiMalloc = mimalloc::MiMalloc;",
        "",
        "mod NativeBench;",
        "mod NativeLibA;",
        "mod NativeLibB;",
        "mod NativeMacroA;",
        "mod NativeMacroB;",
        "mod NativeAdv;",
        "",
        "use fable_library_rust::Native_::Func1;",
        "use std::hint::black_box;",
        "use std::time::{Duration, Instant};",
        "",
        "struct CoreCase {",
        "    label: &'static str,",
        "    act: fn(i32) -> i32,",
        "    input: i32,",
        "    expected: i32,",
        "}",
        "",
        "struct PrepCase {",
        "    label: &'static str,",
        "    prepare: fn(i32) -> Func1<i32, i32>,",
        "    input: i32,",
        "    expected: i32,",
        "}",
        "",
        "const CORE_CASES: &[CoreCase] = &[",
    ]
    for label, mod, fn_name, inp, exp in CORE_CASES:
        lines.append(
            f'    CoreCase {{ label: {json.dumps(label)}, act: {mod}::{mod}::{fn_name}, input: {inp}, expected: {exp} }},'
        )
    lines.append("];")
    lines.append("")
    lines.append("const PREP_CASES: &[PrepCase] = &[")
    for idx, c in enumerate(lib_cases):
        short = c["module"].split(".")[-1]
        mod = module_for_index(idx)
        inp = INPUT_N[short]
        exp = c["expected"]
        lines.append(
            f'    PrepCase {{ label: {json.dumps(c["label"])}, prepare: {mod}::{mod}::prepare{short}, input: {inp}, expected: {exp} }},'
        )
    lines.append("];")
    lines.extend([
        "",
        "#[inline(never)]",
        "fn batch_core(act: fn(i32) -> i32, input: i32, iterations: u32) -> (Duration, i32) {",
        "    let act = black_box(act);",
        "    let mut result = 0;",
        "    let start = Instant::now();",
        "    for _ in 0..iterations {",
        "        result = black_box(act(black_box(input)));",
        "    }",
        "    (start.elapsed(), result)",
        "}",
        "",
        "#[inline(never)]",
        "fn batch_prep(act: &Func1<i32, i32>, input: i32, iterations: u32) -> (Duration, i32) {",
        "    let mut result = 0;",
        "    let start = Instant::now();",
        "    for _ in 0..iterations {",
        "        result = black_box(act(black_box(input)));",
        "    }",
        "    (start.elapsed(), result)",
        "}",
        "",
        "fn run_main() {",
        "    let check_only = std::env::args().any(|a| a == \"--check-only\");",
        "    let prepared: Vec<(&'static str, Func1<i32, i32>, i32, i32)> = PREP_CASES",
        "        .iter()",
        "        .map(|c| (c.label, (c.prepare)(black_box(c.input)), c.input, c.expected))",
        "        .collect();",
        "    if check_only {",
        "        for c in CORE_CASES {",
        "            let got = black_box((c.act)(black_box(c.input)));",
        "            assert_eq!(got, c.expected, \"Core mismatch {}: got {} expected {}\", c.label, got, c.expected);",
        "        }",
        "        for (label, act, input, expected) in &prepared {",
        "            let g1 = black_box(act(black_box(*input)));",
        "            assert_eq!(g1, *expected, \"Prep mismatch (call 1) {}: got {} expected {}\", label, g1, expected);",
        "            let g2 = black_box(act(black_box(*input)));",
        "            assert_eq!(g2, *expected, \"Prep mismatch (call 2) {}: got {} expected {}\", label, g2, expected);",
        "        }",
        '        println!("OK: all {} stock Fable 5.17.2 native benchmarks validated", CORE_CASES.len() + prepared.len());',
        "        return;",
        "    }",
        "    // 3 global warm-ups",
        "    for _ in 0..3 {",
        "        for c in CORE_CASES {",
        "            let got = black_box((c.act)(black_box(c.input)));",
        "            assert_eq!(got, c.expected, \"Warmup mismatch {}\", c.label);",
        "        }",
        "        for (label, act, input, expected) in &prepared {",
        "            let got = black_box(act(black_box(*input)));",
        "            assert_eq!(got, *expected, \"Warmup mismatch {}\", label);",
        "        }",
        "    }",
        "    let mut results: Vec<(&'static str, f64)> = Vec::with_capacity(CORE_CASES.len() + prepared.len());",
        "    for c in CORE_CASES {",
        "        for _ in 0..3 {",
        "            assert_eq!(black_box((c.act)(black_box(c.input))), c.expected);",
        "        }",
        "        let mut iterations = 1u32;",
        "        loop {",
        "            let (elapsed, res) = batch_core(c.act, c.input, iterations);",
        "            assert_eq!(res, c.expected);",
        "            if elapsed >= Duration::from_millis(10) || iterations >= 16_777_216 {",
        "                break;",
        "            }",
        "            iterations *= 2;",
        "        }",
        "        let mut best = Duration::MAX;",
        "        for _ in 0..10 {",
        "            let (elapsed, res) = batch_core(c.act, c.input, iterations);",
        "            assert_eq!(res, c.expected);",
        "            best = best.min(elapsed);",
        "        }",
        "        let us = best.as_secs_f64() * 1_000_000.0 / f64::from(iterations);",
        "        results.push((c.label, us));",
        "    }",
        "    for (label, act, input, expected) in &prepared {",
        "        for _ in 0..3 {",
        "            assert_eq!(black_box(act(black_box(*input))), *expected);",
        "        }",
        "        let mut iterations = 1u32;",
        "        loop {",
        "            let (elapsed, res) = batch_prep(act, *input, iterations);",
        "            assert_eq!(res, *expected);",
        "            if elapsed >= Duration::from_millis(10) || iterations >= 16_777_216 {",
        "                break;",
        "            }",
        "            iterations *= 2;",
        "        }",
        "        let mut best = Duration::MAX;",
        "        for _ in 0..10 {",
        "            let (elapsed, res) = batch_prep(act, *input, iterations);",
        "            assert_eq!(res, *expected);",
        "            best = best.min(elapsed);",
        "        }",
        "        let us = best.as_secs_f64() * 1_000_000.0 / f64::from(iterations);",
        "        results.push((label, us));",
        "    }",
        "    print!(\"{{\");",
        "    for (i, (label, us)) in results.iter().enumerate() {",
        "        if i > 0 { print!(\",\"); }",
        "        print!(\"\\\"{}\\\":{:.6}\", label, us);",
        "    }",
        "    println!(\"}}\");",
        "}",
        "",
        "fn main() {",
        "    std::thread::Builder::new()",
        "        .name(\"fable-native-143\".into())",
        "        .stack_size(1024 * 1024 * 1024)",
        "        .spawn(run_main)",
        "        .expect(\"spawn\")",
        "        .join()",
        "        .expect(\"join\");",
        "}",
    ])
    return "\n".join(lines) + "\n"


def build(dotnet: Path, fable_pkg: Path) -> Path:
    lib_cases = json.loads((ROOT / "bin/benchmark/cases.json").read_text())[14:]
    BUILD_ROOT.mkdir(parents=True, exist_ok=True)
    fsharp = BUILD_ROOT / "fsharp"
    rust = BUILD_ROOT / "rust"
    if fsharp.exists():
        shutil.rmtree(fsharp)
    if rust.exists():
        shutil.rmtree(rust)
    fsharp.mkdir()
    for mod in FS_MODULES:
        shutil.copy2(ASSETS / f"{mod}.fs", fsharp / f"{mod}.fs")
    (fsharp / "NuGet.Config").write_text("<configuration><packageSources><clear/></packageSources></configuration>\n")
    tools = fable_pkg / "tools/net10.0/any"
    project = ET.Element("Project", Sdk="Microsoft.NET.Sdk")
    pg = ET.SubElement(project, "PropertyGroup")
    for k, v in {
        "TargetFramework": "net10.0",
        "EnableDefaultCompileItems": "false",
        "DisableImplicitFSharpCoreReference": "true",
    }.items():
        ET.SubElement(pg, k).text = v
    items = ET.SubElement(project, "ItemGroup")
    for mod in FS_MODULES:
        ET.SubElement(items, "Compile", Include=f"{mod}.fs")
    ref = ET.SubElement(items, "Reference", Include="FSharp.Core")
    ET.SubElement(ref, "HintPath").text = str(tools / "FSharp.Core.dll")
    ET.indent(project)
    fsproj = fsharp / "NativeSuite143.fsproj"
    ET.ElementTree(project).write(fsproj, encoding="unicode")

    env = os.environ.copy()
    env.update({
        "DOTNET_CLI_HOME": str(BUILD_ROOT / "dotnet-home"),
        "DOTNET_ROOT": str(dotnet.parent),
        "DOTNET_SKIP_FIRST_TIME_EXPERIENCE": "1",
        "DOTNET_CLI_TELEMETRY_OPTOUT": "1",
        "DOTNET_NOLOGO": "1",
        "DOTNET_GENERATE_ASPNET_CERTIFICATE": "false",
        "CARGO_TARGET_DIR": str(BUILD_ROOT / "target"),
        "PATH": str(dotnet.parent) + os.pathsep + env.get("PATH", ""),
    })
    print(f"[01-fable-rust] compiling {len(FS_MODULES)} F# modules ({len(CORE_CASES) + len(lib_cases)} benchmarks) with unmodified stock Fable 5.17.2...", flush=True)
    subprocess.run(
        [str(dotnet), str(tools / "fable.dll"), str(fsproj), "--noCache", "--lang", "Rust", "--outDir", str(rust)],
        cwd=BUILD_ROOT, env=env, check=True,
    )
    # Strip inner `#![...]` crate attributes from submodule files (valid only at crate root in Rust)
    for mod in FS_MODULES:
        mod_rs = rust / f"{mod}.rs"
        cleaned = "\n".join(
            line for line in mod_rs.read_text().splitlines()
            if not line.lstrip().startswith("#![")
        ) + "\n"
        mod_rs.write_text(cleaned)
    (rust / "main.rs").write_text(generate_main_rs(lib_cases))
    (BUILD_ROOT / "Cargo.toml").write_text('''[package]
name = "polypurs-fable-native-143"
version = "0.1.0"
edition = "2024"

[[bin]]
name = "polypurs-fable-native-143"
path = "rust/main.rs"

[dependencies]
fable_library_rust = { path = "rust/fable_modules/fable-library-rust", default-features = false, features = ["regexp"] }
mimalloc = "0.1.32"

[profile.release]
opt-level = 3
debug = false
lto = "thin"
''')
    print("[02-cargo-release] compiling Rust binary...", flush=True)
    subprocess.run(
        ["cargo", "build", "--offline", "--release", "--manifest-path", str(BUILD_ROOT / "Cargo.toml")],
        cwd=BUILD_ROOT, env=env, check=True,
    )
    binary = BUILD_ROOT / "target/release/polypurs-fable-native-143"
    print(f"[03-check-only] validating all {len(CORE_CASES) + len(lib_cases)} exact oracles...", flush=True)
    subprocess.run([str(binary), "--check-only"], cwd=BUILD_ROOT, check=True)
    return binary


def measure(binary: Path, processes: int = 3) -> dict:
    runs = []
    for p in range(1, processes + 1):
        print(f"[run {p}/{processes}] measuring all 143 stock Fable benchmarks...", flush=True)
        out = subprocess.check_output([str(binary)], cwd=BUILD_ROOT, text=True).strip()
        runs.append(json.loads(out))
    labels = list(runs[0].keys())
    medians = {lbl: statistics.median([r[lbl] for r in runs]) for lbl in labels}
    return {"medians": medians, "processes": runs}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--build-only", action="store_true")
    parser.add_argument("--run-only", action="store_true")
    parser.add_argument("--processes", type=int, default=3)
    parser.add_argument("--output", type=Path)
    parser.add_argument("--dotnet", type=Path, default=Path("/Users/0x1/.dotnet10/dotnet"))
    parser.add_argument("--fable-package", type=Path, default=Path("/Users/0x1/.nuget/packages/fable/5.17.2"))
    args = parser.parse_args()

    binary = BUILD_ROOT / "target/release/polypurs-fable-native-143"
    if not args.run_only:
        binary = build(args.dotnet, args.fable_package)
    if args.build_only:
        return
    data = measure(binary, processes=args.processes)
    total_ms = sum(data["medians"].values()) / 1000.0
    print(f"Stock Fable 5.17.2 native 143-bench total: {total_ms:.2f} ms", flush=True)
    if args.output:
        args.output.parent.mkdir(parents=True, exist_ok=True)
        args.output.write_text(json.dumps(data, indent=2) + "\n")


if __name__ == "__main__":
    main()
