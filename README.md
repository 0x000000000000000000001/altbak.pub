# 🌈 PureScript universal multi-runtime benchmark

## Project goal
This project is a **proof of concept** demonstrating the power of abstraction and portability offered by **PureScript**. The goal is to show how the exact same pure functional code (without any manual FFI) can be compiled and executed natively on radically different ecosystems. Backends consume either standard `CoreFn` or, for the local AOT backends, the typed `TAST/tcorefn` representation exported by a local PureScript fork (may be subject to an official PR soon).

## Contents

- [Core stresstest (pure computational)](#core-stresstest-benchmark-results-pure-computational)
  - [JavaScript](#javascript)
  - [Go](#go)
  - [Scheme](#scheme)
  - [Erlang](#erlang)
  - [PHP](#php)
  - [Rust](#rust)
  - [F#/C#](#fc)
  - [Java](#java)
  - [Koka](#koka)
  - [Haskell](#haskell)
  - [OCaml](#ocaml)
  - [C++](#c)
  - [C (reference)](#c-reference)
- [Extended (I/O, mutability, async)](#extended-benchmark-results-io-mutability-async)
  - [Extended results](#extended-results)
- [Applications](#application-benchmark-results)
  - [... to Go (instead of JS)](#-to-go-instead-of-js)
- [Rewrites](#rewrite-benchmark-results)
  - [From PHP](#from-php)
- [Compilation times](#compilation-times)
  - [... to anything](#-to-anything)
    - [Frontend (`purs` vs `iris` vs `mu`)](#frontend-purescript--corefn--tast-target-agnostic)
    - [Focus on `b8x` (JS vs Go vs PHP end-to-end)](#focus-on-b8x-js-vs-go-vs-php-end-to-end-compilation-2711-modules-testmain)
  - [... to Go](#-to-go)
    - [Focus on `gopurs` & `googoo`](#focus-on-gopurs--googoo-where-compilation-works-on-both-sides)
  - [... to Rust](#-to-rust)
  - [... to PHP](#-to-php)

## Comprehensive benchmarks
The benchmark suite runs a **wide variety** of computationally intensive tasks: AST evaluation, massive list processing, tail call optimization, deep record updates... These tests apply massive **pressure** on the call stack, garbage collector, disk I/O, event loops, and runtime execution engines to measure the raw ability of the compiler and the underlying virtual machine.

**Methodology (generality & empiricism):** Across every target language in this suite, benchmarks serve strictly as empirical diagnostic probes—paired with generated-code inspection and CPU/allocation profiling—to uncover structural bottlenecks (boxing, closures, monadic overhead, ownership, loop lowering, data-structure dispatch). Every optimization added to a backend, `purescript-backend-optimizer`, or `mu` must remain a **general, semantics-preserving pass**, never a narrow pattern match tailored to an individual benchmark.

> [!NOTE]
> **Legend**
>
> - **Status:** **Stable** = optimized · **WIP** = in progress.
> - **Charts (SVGs):** each target section's charts cover its **Stable** benchmarks (or **WIP** when a section has 0 Stable benchmarks); the `C (reference)` summary compares full-suite totals.
> - **Runners (`bin/*/run`):** run **Stable** benchmarks by default; pass `--wip-included` to include **WIP**.
> - **Ratios:** `/C` (idiomatic C11, `clang -O3`) · `/JS` (1st JS column) · `/PHP` (PHP reference) — **`< 1x` faster, `> 1x` slower**.
> - **Stats:** `μ` = mean · `Q₂` = median · `G` = geometric mean · `Q₄` = max (worst case) — matched cases only, from raw timings.
> - **Totals:** sum of per-test medians (unmeasured `—` rows excluded).
> - **Symbols:** `—` = N/A or unavailable (never 0) · `n=a/b` = measured / listed cases.
> - **Inputs:** opaque at runtime (no constant-folding of driver inputs).

### Core stresstest benchmark results (pure computational)

**Pure computational tests (`src/`)** run each target's **Stable** benchmarks by default (`./bin/<target>/run`), or **Stable + WIP** with `--wip-included`.

#### JavaScript

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/core-javascript-dark.svg?v=e4d2ead0">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/core-javascript-light.svg?v=9a33815c">
  <img alt="JavaScript core benchmarks total (lower is better)" src="docs/assets/charts/core-javascript-light.svg?v=9a33815c">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/core-javascript-ratio-c-dark.svg?v=857c88da">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/core-javascript-ratio-c-light.svg?v=76409303">
  <img alt="JavaScript core benchmarks ratio vs C (lower is better)" src="docs/assets/charts/core-javascript-ratio-c-light.svg?v=76409303">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/core-javascript-ratio-js-dark.svg?v=6372fd28">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/core-javascript-ratio-js-light.svg?v=52b02394">
  <img alt="JavaScript core benchmarks ratio vs JS (lower is better)" src="docs/assets/charts/core-javascript-ratio-js-light.svg?v=52b02394">
</picture>

JS Benchmark            | Hand-written PureScript<br>↓<br>[official](https://github.com/purescript/purescript)<br>↓<br>JS<br>↓<br>V8 JIT | Hand-written PureScript<br>↓<br>[Arista](https://github.com/aristanetworks/purescript-backend-optimizer)<br>↓<br>JS<br>↓<br>V8 JIT | Hand-written FP-style JS FFI<br>↓<br>[official](https://github.com/purescript/purescript)<br>↓<br>JS<br>↓<br>V8 JIT | Hand-written imperative JS FFI<br>↓<br>[official](https://github.com/purescript/purescript)<br>↓<br>JS<br>↓<br>V8 JIT |
----------------------- | ---------------------- | ------------------ | ---------------------- | ---------------------------- |
| [AST Evaluation](src/Test/AstTree/AstTree.purs) | 0.26 μs | 0.19 μs | 0.20 μs | 0.22 μs |
| ↳ /C | 2.67x | 1.95x | 2.03x | 2.27x |
| ↳ /JS | — | 0.73x | 0.76x | 0.85x |
| [Fibonacci](src/Test/Fib/Fib.purs) | 0.30 μs | 0.31 μs | 0.31 μs | 0.37 μs |
| ↳ /C | 3.88x | 3.98x | 4.03x | 4.75x |
| ↳ /JS | — | 1.02x | 1.04x | 1.22x |
| [List Processing](src/Test/ListOps/ListOps.purs) | 8.64 μs | 5.06 μs | 19.06 μs | 0.49 μs |
| ↳ /C | 7407.51x | 4338.64x | 16345.95x | 423.43x |
| ↳ /JS | — | 0.59x | 2.21x | 0.057x |
| [Tail Call Optimization](src/Test/TCO/TCO.purs) | 187.10 μs | 151.13 μs | 65.91 μs | 68.31 μs |
| ↳ /C | 5.77x | 4.66x | 2.03x | 2.11x |
| ↳ /JS | — | 0.81x | 0.35x | 0.37x |
| [Deep Record Updates](src/Test/Records/Records.purs) | 74.34 μs | 134.11 μs | 42.07 μs | 7.69 μs |
| ↳ /C | 22.99x | 41.47x | 13.01x | 2.38x |
| ↳ /JS | — | 1.80x | 0.57x | 0.10x |
| [Ackermann](src/Test/Ackermann/Ackermann.purs) | 66.77 μs | 64.40 μs | 38.25 μs | 38.48 μs |
| ↳ /C | 4.09x | 3.95x | 2.35x | 2.36x |
| ↳ /JS | — | 0.96x | 0.57x | 0.58x |
| [Church Numerals](src/Test/Church/Church.purs) | 1269.89 μs | 1242.29 μs | 1337.51 μs | 49.63 μs |
| ↳ /C | 1124222.16x | 1099793.63x | 1184090.18x | 43937.12x |
| ↳ /JS | — | 0.98x | 1.05x | 0.039x |
| [Prime Sieve](src/Test/Primes/Primes.purs) | 58.01 μs | 26.99 μs | 86.33 μs | 0.65 μs |
| ↳ /C | 785.72x | 365.56x | 1169.25x | 8.82x |
| ↳ /JS | — | 0.47x | 1.49x | 0.011x |
| [Red-Black Tree](src/Test/RBTree/RBTree.purs) | 84263.21 μs | 47272.88 μs | 24486.83 μs | 27249.58 μs |
| ↳ /C | 23.26x | 13.05x | 6.76x | 7.52x |
| ↳ /JS | — | 0.56x | 0.29x | 0.32x |
| [Polymorphism](src/Test/Polymorphism/Polymorphism.purs) | 11836.88 μs | 7368.38 μs | 4843.00 μs | 2805.25 μs |
| ↳ /C | 10231315.57x | 6368925.07x | 4186093.15x | 2424744.54x |
| ↳ /JS | — | 0.62x | 0.41x | 0.24x |
| [State Monad](src/Test/StateMonad/StateMonad.purs) | 47.34 μs | 10.95 μs | 46.87 μs | 0.42 μs |
| ↳ /C | 41715.85x | 9646.29x | 41302.64x | 368.16x |
| ↳ /JS | — | 0.23x | 0.99x | 0.0088x |
| [Lazy Evaluation](src/Test/LazyEvaluation/LazyEvaluation.purs) | 14058.08 μs | 10604.88 μs | 17513.12 μs | 321.48 μs |
| ↳ /C | 12384765.90x | 9342588.52x | 15428557.21x | 283212.72x |
| ↳ /JS | — | 0.75x | 1.25x | 0.023x |
| [Array Processing](src/Test/ArrayOps/ArrayOps.purs) | 7.07 μs | 3.75 μs | 3.12 μs | 0.50 μs |
| ↳ /C | 5108.96x | 2709.90x | 2254.97x | 360.05x |
| ↳ /JS | — | 0.53x | 0.44x | 0.070x |
| [RowToList](src/Test/RowToList/RowToList.purs) | 0.035 μs | 0.017 μs | 0.060 μs | 0.020 μs |
| ↳ /C | 30.66x | 14.83x | 51.86x | 17.69x |
| ↳ /JS | — | 0.48x | 1.69x | 0.58x |
| [array/map-10000](src/Test/ArrayMap10000/ArrayMap10000.purs) | 121.94 μs | 144.60 μs | 92.20 μs | 12.93 μs |
| ↳ /C | 271.66x | 322.15x | 205.40x | 28.82x |
| ↳ /JS | — | 1.19x | 0.76x | 0.11x |
| [array/filter-10000](src/Test/ArrayFilter10000/ArrayFilter10000.purs) | 127.59 μs | 130.46 μs | 74.63 μs | 18.58 μs |
| ↳ /C | 27.55x | 28.17x | 16.11x | 4.01x |
| ↳ /JS | — | 1.02x | 0.58x | 0.15x |
| [array/foldl-sum-10000](src/Test/ArrayFoldlSum10000/ArrayFoldlSum10000.purs) | 70.25 μs | 70.22 μs | 44.01 μs | 3.32 μs |
| ↳ /C | 243.58x | 243.49x | 152.60x | 11.51x |
| ↳ /JS | — | 1.00x | 0.63x | 0.047x |
| [array/sort-descending-10000](src/Test/ArraySortDescending10000/ArraySortDescending10000.purs) | 561.69 μs | 517.87 μs | 114.68 μs | 78.30 μs |
| ↳ /C | 197.40x | 182.00x | 40.30x | 27.52x |
| ↳ /JS | — | 0.92x | 0.20x | 0.14x |
| [array/eq-neq-last-10000](src/Test/ArrayEqNeqLast10000/ArrayEqNeqLast10000.purs) | 51.63 μs | 50.71 μs | 41.04 μs | 5.03 μs |
| ↳ /C | 77.00x | 75.63x | 61.20x | 7.49x |
| ↳ /JS | — | 0.98x | 0.79x | 0.097x |
| [array/append-1000](src/Test/ArrayAppend1000/ArrayAppend1000.purs) | 30.20 μs | 31.05 μs | 2.05 μs | 2.40 μs |
| ↳ /C | 346.69x | 356.43x | 23.56x | 27.52x |
| ↳ /JS | — | 1.03x | 0.068x | 0.079x |
| [foldable/traverse-maybe-1000](src/Test/TraverseMaybe1000/TraverseMaybe1000.purs) | 80.61 μs | 81.04 μs | 49.83 μs | 1.39 μs |
| ↳ /C | 1822.20x | 1832.03x | 1126.52x | 31.40x |
| ↳ /JS | — | 1.01x | 0.62x | 0.017x |
| [foldable/traverse-maybe-fail-first-1000](src/Test/TraverseMaybeFailFirst1000/TraverseMaybeFailFirst1000.purs) | 68.35 μs | 65.14 μs | 42.18 μs | 1.07 μs |
| ↳ /C | 50737.46x | 48355.34x | 31306.38x | 791.99x |
| ↳ /JS | — | 0.95x | 0.62x | 0.016x |
| [foldable/traverse-maybe-fail-last-1000](src/Test/TraverseMaybeFailLast1000/TraverseMaybeFailLast1000.purs) | 68.01 μs | 64.65 μs | 42.45 μs | 1.08 μs |
| ↳ /C | 198.60x | 188.77x | 123.96x | 3.14x |
| ↳ /JS | — | 0.95x | 0.62x | 0.016x |
| [string/cu-length-unicode-1000](src/Test/StringCodeUnitsLengthUnicode1000/StringCodeUnitsLengthUnicode1000.purs) | 0.010 μs | 0.0087 μs | 0.019 μs | 0.020 μs |
| ↳ /C | 8.99x | 7.76x | 17.26x | 17.40x |
| ↳ /JS | — | 0.86x | 1.92x | 1.94x |
| [string/cp-length-unicode-1000](src/Test/StringCodePointsLengthUnicode1000/StringCodePointsLengthUnicode1000.purs) | 37.44 μs | 37.44 μs | 37.09 μs | 8.54 μs |
| ↳ /C | 30.56x | 30.56x | 30.27x | 6.97x |
| ↳ /JS | — | 1.00x | 0.99x | 0.23x |
| [string/indexOf-hit-10000](src/Test/StringIndexOfHit10000/StringIndexOfHit10000.purs) | 0.19 μs | 0.19 μs | 0.19 μs | 0.19 μs |
| ↳ /C | 0.17x | 0.17x | 0.18x | 0.17x |
| ↳ /JS | — | 0.99x | 1.02x | 1.00x |
| [string/indexOf-miss-10000](src/Test/StringIndexOfMiss10000/StringIndexOfMiss10000.purs) | 63.80 μs | 63.97 μs | 63.94 μs | 63.72 μs |
| ↳ /C | 50.22x | 50.36x | 50.33x | 50.17x |
| ↳ /JS | — | 1.00x | 1.00x | 1.00x |
| [string/cp-take-unicode-1500](src/Test/StringTakeCodePointsUnicode1500/StringTakeCodePointsUnicode1500.purs) | 45.28 μs | 44.96 μs | 42.10 μs | 21.01 μs |
| ↳ /C | 67.62x | 67.15x | 62.87x | 31.38x |
| ↳ /JS | — | 0.99x | 0.93x | 0.46x |
| [string/split-1000](src/Test/StringSplit1000/StringSplit1000.purs) | 145.33 μs | 144.87 μs | 138.40 μs | 24.69 μs |
| ↳ /C | 61.12x | 60.93x | 58.21x | 10.38x |
| ↳ /JS | — | 1.00x | 0.95x | 0.17x |
| [string/concat-1000](src/Test/StringConcat1000/StringConcat1000.purs) | 47.71 μs | 46.52 μs | 42.64 μs | 11.85 μs |
| ↳ /C | 49.52x | 48.28x | 44.25x | 12.30x |
| ↳ /JS | — | 0.97x | 0.89x | 0.25x |
| [record/set-small-1000](src/Test/RecordSetSmall1000/RecordSetSmall1000.purs) | 2.44 μs | 4.37 μs | 4.32 μs | 0.72 μs |
| ↳ /C | 2115.43x | 3783.88x | 3743.89x | 627.60x |
| ↳ /JS | — | 1.79x | 1.77x | 0.30x |
| [record/set-medium-1000](src/Test/RecordSetMedium1000/RecordSetMedium1000.purs) | 4.55 μs | 9.34 μs | 9.04 μs | 0.71 μs |
| ↳ /C | 3925.98x | 8055.82x | 7792.43x | 615.50x |
| ↳ /JS | — | 2.05x | 1.98x | 0.16x |
| [record/set-large-1000](src/Test/RecordSetLarge1000/RecordSetLarge1000.purs) | 7.03 μs | 14.73 μs | 14.38 μs | 0.72 μs |
| ↳ /C | 5082.04x | 10649.92x | 10395.32x | 521.37x |
| ↳ /JS | — | 2.10x | 2.05x | 0.10x |
| [st/ref-write-10000](src/Test/STRefWrite10000/STRefWrite10000.purs) | 463.87 μs | 106.02 μs | 2.44 μs | 2.48 μs |
| ↳ /C | 411880.79x | 94139.57x | 2164.35x | 2200.57x |
| ↳ /JS | — | 0.23x | 0.0053x | 0.0053x |
| [st/ref-modify-10000](src/Test/STRefModify10000/STRefModify10000.purs) | 513.20 μs | 106.03 μs | 31.67 μs | 3.41 μs |
| ↳ /C | 456430.14x | 94302.67x | 28169.48x | 3031.43x |
| ↳ /JS | — | 0.21x | 0.062x | 0.0066x |
| [effect/ref-write-10000](src/Test/EffectRefWrite10000/EffectRefWrite10000.purs) | 155.67 μs | 102.38 μs | 2.39 μs | 2.56 μs |
| ↳ /C | 138936.00x | 91369.69x | 2131.25x | 2287.29x |
| ↳ /JS | — | 0.66x | 0.015x | 0.016x |
| [effect/ref-modify-10000](src/Test/EffectRefModify10000/EffectRefModify10000.purs) | 211.84 μs | 113.53 μs | 31.14 μs | 3.52 μs |
| ↳ /C | 189492.19x | 101548.30x | 27857.21x | 3151.35x |
| ↳ /JS | — | 0.54x | 0.15x | 0.017x |
| [Array Indexing](src/Test/ArrayIndexing/ArrayIndexing.purs) | 25303.33 μs | 13027.00 μs | 5986.71 μs | 3899.42 μs |
| ↳ /C | 3.84x | 1.98x | 0.91x | 0.59x |
| ↳ /JS | — | 0.51x | 0.24x | 0.15x |
| [JSON to Typed AST](src/Test/JsonTypedAst/JsonTypedAst.purs) | 80646.58 μs | 63267.67 μs | 24223.88 μs | 23845.50 μs |
| ↳ /C | 7.64x | 5.99x | 2.29x | 2.26x |
| ↳ /JS | — | 0.78x | 0.30x | 0.30x |
| [JSON Decoding](src/Test/JsonDecoding/JsonDecoding.purs) | 9283.94 μs | 6252.79 μs | 2210.58 μs | 1733.83 μs |
| ↳ /C | 14.12x | 9.51x | 3.36x | 2.64x |
| ↳ /JS | — | 0.67x | 0.24x | 0.19x |
| [pure/pattern-match-10000](src/Test/PurePatternMatch10000/PurePatternMatch10000.purs) | 124.32 μs | 76.74 μs | 89.48 μs | 10.24 μs |
| ↳ /C | 26.51x | 16.36x | 19.08x | 2.18x |
| ↳ /JS | — | 0.62x | 0.72x | 0.082x |
| [pure/mutual-rec-1000](src/Test/PureMutualRec1000/PureMutualRec1000.purs) | 89.97 μs | 66.80 μs | 42.72 μs | 30.06 μs |
| ↳ /C | 2.94x | 2.19x | 1.40x | 0.98x |
| ↳ /JS | — | 0.74x | 0.47x | 0.33x |
| [pure/ackermann-cps-3-3](src/Test/PureAckermannCps33/PureAckermannCps33.purs) | 29.39 μs | 30.21 μs | 20.84 μs | 3.01 μs |
| ↳ /C | 26.12x | 26.84x | 18.51x | 2.67x |
| ↳ /JS | — | 1.03x | 0.71x | 0.10x |
| [pure/list-cons-100000](src/Test/PureListCons100000/PureListCons100000.purs) | 761.86 μs | 492.10 μs | 268.06 μs | 258.11 μs |
| ↳ /C | 9.64x | 6.23x | 3.39x | 3.27x |
| ↳ /JS | — | 0.65x | 0.35x | 0.34x |
| [array/mapMaybe-10000](src/Test/ArrayMapMaybe10000/ArrayMapMaybe10000.purs) | 247.29 μs | 218.29 μs | 124.81 μs | 17.82 μs |
| ↳ /C | 91.96x | 81.17x | 46.41x | 6.63x |
| ↳ /JS | — | 0.88x | 0.50x | 0.072x |
| [array/concat-100x100](src/Test/ArrayConcat100x100/ArrayConcat100x100.purs) | 151.01 μs | 146.65 μs | 98.91 μs | 12.13 μs |
| ↳ /C | 119.77x | 116.31x | 78.44x | 9.62x |
| ↳ /JS | — | 0.97x | 0.65x | 0.080x |
| [array/zip-unzip-10000](src/Test/ArrayZipUnzip10000/ArrayZipUnzip10000.purs) | 1038.28 μs | 583.96 μs | 248.13 μs | 50.10 μs |
| ↳ /C | 200.60x | 112.83x | 47.94x | 9.68x |
| ↳ /JS | — | 0.56x | 0.24x | 0.048x |
| [array/st-push-10000](src/Test/ArraySTPush10000/ArraySTPush10000.purs) | 704.91 μs | 334.10 μs | 100.28 μs | 23.57 μs |
| ↳ /C | 157.73x | 74.76x | 22.44x | 5.27x |
| ↳ /JS | — | 0.47x | 0.14x | 0.033x |
| [st/array-peek-poke-10000](src/Test/STArrayPeekPoke10000/STArrayPeekPoke10000.purs) | 741.14 μs | 365.80 μs | 136.28 μs | 11.85 μs |
| ↳ /C | 462.13x | 228.09x | 84.98x | 7.39x |
| ↳ /JS | — | 0.49x | 0.18x | 0.016x |
| [foreign-object/fromFoldable-1000](src/Test/ForeignObjectFromFoldable1000/ForeignObjectFromFoldable1000.purs) | 129.13 μs | 112.32 μs | 68.41 μs | 39.38 μs |
| ↳ /C | 30.61x | 26.63x | 16.22x | 9.34x |
| ↳ /JS | — | 0.87x | 0.53x | 0.30x |
| [foreign-object/lookup-loop-1000](src/Test/ForeignObjectLookupLoop1000/ForeignObjectLookupLoop1000.purs) | 27.97 μs | 21.77 μs | 27.00 μs | 4.99 μs |
| ↳ /C | 9.62x | 7.49x | 9.29x | 1.71x |
| ↳ /JS | — | 0.78x | 0.97x | 0.18x |
| [foreign-object/union-1000](src/Test/ForeignObjectUnion1000/ForeignObjectUnion1000.purs) | 290.60 μs | 364.79 μs | 146.71 μs | 115.93 μs |
| ↳ /C | 25.63x | 32.18x | 12.94x | 10.23x |
| ↳ /JS | — | 1.26x | 0.50x | 0.40x |
| [foreign-object/map-filter-1000](src/Test/ForeignObjectMapFilter1000/ForeignObjectMapFilter1000.purs) | 189.01 μs | 184.34 μs | 133.57 μs | 40.74 μs |
| ↳ /C | 46.36x | 45.21x | 32.76x | 9.99x |
| ↳ /JS | — | 0.98x | 0.71x | 0.22x |
| [string/uncons-countPrefix-1k](src/Test/StringUnconsCountPrefix1k/StringUnconsCountPrefix1k.purs) | 9.42 μs | 7.67 μs | 4.18 μs | 1.41 μs |
| ↳ /C | 18.89x | 15.37x | 8.38x | 2.83x |
| ↳ /JS | — | 0.81x | 0.44x | 0.15x |
| [string/replace-all-1k](src/Test/StringReplaceAll1k/StringReplaceAll1k.purs) | 24.66 μs | 24.29 μs | 7.60 μs | 4.32 μs |
| ↳ /C | 11.52x | 11.35x | 3.55x | 2.02x |
| ↳ /JS | — | 0.98x | 0.31x | 0.17x |
| [string/toLower-1k](src/Test/StringToLower1k/StringToLower1k.purs) | 13.51 μs | 13.63 μs | 3.06 μs | 0.85 μs |
| ↳ /C | 285.94x | 288.46x | 64.70x | 18.07x |
| ↳ /JS | — | 1.01x | 0.23x | 0.063x |
| [string/show-escapes-1k](src/Test/StringShowEscapes1k/StringShowEscapes1k.purs) | 26.37 μs | 26.22 μs | 4.61 μs | 2.21 μs |
| ↳ /C | 48.70x | 48.42x | 8.51x | 4.08x |
| ↳ /JS | — | 0.99x | 0.17x | 0.084x |
| [string/regex-tokenize-1k](src/Test/StringRegexTokenize1k/StringRegexTokenize1k.purs) | 24.76 μs | 21.84 μs | 16.43 μs | 12.53 μs |
| ↳ /C | 0.25x | 0.22x | 0.17x | 0.13x |
| ↳ /JS | — | 0.88x | 0.66x | 0.51x |
| [foldable/traverse-effect-1000](src/Test/FoldableTraverseEffect1000/FoldableTraverseEffect1000.purs) | 174.12 μs | 92.28 μs | 3.34 μs | 1.42 μs |
| ↳ /C | 604.73x | 320.51x | 11.58x | 4.95x |
| ↳ /JS | — | 0.53x | 0.019x | 0.0082x |
| [foldable/foldMap-string-100](src/Test/FoldableFoldMapString100/FoldableFoldMapString100.purs) | 6.98 μs | 6.12 μs | 2.57 μs | 1.27 μs |
| ↳ /C | 2.52x | 2.21x | 0.93x | 0.46x |
| ↳ /JS | — | 0.88x | 0.37x | 0.18x |
| [unfoldable/unfoldr-range-10000](src/Test/UnfoldableUnfoldrRange10000/UnfoldableUnfoldrRange10000.purs) | 291.97 μs | 219.40 μs | 79.93 μs | 20.24 μs |
| ↳ /C | 246.73x | 185.41x | 67.55x | 17.11x |
| ↳ /JS | — | 0.75x | 0.27x | 0.069x |
| [exceptions/try-loop-100](src/Test/ExceptionsTryLoop100/ExceptionsTryLoop100.purs) | 6.38 μs | 2.41 μs | 0.34 μs | 0.048 μs |
| ↳ /C | 0.65x | 0.25x | 0.035x | 0.0049x |
| ↳ /JS | — | 0.38x | 0.053x | 0.0076x |
| [exceptions/throw-catch-loop-100](src/Test/ExceptionsThrowCatchLoop100/ExceptionsThrowCatchLoop100.purs) | 329.75 μs | 306.33 μs | 314.26 μs | 317.36 μs |
| ↳ /C | 10.43x | 9.69x | 9.94x | 10.04x |
| ↳ /JS | — | 0.93x | 0.95x | 0.96x |
| [int/fromString-loop-1000](src/Test/IntFromStringLoop1000/IntFromStringLoop1000.purs) | 29.55 μs | 22.97 μs | 16.19 μs | 5.33 μs |
| ↳ /C | 3.88x | 3.01x | 2.12x | 0.70x |
| ↳ /JS | — | 0.78x | 0.55x | 0.18x |
| [number/math-chain-10000](src/Test/NumberMathChain10000/NumberMathChain10000.purs) | 146.29 μs | 137.57 μs | 111.13 μs | 108.16 μs |
| ↳ /C | 4.27x | 4.01x | 3.24x | 3.16x |
| ↳ /JS | — | 0.94x | 0.76x | 0.74x |
| [record/merge-show-1000](src/Test/RecordMergeShow1000/RecordMergeShow1000.purs) | 308.48 μs | 137.29 μs | 108.18 μs | 6.38 μs |
| ↳ /C | 2.63x | 1.17x | 0.92x | 0.054x |
| ↳ /JS | — | 0.45x | 0.35x | 0.021x |
| [map/ordered-ops-1000](src/Test/MapOrderedOps1000/MapOrderedOps1000.purs) | 362.73 μs | 198.69 μs | 116.21 μs | 17.67 μs |
| ↳ /C | 10.74x | 5.88x | 3.44x | 0.52x |
| ↳ /JS | — | 0.55x | 0.32x | 0.049x |
| [ast/rewrite-10000](src/Test/AstRewrite10000/AstRewrite10000.purs) | 180.96 μs | 96.25 μs | 76.06 μs | 142.33 μs |
| ↳ /C | 6.61x | 3.52x | 2.78x | 5.20x |
| ↳ /JS | — | 0.53x | 0.42x | 0.79x |
| [enum/enumFromTo-10000](src/Test/EnumFromTo10000/EnumFromTo10000.purs) | 619.27 μs | 414.64 μs | 61.41 μs | 20.99 μs |
| ↳ /C | 521.73x | 349.34x | 51.74x | 17.68x |
| ↳ /JS | — | 0.67x | 0.099x | 0.034x |
| [functions/curried-5-loop-10000](src/Test/FunctionsCurried5Loop10000/FunctionsCurried5Loop10000.purs) | 152.80 μs | 199.80 μs | 149.54 μs | 42.68 μs |
| ↳ /C | 4.03x | 5.26x | 3.94x | 1.12x |
| ↳ /JS | — | 1.31x | 0.98x | 0.28x |
| [functions/uncurried-fn5-loop-10000](src/Test/FunctionsUncurriedFn5Loop10000/FunctionsUncurriedFn5Loop10000.purs) | 81.11 μs | 99.16 μs | 66.70 μs | 42.94 μs |
| ↳ /C | 2.13x | 2.61x | 1.75x | 1.13x |
| ↳ /JS | — | 1.22x | 0.82x | 0.53x |
| [number/fromString-loop-1000](src/Test/NumberFromStringLoop1000/NumberFromStringLoop1000.purs) | 35.50 μs | 28.67 μs | 28.00 μs | 22.85 μs |
| ↳ /C | 2.93x | 2.36x | 2.31x | 1.88x |
| ↳ /JS | — | 0.81x | 0.79x | 0.64x |
| [number/show-loop-1000](src/Test/NumberShowLoop1000/NumberShowLoop1000.purs) | 67.76 μs | 67.55 μs | 47.95 μs | 42.42 μs |
| ↳ /C | 0.84x | 0.84x | 0.59x | 0.52x |
| ↳ /JS | — | 1.00x | 0.71x | 0.63x |
| [foldable/find-last-10000](src/Test/FoldableFindLast10000/FoldableFindLast10000.purs) | 227.00 μs | 202.10 μs | 73.76 μs | 9.02 μs |
| ↳ /C | 50.72x | 45.16x | 16.48x | 2.02x |
| ↳ /JS | — | 0.89x | 0.32x | 0.040x |
| [foldable/traverseWithIndex-10000](src/Test/FoldableTraverseWithIndex10000/FoldableTraverseWithIndex10000.purs) | 1087.21 μs | 1052.60 μs | 68.45 μs | 16.75 μs |
| ↳ /C | 186.14x | 180.21x | 11.72x | 2.87x |
| ↳ /JS | — | 0.97x | 0.063x | 0.015x |
| [array/nub-1000](src/Test/ArrayNub1000/ArrayNub1000.purs) | 260.27 μs | 179.11 μs | 76.31 μs | 5.79 μs |
| ↳ /C | 611.97x | 421.15x | 179.43x | 13.61x |
| ↳ /JS | — | 0.69x | 0.29x | 0.022x |
| [string/sort-100](src/Test/StringSort100/StringSort100.purs) | 15.03 μs | 13.54 μs | 4.45 μs | 4.42 μs |
| ↳ /C | 7.99x | 7.20x | 2.36x | 2.35x |
| ↳ /JS | — | 0.90x | 0.30x | 0.29x |
| [string/fromCodePointArray-1k](src/Test/StringFromCodePointArray1k/StringFromCodePointArray1k.purs) | 36.25 μs | 32.34 μs | 9.55 μs | 5.58 μs |
| ↳ /C | 39.19x | 34.97x | 10.32x | 6.04x |
| ↳ /JS | — | 0.89x | 0.26x | 0.15x |
| [lazy/chain-100](src/Test/LazyChain100/LazyChain100.purs) | 112.80 μs | 93.97 μs | 105.22 μs | 8.66 μs |
| ↳ /C | 12.04x | 10.03x | 11.23x | 0.92x |
| ↳ /JS | — | 0.83x | 0.93x | 0.077x |
| [either/traverse-either-1000](src/Test/EitherTraverse1000/EitherTraverse1000.purs) | 157.59 μs | 138.54 μs | 6.90 μs | 3.89 μs |
| ↳ /C | 49.96x | 43.92x | 2.19x | 1.23x |
| ↳ /JS | — | 0.88x | 0.044x | 0.025x |
| [tailrec/tailRecM-either-10000](src/Test/TailRecMEither10000/TailRecMEither10000.purs) | 118.30 μs | 101.58 μs | 68.01 μs | 35.58 μs |
| ↳ /C | 3.68x | 3.16x | 2.12x | 1.11x |
| ↳ /JS | — | 0.86x | 0.57x | 0.30x |
| [tailrec/tailRecM-effect-10000](src/Test/TailRecMEffect10000/TailRecMEffect10000.purs) | 613.78 μs | 111.19 μs | 46.75 μs | 37.99 μs |
| ↳ /C | 19.69x | 3.57x | 1.50x | 1.22x |
| ↳ /JS | — | 0.18x | 0.076x | 0.062x |
| [list/sort-groupby-2000](src/Test/ListSortGroupBy2000/ListSortGroupBy2000.purs) | 524.98 μs | 340.46 μs | 132.93 μs | 11.50 μs |
| ↳ /C | 22.69x | 14.72x | 5.75x | 0.50x |
| ↳ /JS | — | 0.65x | 0.25x | 0.022x |
| [array/sortWith-records-2000](src/Test/ArraySortWithRecords2000/ArraySortWithRecords2000.purs) | 503.84 μs | 470.31 μs | 142.49 μs | 130.68 μs |
| ↳ /C | 11.43x | 10.67x | 3.23x | 2.96x |
| ↳ /JS | — | 0.93x | 0.28x | 0.26x |
| [array/partition-span-5000](src/Test/ArrayPartitionSpan5000/ArrayPartitionSpan5000.purs) | 80.04 μs | 78.46 μs | 28.35 μs | 5.38 μs |
| ↳ /C | 4.97x | 4.87x | 1.76x | 0.33x |
| ↳ /JS | — | 0.98x | 0.35x | 0.067x |
| [array/st-splice-sort-5000](src/Test/ArraySTSpliceSort5000/ArraySTSpliceSort5000.purs) | 539.96 μs | 448.11 μs | 336.92 μs | 351.02 μs |
| ↳ /C | 4.31x | 3.58x | 2.69x | 2.80x |
| ↳ /JS | — | 0.83x | 0.62x | 0.65x |
| [typeclass/generic-eq-ord-show-2000](src/Test/TypeclassGeneric2000/TypeclassGeneric2000.purs) | 318.20 μs | 188.00 μs | 19.81 μs | 7.48 μs |
| ↳ /C | 16.41x | 9.69x | 1.02x | 0.39x |
| ↳ /JS | — | 0.59x | 0.062x | 0.024x |
| [typeclass/polymorphic-dispatch-10000](src/Test/TypeclassPolyDispatch10000/TypeclassPolyDispatch10000.purs) | 337.90 μs | 295.24 μs | 109.21 μs | 7.84 μs |
| ↳ /C | 49.25x | 43.03x | 15.92x | 1.14x |
| ↳ /JS | — | 0.87x | 0.32x | 0.023x |
| [record/builder-rowops-1000](src/Test/RecordBuilderRowOps1000/RecordBuilderRowOps1000.purs) | 449.40 μs | 342.40 μs | 169.84 μs | 3.33 μs |
| ↳ /C | 169.90x | 129.45x | 64.21x | 1.26x |
| ↳ /JS | — | 0.76x | 0.38x | 0.0074x |
| [int/bits-hash-10000](src/Test/IntBitsHash10000/IntBitsHash10000.purs) | 102.64 μs | 89.11 μs | 78.93 μs | 56.64 μs |
| ↳ /C | 0.95x | 0.82x | 0.73x | 0.52x |
| ↳ /JS | — | 0.87x | 0.77x | 0.55x |
| [foldable/foldM-effect-5000](src/Test/FoldableFoldMEffect5000/FoldableFoldMEffect5000.purs) | 496.20 μs | 250.83 μs | 32.47 μs | 29.40 μs |
| ↳ /C | 17.90x | 9.05x | 1.17x | 1.06x |
| ↳ /JS | — | 0.51x | 0.065x | 0.059x |
| [closures/compose-chain-5000](src/Test/ClosuresComposeChain5000/ClosuresComposeChain5000.purs) | 66.40 μs | 55.09 μs | 56.65 μs | 7.33 μs |
| ↳ /C | 9.99x | 8.29x | 8.52x | 1.10x |
| ↳ /JS | — | 0.83x | 0.85x | 0.11x |
| [transformers/state-except-eval-1000](src/Test/TransformersStateExceptEval1000/TransformersStateExceptEval1000.purs) | 165.33 μs | 137.91 μs | 5.57 μs | 2.49 μs |
| ↳ /C | 74.29x | 61.96x | 2.50x | 1.12x |
| ↳ /JS | — | 0.83x | 0.034x | 0.015x |
| [transformers/reader-state-effect-1000](src/Test/TransformersReaderStateEffect1000/TransformersReaderStateEffect1000.purs) | 325.73 μs | 310.65 μs | 1.37 μs | 1.35 μs |
| ↳ /C | 298.83x | 284.99x | 1.26x | 1.24x |
| ↳ /JS | — | 0.95x | 0.0042x | 0.0041x |
| [transformers/writer-tell-1000](src/Test/TransformersWriterTell1000/TransformersWriterTell1000.purs) | 60.86 μs | 77.35 μs | 10.53 μs | 9.45 μs |
| ↳ /C | 15.00x | 19.06x | 2.60x | 2.33x |
| ↳ /JS | — | 1.27x | 0.17x | 0.16x |
| [map/string-keys-1000](src/Test/MapStringKeys1000/MapStringKeys1000.purs) | 499.69 μs | 358.90 μs | 81.78 μs | 33.82 μs |
| ↳ /C | 32.12x | 23.07x | 5.26x | 2.17x |
| ↳ /JS | — | 0.72x | 0.16x | 0.068x |
| [map/composite-key-1000](src/Test/MapCompositeKey1000/MapCompositeKey1000.purs) | 804.10 μs | 598.14 μs | 113.83 μs | 51.02 μs |
| ↳ /C | 57.90x | 43.07x | 8.20x | 3.67x |
| ↳ /JS | — | 0.74x | 0.14x | 0.063x |
| [set/ops-1000](src/Test/SetOps1000/SetOps1000.purs) | 857.80 μs | 579.50 μs | 49.64 μs | 4.91 μs |
| ↳ /C | 114.30x | 77.22x | 6.61x | 0.65x |
| ↳ /JS | — | 0.68x | 0.058x | 0.0057x |
| [parser/combinator-expr-100](src/Test/ParserCombinatorExpr100/ParserCombinatorExpr100.purs) | 603.61 μs | 217.22 μs | 17.94 μs | 8.95 μs |
| ↳ /C | 245.28x | 88.27x | 7.29x | 3.64x |
| ↳ /JS | — | 0.36x | 0.030x | 0.015x |
| [graph/bfs-topo-500](src/Test/GraphBfsTopo500/GraphBfsTopo500.purs) | 335.17 μs | 232.22 μs | 17.13 μs | 2.18 μs |
| ↳ /C | 203.69x | 141.13x | 10.41x | 1.33x |
| ↳ /JS | — | 0.69x | 0.051x | 0.0065x |
| [list/pipeline-10000](src/Test/ListPipeline10000/ListPipeline10000.purs) | 290.75 μs | 182.54 μs | 59.24 μs | 19.48 μs |
| ↳ /C | 20.40x | 12.81x | 4.16x | 1.37x |
| ↳ /JS | — | 0.63x | 0.20x | 0.067x |
| [string/char-enum-fold-2000](src/Test/StringCharEnumFold2000/StringCharEnumFold2000.purs) | 75.68 μs | 49.48 μs | 52.47 μs | 9.53 μs |
| ↳ /C | 12.06x | 7.88x | 8.36x | 1.52x |
| ↳ /JS | — | 0.65x | 0.69x | 0.13x |
| [string/regex-replace-fn-500](src/Test/StringRegexReplaceFn500/StringRegexReplaceFn500.purs) | 302.78 μs | 243.54 μs | 205.02 μs | 127.43 μs |
| ↳ /C | 0.53x | 0.43x | 0.36x | 0.22x |
| ↳ /JS | — | 0.80x | 0.68x | 0.42x |
| [map/union-with-asymmetric-2000](src/Test/MapUnionWithAsymmetric2000/MapUnionWithAsymmetric2000.purs) | 1662.02 μs | 1326.10 μs | 88.55 μs | 85.61 μs |
| ↳ /C | 100.32x | 80.04x | 5.34x | 5.17x |
| ↳ /JS | — | 0.80x | 0.053x | 0.052x |
| [ast/traverse-state-2000](src/Test/AstTraverseState2000/AstTraverseState2000.purs) | 317.38 μs | 276.00 μs | 50.05 μs | 31.72 μs |
| ↳ /C | 21.54x | 18.73x | 3.40x | 2.15x |
| ↳ /JS | — | 0.87x | 0.16x | 0.10x |
| [list/sort-guard-struct-1000](src/Test/ListSortGuardStruct1000/ListSortGuardStruct1000.purs) | 876.41 μs | 608.14 μs | 21.03 μs | 15.79 μs |
| ↳ /C | 170.60x | 118.38x | 4.09x | 3.07x |
| ↳ /JS | — | 0.69x | 0.024x | 0.018x |
| [perceus/rbtree-ck-2000](src/Test/PerceusRBTreeCk2000/PerceusRBTreeCk2000.purs) | 877.12 μs | — | — | — |
| ↳ /C | 11.64x | — | — | — |
| ↳ /JS | — | — | — | — |
| [perceus/deriv-6](src/Test/PerceusDeriv6/PerceusDeriv6.purs) | 501.17 μs | — | — | — |
| ↳ /C | 7.97x | — | — | — |
| ↳ /JS | — | — | — | — |
| [perceus/cfold-12](src/Test/PerceusCFold12/PerceusCFold12.purs) | 525.79 μs | — | — | — |
| ↳ /C | 3.11x | — | — | — |
| ↳ /JS | — | — | — | — |
| [perceus/nqueens-9](src/Test/PerceusNQueens9/PerceusNQueens9.purs) | 2205.83 μs | — | — | — |
| ↳ /C | 6.67x | — | — | — |
| ↳ /JS | — | — | — | — |
| [perceus/quicksort-st-4000](src/Test/PerceusQuicksortST4000/PerceusQuicksortST4000.purs) | 9204.96 μs | — | — | — |
| ↳ /C | 130.44x | — | — | — |
| ↳ /JS | — | — | — | — |
| [vm/stack-machine-5000](src/Test/VmStackMachine5000/VmStackMachine5000.purs) | 954.27 μs | — | — | — |
| ↳ /C | 167.67x | — | — | — |
| ↳ /JS | — | — | — | — |
| [vm/brainfuck-interp](src/Test/VmBrainfuckInterp/VmBrainfuckInterp.purs) | 2922.11 μs | — | — | — |
| ↳ /C | 79.01x | — | — | — |
| ↳ /JS | — | — | — | — |
| [dsl/expr-eval-500](src/Test/DslExprEval500/DslExprEval500.purs) | 1484.86 μs | — | — | — |
| ↳ /C | 30.96x | — | — | — |
| ↳ /JS | — | — | — | — |
| [dsl/regex-deriv-500](src/Test/DslRegexDeriv500/DslRegexDeriv500.purs) | 1550.20 μs | — | — | — |
| ↳ /C | 12.66x | — | — | — |
| ↳ /JS | — | — | — | — |
| [dsl/free-run-2000](src/Test/DslFreeRun2000/DslFreeRun2000.purs) | 201.90 μs | — | — | — |
| ↳ /C | 37.38x | — | — | — |
| ↳ /JS | — | — | — | — |
| [dp/edit-distance-80](src/Test/DpEditDistance80/DpEditDistance80.purs) | 3560.36 μs | — | — | — |
| ↳ /C | 317.69x | — | — | — |
| ↳ /JS | — | — | — | — |
| [dp/matrix-chain-40](src/Test/DpMatrixChain40/DpMatrixChain40.purs) | 1714.62 μs | — | — | — |
| ↳ /C | 448.76x | — | — | — |
| ↳ /JS | — | — | — | — |
| [dp/wildcard-match-100](src/Test/DpWildcardMatch100/DpWildcardMatch100.purs) | 5037.71 μs | — | — | — |
| ↳ /C | 125.67x | — | — | — |
| ↳ /JS | — | — | — | — |
| [sim/game-of-life-32](src/Test/SimGameOfLife32/SimGameOfLife32.purs) | 10743.79 μs | — | — | — |
| ↳ /C | 406.44x | — | — | — |
| ↳ /JS | — | — | — | — |
| [game/sudoku-solver](src/Test/GameSudokuSolver/GameSudokuSolver.purs) | 5154.54 μs | — | — | — |
| ↳ /C | 136.05x | — | — | — |
| ↳ /JS | — | — | — | — |
| [graph/grid-dijkstra-24](src/Test/GraphGridDijkstra24/GraphGridDijkstra24.purs) | 1105.29 μs | — | — | — |
| ↳ /C | 191.91x | — | — | — |
| ↳ /JS | — | — | — | — |
| [graph/kruskal-uf-1000](src/Test/GraphKruskalUf1000/GraphKruskalUf1000.purs) | 1270.10 μs | — | — | — |
| ↳ /C | 23.58x | — | — | — |
| ↳ /JS | — | — | — | — |
| [graph/huffman-tree-1000](src/Test/GraphHuffmanTree1000/GraphHuffmanTree1000.purs) | 386.54 μs | — | — | — |
| ↳ /C | 91.72x | — | — | — |
| ↳ /JS | — | — | — | — |
| [graph/word-ladder-bfs](src/Test/GraphWordLadderBfs/GraphWordLadderBfs.purs) | 704.49 μs | — | — | — |
| ↳ /C | 188.81x | — | — | — |
| ↳ /JS | — | — | — | — |
| [geom/rect-sweep-500](src/Test/GeomRectSweep500/GeomRectSweep500.purs) | 3103.27 μs | — | — | — |
| ↳ /C | 153.46x | — | — | — |
| ↳ /JS | — | — | — | — |
| [cache/lru-2000](src/Test/CacheLru2000/CacheLru2000.purs) | 541.86 μs | — | — | — |
| ↳ /C | 136.01x | — | — | — |
| ↳ /JS | — | — | — | — |
| [cache/lfu-2000](src/Test/CacheLfu2000/CacheLfu2000.purs) | 600.68 μs | — | — | — |
| ↳ /C | 66.98x | — | — | — |
| ↳ /JS | — | — | — | — |
| [trie/prefix-scores-1000](src/Test/TriePrefixScores1000/TriePrefixScores1000.purs) | 1623.12 μs | — | — | — |
| ↳ /C | 230.78x | — | — | — |
| ↳ /JS | — | — | — | — |
| [bits/bloom-filter-5000](src/Test/BitsBloomFilter5000/BitsBloomFilter5000.purs) | 1231.91 μs | — | — | — |
| ↳ /C | 247.23x | — | — | — |
| ↳ /JS | — | — | — | — |
| [algo/sliding-window-5000](src/Test/AlgoSlidingWindow5000/AlgoSlidingWindow5000.purs) | 2931.85 μs | — | — | — |
| ↳ /C | 160.96x | — | — | — |
| ↳ /JS | — | — | — | — |
| [num/dot-product-5000](src/Test/NumDotProduct5000/NumDotProduct5000.purs) | 610.30 μs | — | — | — |
| ↳ /C | 59.27x | — | — | — |
| ↳ /JS | — | — | — | — |
| [num/n-body-50](src/Test/NumNBody50/NumNBody50.purs) | 639.08 μs | — | — | — |
| ↳ /C | 32.29x | — | — | — |
| ↳ /JS | — | — | — | — |
| [num/kmeans-200](src/Test/NumKMeans200/NumKMeans200.purs) | 3008.24 μs | — | — | — |
| ↳ /C | 359.19x | — | — | — |
| ↳ /JS | — | — | — | — |
| [num/image-blur-32](src/Test/NumImageBlur32/NumImageBlur32.purs) | 679.91 μs | — | — | — |
| ↳ /C | 300.81x | — | — | — |
| ↳ /JS | — | — | — | — |
| [num/matmul-24](src/Test/NumMatMul24/NumMatMul24.purs) | 1202.70 μs | — | — | — |
| ↳ /C | 439.65x | — | — | — |
| ↳ /JS | — | — | — | — |
| [text/json-printer-500](src/Test/TextJsonPrinter500/TextJsonPrinter500.purs) | 120.29 μs | — | — | — |
| ↳ /C | 4.70x | — | — | — |
| ↳ /JS | — | — | — | — |
| [text/json-diff-200](src/Test/TextJsonDiff200/TextJsonDiff200.purs) | 217.30 μs | — | — | — |
| ↳ /C | 15.33x | — | — | — |
| ↳ /JS | — | — | — | — |
| [text/csv-report-500](src/Test/TextCsvReport500/TextCsvReport500.purs) | 448.06 μs | — | — | — |
| ↳ /C | 66.76x | — | — | — |
| ↳ /JS | — | — | — | — |
| [text/markdown-render-200](src/Test/TextMarkdownRender200/TextMarkdownRender200.purs) | 250.72 μs | — | — | — |
| ↳ /C | 7.23x | — | — | — |
| ↳ /JS | — | — | — | — |
| [text/lz77-rle-1000](src/Test/TextLz77Rle1000/TextLz77Rle1000.purs) | 589.80 μs | — | — | — |
| ↳ /C | 86.72x | — | — | — |
| ↳ /JS | — | — | — | — |
| [app/inventory-reducer-2000](src/Test/AppInventoryReducer2000/AppInventoryReducer2000.purs) | 536.84 μs | — | — | — |
| ↳ /C | 45.50x | — | — | — |
| ↳ /JS | — | — | — | — |
| [app/order-book-1000](src/Test/AppOrderBook1000/AppOrderBook1000.purs) | 279.34 μs | — | — | — |
| ↳ /C | 30.53x | — | — | — |
| ↳ /JS | — | — | — | — |
| [app/bank-ledger-2000](src/Test/AppBankLedger2000/AppBankLedger2000.purs) | 1017.52 μs | — | — | — |
| ↳ /C | 45.12x | — | — | — |
| ↳ /JS | — | — | — | — |
| [app/sales-join-1000](src/Test/AppSalesJoin1000/AppSalesJoin1000.purs) | 332.49 μs | — | — | — |
| ↳ /C | 137.76x | — | — | — |
| ↳ /JS | — | — | — | — |
| [app/spreadsheet-eval-200](src/Test/AppSpreadsheetEval200/AppSpreadsheetEval200.purs) | 98.42 μs | — | — | — |
| ↳ /C | 76.06x | — | — | — |
| ↳ /JS | — | — | — | — |
| [optics/profunctor-lens-2000](src/Test/OpticsProfunctor2000/OpticsProfunctor2000.purs) | 10243.17 μs | — | — | — |
| ↳ /C | 423.94x | — | — | — |
| ↳ /JS | — | — | — | — |
| [mtl/tagless-appm-2000](src/Test/MtlTaglessAppM2000/MtlTaglessAppM2000.purs) | 828.24 μs | — | — | — |
| ↳ /C | 94.98x | — | — | — |
| ↳ /JS | — | — | — | — |
| [rowtolist/record-codec-2000](src/Test/RowToListCodec2000/RowToListCodec2000.purs) | 2397.57 μs | — | — | — |
| ↳ /C | 38.21x | — | — | — |
| ↳ /JS | — | — | — | — |
| [variant/open-dispatch-2000](src/Test/VariantDispatch2000/VariantDispatch2000.purs) | 1927.87 μs | — | — | — |
| ↳ /C | 58.67x | — | — | — |
| ↳ /JS | — | — | — | — |
| [fold/existential-stream-2000](src/Test/FoldStream2000/FoldStream2000.purs) | 4513.71 μs | — | — | — |
| ↳ /C | 20.66x | — | — | — |
| ↳ /JS | — | — | — | — |
| **Total** | <strong>340.71 ms</strong> | <strong>166.18 ms</strong> (n=106/151) | <strong>86.89 ms</strong> (n=106/151) | <strong>62.86 ms</strong> (n=106/151) |
| ↳ /C | <strong>13.61x</strong> | <strong>7.12x</strong> | <strong>3.72x</strong> | <strong>2.69x</strong> |
| ↳ μ/C | <strong>166592.10x</strong> | <strong>164116.88x</strong> | <strong>201444.88x</strong> | <strong>25379.30x</strong> |
| ↳ Q₂/C | <strong>49.70x</strong> | <strong>33.66x</strong> | <strong>10.16x</strong> | <strong>3.17x</strong> |
| ↳ Q₄/C | <strong>12780072.73x</strong> | <strong>9640800.00x</strong> | <strong>15921018.18x</strong> | <strong>2337708.33x</strong> |
| ↳ G/C | <strong>71.54x</strong> | <strong>56.85x</strong> | <strong>23.83x</strong> | <strong>6.78x</strong> |
| ↳ /JS | — | <strong>0.66x</strong> | <strong>0.35x</strong> | <strong>0.25x</strong> |
| ↳ μ/JS | — | <strong>0.83x</strong> | <strong>0.54x</strong> | <strong>0.22x</strong> |
| ↳ Q₂/JS | — | <strong>0.83x</strong> | <strong>0.43x</strong> | <strong>0.10x</strong> |
| ↳ Q₄/JS | — | <strong>2.10x</strong> | <strong>2.21x</strong> | <strong>2.00x</strong> |
| ↳ G/JS | — | <strong>0.77x</strong> | <strong>0.32x</strong> | <strong>0.092x</strong> |

#### Go

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/core-go-dark.svg?v=16f8b192">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/core-go-light.svg?v=323d2564">
  <img alt="Go core benchmarks total (lower is better, log scale)" src="docs/assets/charts/core-go-light.svg?v=323d2564">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/core-go-ratio-c-dark.svg?v=e24bca89">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/core-go-ratio-c-light.svg?v=4896a3b4">
  <img alt="Go core benchmarks ratio vs C (lower is better, log scale)" src="docs/assets/charts/core-go-ratio-c-light.svg?v=4896a3b4">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/core-go-ratio-js-dark.svg?v=1711a20c">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/core-go-ratio-js-light.svg?v=9ee0f382">
  <img alt="Go core benchmarks ratio vs JS (lower is better, log scale)" src="docs/assets/charts/core-go-ratio-js-light.svg?v=9ee0f382">
</picture>

Go Benchmark            | Hand-written PureScript<br>↓<br>[gopurs](https://github.com/0x000000000000000000001/gopurs)<br>↓<br>Go<br>↓<br>go-build | Hand-written PureScript<br>↓<br>[gopurs](https://github.com/0x000000000000000000001/gopurs) <br>`--dev`<br>↓<br>Go<br>↓<br>go-build<br>`-N -l` | Hand-written PureScript<br>↓<br>[psgo](https://github.com/i-am-the-slime/purescript-native)<br>↓<br>Go<br>↓<br>go-build | Hand-written PureScript<br>↓<br>[googoo](https://github.com/i-am-the-slime/iris-go-backend)<br>↓<br>Go<br>↓<br>go-build | Hand-written FP-style Go FFI<br>↓<br>[gopurs](https://github.com/0x000000000000000000001/gopurs)<br>↓<br>Go<br>↓<br>go-build | Hand-written imperative Go FFI<br>↓<br>[gopurs](https://github.com/0x000000000000000000001/gopurs)<br>↓<br>Go<br>↓<br>go-build |
----------------------- | -------------------------------- | -------------------------------- | ------------------------------------- | ------------------------------------- | ---------------------- | ---------------------------- |
|  | <div align="center">**Stable**<br>↓</div> |  |  | <div align="center">**WIP**<br>↓</div> |  |  |
| [AST Evaluation](src/Test/AstTree/AstTree.purs) | 0.0042 μs | 0.66 μs | 4.33 μs | 0.30 μs | 0.30 μs | 0.29 μs |
| ↳ /C | 0.044x | 6.75x | 44.49x | 3.04x | 3.08x | 3.01x |
| ↳ /JS | 0.016x | 2.53x | 16.66x | 1.14x | 1.15x | 1.13x |
| [Fibonacci](src/Test/Fib/Fib.purs) | 0.11 μs | 0.18 μs | 5.53 μs | 0.13 μs | 0.14 μs | 0.16 μs |
| ↳ /C | 1.44x | 2.36x | 71.49x | 1.66x | 1.83x | 2.03x |
| ↳ /JS | 0.38x | 0.61x | 18.43x | 0.43x | 0.47x | 0.52x |
| [List Processing](src/Test/ListOps/ListOps.purs) | 0.0020 μs | 21.30 μs | 251.58 μs | 4.01 μs | 24.73 μs | 0.47 μs |
| ↳ /C | 1.64x | 18265.24x | 215692.92x | 3434.26x | 21204.29x | 401.99x |
| ↳ /JS | 0.00023x | 2.47x | 29.12x | 0.46x | 2.86x | 0.054x |
| [Tail Call Optimization](src/Test/TCO/TCO.purs) | 37.03 μs | 174.95 μs | 6127.17 μs | 58.33 μs | 36.58 μs | 37.20 μs |
| ↳ /C | 1.14x | 5.40x | 188.99x | 1.80x | 1.13x | 1.15x |
| ↳ /JS | 0.20x | 0.94x | 32.75x | 0.31x | 0.20x | 0.20x |
| [Deep Record Updates](src/Test/Records/Records.purs) | 4.30 μs | 3343.08 μs | 5579.60 μs | 6.74 μs | 43.85 μs | 18.24 μs |
| ↳ /C | 1.33x | 1035.01x | 1727.43x | 2.09x | 13.57x | 5.65x |
| ↳ /JS | 0.058x | 44.97x | 75.06x | 0.091x | 0.59x | 0.25x |
| [Ackermann](src/Test/Ackermann/Ackermann.purs) | 15.77 μs | 28.61 μs | 405.93 μs | 17.86 μs | 20.73 μs | 22.16 μs |
| ↳ /C | 0.97x | 1.75x | 24.89x | 1.09x | 1.27x | 1.36x |
| ↳ /JS | 0.24x | 0.43x | 6.08x | 0.27x | 0.31x | 0.33x |
| [Church Numerals](src/Test/Church/Church.purs) | 0.0022 μs | 0.40 μs | 3866.01 μs | 145.70 μs | 988.44 μs | 25.51 μs |
| ↳ /C | 1.99x | 350.06x | 3422544.22x | 128986.20x | 875057.12x | 22584.50x |
| ↳ /JS | 0.0000017x | 0.00031x | 3.04x | 0.11x | 0.78x | 0.020x |
| [Prime Sieve](src/Test/Primes/Primes.purs) | 0.16 μs | 59.90 μs | 1361.11 μs | 10.49 μs | 110.20 μs | 0.65 μs |
| ↳ /C | 2.21x | 811.27x | 18435.63x | 142.07x | 1492.56x | 8.75x |
| ↳ /JS | 0.0028x | 1.03x | 23.46x | 0.18x | 1.90x | 0.011x |
| [Red-Black Tree](src/Test/RBTree/RBTree.purs) | 1577.98 μs | 31864.54 μs | 872564.17 μs | 10012.33 μs | 23937.08 μs | 9599.90 μs |
| ↳ /C | 0.44x | 8.80x | 240.87x | 2.76x | 6.61x | 2.65x |
| ↳ /JS | 0.019x | 0.38x | 10.36x | 0.12x | 0.28x | 0.11x |
| [Polymorphism](src/Test/Polymorphism/Polymorphism.purs) | 0.0015 μs | 0.018 μs | 517945.92 μs | 2540.03 μs | 48689.75 μs | 2549.82 μs |
| ↳ /C | 1.23x | 15.38x | 447691294.08x | 2195499.26x | 42085431.07x | 2203962.63x |
| ↳ /JS | 0.00000012x | 0.0000015x | 43.76x | 0.21x | 4.11x | 0.22x |
| [State Monad](src/Test/StateMonad/StateMonad.purs) | 0.0015 μs | 92.93 μs | 297.26 μs | 0.34 μs | 51.30 μs | 0.35 μs |
| ↳ /C | 1.33x | 81889.90x | 261942.03x | 295.69x | 45204.21x | 306.03x |
| ↳ /JS | 0.000031x | 1.96x | 6.28x | 0.0071x | 1.08x | 0.0073x |
| [Lazy Evaluation](src/Test/LazyEvaluation/LazyEvaluation.purs) | 0.0015 μs | 25829.58 μs | 73919.71 μs | 10452.12 μs | 14463.88 μs | 0.28 μs |
| ↳ /C | 1.33x | 22755122.94x | 65121146.80x | 9208022.81x | 12742259.67x | 248.95x |
| ↳ /JS | 0.00000010x | 1.84x | 5.26x | 0.74x | 1.03x | 0.000020x |
| [Array Processing](src/Test/ArrayOps/ArrayOps.purs) | 0.0027 μs | 5.26 μs | 45.79 μs | 0.45 μs | 4.93 μs | 0.47 μs |
| ↳ /C | 1.93x | 3803.19x | 33091.62x | 326.61x | 3559.07x | 340.77x |
| ↳ /JS | 0.00038x | 0.74x | 6.48x | 0.064x | 0.70x | 0.067x |
| [RowToList](src/Test/RowToList/RowToList.purs) | 0.0012 μs | 0.22 μs | 0.53 μs | 0.0013 μs | 0.055 μs | 0.014 μs |
| ↳ /C | 1.02x | 193.57x | 464.07x | 1.11x | 48.49x | 12.50x |
| ↳ /JS | 0.035x | 6.31x | 15.14x | 0.036x | 1.58x | 0.41x |
| [array/map-10000](src/Test/ArrayMap10000/ArrayMap10000.purs) | 1.07 μs | 53.32 μs | 2230.92 μs | 5.74 μs | 82.22 μs | 6.70 μs |
| ↳ /C | 2.39x | 118.49x | 4957.59x | 12.77x | 182.70x | 14.89x |
| ↳ /JS | 0.0088x | 0.44x | 18.30x | 0.047x | 0.67x | 0.055x |
| [array/filter-10000](src/Test/ArrayFilter10000/ArrayFilter10000.purs) | 2.79 μs | 37.72 μs | 1372.80 μs | 10.96 μs | 72.40 μs | 7.27 μs |
| ↳ /C | 0.60x | 8.15x | 296.50x | 2.37x | 15.64x | 1.57x |
| ↳ /JS | 0.022x | 0.30x | 10.76x | 0.086x | 0.57x | 0.057x |
| [array/foldl-sum-10000](src/Test/ArrayFoldlSum10000/ArrayFoldlSum10000.purs) | 0.24 μs | 0.27 μs | 135.78 μs | 0.74 μs | 51.86 μs | 2.57 μs |
| ↳ /C | 0.82x | 0.93x | 468.22x | 2.56x | 178.84x | 8.87x |
| ↳ /JS | 0.0034x | 0.0038x | 1.93x | 0.011x | 0.74x | 0.037x |
| [array/sort-descending-10000](src/Test/ArraySortDescending10000/ArraySortDescending10000.purs) | 1.25 μs | 74.06 μs | 12026.12 μs | 10.69 μs | 855.82 μs | 10.64 μs |
| ↳ /C | 0.44x | 25.99x | 4219.69x | 3.75x | 300.29x | 3.73x |
| ↳ /JS | 0.0022x | 0.13x | 21.41x | 0.019x | 1.52x | 0.019x |
| [array/eq-neq-last-10000](src/Test/ArrayEqNeqLast10000/ArrayEqNeqLast10000.purs) | 0.48 μs | 0.53 μs | 100.86 μs | 2.62 μs | 50.41 μs | 2.66 μs |
| ↳ /C | 0.71x | 0.80x | 150.53x | 3.92x | 75.24x | 3.97x |
| ↳ /JS | 0.0092x | 0.010x | 1.95x | 0.051x | 0.98x | 0.051x |
| [array/append-1000](src/Test/ArrayAppend1000/ArrayAppend1000.purs) | 0.18 μs | 17.20 μs | 385.05 μs | 1.25 μs | 14.78 μs | 1.20 μs |
| ↳ /C | 2.01x | 197.42x | 4420.29x | 14.38x | 169.68x | 13.83x |
| ↳ /JS | 0.0058x | 0.57x | 12.75x | 0.041x | 0.49x | 0.040x |
| [foldable/traverse-maybe-1000](src/Test/TraverseMaybe1000/TraverseMaybe1000.purs) | 0.11 μs | 9.23 μs | 512.05 μs | 0.85 μs | 20.36 μs | 0.88 μs |
| ↳ /C | 2.60x | 208.58x | 11574.89x | 19.18x | 460.18x | 19.91x |
| ↳ /JS | 0.0014x | 0.11x | 6.35x | 0.011x | 0.25x | 0.011x |
| [foldable/traverse-maybe-fail-first-1000](src/Test/TraverseMaybeFailFirst1000/TraverseMaybeFailFirst1000.purs) | 0.0032 μs | 0.53 μs | 333.66 μs | 0.30 μs | 11.90 μs | 0.77 μs |
| ↳ /C | 2.44x | 390.12x | 247682.06x | 221.05x | 8832.85x | 570.61x |
| ↳ /JS | 0.000046x | 0.0077x | 4.88x | 0.0044x | 0.17x | 0.011x |
| [foldable/traverse-maybe-fail-last-1000](src/Test/TraverseMaybeFailLast1000/TraverseMaybeFailLast1000.purs) | 0.38 μs | 5.12 μs | 328.91 μs | 0.57 μs | 11.73 μs | 0.79 μs |
| ↳ /C | 1.11x | 15.06x | 967.39x | 1.69x | 34.50x | 2.33x |
| ↳ /JS | 0.0055x | 0.075x | 4.84x | 0.0084x | 0.17x | 0.012x |
| [string/cu-length-unicode-1000](src/Test/StringCodeUnitsLengthUnicode1000/StringCodeUnitsLengthUnicode1000.purs) | 0.0015 μs | 0.017 μs | 3.59 μs | 0.84 μs | 3.60 μs | 3.64 μs |
| ↳ /C | 1.34x | 15.21x | 3226.60x | 753.18x | 3232.77x | 3274.35x |
| ↳ /JS | 0.15x | 1.69x | 358.91x | 83.78x | 359.60x | 364.22x |
| [string/cp-length-unicode-1000](src/Test/StringCodePointsLengthUnicode1000/StringCodePointsLengthUnicode1000.purs) | 0.55 μs | 0.61 μs | 67.08 μs | 4.43 μs | 7.34 μs | 3.64 μs |
| ↳ /C | 0.44x | 0.50x | 54.54x | 3.60x | 5.97x | 2.96x |
| ↳ /JS | 0.015x | 0.016x | 1.79x | 0.12x | 0.20x | 0.097x |
| [string/indexOf-hit-10000](src/Test/StringIndexOfHit10000/StringIndexOfHit10000.purs) | 0.16 μs | 0.29 μs | 2.93 μs | 0.37 μs | 0.12 μs | 0.12 μs |
| ↳ /C | 0.15x | 0.26x | 2.64x | 0.33x | 0.11x | 0.11x |
| ↳ /JS | 0.86x | 1.54x | 15.40x | 1.93x | 0.63x | 0.62x |
| [string/indexOf-miss-10000](src/Test/StringIndexOfMiss10000/StringIndexOfMiss10000.purs) | 0.17 μs | 0.31 μs | 2.69 μs | 2.57 μs | 2.61 μs | 2.62 μs |
| ↳ /C | 0.14x | 0.24x | 2.12x | 2.03x | 2.05x | 2.06x |
| ↳ /JS | 0.0027x | 0.0048x | 0.042x | 0.040x | 0.041x | 0.041x |
| [string/cp-take-unicode-1500](src/Test/StringTakeCodePointsUnicode1500/StringTakeCodePointsUnicode1500.purs) | 1.23 μs | 40.92 μs | 111.36 μs | 9.82 μs | 151.66 μs | 3.91 μs |
| ↳ /C | 1.84x | 61.08x | 166.21x | 14.66x | 226.35x | 5.83x |
| ↳ /JS | 0.027x | 0.90x | 2.46x | 0.22x | 3.35x | 0.086x |
| [string/split-1000](src/Test/StringSplit1000/StringSplit1000.purs) | 1.87 μs | 163.09 μs | 319.54 μs | 22.96 μs | 34.99 μs | 10.44 μs |
| ↳ /C | 0.79x | 68.53x | 134.26x | 9.65x | 14.70x | 4.38x |
| ↳ /JS | 0.013x | 1.12x | 2.20x | 0.16x | 0.24x | 0.072x |
| [string/concat-1000](src/Test/StringConcat1000/StringConcat1000.purs) | 0.95 μs | 76.73 μs | 187.87 μs | 5.11 μs | 79.61 μs | 3.89 μs |
| ↳ /C | 0.99x | 79.93x | 195.70x | 5.33x | 82.93x | 4.06x |
| ↳ /JS | 0.020x | 1.61x | 3.94x | 0.11x | 1.67x | 0.082x |
| [record/set-small-1000](src/Test/RecordSetSmall1000/RecordSetSmall1000.purs) | 0.0029 μs | 43.30 μs | 156.88 μs | 0.26 μs | 0.79 μs | 0.27 μs |
| ↳ /C | 2.43x | 37535.95x | 136013.06x | 227.76x | 681.03x | 234.32x |
| ↳ /JS | 0.0012x | 17.74x | 64.30x | 0.11x | 0.32x | 0.11x |
| [record/set-medium-1000](src/Test/RecordSetMedium1000/RecordSetMedium1000.purs) | 0.0027 μs | 70.41 μs | 202.14 μs | 0.26 μs | 7.86 μs | 0.28 μs |
| ↳ /C | 2.27x | 60755.28x | 174416.47x | 226.60x | 6783.87x | 237.94x |
| ↳ /JS | 0.00060x | 15.48x | 44.43x | 0.058x | 1.73x | 0.061x |
| [record/set-large-1000](src/Test/RecordSetLarge1000/RecordSetLarge1000.purs) | 0.0027 μs | 116.76 μs | 726.61 μs | 0.27 μs | 13.81 μs | 0.31 μs |
| ↳ /C | 1.95x | 84403.69x | 525275.15x | 197.89x | 9981.16x | 226.96x |
| ↳ /JS | 0.00039x | 16.61x | 103.36x | 0.039x | 1.96x | 0.045x |
| [st/ref-write-10000](src/Test/STRefWrite10000/STRefWrite10000.purs) | 0.0015 μs | 85.94 μs | 3418.21 μs | 2.53 μs | 2.54 μs | 2.56 μs |
| ↳ /C | 1.34x | 76306.45x | 3035105.56x | 2242.85x | 2255.86x | 2274.13x |
| ↳ /JS | 0.0000032x | 0.19x | 7.37x | 0.0054x | 0.0055x | 0.0055x |
| [st/ref-modify-10000](src/Test/STRefModify10000/STRefModify10000.purs) | 0.0015 μs | 167.32 μs | 4482.29 μs | 2.53 μs | 2.78 μs | 2.80 μs |
| ↳ /C | 1.32x | 148808.54x | 3986463.24x | 2253.82x | 2476.25x | 2487.14x |
| ↳ /JS | 0.0000028x | 0.33x | 8.73x | 0.0049x | 0.0054x | 0.0054x |
| [effect/ref-write-10000](src/Test/EffectRefWrite10000/EffectRefWrite10000.purs) | 0.0015 μs | 315.50 μs | 3390.36 μs | 2.54 μs | 2.53 μs | 2.55 μs |
| ↳ /C | 1.34x | 281588.30x | 3025911.97x | 2267.08x | 2259.61x | 2279.77x |
| ↳ /JS | 0.0000095x | 2.03x | 21.78x | 0.016x | 0.016x | 0.016x |
| [effect/ref-modify-10000](src/Test/EffectRefModify10000/EffectRefModify10000.purs) | 0.0015 μs | 117.86 μs | 4488.08 μs | 2.52 μs | 2.62 μs | 2.70 μs |
| ↳ /C | 1.34x | 105430.31x | 4014618.22x | 2252.97x | 2347.09x | 2417.76x |
| ↳ /JS | 0.0000069x | 0.56x | 21.19x | 0.012x | 0.012x | 0.013x |
| [Array Indexing](src/Test/ArrayIndexing/ArrayIndexing.purs) | 4705.62 μs | 583895.08 μs | 1595438.29 μs | — | 3827.17 μs | 3241.50 μs |
| ↳ /C | 0.71x | 88.62x | 242.14x | — | 0.58x | 0.49x |
| ↳ /JS | 0.19x | 23.08x | 63.05x | — | 0.15x | 0.13x |
| [JSON to Typed AST](src/Test/JsonTypedAst/JsonTypedAst.purs) | 12182.88 μs | 51932.58 μs | 1509892.75 μs | — | 98639.50 μs | 15878.58 μs |
| ↳ /C | 1.15x | 4.92x | 142.98x | — | 9.34x | 1.50x |
| ↳ /JS | 0.15x | 0.64x | 18.72x | — | 1.22x | 0.20x |
| [JSON Decoding](src/Test/JsonDecoding/JsonDecoding.purs) | 847.38 μs | 9196.50 μs | 116940.08 μs | 4573.96 μs | 7035.00 μs | 3924.25 μs |
| ↳ /C | 1.29x | 13.98x | 177.80x | 6.95x | 10.70x | 5.97x |
| ↳ /JS | 0.091x | 0.99x | 12.60x | 0.49x | 0.76x | 0.42x |
| [pure/mutual-rec-1000](src/Test/PureMutualRec1000/PureMutualRec1000.purs) | 16.00 μs | 58.67 μs | 1191.84 μs | 37.92 μs | 46.94 μs | 32.87 μs |
| ↳ /C | 0.52x | 1.92x | 39.00x | 1.24x | 1.54x | 1.08x |
| ↳ /JS | 0.18x | 0.65x | 13.25x | 0.42x | 0.52x | 0.37x |
| [pure/ackermann-cps-3-3](src/Test/PureAckermannCps33/PureAckermannCps33.purs) | 1.70 μs | 43.63 μs | 161.74 μs | 19.16 μs | 19.47 μs | 1.91 μs |
| ↳ /C | 1.50x | 38.61x | 143.13x | 16.96x | 17.23x | 1.69x |
| ↳ /JS | 0.058x | 1.48x | 5.50x | 0.65x | 0.66x | 0.065x |
| [pure/list-cons-100000](src/Test/PureListCons100000/PureListCons100000.purs) | 189.59 μs | 1380.01 μs | 28731.96 μs | 384.56 μs | 1674.01 μs | 137.07 μs |
| ↳ /C | 2.40x | 17.46x | 363.51x | 4.87x | 21.18x | 1.73x |
| ↳ /JS | 0.25x | 1.81x | 37.71x | 0.50x | 2.20x | 0.18x |
| [array/mapMaybe-10000](src/Test/ArrayMapMaybe10000/ArrayMapMaybe10000.purs) | 5.01 μs | 39.51 μs | 2770.10 μs | 9.89 μs | 77.23 μs | 9.60 μs |
| ↳ /C | 1.86x | 14.69x | 1029.78x | 3.68x | 28.71x | 3.57x |
| ↳ /JS | 0.020x | 0.16x | 11.20x | 0.040x | 0.31x | 0.039x |
| [array/concat-100x100](src/Test/ArrayConcat100x100/ArrayConcat100x100.purs) | 0.96 μs | 8.43 μs | 1968.82 μs | 6.13 μs | 73.54 μs | 5.84 μs |
| ↳ /C | 0.77x | 6.69x | 1562.55x | 4.86x | 58.36x | 4.64x |
| ↳ /JS | 0.0064x | 0.056x | 13.04x | 0.041x | 0.49x | 0.039x |
| [array/zip-unzip-10000](src/Test/ArrayZipUnzip10000/ArrayZipUnzip10000.purs) | 1.54 μs | 11.04 μs | 10278.54 μs | 25.85 μs | 26.32 μs | 22.50 μs |
| ↳ /C | 0.30x | 2.13x | 1984.27x | 4.99x | 5.08x | 4.34x |
| ↳ /JS | 0.0015x | 0.011x | 9.90x | 0.025x | 0.025x | 0.022x |
| [foreign-object/fromFoldable-1000](src/Test/ForeignObjectFromFoldable1000/ForeignObjectFromFoldable1000.purs) | 7.62 μs | 26.24 μs | 223.09 μs | 48.52 μs | 51.02 μs | 13.86 μs |
| ↳ /C | 1.81x | 6.22x | 52.87x | 11.50x | 12.09x | 3.29x |
| ↳ /JS | 0.059x | 0.20x | 1.73x | 0.38x | 0.40x | 0.11x |
| [foreign-object/lookup-loop-1000](src/Test/ForeignObjectLookupLoop1000/ForeignObjectLookupLoop1000.purs) | 5.00 μs | 35.58 μs | 168.57 μs | 5.76 μs | 14.12 μs | 6.30 μs |
| ↳ /C | 1.72x | 12.23x | 57.93x | 1.98x | 4.85x | 2.16x |
| ↳ /JS | 0.18x | 1.27x | 6.03x | 0.21x | 0.50x | 0.23x |
| [foreign-object/union-1000](src/Test/ForeignObjectUnion1000/ForeignObjectUnion1000.purs) | 6.55 μs | 14.23 μs | 286.95 μs | 45.55 μs | 47.14 μs | 46.26 μs |
| ↳ /C | 0.58x | 1.25x | 25.30x | 4.02x | 4.16x | 4.08x |
| ↳ /JS | 0.023x | 0.049x | 0.99x | 0.16x | 0.16x | 0.16x |
| [foreign-object/map-filter-1000](src/Test/ForeignObjectMapFilter1000/ForeignObjectMapFilter1000.purs) | 3.47 μs | 10.38 μs | 296.57 μs | 53.27 μs | 48.80 μs | 14.19 μs |
| ↳ /C | 0.85x | 2.55x | 72.69x | 13.06x | 11.96x | 3.48x |
| ↳ /JS | 0.018x | 0.055x | 1.57x | 0.28x | 0.26x | 0.075x |
| [string/replace-all-1k](src/Test/StringReplaceAll1k/StringReplaceAll1k.purs) | 2.38 μs | 31.12 μs | 79.00 μs | 3.47 μs | 2.47 μs | 2.45 μs |
| ↳ /C | 1.11x | 14.54x | 36.92x | 1.62x | 1.16x | 1.14x |
| ↳ /JS | 0.096x | 1.26x | 3.20x | 0.14x | 0.10x | 0.099x |
| [string/toLower-1k](src/Test/StringToLower1k/StringToLower1k.purs) | 0.031 μs | 25.15 μs | 62.36 μs | 2.77 μs | 1.79 μs | 1.73 μs |
| ↳ /C | 0.67x | 532.40x | 1319.75x | 58.53x | 37.98x | 36.60x |
| ↳ /JS | 0.0023x | 1.86x | 4.62x | 0.20x | 0.13x | 0.13x |
| [string/show-escapes-1k](src/Test/StringShowEscapes1k/StringShowEscapes1k.purs) | 0.18 μs | 31.59 μs | 72.43 μs | 4.78 μs | 3.16 μs | 3.20 μs |
| ↳ /C | 0.34x | 58.51x | 134.12x | 8.85x | 5.86x | 5.93x |
| ↳ /JS | 0.0070x | 1.20x | 2.75x | 0.18x | 0.12x | 0.12x |
| [string/regex-tokenize-1k](src/Test/StringRegexTokenize1k/StringRegexTokenize1k.purs) | 5.44 μs | 212.99 μs | 2073.71 μs | 70.66 μs | 47.84 μs | 49.94 μs |
| ↳ /C | 0.055x | 2.17x | 21.15x | 0.72x | 0.49x | 0.51x |
| ↳ /JS | 0.22x | 8.60x | 83.75x | 2.85x | 1.93x | 2.02x |
| [foldable/foldMap-string-100](src/Test/FoldableFoldMapString100/FoldableFoldMapString100.purs) | 0.74 μs | 8.04 μs | 31.97 μs | 3.12 μs | 3.87 μs | 0.68 μs |
| ↳ /C | 0.27x | 2.90x | 11.54x | 1.13x | 1.40x | 0.24x |
| ↳ /JS | 0.11x | 1.15x | 4.58x | 0.45x | 0.56x | 0.097x |
| [unfoldable/unfoldr-range-10000](src/Test/UnfoldableUnfoldrRange10000/UnfoldableUnfoldrRange10000.purs) | 0.90 μs | 110.61 μs | 4558.90 μs | 43.72 μs | 19.62 μs | 6.40 μs |
| ↳ /C | 0.77x | 93.74x | 3863.47x | 37.05x | 16.63x | 5.42x |
| ↳ /JS | 0.0031x | 0.38x | 15.61x | 0.15x | 0.067x | 0.022x |
| [exceptions/try-loop-100](src/Test/ExceptionsTryLoop100/ExceptionsTryLoop100.purs) | 1.67 μs | 44.93 μs | 69.29 μs | 2.64 μs | 0.38 μs | 0.32 μs |
| ↳ /C | 0.17x | 4.61x | 7.11x | 0.27x | 0.039x | 0.033x |
| ↳ /JS | 0.26x | 7.04x | 10.86x | 0.41x | 0.059x | 0.050x |
| [exceptions/throw-catch-loop-100](src/Test/ExceptionsThrowCatchLoop100/ExceptionsThrowCatchLoop100.purs) | 28.19 μs | 51.32 μs | 78.93 μs | 15.15 μs | 13.37 μs | 11.75 μs |
| ↳ /C | 0.89x | 1.62x | 2.50x | 0.48x | 0.42x | 0.37x |
| ↳ /JS | 0.085x | 0.16x | 0.24x | 0.046x | 0.041x | 0.036x |
| [int/fromString-loop-1000](src/Test/IntFromStringLoop1000/IntFromStringLoop1000.purs) | 2.63 μs | 23.37 μs | 244.66 μs | 8.12 μs | 17.23 μs | 12.28 μs |
| ↳ /C | 0.34x | 3.07x | 32.11x | 1.07x | 2.26x | 1.61x |
| ↳ /JS | 0.089x | 0.79x | 8.28x | 0.27x | 0.58x | 0.42x |
| [number/math-chain-10000](src/Test/NumberMathChain10000/NumberMathChain10000.purs) | 48.99 μs | 71.29 μs | 2493.44 μs | 49.51 μs | 54.08 μs | 49.89 μs |
| ↳ /C | 1.43x | 2.08x | 72.76x | 1.44x | 1.58x | 1.46x |
| ↳ /JS | 0.33x | 0.49x | 17.04x | 0.34x | 0.37x | 0.34x |
| [record/merge-show-1000](src/Test/RecordMergeShow1000/RecordMergeShow1000.purs) | 73.34 μs | 627.11 μs | 3470.50 μs | 84.41 μs | 111.50 μs | 62.45 μs |
| ↳ /C | 0.63x | 5.35x | 29.63x | 0.72x | 0.95x | 0.53x |
| ↳ /JS | 0.24x | 2.03x | 11.25x | 0.27x | 0.36x | 0.20x |
| [map/ordered-ops-1000](src/Test/MapOrderedOps1000/MapOrderedOps1000.purs) | 68.85 μs | 747.86 μs | 10713.79 μs | 68.92 μs | 142.07 μs | 43.74 μs |
| ↳ /C | 2.04x | 22.15x | 317.26x | 2.04x | 4.21x | 1.30x |
| ↳ /JS | 0.19x | 2.06x | 29.54x | 0.19x | 0.39x | 0.12x |
| [enum/enumFromTo-10000](src/Test/EnumFromTo10000/EnumFromTo10000.purs) | 0.90 μs | 31.19 μs | 7735.27 μs | 61.51 μs | 7.23 μs | 6.38 μs |
| ↳ /C | 0.76x | 26.21x | 6500.23x | 51.69x | 6.08x | 5.36x |
| ↳ /JS | 0.0015x | 0.050x | 12.49x | 0.099x | 0.012x | 0.010x |
| [functions/curried-5-loop-10000](src/Test/FunctionsCurried5Loop10000/FunctionsCurried5Loop10000.purs) | 51.48 μs | 390.06 μs | 3950.64 μs | 253.88 μs | 252.87 μs | 50.74 μs |
| ↳ /C | 1.36x | 10.28x | 104.10x | 6.69x | 6.66x | 1.34x |
| ↳ /JS | 0.34x | 2.55x | 25.85x | 1.66x | 1.65x | 0.33x |
| [functions/uncurried-fn5-loop-10000](src/Test/FunctionsUncurriedFn5Loop10000/FunctionsUncurriedFn5Loop10000.purs) | 37.17 μs | 358.89 μs | 4723.57 μs | 248.46 μs | 41.63 μs | 51.20 μs |
| ↳ /C | 0.98x | 9.43x | 124.14x | 6.53x | 1.09x | 1.35x |
| ↳ /JS | 0.46x | 4.42x | 58.24x | 3.06x | 0.51x | 0.63x |
| [number/fromString-loop-1000](src/Test/NumberFromStringLoop1000/NumberFromStringLoop1000.purs) | 5.60 μs | 37.43 μs | 273.58 μs | 26.80 μs | 23.74 μs | 19.61 μs |
| ↳ /C | 0.46x | 3.09x | 22.55x | 2.21x | 1.96x | 1.62x |
| ↳ /JS | 0.16x | 1.05x | 7.71x | 0.76x | 0.67x | 0.55x |
| [number/show-loop-1000](src/Test/NumberShowLoop1000/NumberShowLoop1000.purs) | 1.74 μs | 6.92 μs | 123.59 μs | 39.43 μs | 54.52 μs | 26.58 μs |
| ↳ /C | 0.021x | 0.086x | 1.53x | 0.49x | 0.67x | 0.33x |
| ↳ /JS | 0.026x | 0.10x | 1.82x | 0.58x | 0.80x | 0.39x |
| [foldable/find-last-10000](src/Test/FoldableFindLast10000/FoldableFindLast10000.purs) | 4.59 μs | 14.87 μs | 753.58 μs | 10.16 μs | 15.56 μs | 5.21 μs |
| ↳ /C | 1.03x | 3.32x | 168.21x | 2.27x | 3.47x | 1.16x |
| ↳ /JS | 0.020x | 0.066x | 3.32x | 0.045x | 0.069x | 0.023x |
| [array/nub-1000](src/Test/ArrayNub1000/ArrayNub1000.purs) | 1.05 μs | 3.22 μs | 2528.95 μs | 10.74 μs | 66.38 μs | 6.16 μs |
| ↳ /C | 2.44x | 7.48x | 5881.27x | 24.97x | 154.36x | 14.32x |
| ↳ /JS | 0.0040x | 0.012x | 9.72x | 0.041x | 0.26x | 0.024x |
| [string/fromCodePointArray-1k](src/Test/StringFromCodePointArray1k/StringFromCodePointArray1k.purs) | 0.22 μs | 27.32 μs | 69.89 μs | 5.48 μs | 4.53 μs | 5.31 μs |
| ↳ /C | 0.24x | 29.70x | 75.97x | 5.96x | 4.92x | 5.77x |
| ↳ /JS | 0.0060x | 0.75x | 1.93x | 0.15x | 0.12x | 0.15x |
| [pure/pattern-match-10000](src/Test/PurePatternMatch10000/PurePatternMatch10000.purs) | 8.28 μs | 45.37 μs | 969.93 μs | 6.79 μs | 67.18 μs | 7.69 μs |
| ↳ /C | 1.77x | 9.67x | 206.81x | 1.45x | 14.32x | 1.64x |
| ↳ /JS | 0.067x | 0.36x | 7.80x | 0.055x | 0.54x | 0.062x |
| [array/st-push-10000](src/Test/ArraySTPush10000/ArraySTPush10000.purs) | 3.67 μs | 25.31 μs | 5574.67 μs | 17.36 μs | 31.86 μs | 16.67 μs |
| ↳ /C | 0.82x | 5.66x | 1247.13x | 3.88x | 7.13x | 3.73x |
| ↳ /JS | 0.0052x | 0.036x | 7.91x | 0.025x | 0.045x | 0.024x |
| [st/array-peek-poke-10000](src/Test/STArrayPeekPoke10000/STArrayPeekPoke10000.purs) | 2.26 μs | 8.45 μs | 7724.19 μs | 7.75 μs | 169.18 μs | 8.04 μs |
| ↳ /C | 1.41x | 5.28x | 4827.62x | 4.85x | 105.74x | 5.02x |
| ↳ /JS | 0.0030x | 0.011x | 10.42x | 0.010x | 0.23x | 0.011x |
| [string/uncons-countPrefix-1k](src/Test/StringUnconsCountPrefix1k/StringUnconsCountPrefix1k.purs) | 0.73 μs | 4.02 μs | 2271.17 μs | 3.20 μs | 1.72 μs | 0.61 μs |
| ↳ /C | 1.45x | 8.05x | 4542.33x | 6.40x | 3.44x | 1.23x |
| ↳ /JS | 0.077x | 0.43x | 241.10x | 0.34x | 0.18x | 0.065x |
| [foldable/traverse-effect-1000](src/Test/FoldableTraverseEffect1000/FoldableTraverseEffect1000.purs) | 0.34 μs | 12.84 μs | 611.18 μs | 0.84 μs | 8.50 μs | 0.85 μs |
| ↳ /C | 1.16x | 44.29x | 2107.52x | 2.90x | 29.29x | 2.91x |
| ↳ /JS | 0.0019x | 0.074x | 3.51x | 0.0048x | 0.049x | 0.0049x |
| [ast/rewrite-10000](src/Test/AstRewrite10000/AstRewrite10000.purs) | 35.52 μs | 89.16 μs | 1634.25 μs | 71.33 μs | 95.54 μs | 34.30 μs |
| ↳ /C | 1.30x | 3.26x | 59.69x | 2.61x | 3.49x | 1.25x |
| ↳ /JS | 0.20x | 0.49x | 9.03x | 0.39x | 0.53x | 0.19x |
| [foldable/traverseWithIndex-10000](src/Test/FoldableTraverseWithIndex10000/FoldableTraverseWithIndex10000.purs) | 6.09 μs | 101.09 μs | 6266.04 μs | 9.54 μs | 17.72 μs | 9.03 μs |
| ↳ /C | 1.04x | 17.31x | 1072.95x | 1.63x | 3.03x | 1.55x |
| ↳ /JS | 0.0056x | 0.093x | 5.76x | 0.0088x | 0.016x | 0.0083x |
| [string/sort-100](src/Test/StringSort100/StringSort100.purs) | 2.18 μs | 10.70 μs | 99.31 μs | 3.52 μs | 1.84 μs | 1.82 μs |
| ↳ /C | 1.16x | 5.69x | 52.82x | 1.87x | 0.98x | 0.97x |
| ↳ /JS | 0.14x | 0.71x | 6.61x | 0.23x | 0.12x | 0.12x |
| [lazy/chain-100](src/Test/LazyChain100/LazyChain100.purs) | 13.95 μs | 30.36 μs | 669.42 μs | 110.03 μs | 142.97 μs | 9.40 μs |
| ↳ /C | 1.49x | 3.24x | 71.44x | 11.74x | 15.26x | 1.00x |
| ↳ /JS | 0.12x | 0.27x | 5.93x | 0.98x | 1.27x | 0.083x |
| [either/traverse-either-1000](src/Test/EitherTraverse1000/EitherTraverse1000.purs) | 4.69 μs | 19.19 μs | 912.56 μs | 4.39 μs | 4.10 μs | 3.61 μs |
| ↳ /C | 1.49x | 6.09x | 289.70x | 1.39x | 1.30x | 1.15x |
| ↳ /JS | 0.030x | 0.12x | 5.79x | 0.028x | 0.026x | 0.023x |
| [tailrec/tailRecM-either-10000](src/Test/TailRecMEither10000/TailRecMEither10000.purs) | 22.21 μs | 748.49 μs | 6362.85 μs | 153.19 μs | 42.47 μs | 40.82 μs |
| ↳ /C | 0.69x | 23.30x | 198.10x | 4.77x | 1.32x | 1.27x |
| ↳ /JS | 0.19x | 6.33x | 53.79x | 1.29x | 0.36x | 0.35x |
| [tailrec/tailRecM-effect-10000](src/Test/TailRecMEffect10000/TailRecMEffect10000.purs) | 41.16 μs | 167.18 μs | 7053.06 μs | 45.46 μs | 41.53 μs | 40.23 μs |
| ↳ /C | 1.32x | 5.36x | 226.28x | 1.46x | 1.33x | 1.29x |
| ↳ /JS | 0.067x | 0.27x | 11.49x | 0.074x | 0.068x | 0.066x |
| [list/sort-groupby-2000](src/Test/ListSortGroupBy2000/ListSortGroupBy2000.purs) | 27.21 μs | 1259.59 μs | 4628.91 μs | 221.66 μs | 30.96 μs | 16.48 μs |
| ↳ /C | 1.18x | 54.46x | 200.13x | 9.58x | 1.34x | 0.71x |
| ↳ /JS | 0.052x | 2.40x | 8.82x | 0.42x | 0.059x | 0.031x |
| [array/sortWith-records-2000](src/Test/ArraySortWithRecords2000/ArraySortWithRecords2000.purs) | 25.28 μs | 1840.98 μs | 4104.34 μs | 38.61 μs | 140.97 μs | 136.14 μs |
| ↳ /C | 0.57x | 41.77x | 93.13x | 0.88x | 3.20x | 3.09x |
| ↳ /JS | 0.050x | 3.65x | 8.15x | 0.077x | 0.28x | 0.27x |
| [array/partition-span-5000](src/Test/ArrayPartitionSpan5000/ArrayPartitionSpan5000.purs) | 14.17 μs | 43.57 μs | 477.96 μs | 15.85 μs | 13.51 μs | 4.91 μs |
| ↳ /C | 0.88x | 2.71x | 29.69x | 0.98x | 0.84x | 0.30x |
| ↳ /JS | 0.18x | 0.54x | 5.97x | 0.20x | 0.17x | 0.061x |
| [array/st-splice-sort-5000](src/Test/ArraySTSpliceSort5000/ArraySTSpliceSort5000.purs) | 71.55 μs | 497.30 μs | 5991.44 μs | 90.31 μs | 218.69 μs | 84.90 μs |
| ↳ /C | 0.57x | 3.97x | 47.81x | 0.72x | 1.75x | 0.68x |
| ↳ /JS | 0.13x | 0.92x | 11.10x | 0.17x | 0.41x | 0.16x |
| [typeclass/generic-eq-ord-show-2000](src/Test/TypeclassGeneric2000/TypeclassGeneric2000.purs) | 28.92 μs | 897.54 μs | 3942.78 μs | 148.32 μs | 19.01 μs | 7.32 μs |
| ↳ /C | 1.49x | 46.29x | 203.34x | 7.65x | 0.98x | 0.38x |
| ↳ /JS | 0.091x | 2.82x | 12.39x | 0.47x | 0.060x | 0.023x |
| [typeclass/polymorphic-dispatch-10000](src/Test/TypeclassPolyDispatch10000/TypeclassPolyDispatch10000.purs) | 9.29 μs | 1067.21 μs | 1544.08 μs | 13.49 μs | 34.57 μs | 7.12 μs |
| ↳ /C | 1.35x | 155.57x | 225.08x | 1.97x | 5.04x | 1.04x |
| ↳ /JS | 0.027x | 3.16x | 4.57x | 0.040x | 0.10x | 0.021x |
| [record/builder-rowops-1000](src/Test/RecordBuilderRowOps1000/RecordBuilderRowOps1000.purs) | 4.18 μs | 1910.40 μs | 3029.84 μs | 4.54 μs | 142.81 μs | 5.29 μs |
| ↳ /C | 1.58x | 720.90x | 1143.34x | 1.71x | 53.89x | 2.00x |
| ↳ /JS | 0.0093x | 4.25x | 6.74x | 0.010x | 0.32x | 0.012x |
| [int/bits-hash-10000](src/Test/IntBitsHash10000/IntBitsHash10000.purs) | 73.73 μs | 187.46 μs | 1754.11 μs | — | 125.30 μs | 122.70 μs |
| ↳ /C | 0.68x | 1.73x | 16.15x | — | 1.15x | 1.13x |
| ↳ /JS | 0.72x | 1.83x | 17.09x | — | 1.22x | 1.20x |
| [foldable/foldM-effect-5000](src/Test/FoldableFoldMEffect5000/FoldableFoldMEffect5000.purs) | 16.23 μs | 42.39 μs | 2977.97 μs | 33.71 μs | 29.08 μs | 28.42 μs |
| ↳ /C | 0.59x | 1.53x | 107.39x | 1.22x | 1.05x | 1.02x |
| ↳ /JS | 0.033x | 0.085x | 6.00x | 0.068x | 0.059x | 0.057x |
| [closures/compose-chain-5000](src/Test/ClosuresComposeChain5000/ClosuresComposeChain5000.purs) | 8.29 μs | 79.87 μs | 578.04 μs | 29.99 μs | 30.29 μs | 7.72 μs |
| ↳ /C | 1.25x | 12.01x | 86.92x | 4.51x | 4.56x | 1.16x |
| ↳ /JS | 0.12x | 1.20x | 8.71x | 0.45x | 0.46x | 0.12x |
| [transformers/state-except-eval-1000](src/Test/TransformersStateExceptEval1000/TransformersStateExceptEval1000.purs) | 2.74 μs | 6361.85 μs | 3011.86 μs | 14.64 μs | 6.20 μs | 2.34 μs |
| ↳ /C | 1.23x | 2852.85x | 1350.61x | 6.56x | 2.78x | 1.05x |
| ↳ /JS | 0.017x | 38.48x | 18.22x | 0.089x | 0.037x | 0.014x |
| [transformers/reader-state-effect-1000](src/Test/TransformersReaderStateEffect1000/TransformersReaderStateEffect1000.purs) | 1.94 μs | 10236.71 μs | 13660.12 μs | 1.49 μs | 1.80 μs | 1.81 μs |
| ↳ /C | 1.78x | 9391.48x | 12532.22x | 1.37x | 1.65x | 1.66x |
| ↳ /JS | 0.0060x | 31.43x | 41.94x | 0.0046x | 0.0055x | 0.0055x |
| [map/string-keys-1000](src/Test/MapStringKeys1000/MapStringKeys1000.purs) | 36.70 μs | 142.53 μs | 9882.29 μs | 143.18 μs | 54.81 μs | 31.34 μs |
| ↳ /C | 2.36x | 9.16x | 635.11x | 9.20x | 3.52x | 2.01x |
| ↳ /JS | 0.073x | 0.29x | 19.78x | 0.29x | 0.11x | 0.063x |
| [map/composite-key-1000](src/Test/MapCompositeKey1000/MapCompositeKey1000.purs) | 35.15 μs | 168.10 μs | 17630.17 μs | 177.43 μs | 35.68 μs | 34.73 μs |
| ↳ /C | 2.53x | 12.10x | 1269.27x | 12.77x | 2.57x | 2.50x |
| ↳ /JS | 0.044x | 0.21x | 21.93x | 0.22x | 0.044x | 0.043x |
| [set/ops-1000](src/Test/SetOps1000/SetOps1000.purs) | 11.93 μs | 1402.70 μs | 22146.12 μs | 128.08 μs | 73.83 μs | 3.56 μs |
| ↳ /C | 1.59x | 187.03x | 2952.82x | 17.08x | 9.84x | 0.47x |
| ↳ /JS | 0.014x | 1.64x | 25.82x | 0.15x | 0.086x | 0.0042x |
| [list/pipeline-10000](src/Test/ListPipeline10000/ListPipeline10000.purs) | 16.36 μs | 494.66 μs | 5852.27 μs | 93.39 μs | 193.35 μs | 18.60 μs |
| ↳ /C | 1.15x | 34.71x | 410.69x | 6.55x | 13.57x | 1.31x |
| ↳ /JS | 0.056x | 1.70x | 20.13x | 0.32x | 0.67x | 0.064x |
| [string/char-enum-fold-2000](src/Test/StringCharEnumFold2000/StringCharEnumFold2000.purs) | 7.57 μs | 80.88 μs | 1436.44 μs | 25.24 μs | 16.92 μs | 6.76 μs |
| ↳ /C | 1.21x | 12.88x | 228.73x | 4.02x | 2.69x | 1.08x |
| ↳ /JS | 0.10x | 1.07x | 18.98x | 0.33x | 0.22x | 0.089x |
| [string/regex-replace-fn-500](src/Test/StringRegexReplaceFn500/StringRegexReplaceFn500.purs) | 191.58 μs | 592.25 μs | 2259.41 μs | 410.81 μs | 365.72 μs | 360.77 μs |
| ↳ /C | 0.34x | 1.05x | 3.99x | 0.73x | 0.65x | 0.64x |
| ↳ /JS | 0.63x | 1.96x | 7.46x | 1.36x | 1.21x | 1.19x |
| [transformers/writer-tell-1000](src/Test/TransformersWriterTell1000/TransformersWriterTell1000.purs) | 6.66 μs | 1197.38 μs | 2015.62 μs | 18.81 μs | 9.47 μs | 4.63 μs |
| ↳ /C | 1.64x | 294.92x | 496.46x | 4.63x | 2.33x | 1.14x |
| ↳ /JS | 0.11x | 19.67x | 33.12x | 0.31x | 0.16x | 0.076x |
| [graph/bfs-topo-500](src/Test/GraphBfsTopo500/GraphBfsTopo500.purs) | 3.97 μs | 673.10 μs | 5299.62 μs | 36.35 μs | 39.09 μs | 2.01 μs |
| ↳ /C | 2.40x | 407.94x | 3211.89x | 22.03x | 23.69x | 1.22x |
| ↳ /JS | 0.012x | 2.01x | 15.81x | 0.11x | 0.12x | 0.0060x |
| [map/union-with-asymmetric-2000](src/Test/MapUnionWithAsymmetric2000/MapUnionWithAsymmetric2000.purs) | 31.02 μs | 74.85 μs | 55360.83 μs | 906.32 μs | 39.03 μs | 38.39 μs |
| ↳ /C | 1.87x | 4.52x | 3341.03x | 54.70x | 2.36x | 2.32x |
| ↳ /JS | 0.019x | 0.045x | 33.31x | 0.55x | 0.023x | 0.023x |
| [ast/traverse-state-2000](src/Test/AstTraverseState2000/AstTraverseState2000.purs) | 19.72 μs | 1264.29 μs | 5577.15 μs | 129.11 μs | 44.79 μs | 38.65 μs |
| ↳ /C | 1.34x | 85.83x | 378.62x | 8.76x | 3.04x | 2.62x |
| ↳ /JS | 0.062x | 3.98x | 17.57x | 0.41x | 0.14x | 0.12x |
| [parser/combinator-expr-100](src/Test/ParserCombinatorExpr100/ParserCombinatorExpr100.purs) | 5.07 μs | 591.55 μs | 6404.44 μs | 57.19 μs | 16.71 μs | 4.49 μs |
| ↳ /C | 2.06x | 240.47x | 2603.43x | 23.25x | 6.79x | 1.82x |
| ↳ /JS | 0.0084x | 0.98x | 10.61x | 0.095x | 0.028x | 0.0074x |
| [list/sort-guard-struct-1000](src/Test/ListSortGuardStruct1000/ListSortGuardStruct1000.purs) | 13.54 μs | 187.60 μs | 13504.04 μs | 445.74 μs | 40.55 μs | 27.56 μs |
| ↳ /C | 2.63x | 36.50x | 2627.25x | 86.72x | 7.89x | 5.36x |
| ↳ /JS | 0.015x | 0.21x | 15.41x | 0.51x | 0.046x | 0.031x |
| [perceus/rbtree-ck-2000](src/Test/PerceusRBTreeCk2000/PerceusRBTreeCk2000.purs) | 117.79 μs | 402.81 μs | 15902.33 μs | 212.41 μs | 370.74 μs | 158.57 μs |
| ↳ /C | 1.56x | 5.34x | 211.00x | 2.82x | 4.92x | 2.10x |
| ↳ /JS | 0.13x | 0.46x | 18.13x | 0.24x | 0.42x | 0.18x |
| [perceus/deriv-6](src/Test/PerceusDeriv6/PerceusDeriv6.purs) | 101.45 μs | 323.53 μs | 4553.81 μs | 188.38 μs | 166.50 μs | 95.56 μs |
| ↳ /C | 1.61x | 5.15x | 72.44x | 3.00x | 2.65x | 1.52x |
| ↳ /JS | 0.20x | 0.65x | 9.09x | 0.38x | 0.33x | 0.19x |
| [perceus/cfold-12](src/Test/PerceusCFold12/PerceusCFold12.purs) | 243.22 μs | 555.06 μs | 5641.06 μs | 379.01 μs | 407.91 μs | 219.19 μs |
| ↳ /C | 1.44x | 3.28x | 33.34x | 2.24x | 2.41x | 1.30x |
| ↳ /JS | 0.46x | 1.06x | 10.73x | 0.72x | 0.78x | 0.42x |
| [perceus/nqueens-9](src/Test/PerceusNQueens9/PerceusNQueens9.purs) | 326.82 μs | 1496.36 μs | 166440.62 μs | 406.11 μs | 555.38 μs | 307.81 μs |
| ↳ /C | 0.99x | 4.52x | 502.94x | 1.23x | 1.68x | 0.93x |
| ↳ /JS | 0.15x | 0.68x | 75.45x | 0.18x | 0.25x | 0.14x |
| [perceus/quicksort-st-4000](src/Test/PerceusQuicksortST4000/PerceusQuicksortST4000.purs) | 89.44 μs | 87404.75 μs | 78337.46 μs | 110.64 μs | 177.28 μs | 78.75 μs |
| ↳ /C | 1.27x | 1238.55x | 1110.06x | 1.57x | 2.51x | 1.12x |
| ↳ /JS | 0.0097x | 9.50x | 8.51x | 0.012x | 0.019x | 0.0086x |
| [vm/stack-machine-5000](src/Test/VmStackMachine5000/VmStackMachine5000.purs) | 10.59 μs | 995.99 μs | 7736.92 μs | 5.72 μs | 12.59 μs | 5.79 μs |
| ↳ /C | 1.86x | 175.00x | 1359.40x | 1.00x | 2.21x | 1.02x |
| ↳ /JS | 0.011x | 1.04x | 8.11x | 0.0060x | 0.013x | 0.0061x |
| [vm/brainfuck-interp](src/Test/VmBrainfuckInterp/VmBrainfuckInterp.purs) | 36.95 μs | 2382.31 μs | 25251.50 μs | 27.62 μs | 78.83 μs | 23.38 μs |
| ↳ /C | 1.00x | 64.41x | 682.76x | 0.75x | 2.13x | 0.63x |
| ↳ /JS | 0.013x | 0.82x | 8.64x | 0.0095x | 0.027x | 0.0080x |
| [dsl/expr-eval-500](src/Test/DslExprEval500/DslExprEval500.purs) | 116.25 μs | 828.59 μs | 32601.83 μs | 1114.36 μs | 185.95 μs | 55.58 μs |
| ↳ /C | 2.42x | 17.28x | 679.87x | 23.24x | 3.88x | 1.16x |
| ↳ /JS | 0.078x | 0.56x | 21.96x | 0.75x | 0.13x | 0.037x |
| [dsl/regex-deriv-500](src/Test/DslRegexDeriv500/DslRegexDeriv500.purs) | 216.11 μs | 764.68 μs | 11683.67 μs | 248.27 μs | 420.31 μs | 210.63 μs |
| ↳ /C | 1.77x | 6.25x | 95.43x | 2.03x | 3.43x | 1.72x |
| ↳ /JS | 0.14x | 0.49x | 7.54x | 0.16x | 0.27x | 0.14x |
| [dsl/free-run-2000](src/Test/DslFreeRun2000/DslFreeRun2000.purs) | 11.68 μs | 172.16 μs | 2975.62 μs | 223.07 μs | 237.41 μs | 7.15 μs |
| ↳ /C | 2.16x | 31.87x | 550.90x | 41.30x | 43.95x | 1.32x |
| ↳ /JS | 0.058x | 0.85x | 14.74x | 1.10x | 1.18x | 0.035x |
| [dp/edit-distance-80](src/Test/DpEditDistance80/DpEditDistance80.purs) | 15.46 μs | 10982.29 μs | 31671.75 μs | 19.81 μs | 100.36 μs | 18.62 μs |
| ↳ /C | 1.38x | 979.95x | 2826.06x | 1.77x | 8.96x | 1.66x |
| ↳ /JS | 0.0043x | 3.08x | 8.90x | 0.0056x | 0.028x | 0.0052x |
| [dp/matrix-chain-40](src/Test/DpMatrixChain40/DpMatrixChain40.purs) | 9.26 μs | 9777.38 μs | 17624.17 μs | 11.70 μs | 18.54 μs | 7.41 μs |
| ↳ /C | 2.42x | 2558.99x | 4612.69x | 3.06x | 4.85x | 1.94x |
| ↳ /JS | 0.0054x | 5.70x | 10.28x | 0.0068x | 0.011x | 0.0043x |
| [dp/wildcard-match-100](src/Test/DpWildcardMatch100/DpWildcardMatch100.purs) | 62.34 μs | 31081.33 μs | 59217.00 μs | 77.12 μs | 404.34 μs | 66.33 μs |
| ↳ /C | 1.55x | 775.37x | 1477.25x | 1.92x | 10.09x | 1.65x |
| ↳ /JS | 0.012x | 6.17x | 11.75x | 0.015x | 0.080x | 0.013x |
| [sim/game-of-life-32](src/Test/SimGameOfLife32/SimGameOfLife32.purs) | 63.22 μs | 4898.88 μs | 97129.04 μs | 83.42 μs | 117.68 μs | 46.25 μs |
| ↳ /C | 2.39x | 185.33x | 3674.45x | 3.16x | 4.45x | 1.75x |
| ↳ /JS | 0.0059x | 0.46x | 9.04x | 0.0078x | 0.011x | 0.0043x |
| [game/sudoku-solver](src/Test/GameSudokuSolver/GameSudokuSolver.purs) | 74.43 μs | 1958.54 μs | 61580.33 μs | 63.61 μs | 220.39 μs | 44.63 μs |
| ↳ /C | 1.96x | 51.69x | 1625.38x | 1.68x | 5.82x | 1.18x |
| ↳ /JS | 0.014x | 0.38x | 11.95x | 0.012x | 0.043x | 0.0087x |
| [graph/grid-dijkstra-24](src/Test/GraphGridDijkstra24/GraphGridDijkstra24.purs) | 13.74 μs | 7047.50 μs | 10163.50 μs | 14.25 μs | 18.03 μs | 8.22 μs |
| ↳ /C | 2.39x | 1223.68x | 1764.72x | 2.47x | 3.13x | 1.43x |
| ↳ /JS | 0.012x | 6.38x | 9.20x | 0.013x | 0.016x | 0.0074x |
| [graph/kruskal-uf-1000](src/Test/GraphKruskalUf1000/GraphKruskalUf1000.purs) | 51.87 μs | 1109.38 μs | 11532.79 μs | 67.63 μs | 219.46 μs | 80.55 μs |
| ↳ /C | 0.96x | 20.60x | 214.13x | 1.26x | 4.07x | 1.50x |
| ↳ /JS | 0.041x | 0.87x | 9.08x | 0.053x | 0.17x | 0.063x |
| [graph/huffman-tree-1000](src/Test/GraphHuffmanTree1000/GraphHuffmanTree1000.purs) | 16.72 μs | 5550.88 μs | 5055.23 μs | 15.12 μs | 22.73 μs | 6.41 μs |
| ↳ /C | 3.97x | 1317.21x | 1199.60x | 3.59x | 5.39x | 1.52x |
| ↳ /JS | 0.043x | 14.36x | 13.08x | 0.039x | 0.059x | 0.017x |
| [graph/word-ladder-bfs](src/Test/GraphWordLadderBfs/GraphWordLadderBfs.purs) | 19.14 μs | 1112.45 μs | 5492.96 μs | 100.19 μs | 116.37 μs | 9.02 μs |
| ↳ /C | 5.13x | 298.15x | 1472.17x | 26.85x | 31.19x | 2.42x |
| ↳ /JS | 0.027x | 1.58x | 7.80x | 0.14x | 0.17x | 0.013x |
| [geom/rect-sweep-500](src/Test/GeomRectSweep500/GeomRectSweep500.purs) | 37.90 μs | 1443.51 μs | 37799.12 μs | 48.36 μs | 212.04 μs | 43.24 μs |
| ↳ /C | 1.87x | 71.38x | 1869.15x | 2.39x | 10.49x | 2.14x |
| ↳ /JS | 0.012x | 0.47x | 12.18x | 0.016x | 0.068x | 0.014x |
| [cache/lru-2000](src/Test/CacheLru2000/CacheLru2000.purs) | 11.35 μs | 601.60 μs | 10993.96 μs | 161.33 μs | 154.19 μs | 5.96 μs |
| ↳ /C | 2.85x | 151.01x | 2759.61x | 40.50x | 38.70x | 1.50x |
| ↳ /JS | 0.021x | 1.11x | 20.29x | 0.30x | 0.28x | 0.011x |
| [cache/lfu-2000](src/Test/CacheLfu2000/CacheLfu2000.purs) | 24.00 μs | 756.74 μs | 11708.29 μs | 170.08 μs | 158.91 μs | 16.47 μs |
| ↳ /C | 2.68x | 84.38x | 1305.53x | 18.96x | 17.72x | 1.84x |
| ↳ /JS | 0.040x | 1.26x | 19.49x | 0.28x | 0.26x | 0.027x |
| [trie/prefix-scores-1000](src/Test/TriePrefixScores1000/TriePrefixScores1000.purs) | 20.12 μs | 13632.75 μs | 15255.25 μs | 19.03 μs | 37.30 μs | 11.84 μs |
| ↳ /C | 2.86x | 1938.34x | 2169.03x | 2.71x | 5.30x | 1.68x |
| ↳ /JS | 0.012x | 8.40x | 9.40x | 0.012x | 0.023x | 0.0073x |
| [bits/bloom-filter-5000](src/Test/BitsBloomFilter5000/BitsBloomFilter5000.purs) | 11.70 μs | 1271.95 μs | 13143.54 μs | 11.66 μs | 18.99 μs | 14.11 μs |
| ↳ /C | 2.35x | 255.26x | 2637.72x | 2.34x | 3.81x | 2.83x |
| ↳ /JS | 0.0095x | 1.03x | 10.67x | 0.0095x | 0.015x | 0.011x |
| [algo/sliding-window-5000](src/Test/AlgoSlidingWindow5000/AlgoSlidingWindow5000.purs) | 34.73 μs | 843861.62 μs | 30186.08 μs | 29.17 μs | 48.00 μs | 21.56 μs |
| ↳ /C | 1.91x | 46328.24x | 1657.22x | 1.60x | 2.63x | 1.18x |
| ↳ /JS | 0.012x | 287.83x | 10.30x | 0.0099x | 0.016x | 0.0074x |
| [num/dot-product-5000](src/Test/NumDotProduct5000/NumDotProduct5000.purs) | 19.82 μs | 655300.08 μs | 9062.42 μs | 23.79 μs | 23.44 μs | 15.12 μs |
| ↳ /C | 1.92x | 63640.68x | 880.11x | 2.31x | 2.28x | 1.47x |
| ↳ /JS | 0.032x | 1073.74x | 14.85x | 0.039x | 0.038x | 0.025x |
| [num/n-body-50](src/Test/NumNBody50/NumNBody50.purs) | 26.00 μs | 2499.35 μs | 14099.50 μs | 67.49 μs | 136.81 μs | 23.22 μs |
| ↳ /C | 1.31x | 126.30x | 712.49x | 3.41x | 6.91x | 1.17x |
| ↳ /JS | 0.041x | 3.91x | 22.06x | 0.11x | 0.21x | 0.036x |
| [num/kmeans-200](src/Test/NumKMeans200/NumKMeans200.purs) | 21.17 μs | 1910.85 μs | 30441.17 μs | 32.83 μs | 60.48 μs | 21.31 μs |
| ↳ /C | 2.53x | 228.16x | 3634.77x | 3.92x | 7.22x | 2.54x |
| ↳ /JS | 0.0070x | 0.64x | 10.12x | 0.011x | 0.020x | 0.0071x |
| [num/image-blur-32](src/Test/NumImageBlur32/NumImageBlur32.purs) | 3.27 μs | 343.39 μs | 6762.17 μs | 6.85 μs | 7.49 μs | 4.53 μs |
| ↳ /C | 1.45x | 151.92x | 2991.77x | 3.03x | 3.31x | 2.00x |
| ↳ /JS | 0.0048x | 0.51x | 9.95x | 0.010x | 0.011x | 0.0067x |
| [num/matmul-24](src/Test/NumMatMul24/NumMatMul24.purs) | 4.18 μs | 38284.12 μs | 13070.67 μs | 13.29 μs | 20.34 μs | 4.78 μs |
| ↳ /C | 1.52x | 13994.80x | 4778.00x | 4.86x | 7.43x | 1.75x |
| ↳ /JS | 0.0035x | 31.83x | 10.87x | 0.011x | 0.017x | 0.0040x |
| [text/json-printer-500](src/Test/TextJsonPrinter500/TextJsonPrinter500.purs) | 33.94 μs | 158.16 μs | 34670.50 μs | 68.58 μs | 52.68 μs | 23.84 μs |
| ↳ /C | 1.33x | 6.17x | 1353.61x | 2.68x | 2.06x | 0.93x |
| ↳ /JS | 0.28x | 1.31x | 288.21x | 0.57x | 0.44x | 0.20x |
| [text/json-diff-200](src/Test/TextJsonDiff200/TextJsonDiff200.purs) | 39.10 μs | 181.57 μs | 2372.10 μs | 136.15 μs | 60.34 μs | 20.00 μs |
| ↳ /C | 2.76x | 12.81x | 167.32x | 9.60x | 4.26x | 1.41x |
| ↳ /JS | 0.18x | 0.84x | 10.92x | 0.63x | 0.28x | 0.092x |
| [text/csv-report-500](src/Test/TextCsvReport500/TextCsvReport500.purs) | 21.70 μs | 975.12 μs | 6631.69 μs | 261.96 μs | 86.92 μs | 9.20 μs |
| ↳ /C | 3.23x | 145.28x | 988.05x | 39.03x | 12.95x | 1.37x |
| ↳ /JS | 0.048x | 2.18x | 14.80x | 0.58x | 0.19x | 0.021x |
| [text/markdown-render-200](src/Test/TextMarkdownRender200/TextMarkdownRender200.purs) | 68.65 μs | 409.50 μs | 91093.96 μs | 135.34 μs | 76.12 μs | 39.85 μs |
| ↳ /C | 1.98x | 11.80x | 2625.54x | 3.90x | 2.19x | 1.15x |
| ↳ /JS | 0.27x | 1.63x | 363.34x | 0.54x | 0.30x | 0.16x |
| [text/lz77-rle-1000](src/Test/TextLz77Rle1000/TextLz77Rle1000.purs) | 18.65 μs | 106145.08 μs | 9380.69 μs | 17.35 μs | 13.11 μs | 11.35 μs |
| ↳ /C | 2.74x | 15606.66x | 1379.26x | 2.55x | 1.93x | 1.67x |
| ↳ /JS | 0.032x | 179.97x | 15.90x | 0.029x | 0.022x | 0.019x |
| [app/inventory-reducer-2000](src/Test/AppInventoryReducer2000/AppInventoryReducer2000.purs) | 11.03 μs | 831.21 μs | 8357.42 μs | 89.56 μs | 230.60 μs | 16.75 μs |
| ↳ /C | 0.93x | 70.45x | 708.33x | 7.59x | 19.54x | 1.42x |
| ↳ /JS | 0.021x | 1.55x | 15.57x | 0.17x | 0.43x | 0.031x |
| [app/order-book-1000](src/Test/AppOrderBook1000/AppOrderBook1000.purs) | 29.57 μs | 1062.30 μs | 4346.95 μs | 42.92 μs | 59.37 μs | 9.91 μs |
| ↳ /C | 3.23x | 116.11x | 475.13x | 4.69x | 6.49x | 1.08x |
| ↳ /JS | 0.11x | 3.80x | 15.56x | 0.15x | 0.21x | 0.035x |
| [app/bank-ledger-2000](src/Test/AppBankLedger2000/AppBankLedger2000.purs) | 35.59 μs | 1025.26 μs | 15358.54 μs | 57.52 μs | 271.43 μs | 22.78 μs |
| ↳ /C | 1.58x | 45.46x | 681.06x | 2.55x | 12.04x | 1.01x |
| ↳ /JS | 0.035x | 1.01x | 15.09x | 0.057x | 0.27x | 0.022x |
| [app/sales-join-1000](src/Test/AppSalesJoin1000/AppSalesJoin1000.purs) | 7.35 μs | 355.98 μs | 5427.75 μs | 24.94 μs | 58.87 μs | 5.21 μs |
| ↳ /C | 3.05x | 147.49x | 2248.84x | 10.33x | 24.39x | 2.16x |
| ↳ /JS | 0.022x | 1.07x | 16.32x | 0.075x | 0.18x | 0.016x |
| [app/spreadsheet-eval-200](src/Test/AppSpreadsheetEval200/AppSpreadsheetEval200.purs) | 3.47 μs | 47.92 μs | 781.56 μs | 3.01 μs | 4.09 μs | 2.00 μs |
| ↳ /C | 2.69x | 37.03x | 603.96x | 2.32x | 3.16x | 1.54x |
| ↳ /JS | 0.035x | 0.49x | 7.94x | 0.031x | 0.042x | 0.020x |
| [optics/profunctor-lens-2000](src/Test/OpticsProfunctor2000/OpticsProfunctor2000.purs) | 27.16 μs | 40726.71 μs | — | — | 359.06 μs | 35.60 μs |
| ↳ /C | 1.12x | 1685.71x | — | — | 14.86x | 1.47x |
| ↳ /JS | 0.0027x | 3.98x | — | — | 0.035x | 0.0035x |
| **Total Stable** | <strong>22.87 ms</strong> | <strong>2625.55 ms</strong> | <strong>6084.57 ms</strong> (n=146/147) | <strong>37.97 ms</strong> (n=143/147) | <strong>210.67 ms</strong> | <strong>39.08 ms</strong> |
| ↳ /C | <strong>0.93x</strong> | <strong>106.25x</strong> | <strong>246.47x</strong> | <strong>5.11x</strong> | <strong>8.53x</strong> | <strong>1.58x</strong> |
| ↳ μ/C | <strong>1.47x</strong> | <strong>162089.41x</strong> | <strong>3644368.09x</strong> | <strong>80757.88x</strong> | <strong>379700.84x</strong> | <strong>15253.20x</strong> |
| ↳ Q₂/C | <strong>1.34x</strong> | <strong>29.70x</strong> | <strong>657.49x</strong> | <strong>3.88x</strong> | <strong>5.39x</strong> | <strong>1.67x</strong> |
| ↳ Q₄/C | <strong>5.13x</strong> | <strong>22755122.94x</strong> | <strong>447691294.08x</strong> | <strong>9208022.81x</strong> | <strong>42085431.07x</strong> | <strong>2203962.63x</strong> |
| ↳ G/C | <strong>1.17x</strong> | <strong>56.19x</strong> | <strong>808.01x</strong> | <strong>7.92x</strong> | <strong>13.53x</strong> | <strong>3.49x</strong> |
| ↳ /JS | <strong>0.069x</strong> | <strong>7.93x</strong> | <strong>18.97x</strong> | <strong>0.18x</strong> | <strong>0.64x</strong> | <strong>0.12x</strong> |
| ↳ μ/JS | <strong>0.082x</strong> | <strong>13.53x</strong> | <strong>23.87x</strong> | <strong>0.87x</strong> | <strong>2.90x</strong> | <strong>2.61x</strong> |
| ↳ Q₂/JS | <strong>0.026x</strong> | <strong>0.99x</strong> | <strong>10.86x</strong> | <strong>0.14x</strong> | <strong>0.23x</strong> | <strong>0.050x</strong> |
| ↳ Q₄/JS | <strong>0.86x</strong> | <strong>1073.74x</strong> | <strong>363.34x</strong> | <strong>83.78x</strong> | <strong>359.60x</strong> | <strong>364.22x</strong> |
| ↳ G/JS | <strong>0.016x</strong> | <strong>0.78x</strong> | <strong>11.30x</strong> | <strong>0.10x</strong> | <strong>0.19x</strong> | <strong>0.048x</strong> |
|  | <div align="center">**WIP**<br>↓</div> |  |  |  |  |  |
| [mtl/tagless-appm-2000](src/Test/MtlTaglessAppM2000/MtlTaglessAppM2000.purs) | 1522.95 μs | 6108.27 μs | — | — | 226.14 μs | 6.53 μs |
| ↳ /C | 174.65x | 700.49x | — | — | 25.93x | 0.75x |
| ↳ /JS | 1.84x | 7.38x | — | — | 0.27x | 0.0079x |
| [rowtolist/record-codec-2000](src/Test/RowToListCodec2000/RowToListCodec2000.purs) | 324.55 μs | 8672.04 μs | — | — | 61.80 μs | 50.82 μs |
| ↳ /C | 5.17x | 138.20x | — | — | 0.98x | 0.81x |
| ↳ /JS | 0.14x | 3.62x | — | — | 0.026x | 0.021x |
| [variant/open-dispatch-2000](src/Test/VariantDispatch2000/VariantDispatch2000.purs) | 7333.88 μs | 7788.54 μs | — | — | 19.98 μs | 17.91 μs |
| ↳ /C | 223.19x | 237.02x | — | — | 0.61x | 0.54x |
| ↳ /JS | 3.80x | 4.04x | — | — | 0.010x | 0.0093x |
| [fold/existential-stream-2000](src/Test/FoldStream2000/FoldStream2000.purs) | 3901.85 μs | 14020.29 μs | — | — | 573.33 μs | 211.38 μs |
| ↳ /C | 17.86x | 64.17x | — | — | 2.62x | 0.97x |
| ↳ /JS | 0.86x | 3.11x | — | — | 0.13x | 0.047x |
| **Total WIP** | <strong>13.08 ms</strong> | <strong>36.59 ms</strong> | — | — | <strong>0.88 ms</strong> | <strong>0.29 ms</strong> |
| ↳ /C | <strong>40.53x</strong> | <strong>113.34x</strong> | — | — | <strong>2.73x</strong> | <strong>0.89x</strong> |
| ↳ μ/C | <strong>105.22x</strong> | <strong>284.97x</strong> | — | — | <strong>7.54x</strong> | <strong>0.77x</strong> |
| ↳ Q₂/C | <strong>96.25x</strong> | <strong>187.61x</strong> | — | — | <strong>1.80x</strong> | <strong>0.78x</strong> |
| ↳ Q₄/C | <strong>223.19x</strong> | <strong>700.49x</strong> | — | — | <strong>25.93x</strong> | <strong>0.97x</strong> |
| ↳ G/C | <strong>43.56x</strong> | <strong>195.89x</strong> | — | — | <strong>2.52x</strong> | <strong>0.75x</strong> |
| ↳ /JS | <strong>1.35x</strong> | <strong>3.78x</strong> | — | — | <strong>0.091x</strong> | <strong>0.030x</strong> |
| ↳ μ/JS | <strong>1.66x</strong> | <strong>4.54x</strong> | — | — | <strong>0.11x</strong> | <strong>0.021x</strong> |
| ↳ Q₂/JS | <strong>1.35x</strong> | <strong>3.83x</strong> | — | — | <strong>0.078x</strong> | <strong>0.015x</strong> |
| ↳ Q₄/JS | <strong>3.80x</strong> | <strong>7.38x</strong> | — | — | <strong>0.27x</strong> | <strong>0.047x</strong> |
| ↳ G/JS | <strong>0.96x</strong> | <strong>4.28x</strong> | — | — | <strong>0.055x</strong> | <strong>0.016x</strong> |
| **Total** | <strong>35.95 ms</strong> | <strong>2662.14 ms</strong> | <strong>6084.57 ms</strong> (n=146/151) | <strong>37.97 ms</strong> (n=143/151) | <strong>211.55 ms</strong> | <strong>39.36 ms</strong> |
| ↳ /C | <strong>1.44x</strong> | <strong>106.34x</strong> | <strong>246.47x</strong> | <strong>5.11x</strong> | <strong>8.45x</strong> | <strong>1.57x</strong> |
| ↳ μ/C | <strong>4.22x</strong> | <strong>157803.20x</strong> | <strong>3644368.09x</strong> | <strong>80757.88x</strong> | <strong>369642.73x</strong> | <strong>14849.16x</strong> |
| ↳ Q₂/C | <strong>1.35x</strong> | <strong>34.71x</strong> | <strong>657.49x</strong> | <strong>3.88x</strong> | <strong>5.30x</strong> | <strong>1.66x</strong> |
| ↳ Q₄/C | <strong>223.19x</strong> | <strong>22755122.94x</strong> | <strong>447691294.08x</strong> | <strong>9208022.81x</strong> | <strong>42085431.07x</strong> | <strong>2203962.63x</strong> |
| ↳ G/C | <strong>1.29x</strong> | <strong>58.08x</strong> | <strong>808.01x</strong> | <strong>7.92x</strong> | <strong>12.94x</strong> | <strong>3.35x</strong> |
| ↳ /JS | <strong>0.11x</strong> | <strong>7.81x</strong> | <strong>18.97x</strong> | <strong>0.18x</strong> | <strong>0.62x</strong> | <strong>0.12x</strong> |
| ↳ μ/JS | <strong>0.12x</strong> | <strong>13.30x</strong> | <strong>23.87x</strong> | <strong>0.87x</strong> | <strong>2.82x</strong> | <strong>2.54x</strong> |
| ↳ Q₂/JS | <strong>0.027x</strong> | <strong>1.03x</strong> | <strong>10.86x</strong> | <strong>0.14x</strong> | <strong>0.22x</strong> | <strong>0.045x</strong> |
| ↳ Q₄/JS | <strong>3.80x</strong> | <strong>1073.74x</strong> | <strong>363.34x</strong> | <strong>83.78x</strong> | <strong>359.60x</strong> | <strong>364.22x</strong> |
| ↳ G/JS | <strong>0.018x</strong> | <strong>0.81x</strong> | <strong>11.30x</strong> | <strong>0.10x</strong> | <strong>0.18x</strong> | <strong>0.047x</strong> |

#### Scheme

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/core-scheme-dark.svg?v=00f55006">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/core-scheme-light.svg?v=78806344">
  <img alt="Scheme core benchmarks total (lower is better)" src="docs/assets/charts/core-scheme-light.svg?v=78806344">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/core-scheme-ratio-c-dark.svg?v=70c72e9a">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/core-scheme-ratio-c-light.svg?v=36efb598">
  <img alt="Scheme core benchmarks ratio vs C (lower is better)" src="docs/assets/charts/core-scheme-ratio-c-light.svg?v=36efb598">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/core-scheme-ratio-js-dark.svg?v=b8a482f3">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/core-scheme-ratio-js-light.svg?v=0fa80379">
  <img alt="Scheme core benchmarks ratio vs JS (lower is better)" src="docs/assets/charts/core-scheme-ratio-js-light.svg?v=0fa80379">
</picture>

Scheme Benchmark        | Hand-written PureScript<br>↓<br>[pscm](https://github.com/purescm/purescm)<br>↓<br>Scheme<br>↓<br>Chez-O3 | Hand-written FP-style Scheme FFI<br>↓<br>[pscm](https://github.com/purescm/purescm)<br>↓<br>Scheme<br>↓<br>Chez-O3 | Hand-written Scheme FFI<br>↓<br>[pscm](https://github.com/purescm/purescm)<br>↓<br>Scheme<br>↓<br>Chez-O3 |
----------------------- | ----------------| -------------------------- | -------------------------------- |
| [AST Evaluation](src/Test/AstTree/AstTree.purs) | 0.074 μs | 0.076 μs | 0.069 μs |
| ↳ /C | 0.76x | 0.78x | 0.71x |
| ↳ /JS | 0.29x | 0.29x | 0.27x |
| [Fibonacci](src/Test/Fib/Fib.purs) | 0.15 μs | 0.15 μs | 0.14 μs |
| ↳ /C | 1.89x | 1.89x | 1.85x |
| ↳ /JS | 0.49x | 0.49x | 0.48x |
| [List Processing](src/Test/ListOps/ListOps.purs) | 6.35 μs | 3.76 μs | 2.84 μs |
| ↳ /C | 5448.91x | 3224.57x | 2432.51x |
| ↳ /JS | 0.74x | 0.44x | 0.33x |
| [Tail Call Optimization](src/Test/TCO/TCO.purs) | 277.12 μs | 322.34 μs | 329.88 μs |
| ↳ /C | 8.55x | 9.94x | 10.18x |
| ↳ /JS | 1.48x | 1.72x | 1.76x |
| [Deep Record Updates](src/Test/Records/Records.purs) | 228.44 μs | 48.07 μs | 43.57 μs |
| ↳ /C | 70.64x | 14.87x | 13.48x |
| ↳ /JS | 3.07x | 0.65x | 0.59x |
| [Ackermann](src/Test/Ackermann/Ackermann.purs) | 16.99 μs | 9.07 μs | 9.14 μs |
| ↳ /C | 1.04x | 0.56x | 0.56x |
| ↳ /JS | 0.25x | 0.14x | 0.14x |
| [Church Numerals](src/Test/Church/Church.purs) | 237.12 μs | 235.53 μs | 62.26 μs |
| ↳ /C | 209925.39x | 208514.45x | 55116.48x |
| ↳ /JS | 0.19x | 0.19x | 0.049x |
| [Prime Sieve](src/Test/Primes/Primes.purs) | 37.49 μs | 22.68 μs | 0.80 μs |
| ↳ /C | 507.85x | 307.19x | 10.82x |
| ↳ /JS | 0.65x | 0.39x | 0.014x |
| [Red-Black Tree](src/Test/RBTree/RBTree.purs) | 22551.00 μs | 15428.00 μs | 11970.00 μs |
| ↳ /C | 6.23x | 4.26x | 3.30x |
| ↳ /JS | 0.27x | 0.18x | 0.14x |
| [Polymorphism](src/Test/Polymorphism/Polymorphism.purs) | 17812.00 μs | 27373.00 μs | 6730.50 μs |
| ↳ /C | 15395971.74x | 23660113.09x | 5817571.74x |
| ↳ /JS | 1.50x | 2.31x | 0.57x |
| [State Monad](src/Test/StateMonad/StateMonad.purs) | 1.70 μs | 2.02 μs | 0.84 μs |
| ↳ /C | 1498.65x | 1783.70x | 740.40x |
| ↳ /JS | 0.036x | 0.043x | 0.018x |
| [Lazy Evaluation](src/Test/LazyEvaluation/LazyEvaluation.purs) | 2989.50 μs | 1964.00 μs | 0.61 μs |
| ↳ /C | 2633663.14x | 1730227.26x | 537.16x |
| ↳ /JS | 0.21x | 0.14x | 0.000043x |
| [Array Processing](src/Test/ArrayOps/ArrayOps.purs) | 7.29 μs | 5.04 μs | 2.79 μs |
| ↳ /C | 5267.45x | 3642.03x | 2017.84x |
| ↳ /JS | 1.03x | 0.71x | 0.39x |
| [RowToList](src/Test/RowToList/RowToList.purs) | 0.0010 μs | 0.015 μs | 0.0010 μs |
| ↳ /C | 0.86x | 12.60x | 0.86x |
| ↳ /JS | 0.028x | 0.41x | 0.028x |
| [array/map-10000](src/Test/ArrayMap10000/ArrayMap10000.purs) | — | — | — |
| [array/filter-10000](src/Test/ArrayFilter10000/ArrayFilter10000.purs) | — | — | — |
| [array/foldl-sum-10000](src/Test/ArrayFoldlSum10000/ArrayFoldlSum10000.purs) | — | — | — |
| [array/sort-descending-10000](src/Test/ArraySortDescending10000/ArraySortDescending10000.purs) | — | — | — |
| [array/eq-neq-last-10000](src/Test/ArrayEqNeqLast10000/ArrayEqNeqLast10000.purs) | — | — | — |
| [array/append-1000](src/Test/ArrayAppend1000/ArrayAppend1000.purs) | — | — | — |
| [foldable/traverse-maybe-1000](src/Test/TraverseMaybe1000/TraverseMaybe1000.purs) | — | — | — |
| [foldable/traverse-maybe-fail-first-1000](src/Test/TraverseMaybeFailFirst1000/TraverseMaybeFailFirst1000.purs) | — | — | — |
| [foldable/traverse-maybe-fail-last-1000](src/Test/TraverseMaybeFailLast1000/TraverseMaybeFailLast1000.purs) | — | — | — |
| [string/cu-length-unicode-1000](src/Test/StringCodeUnitsLengthUnicode1000/StringCodeUnitsLengthUnicode1000.purs) | — | — | — |
| [string/cp-length-unicode-1000](src/Test/StringCodePointsLengthUnicode1000/StringCodePointsLengthUnicode1000.purs) | — | — | — |
| [string/indexOf-hit-10000](src/Test/StringIndexOfHit10000/StringIndexOfHit10000.purs) | — | — | — |
| [string/indexOf-miss-10000](src/Test/StringIndexOfMiss10000/StringIndexOfMiss10000.purs) | — | — | — |
| [string/cp-take-unicode-1500](src/Test/StringTakeCodePointsUnicode1500/StringTakeCodePointsUnicode1500.purs) | — | — | — |
| [string/split-1000](src/Test/StringSplit1000/StringSplit1000.purs) | — | — | — |
| [string/concat-1000](src/Test/StringConcat1000/StringConcat1000.purs) | — | — | — |
| [record/set-small-1000](src/Test/RecordSetSmall1000/RecordSetSmall1000.purs) | — | — | — |
| [record/set-medium-1000](src/Test/RecordSetMedium1000/RecordSetMedium1000.purs) | — | — | — |
| [record/set-large-1000](src/Test/RecordSetLarge1000/RecordSetLarge1000.purs) | — | — | — |
| [st/ref-write-10000](src/Test/STRefWrite10000/STRefWrite10000.purs) | — | — | — |
| [st/ref-modify-10000](src/Test/STRefModify10000/STRefModify10000.purs) | — | — | — |
| [effect/ref-write-10000](src/Test/EffectRefWrite10000/EffectRefWrite10000.purs) | — | — | — |
| [effect/ref-modify-10000](src/Test/EffectRefModify10000/EffectRefModify10000.purs) | — | — | — |
| [Array Indexing](src/Test/ArrayIndexing/ArrayIndexing.purs) | — | — | — |
| [JSON to Typed AST](src/Test/JsonTypedAst/JsonTypedAst.purs) | — | — | — |
| [JSON Decoding](src/Test/JsonDecoding/JsonDecoding.purs) | — | — | — |
| [pure/pattern-match-10000](src/Test/PurePatternMatch10000/PurePatternMatch10000.purs) | — | — | — |
| [pure/mutual-rec-1000](src/Test/PureMutualRec1000/PureMutualRec1000.purs) | — | — | — |
| [pure/ackermann-cps-3-3](src/Test/PureAckermannCps33/PureAckermannCps33.purs) | — | — | — |
| [pure/list-cons-100000](src/Test/PureListCons100000/PureListCons100000.purs) | — | — | — |
| [array/mapMaybe-10000](src/Test/ArrayMapMaybe10000/ArrayMapMaybe10000.purs) | — | — | — |
| [array/concat-100x100](src/Test/ArrayConcat100x100/ArrayConcat100x100.purs) | — | — | — |
| [array/zip-unzip-10000](src/Test/ArrayZipUnzip10000/ArrayZipUnzip10000.purs) | — | — | — |
| [array/st-push-10000](src/Test/ArraySTPush10000/ArraySTPush10000.purs) | — | — | — |
| [st/array-peek-poke-10000](src/Test/STArrayPeekPoke10000/STArrayPeekPoke10000.purs) | — | — | — |
| [foreign-object/fromFoldable-1000](src/Test/ForeignObjectFromFoldable1000/ForeignObjectFromFoldable1000.purs) | — | — | — |
| [foreign-object/lookup-loop-1000](src/Test/ForeignObjectLookupLoop1000/ForeignObjectLookupLoop1000.purs) | — | — | — |
| [foreign-object/union-1000](src/Test/ForeignObjectUnion1000/ForeignObjectUnion1000.purs) | — | — | — |
| [foreign-object/map-filter-1000](src/Test/ForeignObjectMapFilter1000/ForeignObjectMapFilter1000.purs) | — | — | — |
| [string/uncons-countPrefix-1k](src/Test/StringUnconsCountPrefix1k/StringUnconsCountPrefix1k.purs) | — | — | — |
| [string/replace-all-1k](src/Test/StringReplaceAll1k/StringReplaceAll1k.purs) | — | — | — |
| [string/toLower-1k](src/Test/StringToLower1k/StringToLower1k.purs) | — | — | — |
| [string/show-escapes-1k](src/Test/StringShowEscapes1k/StringShowEscapes1k.purs) | — | — | — |
| [string/regex-tokenize-1k](src/Test/StringRegexTokenize1k/StringRegexTokenize1k.purs) | — | — | — |
| [foldable/traverse-effect-1000](src/Test/FoldableTraverseEffect1000/FoldableTraverseEffect1000.purs) | — | — | — |
| [foldable/foldMap-string-100](src/Test/FoldableFoldMapString100/FoldableFoldMapString100.purs) | — | — | — |
| [unfoldable/unfoldr-range-10000](src/Test/UnfoldableUnfoldrRange10000/UnfoldableUnfoldrRange10000.purs) | — | — | — |
| [exceptions/try-loop-100](src/Test/ExceptionsTryLoop100/ExceptionsTryLoop100.purs) | — | — | — |
| [exceptions/throw-catch-loop-100](src/Test/ExceptionsThrowCatchLoop100/ExceptionsThrowCatchLoop100.purs) | — | — | — |
| [int/fromString-loop-1000](src/Test/IntFromStringLoop1000/IntFromStringLoop1000.purs) | — | — | — |
| [number/math-chain-10000](src/Test/NumberMathChain10000/NumberMathChain10000.purs) | — | — | — |
| [record/merge-show-1000](src/Test/RecordMergeShow1000/RecordMergeShow1000.purs) | — | — | — |
| [map/ordered-ops-1000](src/Test/MapOrderedOps1000/MapOrderedOps1000.purs) | — | — | — |
| [ast/rewrite-10000](src/Test/AstRewrite10000/AstRewrite10000.purs) | — | — | — |
| [enum/enumFromTo-10000](src/Test/EnumFromTo10000/EnumFromTo10000.purs) | — | — | — |
| [functions/curried-5-loop-10000](src/Test/FunctionsCurried5Loop10000/FunctionsCurried5Loop10000.purs) | — | — | — |
| [functions/uncurried-fn5-loop-10000](src/Test/FunctionsUncurriedFn5Loop10000/FunctionsUncurriedFn5Loop10000.purs) | — | — | — |
| [number/fromString-loop-1000](src/Test/NumberFromStringLoop1000/NumberFromStringLoop1000.purs) | — | — | — |
| [number/show-loop-1000](src/Test/NumberShowLoop1000/NumberShowLoop1000.purs) | — | — | — |
| [foldable/find-last-10000](src/Test/FoldableFindLast10000/FoldableFindLast10000.purs) | — | — | — |
| [foldable/traverseWithIndex-10000](src/Test/FoldableTraverseWithIndex10000/FoldableTraverseWithIndex10000.purs) | — | — | — |
| [array/nub-1000](src/Test/ArrayNub1000/ArrayNub1000.purs) | — | — | — |
| [string/sort-100](src/Test/StringSort100/StringSort100.purs) | — | — | — |
| [string/fromCodePointArray-1k](src/Test/StringFromCodePointArray1k/StringFromCodePointArray1k.purs) | — | — | — |
| [lazy/chain-100](src/Test/LazyChain100/LazyChain100.purs) | — | — | — |
| [either/traverse-either-1000](src/Test/EitherTraverse1000/EitherTraverse1000.purs) | — | — | — |
| [tailrec/tailRecM-either-10000](src/Test/TailRecMEither10000/TailRecMEither10000.purs) | — | — | — |
| [tailrec/tailRecM-effect-10000](src/Test/TailRecMEffect10000/TailRecMEffect10000.purs) | — | — | — |
| [list/sort-groupby-2000](src/Test/ListSortGroupBy2000/ListSortGroupBy2000.purs) | — | — | — |
| [array/sortWith-records-2000](src/Test/ArraySortWithRecords2000/ArraySortWithRecords2000.purs) | — | — | — |
| [array/partition-span-5000](src/Test/ArrayPartitionSpan5000/ArrayPartitionSpan5000.purs) | — | — | — |
| [array/st-splice-sort-5000](src/Test/ArraySTSpliceSort5000/ArraySTSpliceSort5000.purs) | — | — | — |
| [typeclass/generic-eq-ord-show-2000](src/Test/TypeclassGeneric2000/TypeclassGeneric2000.purs) | — | — | — |
| [typeclass/polymorphic-dispatch-10000](src/Test/TypeclassPolyDispatch10000/TypeclassPolyDispatch10000.purs) | — | — | — |
| [record/builder-rowops-1000](src/Test/RecordBuilderRowOps1000/RecordBuilderRowOps1000.purs) | — | — | — |
| [int/bits-hash-10000](src/Test/IntBitsHash10000/IntBitsHash10000.purs) | — | — | — |
| [foldable/foldM-effect-5000](src/Test/FoldableFoldMEffect5000/FoldableFoldMEffect5000.purs) | — | — | — |
| [closures/compose-chain-5000](src/Test/ClosuresComposeChain5000/ClosuresComposeChain5000.purs) | — | — | — |
| [transformers/state-except-eval-1000](src/Test/TransformersStateExceptEval1000/TransformersStateExceptEval1000.purs) | — | — | — |
| [transformers/reader-state-effect-1000](src/Test/TransformersReaderStateEffect1000/TransformersReaderStateEffect1000.purs) | — | — | — |
| [transformers/writer-tell-1000](src/Test/TransformersWriterTell1000/TransformersWriterTell1000.purs) | — | — | — |
| [map/string-keys-1000](src/Test/MapStringKeys1000/MapStringKeys1000.purs) | — | — | — |
| [map/composite-key-1000](src/Test/MapCompositeKey1000/MapCompositeKey1000.purs) | — | — | — |
| [set/ops-1000](src/Test/SetOps1000/SetOps1000.purs) | — | — | — |
| [parser/combinator-expr-100](src/Test/ParserCombinatorExpr100/ParserCombinatorExpr100.purs) | — | — | — |
| [graph/bfs-topo-500](src/Test/GraphBfsTopo500/GraphBfsTopo500.purs) | — | — | — |
| [list/pipeline-10000](src/Test/ListPipeline10000/ListPipeline10000.purs) | — | — | — |
| [string/char-enum-fold-2000](src/Test/StringCharEnumFold2000/StringCharEnumFold2000.purs) | — | — | — |
| [string/regex-replace-fn-500](src/Test/StringRegexReplaceFn500/StringRegexReplaceFn500.purs) | — | — | — |
| [map/union-with-asymmetric-2000](src/Test/MapUnionWithAsymmetric2000/MapUnionWithAsymmetric2000.purs) | — | — | — |
| [ast/traverse-state-2000](src/Test/AstTraverseState2000/AstTraverseState2000.purs) | — | — | — |
| [list/sort-guard-struct-1000](src/Test/ListSortGuardStruct1000/ListSortGuardStruct1000.purs) | — | — | — |
| [perceus/rbtree-ck-2000](src/Test/PerceusRBTreeCk2000/PerceusRBTreeCk2000.purs) | — | — | — |
| [perceus/deriv-6](src/Test/PerceusDeriv6/PerceusDeriv6.purs) | — | — | — |
| [perceus/cfold-12](src/Test/PerceusCFold12/PerceusCFold12.purs) | — | — | — |
| [perceus/nqueens-9](src/Test/PerceusNQueens9/PerceusNQueens9.purs) | — | — | — |
| [perceus/quicksort-st-4000](src/Test/PerceusQuicksortST4000/PerceusQuicksortST4000.purs) | — | — | — |
| [vm/stack-machine-5000](src/Test/VmStackMachine5000/VmStackMachine5000.purs) | — | — | — |
| [vm/brainfuck-interp](src/Test/VmBrainfuckInterp/VmBrainfuckInterp.purs) | — | — | — |
| [dsl/expr-eval-500](src/Test/DslExprEval500/DslExprEval500.purs) | — | — | — |
| [dsl/regex-deriv-500](src/Test/DslRegexDeriv500/DslRegexDeriv500.purs) | — | — | — |
| [dsl/free-run-2000](src/Test/DslFreeRun2000/DslFreeRun2000.purs) | — | — | — |
| [dp/edit-distance-80](src/Test/DpEditDistance80/DpEditDistance80.purs) | — | — | — |
| [dp/matrix-chain-40](src/Test/DpMatrixChain40/DpMatrixChain40.purs) | — | — | — |
| [dp/wildcard-match-100](src/Test/DpWildcardMatch100/DpWildcardMatch100.purs) | — | — | — |
| [sim/game-of-life-32](src/Test/SimGameOfLife32/SimGameOfLife32.purs) | — | — | — |
| [game/sudoku-solver](src/Test/GameSudokuSolver/GameSudokuSolver.purs) | — | — | — |
| [graph/grid-dijkstra-24](src/Test/GraphGridDijkstra24/GraphGridDijkstra24.purs) | — | — | — |
| [graph/kruskal-uf-1000](src/Test/GraphKruskalUf1000/GraphKruskalUf1000.purs) | — | — | — |
| [graph/huffman-tree-1000](src/Test/GraphHuffmanTree1000/GraphHuffmanTree1000.purs) | — | — | — |
| [graph/word-ladder-bfs](src/Test/GraphWordLadderBfs/GraphWordLadderBfs.purs) | — | — | — |
| [geom/rect-sweep-500](src/Test/GeomRectSweep500/GeomRectSweep500.purs) | — | — | — |
| [cache/lru-2000](src/Test/CacheLru2000/CacheLru2000.purs) | — | — | — |
| [cache/lfu-2000](src/Test/CacheLfu2000/CacheLfu2000.purs) | — | — | — |
| [trie/prefix-scores-1000](src/Test/TriePrefixScores1000/TriePrefixScores1000.purs) | — | — | — |
| [bits/bloom-filter-5000](src/Test/BitsBloomFilter5000/BitsBloomFilter5000.purs) | — | — | — |
| [algo/sliding-window-5000](src/Test/AlgoSlidingWindow5000/AlgoSlidingWindow5000.purs) | — | — | — |
| [num/dot-product-5000](src/Test/NumDotProduct5000/NumDotProduct5000.purs) | — | — | — |
| [num/n-body-50](src/Test/NumNBody50/NumNBody50.purs) | — | — | — |
| [num/kmeans-200](src/Test/NumKMeans200/NumKMeans200.purs) | — | — | — |
| [num/image-blur-32](src/Test/NumImageBlur32/NumImageBlur32.purs) | — | — | — |
| [num/matmul-24](src/Test/NumMatMul24/NumMatMul24.purs) | — | — | — |
| [text/json-printer-500](src/Test/TextJsonPrinter500/TextJsonPrinter500.purs) | — | — | — |
| [text/json-diff-200](src/Test/TextJsonDiff200/TextJsonDiff200.purs) | — | — | — |
| [text/csv-report-500](src/Test/TextCsvReport500/TextCsvReport500.purs) | — | — | — |
| [text/markdown-render-200](src/Test/TextMarkdownRender200/TextMarkdownRender200.purs) | — | — | — |
| [text/lz77-rle-1000](src/Test/TextLz77Rle1000/TextLz77Rle1000.purs) | — | — | — |
| [app/inventory-reducer-2000](src/Test/AppInventoryReducer2000/AppInventoryReducer2000.purs) | — | — | — |
| [app/order-book-1000](src/Test/AppOrderBook1000/AppOrderBook1000.purs) | — | — | — |
| [app/bank-ledger-2000](src/Test/AppBankLedger2000/AppBankLedger2000.purs) | — | — | — |
| [app/sales-join-1000](src/Test/AppSalesJoin1000/AppSalesJoin1000.purs) | — | — | — |
| [app/spreadsheet-eval-200](src/Test/AppSpreadsheetEval200/AppSpreadsheetEval200.purs) | — | — | — |
| [optics/profunctor-lens-2000](src/Test/OpticsProfunctor2000/OpticsProfunctor2000.purs) | — | — | — |
| [mtl/tagless-appm-2000](src/Test/MtlTaglessAppM2000/MtlTaglessAppM2000.purs) | — | — | — |
| [rowtolist/record-codec-2000](src/Test/RowToListCodec2000/RowToListCodec2000.purs) | — | — | — |
| [variant/open-dispatch-2000](src/Test/VariantDispatch2000/VariantDispatch2000.purs) | — | — | — |
| [fold/existential-stream-2000](src/Test/FoldStream2000/FoldStream2000.purs) | — | — | — |
| **Total** | <strong>44.17 ms</strong> (n=14/151) | <strong>45.41 ms</strong> (n=14/151) | <strong>19.15 ms</strong> (n=14/151) |
| ↳ /C | <strong>12.02x</strong> | <strong>12.36x</strong> | <strong>5.21x</strong> |
| ↳ μ/C | <strong>1303740.93x</strong> | <strong>1829132.66x</strong> | <strong>419889.85x</strong> |
| ↳ Q₂/C | <strong>289.25x</strong> | <strong>161.03x</strong> | <strong>12.15x</strong> |
| ↳ Q₄/C | <strong>15395971.74x</strong> | <strong>23660113.09x</strong> | <strong>5817571.74x</strong> |
| ↳ G/C | <strong>370.18x</strong> | <strong>346.50x</strong> | <strong>89.02x</strong> |
| ↳ /JS | <strong>0.39x</strong> | <strong>0.41x</strong> | <strong>0.17x</strong> |
| ↳ μ/JS | <strong>0.73x</strong> | <strong>0.58x</strong> | <strong>0.34x</strong> |
| ↳ Q₂/JS | <strong>0.39x</strong> | <strong>0.40x</strong> | <strong>0.20x</strong> |
| ↳ Q₄/JS | <strong>3.07x</strong> | <strong>2.31x</strong> | <strong>1.76x</strong> |
| ↳ G/JS | <strong>0.38x</strong> | <strong>0.36x</strong> | <strong>0.091x</strong> |

#### Erlang

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/core-erlang-dark.svg?v=966056df">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/core-erlang-light.svg?v=ba4511fa">
  <img alt="Erlang core benchmarks total (lower is better)" src="docs/assets/charts/core-erlang-light.svg?v=ba4511fa">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/core-erlang-ratio-c-dark.svg?v=ed07c37a">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/core-erlang-ratio-c-light.svg?v=2d3865ea">
  <img alt="Erlang core benchmarks ratio vs C (lower is better)" src="docs/assets/charts/core-erlang-ratio-c-light.svg?v=2d3865ea">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/core-erlang-ratio-js-dark.svg?v=e4fc257f">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/core-erlang-ratio-js-light.svg?v=8b2904a3">
  <img alt="Erlang core benchmarks ratio vs JS (lower is better)" src="docs/assets/charts/core-erlang-ratio-js-light.svg?v=8b2904a3">
</picture>

Erlang Benchmark        | Hand-written PureScript<br>↓<br>[purerl](https://github.com/purerl/purerl)<br>↓<br>Erlang<br>↓<br>BEAM JIT | Hand-written FP-style Erlang FFI<br>↓<br>[purerl](https://github.com/purerl/purerl)<br>↓<br>Erlang<br>↓<br>BEAM JIT | Hand-written imperative Erlang FFI<br>↓<br>[purerl](https://github.com/purerl/purerl)<br>↓<br>Erlang<br>↓<br>BEAM JIT |
----------------------- | ----------------| -------------------------- | -------------------------------- |
| [AST Evaluation](src/Test/AstTree/AstTree.purs) | 0.11 μs | 0.11 μs | 0.10 μs |
| ↳ /C | 1.15x | 1.19x | 1.04x |
| ↳ /JS | 0.43x | 0.44x | 0.39x |
| [Fibonacci](src/Test/Fib/Fib.purs) | 0.21 μs | 0.23 μs | 0.24 μs |
| ↳ /C | 2.67x | 2.96x | 3.10x |
| ↳ /JS | 0.69x | 0.76x | 0.80x |
| [List Processing](src/Test/ListOps/ListOps.purs) | 37.32 μs | 5.22 μs | 0.86 μs |
| ↳ /C | 32013.14x | 4479.43x | 736.80x |
| ↳ /JS | 4.32x | 0.60x | 0.099x |
| [Tail Call Optimization](src/Test/TCO/TCO.purs) | 1341.30 μs | 103.95 μs | 104.62 μs |
| ↳ /C | 41.38x | 3.21x | 3.23x |
| ↳ /JS | 7.17x | 0.56x | 0.56x |
| [Deep Record Updates](src/Test/Records/Records.purs) | 404.77 μs | 1276.40 μs | 15.46 μs |
| ↳ /C | 125.17x | 394.72x | 4.78x |
| ↳ /JS | 5.44x | 17.17x | 0.21x |
| [Ackermann](src/Test/Ackermann/Ackermann.purs) | 19.24 μs | 18.81 μs | 19.68 μs |
| ↳ /C | 1.18x | 1.15x | 1.21x |
| ↳ /JS | 0.29x | 0.28x | 0.29x |
| [Church Numerals](src/Test/Church/Church.purs) | 520.08 μs | 418.19 μs | 0.012 μs |
| ↳ /C | 460424.42x | 370222.43x | 10.54x |
| ↳ /JS | 0.41x | 0.33x | 0.0000094x |
| [Prime Sieve](src/Test/Primes/Primes.purs) | 148.04 μs | 30.95 μs | 36.68 μs |
| ↳ /C | 2005.09x | 419.25x | 496.87x |
| ↳ /JS | 2.55x | 0.53x | 0.63x |
| [Red-Black Tree](src/Test/RBTree/RBTree.purs) | 16911.71 μs | 14282.54 μs | 14426.50 μs |
| ↳ /C | 4.67x | 3.94x | 3.98x |
| ↳ /JS | 0.20x | 0.17x | 0.17x |
| [Polymorphism](src/Test/Polymorphism/Polymorphism.purs) | 66666.38 μs | 52475.29 μs | 0.0097 μs |
| ↳ /C | 57623715.78x | 45357517.25x | 8.41x |
| ↳ /JS | 5.63x | 4.43x | 0.00000082x |
| [State Monad](src/Test/StateMonad/StateMonad.purs) | 20.41 μs | 14.55 μs | 7.61 μs |
| ↳ /C | 17985.77x | 12819.06x | 6709.61x |
| ↳ /JS | 0.43x | 0.31x | 0.16x |
| [Lazy Evaluation](src/Test/LazyEvaluation/LazyEvaluation.purs) | 8739.06 μs | 6780.02 μs | 0.010 μs |
| ↳ /C | 7698861.61x | 5973002.64x | 8.84x |
| ↳ /JS | 0.62x | 0.48x | 0.00000071x |
| [Array Processing](src/Test/ArrayOps/ArrayOps.purs) | 27.82 μs | 16.21 μs | 1.04 μs |
| ↳ /C | 20100.87x | 11707.92x | 753.97x |
| ↳ /JS | 3.93x | 2.29x | 0.15x |
| [RowToList](src/Test/RowToList/RowToList.purs) | 0.040 μs | 0.044 μs | 0.0095 μs |
| ↳ /C | 34.41x | 38.09x | 8.23x |
| ↳ /JS | 1.12x | 1.24x | 0.27x |
| [array/map-10000](src/Test/ArrayMap10000/ArrayMap10000.purs) | — | — | — |
| [array/filter-10000](src/Test/ArrayFilter10000/ArrayFilter10000.purs) | — | — | — |
| [array/foldl-sum-10000](src/Test/ArrayFoldlSum10000/ArrayFoldlSum10000.purs) | — | — | — |
| [array/sort-descending-10000](src/Test/ArraySortDescending10000/ArraySortDescending10000.purs) | — | — | — |
| [array/eq-neq-last-10000](src/Test/ArrayEqNeqLast10000/ArrayEqNeqLast10000.purs) | — | — | — |
| [array/append-1000](src/Test/ArrayAppend1000/ArrayAppend1000.purs) | — | — | — |
| [foldable/traverse-maybe-1000](src/Test/TraverseMaybe1000/TraverseMaybe1000.purs) | — | — | — |
| [foldable/traverse-maybe-fail-first-1000](src/Test/TraverseMaybeFailFirst1000/TraverseMaybeFailFirst1000.purs) | — | — | — |
| [foldable/traverse-maybe-fail-last-1000](src/Test/TraverseMaybeFailLast1000/TraverseMaybeFailLast1000.purs) | — | — | — |
| [string/cu-length-unicode-1000](src/Test/StringCodeUnitsLengthUnicode1000/StringCodeUnitsLengthUnicode1000.purs) | — | — | — |
| [string/cp-length-unicode-1000](src/Test/StringCodePointsLengthUnicode1000/StringCodePointsLengthUnicode1000.purs) | — | — | — |
| [string/indexOf-hit-10000](src/Test/StringIndexOfHit10000/StringIndexOfHit10000.purs) | — | — | — |
| [string/indexOf-miss-10000](src/Test/StringIndexOfMiss10000/StringIndexOfMiss10000.purs) | — | — | — |
| [string/cp-take-unicode-1500](src/Test/StringTakeCodePointsUnicode1500/StringTakeCodePointsUnicode1500.purs) | — | — | — |
| [string/split-1000](src/Test/StringSplit1000/StringSplit1000.purs) | — | — | — |
| [string/concat-1000](src/Test/StringConcat1000/StringConcat1000.purs) | — | — | — |
| [record/set-small-1000](src/Test/RecordSetSmall1000/RecordSetSmall1000.purs) | — | — | — |
| [record/set-medium-1000](src/Test/RecordSetMedium1000/RecordSetMedium1000.purs) | — | — | — |
| [record/set-large-1000](src/Test/RecordSetLarge1000/RecordSetLarge1000.purs) | — | — | — |
| [st/ref-write-10000](src/Test/STRefWrite10000/STRefWrite10000.purs) | — | — | — |
| [st/ref-modify-10000](src/Test/STRefModify10000/STRefModify10000.purs) | — | — | — |
| [effect/ref-write-10000](src/Test/EffectRefWrite10000/EffectRefWrite10000.purs) | — | — | — |
| [effect/ref-modify-10000](src/Test/EffectRefModify10000/EffectRefModify10000.purs) | — | — | — |
| [Array Indexing](src/Test/ArrayIndexing/ArrayIndexing.purs) | — | — | — |
| [JSON to Typed AST](src/Test/JsonTypedAst/JsonTypedAst.purs) | — | — | — |
| [JSON Decoding](src/Test/JsonDecoding/JsonDecoding.purs) | — | — | — |
| [pure/pattern-match-10000](src/Test/PurePatternMatch10000/PurePatternMatch10000.purs) | — | — | — |
| [pure/mutual-rec-1000](src/Test/PureMutualRec1000/PureMutualRec1000.purs) | — | — | — |
| [pure/ackermann-cps-3-3](src/Test/PureAckermannCps33/PureAckermannCps33.purs) | — | — | — |
| [pure/list-cons-100000](src/Test/PureListCons100000/PureListCons100000.purs) | — | — | — |
| [array/mapMaybe-10000](src/Test/ArrayMapMaybe10000/ArrayMapMaybe10000.purs) | — | — | — |
| [array/concat-100x100](src/Test/ArrayConcat100x100/ArrayConcat100x100.purs) | — | — | — |
| [array/zip-unzip-10000](src/Test/ArrayZipUnzip10000/ArrayZipUnzip10000.purs) | — | — | — |
| [array/st-push-10000](src/Test/ArraySTPush10000/ArraySTPush10000.purs) | — | — | — |
| [st/array-peek-poke-10000](src/Test/STArrayPeekPoke10000/STArrayPeekPoke10000.purs) | — | — | — |
| [foreign-object/fromFoldable-1000](src/Test/ForeignObjectFromFoldable1000/ForeignObjectFromFoldable1000.purs) | — | — | — |
| [foreign-object/lookup-loop-1000](src/Test/ForeignObjectLookupLoop1000/ForeignObjectLookupLoop1000.purs) | — | — | — |
| [foreign-object/union-1000](src/Test/ForeignObjectUnion1000/ForeignObjectUnion1000.purs) | — | — | — |
| [foreign-object/map-filter-1000](src/Test/ForeignObjectMapFilter1000/ForeignObjectMapFilter1000.purs) | — | — | — |
| [string/uncons-countPrefix-1k](src/Test/StringUnconsCountPrefix1k/StringUnconsCountPrefix1k.purs) | — | — | — |
| [string/replace-all-1k](src/Test/StringReplaceAll1k/StringReplaceAll1k.purs) | — | — | — |
| [string/toLower-1k](src/Test/StringToLower1k/StringToLower1k.purs) | — | — | — |
| [string/show-escapes-1k](src/Test/StringShowEscapes1k/StringShowEscapes1k.purs) | — | — | — |
| [string/regex-tokenize-1k](src/Test/StringRegexTokenize1k/StringRegexTokenize1k.purs) | — | — | — |
| [foldable/traverse-effect-1000](src/Test/FoldableTraverseEffect1000/FoldableTraverseEffect1000.purs) | — | — | — |
| [foldable/foldMap-string-100](src/Test/FoldableFoldMapString100/FoldableFoldMapString100.purs) | — | — | — |
| [unfoldable/unfoldr-range-10000](src/Test/UnfoldableUnfoldrRange10000/UnfoldableUnfoldrRange10000.purs) | — | — | — |
| [exceptions/try-loop-100](src/Test/ExceptionsTryLoop100/ExceptionsTryLoop100.purs) | — | — | — |
| [exceptions/throw-catch-loop-100](src/Test/ExceptionsThrowCatchLoop100/ExceptionsThrowCatchLoop100.purs) | — | — | — |
| [int/fromString-loop-1000](src/Test/IntFromStringLoop1000/IntFromStringLoop1000.purs) | — | — | — |
| [number/math-chain-10000](src/Test/NumberMathChain10000/NumberMathChain10000.purs) | — | — | — |
| [record/merge-show-1000](src/Test/RecordMergeShow1000/RecordMergeShow1000.purs) | — | — | — |
| [map/ordered-ops-1000](src/Test/MapOrderedOps1000/MapOrderedOps1000.purs) | — | — | — |
| [ast/rewrite-10000](src/Test/AstRewrite10000/AstRewrite10000.purs) | — | — | — |
| [enum/enumFromTo-10000](src/Test/EnumFromTo10000/EnumFromTo10000.purs) | — | — | — |
| [functions/curried-5-loop-10000](src/Test/FunctionsCurried5Loop10000/FunctionsCurried5Loop10000.purs) | — | — | — |
| [functions/uncurried-fn5-loop-10000](src/Test/FunctionsUncurriedFn5Loop10000/FunctionsUncurriedFn5Loop10000.purs) | — | — | — |
| [number/fromString-loop-1000](src/Test/NumberFromStringLoop1000/NumberFromStringLoop1000.purs) | — | — | — |
| [number/show-loop-1000](src/Test/NumberShowLoop1000/NumberShowLoop1000.purs) | — | — | — |
| [foldable/find-last-10000](src/Test/FoldableFindLast10000/FoldableFindLast10000.purs) | — | — | — |
| [foldable/traverseWithIndex-10000](src/Test/FoldableTraverseWithIndex10000/FoldableTraverseWithIndex10000.purs) | — | — | — |
| [array/nub-1000](src/Test/ArrayNub1000/ArrayNub1000.purs) | — | — | — |
| [string/sort-100](src/Test/StringSort100/StringSort100.purs) | — | — | — |
| [string/fromCodePointArray-1k](src/Test/StringFromCodePointArray1k/StringFromCodePointArray1k.purs) | — | — | — |
| [lazy/chain-100](src/Test/LazyChain100/LazyChain100.purs) | — | — | — |
| [either/traverse-either-1000](src/Test/EitherTraverse1000/EitherTraverse1000.purs) | — | — | — |
| [tailrec/tailRecM-either-10000](src/Test/TailRecMEither10000/TailRecMEither10000.purs) | — | — | — |
| [tailrec/tailRecM-effect-10000](src/Test/TailRecMEffect10000/TailRecMEffect10000.purs) | — | — | — |
| [list/sort-groupby-2000](src/Test/ListSortGroupBy2000/ListSortGroupBy2000.purs) | — | — | — |
| [array/sortWith-records-2000](src/Test/ArraySortWithRecords2000/ArraySortWithRecords2000.purs) | — | — | — |
| [array/partition-span-5000](src/Test/ArrayPartitionSpan5000/ArrayPartitionSpan5000.purs) | — | — | — |
| [array/st-splice-sort-5000](src/Test/ArraySTSpliceSort5000/ArraySTSpliceSort5000.purs) | — | — | — |
| [typeclass/generic-eq-ord-show-2000](src/Test/TypeclassGeneric2000/TypeclassGeneric2000.purs) | — | — | — |
| [typeclass/polymorphic-dispatch-10000](src/Test/TypeclassPolyDispatch10000/TypeclassPolyDispatch10000.purs) | — | — | — |
| [record/builder-rowops-1000](src/Test/RecordBuilderRowOps1000/RecordBuilderRowOps1000.purs) | — | — | — |
| [int/bits-hash-10000](src/Test/IntBitsHash10000/IntBitsHash10000.purs) | — | — | — |
| [foldable/foldM-effect-5000](src/Test/FoldableFoldMEffect5000/FoldableFoldMEffect5000.purs) | — | — | — |
| [closures/compose-chain-5000](src/Test/ClosuresComposeChain5000/ClosuresComposeChain5000.purs) | — | — | — |
| [transformers/state-except-eval-1000](src/Test/TransformersStateExceptEval1000/TransformersStateExceptEval1000.purs) | — | — | — |
| [transformers/reader-state-effect-1000](src/Test/TransformersReaderStateEffect1000/TransformersReaderStateEffect1000.purs) | — | — | — |
| [transformers/writer-tell-1000](src/Test/TransformersWriterTell1000/TransformersWriterTell1000.purs) | — | — | — |
| [map/string-keys-1000](src/Test/MapStringKeys1000/MapStringKeys1000.purs) | — | — | — |
| [map/composite-key-1000](src/Test/MapCompositeKey1000/MapCompositeKey1000.purs) | — | — | — |
| [set/ops-1000](src/Test/SetOps1000/SetOps1000.purs) | — | — | — |
| [parser/combinator-expr-100](src/Test/ParserCombinatorExpr100/ParserCombinatorExpr100.purs) | — | — | — |
| [graph/bfs-topo-500](src/Test/GraphBfsTopo500/GraphBfsTopo500.purs) | — | — | — |
| [list/pipeline-10000](src/Test/ListPipeline10000/ListPipeline10000.purs) | — | — | — |
| [string/char-enum-fold-2000](src/Test/StringCharEnumFold2000/StringCharEnumFold2000.purs) | — | — | — |
| [string/regex-replace-fn-500](src/Test/StringRegexReplaceFn500/StringRegexReplaceFn500.purs) | — | — | — |
| [map/union-with-asymmetric-2000](src/Test/MapUnionWithAsymmetric2000/MapUnionWithAsymmetric2000.purs) | — | — | — |
| [ast/traverse-state-2000](src/Test/AstTraverseState2000/AstTraverseState2000.purs) | — | — | — |
| [list/sort-guard-struct-1000](src/Test/ListSortGuardStruct1000/ListSortGuardStruct1000.purs) | — | — | — |
| [perceus/rbtree-ck-2000](src/Test/PerceusRBTreeCk2000/PerceusRBTreeCk2000.purs) | — | — | — |
| [perceus/deriv-6](src/Test/PerceusDeriv6/PerceusDeriv6.purs) | — | — | — |
| [perceus/cfold-12](src/Test/PerceusCFold12/PerceusCFold12.purs) | — | — | — |
| [perceus/nqueens-9](src/Test/PerceusNQueens9/PerceusNQueens9.purs) | — | — | — |
| [perceus/quicksort-st-4000](src/Test/PerceusQuicksortST4000/PerceusQuicksortST4000.purs) | — | — | — |
| [vm/stack-machine-5000](src/Test/VmStackMachine5000/VmStackMachine5000.purs) | — | — | — |
| [vm/brainfuck-interp](src/Test/VmBrainfuckInterp/VmBrainfuckInterp.purs) | — | — | — |
| [dsl/expr-eval-500](src/Test/DslExprEval500/DslExprEval500.purs) | — | — | — |
| [dsl/regex-deriv-500](src/Test/DslRegexDeriv500/DslRegexDeriv500.purs) | — | — | — |
| [dsl/free-run-2000](src/Test/DslFreeRun2000/DslFreeRun2000.purs) | — | — | — |
| [dp/edit-distance-80](src/Test/DpEditDistance80/DpEditDistance80.purs) | — | — | — |
| [dp/matrix-chain-40](src/Test/DpMatrixChain40/DpMatrixChain40.purs) | — | — | — |
| [dp/wildcard-match-100](src/Test/DpWildcardMatch100/DpWildcardMatch100.purs) | — | — | — |
| [sim/game-of-life-32](src/Test/SimGameOfLife32/SimGameOfLife32.purs) | — | — | — |
| [game/sudoku-solver](src/Test/GameSudokuSolver/GameSudokuSolver.purs) | — | — | — |
| [graph/grid-dijkstra-24](src/Test/GraphGridDijkstra24/GraphGridDijkstra24.purs) | — | — | — |
| [graph/kruskal-uf-1000](src/Test/GraphKruskalUf1000/GraphKruskalUf1000.purs) | — | — | — |
| [graph/huffman-tree-1000](src/Test/GraphHuffmanTree1000/GraphHuffmanTree1000.purs) | — | — | — |
| [graph/word-ladder-bfs](src/Test/GraphWordLadderBfs/GraphWordLadderBfs.purs) | — | — | — |
| [geom/rect-sweep-500](src/Test/GeomRectSweep500/GeomRectSweep500.purs) | — | — | — |
| [cache/lru-2000](src/Test/CacheLru2000/CacheLru2000.purs) | — | — | — |
| [cache/lfu-2000](src/Test/CacheLfu2000/CacheLfu2000.purs) | — | — | — |
| [trie/prefix-scores-1000](src/Test/TriePrefixScores1000/TriePrefixScores1000.purs) | — | — | — |
| [bits/bloom-filter-5000](src/Test/BitsBloomFilter5000/BitsBloomFilter5000.purs) | — | — | — |
| [algo/sliding-window-5000](src/Test/AlgoSlidingWindow5000/AlgoSlidingWindow5000.purs) | — | — | — |
| [num/dot-product-5000](src/Test/NumDotProduct5000/NumDotProduct5000.purs) | — | — | — |
| [num/n-body-50](src/Test/NumNBody50/NumNBody50.purs) | — | — | — |
| [num/kmeans-200](src/Test/NumKMeans200/NumKMeans200.purs) | — | — | — |
| [num/image-blur-32](src/Test/NumImageBlur32/NumImageBlur32.purs) | — | — | — |
| [num/matmul-24](src/Test/NumMatMul24/NumMatMul24.purs) | — | — | — |
| [text/json-printer-500](src/Test/TextJsonPrinter500/TextJsonPrinter500.purs) | — | — | — |
| [text/json-diff-200](src/Test/TextJsonDiff200/TextJsonDiff200.purs) | — | — | — |
| [text/csv-report-500](src/Test/TextCsvReport500/TextCsvReport500.purs) | — | — | — |
| [text/markdown-render-200](src/Test/TextMarkdownRender200/TextMarkdownRender200.purs) | — | — | — |
| [text/lz77-rle-1000](src/Test/TextLz77Rle1000/TextLz77Rle1000.purs) | — | — | — |
| [app/inventory-reducer-2000](src/Test/AppInventoryReducer2000/AppInventoryReducer2000.purs) | — | — | — |
| [app/order-book-1000](src/Test/AppOrderBook1000/AppOrderBook1000.purs) | — | — | — |
| [app/bank-ledger-2000](src/Test/AppBankLedger2000/AppBankLedger2000.purs) | — | — | — |
| [app/sales-join-1000](src/Test/AppSalesJoin1000/AppSalesJoin1000.purs) | — | — | — |
| [app/spreadsheet-eval-200](src/Test/AppSpreadsheetEval200/AppSpreadsheetEval200.purs) | — | — | — |
| [optics/profunctor-lens-2000](src/Test/OpticsProfunctor2000/OpticsProfunctor2000.purs) | — | — | — |
| [mtl/tagless-appm-2000](src/Test/MtlTaglessAppM2000/MtlTaglessAppM2000.purs) | — | — | — |
| [rowtolist/record-codec-2000](src/Test/RowToListCodec2000/RowToListCodec2000.purs) | — | — | — |
| [variant/open-dispatch-2000](src/Test/VariantDispatch2000/VariantDispatch2000.purs) | — | — | — |
| [fold/existential-stream-2000](src/Test/FoldStream2000/FoldStream2000.purs) | — | — | — |
| **Total** | <strong>94.84 ms</strong> (n=14/151) | <strong>75.42 ms</strong> (n=14/151) | <strong>14.61 ms</strong> (n=14/151) |
| ↳ /C | <strong>25.81x</strong> | <strong>20.52x</strong> | <strong>3.98x</strong> |
| ↳ μ/C | <strong>4703951.24x</strong> | <strong>3695043.80x</strong> | <strong>625.04x</strong> |
| ↳ Q₂/C | <strong>1065.13x</strong> | <strong>406.99x</strong> | <strong>8.32x</strong> |
| ↳ Q₄/C | <strong>57623715.78x</strong> | <strong>45357517.25x</strong> | <strong>6709.61x</strong> |
| ↳ G/C | <strong>1209.23x</strong> | <strong>760.73x</strong> | <strong>20.81x</strong> |
| ↳ /JS | <strong>0.85x</strong> | <strong>0.67x</strong> | <strong>0.13x</strong> |
| ↳ μ/JS | <strong>2.37x</strong> | <strong>2.11x</strong> | <strong>0.27x</strong> |
| ↳ Q₂/JS | <strong>0.91x</strong> | <strong>0.54x</strong> | <strong>0.19x</strong> |
| ↳ Q₄/JS | <strong>7.17x</strong> | <strong>17.17x</strong> | <strong>0.80x</strong> |
| ↳ G/JS | <strong>1.24x</strong> | <strong>0.78x</strong> | <strong>0.021x</strong> |

#### PHP

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/core-php-dark.svg?v=107ff8c4">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/core-php-light.svg?v=302b8b51">
  <img alt="PHP core benchmarks total (lower is better)" src="docs/assets/charts/core-php-light.svg?v=302b8b51">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/core-php-ratio-c-dark.svg?v=6d968715">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/core-php-ratio-c-light.svg?v=7cd98c11">
  <img alt="PHP core benchmarks ratio vs C (lower is better)" src="docs/assets/charts/core-php-ratio-c-light.svg?v=7cd98c11">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/core-php-ratio-js-dark.svg?v=80441ff9">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/core-php-ratio-js-light.svg?v=3bf5d858">
  <img alt="PHP core benchmarks ratio vs JS (lower is better)" src="docs/assets/charts/core-php-ratio-js-light.svg?v=3bf5d858">
</picture>

PHP Benchmark           | Hand-written PureScript<br>↓<br>[phpurs](https://github.com/0x000000000000000000001/phpurs)<br>↓<br>PHP<br>↓<br>Zend JIT | Hand-written FP-style PHP FFI<br>↓<br>[phpurs](https://github.com/0x000000000000000000001/phpurs)<br>↓<br>PHP<br>↓<br>Zend JIT | Hand-written imperative PHP FFI<br>↓<br>[phpurs](https://github.com/0x000000000000000000001/phpurs)<br>↓<br>PHP<br>↓<br>Zend JIT |
----------------------- | ------------------------- | ----------------------- | ----------------------------- |
|  | <div align="center">**Stable**<br>↓</div> |  |  |
| [AST Evaluation](src/Test/AstTree/AstTree.purs) | 2.64 μs | 3.12 μs | 2.41 μs |
| ↳ /C | 27.47x | 32.49x | 25.12x |
| ↳ /JS | 10.14x | 12.00x | 9.28x |
| [Fibonacci](src/Test/Fib/Fib.purs) | 2.23 μs | 3.68 μs | 1.36 μs |
| ↳ /C | 28.64x | 47.24x | 17.49x |
| ↳ /JS | 7.45x | 12.28x | 4.55x |
| [List Processing](src/Test/ListOps/ListOps.purs) | 0.20 μs | 182.74 μs | 0.72 μs |
| ↳ /C | 162.72x | 152280.82x | 598.94x |
| ↳ /JS | 0.023x | 21.15x | 0.083x |
| [Tail Call Optimization](src/Test/TCO/TCO.purs) | 49.90 μs | 51.31 μs | 49.72 μs |
| ↳ /C | 1.54x | 1.58x | 1.53x |
| ↳ /JS | 0.27x | 0.27x | 0.27x |
| [Deep Record Updates](src/Test/Records/Records.purs) | 13.48 μs | 1786.03 μs | 492.99 μs |
| ↳ /C | 4.17x | 552.95x | 152.63x |
| ↳ /JS | 0.18x | 24.03x | 6.63x |
| [Ackermann](src/Test/Ackermann/Ackermann.purs) | 30.77 μs | 98.10 μs | 50.97 μs |
| ↳ /C | 1.89x | 6.01x | 3.12x |
| ↳ /JS | 0.46x | 1.47x | 0.76x |
| [Church Numerals](src/Test/Church/Church.purs) | 0.19 μs | 6782.81 μs | 34.18 μs |
| ↳ /C | 171.95x | 6166193.18x | 31069.78x |
| ↳ /JS | 0.00015x | 5.34x | 0.027x |
| [Prime Sieve](src/Test/Primes/Primes.purs) | 2.20 μs | 1000.84 μs | 1.98 μs |
| ↳ /C | 29.77x | 13524.88x | 26.74x |
| ↳ /JS | 0.038x | 17.25x | 0.034x |
| [Red-Black Tree](src/Test/RBTree/RBTree.purs) | 36261.29 μs | 547614.33 μs | 112938.17 μs |
| ↳ /C | 10.01x | 151.17x | 31.18x |
| ↳ /JS | 0.43x | 6.50x | 1.34x |
| [Polymorphism](src/Test/Polymorphism/Polymorphism.purs) | 0.12 μs | 432205.79 μs | 88030.29 μs |
| ↳ /C | 100.63x | 360171492.50x | 73358576.67x |
| ↳ /JS | 0.000010x | 36.51x | 7.44x |
| [State Monad](src/Test/StateMonad/StateMonad.purs) | 0.15 μs | 565.61 μs | 0.57 μs |
| ↳ /C | 138.52x | 514191.51x | 518.25x |
| ↳ /JS | 0.0032x | 11.95x | 0.012x |
| [Lazy Evaluation](src/Test/LazyEvaluation/LazyEvaluation.purs) | 0.15 μs | 113974.25 μs | 330.27 μs |
| ↳ /C | 136.66x | 103612954.55x | 300248.58x |
| ↳ /JS | 0.000011x | 8.11x | 0.023x |
| [Array Processing](src/Test/ArrayOps/ArrayOps.purs) | 0.20 μs | 28.04 μs | 0.82 μs |
| ↳ /C | 144.37x | 20029.53x | 586.72x |
| ↳ /JS | 0.029x | 3.97x | 0.12x |
| [RowToList](src/Test/RowToList/RowToList.purs) | 0.10 μs | 1.03 μs | 0.14 μs |
| ↳ /C | 86.84x | 855.77x | 115.42x |
| ↳ /JS | 2.98x | 29.34x | 3.96x |
| [array/map-10000](src/Test/ArrayMap10000/ArrayMap10000.purs) | 42.63 μs | 154.23 μs | 38.04 μs |
| ↳ /C | 94.73x | 342.73x | 84.52x |
| ↳ /JS | 0.35x | 1.26x | 0.31x |
| [array/filter-10000](src/Test/ArrayFilter10000/ArrayFilter10000.purs) | 27.20 μs | 192.78 μs | 26.10 μs |
| ↳ /C | 5.87x | 41.64x | 5.64x |
| ↳ /JS | 0.21x | 1.51x | 0.20x |
| [array/foldl-sum-10000](src/Test/ArrayFoldlSum10000/ArrayFoldlSum10000.purs) | 14.40 μs | 161.03 μs | 6.23 μs |
| ↳ /C | 49.64x | 555.28x | 21.48x |
| ↳ /JS | 0.20x | 2.29x | 0.089x |
| [array/sort-descending-10000](src/Test/ArraySortDescending10000/ArraySortDescending10000.purs) | 480.89 μs | 2797.05 μs | 764.62 μs |
| ↳ /C | 168.73x | 981.42x | 268.29x |
| ↳ /JS | 0.86x | 4.98x | 1.36x |
| [array/eq-neq-last-10000](src/Test/ArrayEqNeqLast10000/ArrayEqNeqLast10000.purs) | 33.37 μs | 71.44 μs | 9.89 μs |
| ↳ /C | 49.81x | 106.63x | 14.77x |
| ↳ /JS | 0.65x | 1.38x | 0.19x |
| [array/append-1000](src/Test/ArrayAppend1000/ArrayAppend1000.purs) | 4.33 μs | 4.91 μs | 3.65 μs |
| ↳ /C | 49.78x | 56.42x | 41.90x |
| ↳ /JS | 0.14x | 0.16x | 0.12x |
| [foldable/traverse-maybe-1000](src/Test/TraverseMaybe1000/TraverseMaybe1000.purs) | 4.22 μs | 280.12 μs | 4.09 μs |
| ↳ /C | 95.85x | 6366.39x | 92.92x |
| ↳ /JS | 0.052x | 3.48x | 0.051x |
| [foldable/traverse-maybe-fail-first-1000](src/Test/TraverseMaybeFailFirst1000/TraverseMaybeFailFirst1000.purs) | 0.17 μs | 283.96 μs | 3.27 μs |
| ↳ /C | 128.79x | 218432.99x | 2516.57x |
| ↳ /JS | 0.0024x | 4.15x | 0.048x |
| [foldable/traverse-maybe-fail-last-1000](src/Test/TraverseMaybeFailLast1000/TraverseMaybeFailLast1000.purs) | 3.34 μs | 280.14 μs | 3.29 μs |
| ↳ /C | 9.82x | 823.94x | 9.69x |
| ↳ /JS | 0.049x | 4.12x | 0.048x |
| [string/cu-length-unicode-1000](src/Test/StringCodeUnitsLengthUnicode1000/StringCodeUnitsLengthUnicode1000.purs) | 0.070 μs | 5.92 μs | 5.93 μs |
| ↳ /C | 63.78x | 5381.49x | 5394.16x |
| ↳ /JS | 7.02x | 591.96x | 593.36x |
| [string/cp-length-unicode-1000](src/Test/StringCodePointsLengthUnicode1000/StringCodePointsLengthUnicode1000.purs) | 0.47 μs | 83.96 μs | 3.45 μs |
| ↳ /C | 0.38x | 68.26x | 2.80x |
| ↳ /JS | 0.012x | 2.24x | 0.092x |
| [string/indexOf-hit-10000](src/Test/StringIndexOfHit10000/StringIndexOfHit10000.purs) | 0.38 μs | 0.31 μs | 0.26 μs |
| ↳ /C | 0.35x | 0.28x | 0.24x |
| ↳ /JS | 2.03x | 1.64x | 1.38x |
| [string/indexOf-miss-10000](src/Test/StringIndexOfMiss10000/StringIndexOfMiss10000.purs) | 59.28 μs | 62.19 μs | 59.94 μs |
| ↳ /C | 46.68x | 48.97x | 47.20x |
| ↳ /JS | 0.93x | 0.97x | 0.94x |
| [string/cp-take-unicode-1500](src/Test/StringTakeCodePointsUnicode1500/StringTakeCodePointsUnicode1500.purs) | 16.31 μs | 71.79 μs | 14.08 μs |
| ↳ /C | 24.34x | 107.14x | 21.02x |
| ↳ /JS | 0.36x | 1.59x | 0.31x |
| [string/split-1000](src/Test/StringSplit1000/StringSplit1000.purs) | 112.87 μs | 269.48 μs | 22.78 μs |
| ↳ /C | 47.43x | 113.23x | 9.57x |
| ↳ /JS | 0.78x | 1.85x | 0.16x |
| [string/concat-1000](src/Test/StringConcat1000/StringConcat1000.purs) | 45.15 μs | 124.50 μs | 16.63 μs |
| ↳ /C | 47.03x | 129.68x | 17.33x |
| ↳ /JS | 0.95x | 2.61x | 0.35x |
| [record/set-small-1000](src/Test/RecordSetSmall1000/RecordSetSmall1000.purs) | 0.21 μs | 35.62 μs | 4.35 μs |
| ↳ /C | 177.34x | 29680.72x | 3626.47x |
| ↳ /JS | 0.087x | 14.60x | 1.78x |
| [record/set-medium-1000](src/Test/RecordSetMedium1000/RecordSetMedium1000.purs) | 0.26 μs | 46.09 μs | 4.39 μs |
| ↳ /C | 218.43x | 38404.41x | 3655.04x |
| ↳ /JS | 0.058x | 10.13x | 0.96x |
| [record/set-large-1000](src/Test/RecordSetLarge1000/RecordSetLarge1000.purs) | 0.32 μs | 62.44 μs | 4.46 μs |
| ↳ /C | 228.13x | 44601.58x | 3187.91x |
| ↳ /JS | 0.045x | 8.88x | 0.63x |
| [st/ref-write-10000](src/Test/STRefWrite10000/STRefWrite10000.purs) | 0.11 μs | 102.05 μs | 60.39 μs |
| ↳ /C | 101.56x | 92775.21x | 54898.94x |
| ↳ /JS | 0.00024x | 0.22x | 0.13x |
| [st/ref-modify-10000](src/Test/STRefModify10000/STRefModify10000.purs) | 0.11 μs | 380.24 μs | 42.66 μs |
| ↳ /C | 101.64x | 345673.55x | 38786.25x |
| ↳ /JS | 0.00022x | 0.74x | 0.083x |
| [effect/ref-write-10000](src/Test/EffectRefWrite10000/EffectRefWrite10000.purs) | 0.11 μs | 102.13 μs | 60.68 μs |
| ↳ /C | 102.01x | 92847.41x | 55160.25x |
| ↳ /JS | 0.00072x | 0.66x | 0.39x |
| [effect/ref-modify-10000](src/Test/EffectRefModify10000/EffectRefModify10000.purs) | 0.12 μs | 373.00 μs | 42.31 μs |
| ↳ /C | 106.53x | 339093.27x | 38464.58x |
| ↳ /JS | 0.00055x | 1.76x | 0.20x |
| [pure/pattern-match-10000](src/Test/PurePatternMatch10000/PurePatternMatch10000.purs) | 225.36 μs | 582.92 μs | 137.80 μs |
| ↳ /C | 48.05x | 124.29x | 29.38x |
| ↳ /JS | 1.81x | 4.69x | 1.11x |
| [pure/mutual-rec-1000](src/Test/PureMutualRec1000/PureMutualRec1000.purs) | 59.29 μs | 135.91 μs | 30.84 μs |
| ↳ /C | 1.94x | 4.45x | 1.01x |
| ↳ /JS | 0.66x | 1.51x | 0.34x |
| [pure/ackermann-cps-3-3](src/Test/PureAckermannCps33/PureAckermannCps33.purs) | 107.83 μs | 125.81 μs | 5.12 μs |
| ↳ /C | 95.42x | 111.34x | 4.53x |
| ↳ /JS | 3.67x | 4.28x | 0.17x |
| [pure/list-cons-100000](src/Test/PureListCons100000/PureListCons100000.purs) | 2672.04 μs | 21626.04 μs | 2062.25 μs |
| ↳ /C | 33.81x | 273.61x | 26.09x |
| ↳ /JS | 3.51x | 28.39x | 2.71x |
| [array/mapMaybe-10000](src/Test/ArrayMapMaybe10000/ArrayMapMaybe10000.purs) | 36.31 μs | 352.42 μs | 36.28 μs |
| ↳ /C | 13.50x | 131.01x | 13.49x |
| ↳ /JS | 0.15x | 1.43x | 0.15x |
| [array/concat-100x100](src/Test/ArrayConcat100x100/ArrayConcat100x100.purs) | 21.89 μs | 26.28 μs | 28.65 μs |
| ↳ /C | 17.37x | 20.86x | 22.74x |
| ↳ /JS | 0.14x | 0.17x | 0.19x |
| [array/zip-unzip-10000](src/Test/ArrayZipUnzip10000/ArrayZipUnzip10000.purs) | 352.67 μs | 644.37 μs | 291.84 μs |
| ↳ /C | 68.08x | 124.40x | 56.34x |
| ↳ /JS | 0.34x | 0.62x | 0.28x |
| [array/st-push-10000](src/Test/ArraySTPush10000/ArraySTPush10000.purs) | 111.24 μs | 531.07 μs | 34.50 μs |
| ↳ /C | 24.89x | 118.81x | 7.72x |
| ↳ /JS | 0.16x | 0.75x | 0.049x |
| [st/array-peek-poke-10000](src/Test/STArrayPeekPoke10000/STArrayPeekPoke10000.purs) | 374.67 μs | 1140.99 μs | 32.69 μs |
| ↳ /C | 234.17x | 713.12x | 20.43x |
| ↳ /JS | 0.51x | 1.54x | 0.044x |
| [foreign-object/fromFoldable-1000](src/Test/ForeignObjectFromFoldable1000/ForeignObjectFromFoldable1000.purs) | 51.58 μs | 31.22 μs | 14.30 μs |
| ↳ /C | 12.22x | 7.40x | 3.39x |
| ↳ /JS | 0.40x | 0.24x | 0.11x |
| [foreign-object/lookup-loop-1000](src/Test/ForeignObjectLookupLoop1000/ForeignObjectLookupLoop1000.purs) | 64.77 μs | 30.03 μs | 6.44 μs |
| ↳ /C | 22.26x | 10.32x | 2.21x |
| ↳ /JS | 2.32x | 1.07x | 0.23x |
| [foreign-object/union-1000](src/Test/ForeignObjectUnion1000/ForeignObjectUnion1000.purs) | 363.80 μs | 34.87 μs | 11.56 μs |
| ↳ /C | 32.08x | 3.08x | 1.02x |
| ↳ /JS | 1.25x | 0.12x | 0.040x |
| [foreign-object/map-filter-1000](src/Test/ForeignObjectMapFilter1000/ForeignObjectMapFilter1000.purs) | 370.43 μs | 43.76 μs | 6.60 μs |
| ↳ /C | 90.79x | 10.73x | 1.62x |
| ↳ /JS | 1.96x | 0.23x | 0.035x |
| [string/uncons-countPrefix-1k](src/Test/StringUnconsCountPrefix1k/StringUnconsCountPrefix1k.purs) | 16.06 μs | 30.78 μs | 5.01 μs |
| ↳ /C | 32.12x | 61.56x | 10.02x |
| ↳ /JS | 1.70x | 3.27x | 0.53x |
| [string/replace-all-1k](src/Test/StringReplaceAll1k/StringReplaceAll1k.purs) | 10.56 μs | 31.28 μs | 6.71 μs |
| ↳ /C | 4.93x | 14.62x | 3.14x |
| ↳ /JS | 0.43x | 1.27x | 0.27x |
| [string/toLower-1k](src/Test/StringToLower1k/StringToLower1k.purs) | 9.43 μs | 23.74 μs | 3.98 μs |
| ↳ /C | 200.67x | 505.17x | 84.77x |
| ↳ /JS | 0.70x | 1.76x | 0.29x |
| [string/show-escapes-1k](src/Test/StringShowEscapes1k/StringShowEscapes1k.purs) | 8.73 μs | 28.44 μs | 5.59 μs |
| ↳ /C | 16.17x | 52.67x | 10.36x |
| ↳ /JS | 0.33x | 1.08x | 0.21x |
| [string/regex-tokenize-1k](src/Test/StringRegexTokenize1k/StringRegexTokenize1k.purs) | 24.20 μs | 38.95 μs | 26.04 μs |
| ↳ /C | 0.25x | 0.40x | 0.27x |
| ↳ /JS | 0.98x | 1.57x | 1.05x |
| [foldable/traverse-effect-1000](src/Test/FoldableTraverseEffect1000/FoldableTraverseEffect1000.purs) | 13.80 μs | 25.14 μs | 3.86 μs |
| ↳ /C | 47.59x | 86.70x | 13.30x |
| ↳ /JS | 0.079x | 0.14x | 0.022x |
| [foldable/foldMap-string-100](src/Test/FoldableFoldMapString100/FoldableFoldMapString100.purs) | 11.53 μs | 10.24 μs | 3.20 μs |
| ↳ /C | 4.16x | 3.70x | 1.16x |
| ↳ /JS | 1.65x | 1.47x | 0.46x |
| [unfoldable/unfoldr-range-10000](src/Test/UnfoldableUnfoldrRange10000/UnfoldableUnfoldrRange10000.purs) | 37.32 μs | 236.04 μs | 34.59 μs |
| ↳ /C | 31.63x | 200.03x | 29.31x |
| ↳ /JS | 0.13x | 0.81x | 0.12x |
| [exceptions/try-loop-100](src/Test/ExceptionsTryLoop100/ExceptionsTryLoop100.purs) | 9.66 μs | 8.39 μs | 0.11 μs |
| ↳ /C | 0.99x | 0.86x | 0.012x |
| ↳ /JS | 1.51x | 1.31x | 0.018x |
| [exceptions/throw-catch-loop-100](src/Test/ExceptionsThrowCatchLoop100/ExceptionsThrowCatchLoop100.purs) | 67.87 μs | 46.83 μs | 30.69 μs |
| ↳ /C | 2.15x | 1.48x | 0.97x |
| ↳ /JS | 0.21x | 0.14x | 0.093x |
| [int/fromString-loop-1000](src/Test/IntFromStringLoop1000/IntFromStringLoop1000.purs) | 49.46 μs | 55.14 μs | 19.24 μs |
| ↳ /C | 6.49x | 7.24x | 2.52x |
| ↳ /JS | 1.67x | 1.87x | 0.65x |
| [number/math-chain-10000](src/Test/NumberMathChain10000/NumberMathChain10000.purs) | 222.87 μs | 300.69 μs | 231.53 μs |
| ↳ /C | 6.50x | 8.77x | 6.76x |
| ↳ /JS | 1.52x | 2.06x | 1.58x |
| [record/merge-show-1000](src/Test/RecordMergeShow1000/RecordMergeShow1000.purs) | 1103.57 μs | 244.73 μs | 110.88 μs |
| ↳ /C | 9.42x | 2.09x | 0.95x |
| ↳ /JS | 3.58x | 0.79x | 0.36x |
| [map/ordered-ops-1000](src/Test/MapOrderedOps1000/MapOrderedOps1000.purs) | 1190.72 μs | 2437.83 μs | 10.85 μs |
| ↳ /C | 35.26x | 72.19x | 0.32x |
| ↳ /JS | 3.28x | 6.72x | 0.030x |
| [ast/rewrite-10000](src/Test/AstRewrite10000/AstRewrite10000.purs) | 642.03 μs | 1073.28 μs | 724.65 μs |
| ↳ /C | 23.45x | 39.20x | 26.47x |
| ↳ /JS | 3.55x | 5.93x | 4.00x |
| [enum/enumFromTo-10000](src/Test/EnumFromTo10000/EnumFromTo10000.purs) | 17.38 μs | 40.20 μs | 35.54 μs |
| ↳ /C | 14.60x | 33.78x | 29.87x |
| ↳ /JS | 0.028x | 0.065x | 0.057x |
| [functions/curried-5-loop-10000](src/Test/FunctionsCurried5Loop10000/FunctionsCurried5Loop10000.purs) | 134.05 μs | 1783.17 μs | 81.93 μs |
| ↳ /C | 3.53x | 46.99x | 2.16x |
| ↳ /JS | 0.88x | 11.67x | 0.54x |
| [functions/uncurried-fn5-loop-10000](src/Test/FunctionsUncurriedFn5Loop10000/FunctionsUncurriedFn5Loop10000.purs) | 94.49 μs | 141.20 μs | 82.87 μs |
| ↳ /C | 2.48x | 3.71x | 2.18x |
| ↳ /JS | 1.16x | 1.74x | 1.02x |
| [number/fromString-loop-1000](src/Test/NumberFromStringLoop1000/NumberFromStringLoop1000.purs) | 79.78 μs | 39.68 μs | 17.55 μs |
| ↳ /C | 6.58x | 3.27x | 1.45x |
| ↳ /JS | 2.25x | 1.12x | 0.49x |
| [number/show-loop-1000](src/Test/NumberShowLoop1000/NumberShowLoop1000.purs) | 210.15 μs | 125.88 μs | 100.43 μs |
| ↳ /C | 2.60x | 1.56x | 1.24x |
| ↳ /JS | 3.10x | 1.86x | 1.48x |
| [foldable/find-last-10000](src/Test/FoldableFindLast10000/FoldableFindLast10000.purs) | 94.49 μs | 117.44 μs | 11.66 μs |
| ↳ /C | 21.09x | 26.21x | 2.60x |
| ↳ /JS | 0.42x | 0.52x | 0.051x |
| [foldable/traverseWithIndex-10000](src/Test/FoldableTraverseWithIndex10000/FoldableTraverseWithIndex10000.purs) | 794.20 μs | 99.34 μs | 41.84 μs |
| ↳ /C | 135.99x | 17.01x | 7.16x |
| ↳ /JS | 0.73x | 0.091x | 0.038x |
| [array/nub-1000](src/Test/ArrayNub1000/ArrayNub1000.purs) | 3.64 μs | 342.54 μs | 3.90 μs |
| ↳ /C | 8.45x | 796.59x | 9.08x |
| ↳ /JS | 0.014x | 1.32x | 0.015x |
| [string/sort-100](src/Test/StringSort100/StringSort100.purs) | 12.87 μs | 4.15 μs | 3.48 μs |
| ↳ /C | 6.85x | 2.21x | 1.85x |
| ↳ /JS | 0.86x | 0.28x | 0.23x |
| [string/fromCodePointArray-1k](src/Test/StringFromCodePointArray1k/StringFromCodePointArray1k.purs) | 31.64 μs | 52.35 μs | 12.47 μs |
| ↳ /C | 34.39x | 56.91x | 13.55x |
| ↳ /JS | 0.87x | 1.44x | 0.34x |
| [lazy/chain-100](src/Test/LazyChain100/LazyChain100.purs) | 85.46 μs | 1745.09 μs | 8.90 μs |
| ↳ /C | 9.12x | 186.24x | 0.95x |
| ↳ /JS | 0.76x | 15.47x | 0.079x |
| [transformers/state-except-eval-1000](src/Test/TransformersStateExceptEval1000/TransformersStateExceptEval1000.purs) | 118.53 μs | 77.55 μs | 2.86 μs |
| ↳ /C | 53.15x | 34.78x | 1.28x |
| ↳ /JS | 0.72x | 0.47x | 0.017x |
| [transformers/reader-state-effect-1000](src/Test/TransformersReaderStateEffect1000/TransformersReaderStateEffect1000.purs) | 14.78 μs | 16.80 μs | 1.60 μs |
| ↳ /C | 13.56x | 15.41x | 1.46x |
| ↳ /JS | 0.045x | 0.052x | 0.0049x |
| [transformers/writer-tell-1000](src/Test/TransformersWriterTell1000/TransformersWriterTell1000.purs) | 184.07 μs | 146.38 μs | 22.40 μs |
| ↳ /C | 45.34x | 36.05x | 5.52x |
| ↳ /JS | 3.02x | 2.41x | 0.37x |
| [either/traverse-either-1000](src/Test/EitherTraverse1000/EitherTraverse1000.purs) | 9.77 μs | 23.77 μs | 7.08 μs |
| ↳ /C | 3.10x | 7.55x | 2.25x |
| ↳ /JS | 0.062x | 0.15x | 0.045x |
| [tailrec/tailRecM-either-10000](src/Test/TailRecMEither10000/TailRecMEither10000.purs) | 49.85 μs | 566.80 μs | 39.41 μs |
| ↳ /C | 1.55x | 17.65x | 1.23x |
| ↳ /JS | 0.42x | 4.79x | 0.33x |
| [tailrec/tailRecM-effect-10000](src/Test/TailRecMEffect10000/TailRecMEffect10000.purs) | 49.93 μs | 474.10 μs | 41.03 μs |
| ↳ /C | 1.60x | 15.21x | 1.32x |
| ↳ /JS | 0.081x | 0.77x | 0.067x |
| [map/string-keys-1000](src/Test/MapStringKeys1000/MapStringKeys1000.purs) | 1579.30 μs | 77.40 μs | 29.34 μs |
| ↳ /C | 101.50x | 4.97x | 1.89x |
| ↳ /JS | 3.16x | 0.15x | 0.059x |
| [map/composite-key-1000](src/Test/MapCompositeKey1000/MapCompositeKey1000.purs) | 2126.96 μs | 176.23 μs | 37.45 μs |
| ↳ /C | 153.13x | 12.69x | 2.70x |
| ↳ /JS | 2.65x | 0.22x | 0.047x |
| [set/ops-1000](src/Test/SetOps1000/SetOps1000.purs) | 2865.14 μs | 51.58 μs | 15.10 μs |
| ↳ /C | 382.02x | 6.88x | 2.01x |
| ↳ /JS | 3.34x | 0.060x | 0.018x |
| [parser/combinator-expr-100](src/Test/ParserCombinatorExpr100/ParserCombinatorExpr100.purs) | 684.42 μs | 341.92 μs | 102.15 μs |
| ↳ /C | 278.22x | 138.99x | 41.52x |
| ↳ /JS | 1.13x | 0.57x | 0.17x |
| [graph/bfs-topo-500](src/Test/GraphBfsTopo500/GraphBfsTopo500.purs) | 1014.88 μs | 73.29 μs | 8.37 μs |
| ↳ /C | 615.08x | 44.42x | 5.07x |
| ↳ /JS | 3.03x | 0.22x | 0.025x |
| [list/pipeline-10000](src/Test/ListPipeline10000/ListPipeline10000.purs) | 985.10 μs | 3888.19 μs | 30.04 μs |
| ↳ /C | 69.13x | 272.86x | 2.11x |
| ↳ /JS | 3.39x | 13.37x | 0.10x |
| [list/sort-groupby-2000](src/Test/ListSortGroupBy2000/ListSortGroupBy2000.purs) | 1786.34 μs | 472.65 μs | 159.00 μs |
| ↳ /C | 77.23x | 20.43x | 6.87x |
| ↳ /JS | 3.40x | 0.90x | 0.30x |
| [array/sortWith-records-2000](src/Test/ArraySortWithRecords2000/ArraySortWithRecords2000.purs) | 219.73 μs | 642.23 μs | 581.53 μs |
| ↳ /C | 4.99x | 14.57x | 13.20x |
| ↳ /JS | 0.44x | 1.27x | 1.15x |
| [array/partition-span-5000](src/Test/ArrayPartitionSpan5000/ArrayPartitionSpan5000.purs) | 110.53 μs | 82.36 μs | 12.85 μs |
| ↳ /C | 6.87x | 5.12x | 0.80x |
| ↳ /JS | 1.38x | 1.03x | 0.16x |
| [array/st-splice-sort-5000](src/Test/ArraySTSpliceSort5000/ArraySTSpliceSort5000.purs) | 1067.10 μs | 1898.64 μs | 1039.36 μs |
| ↳ /C | 8.52x | 15.15x | 8.29x |
| ↳ /JS | 1.98x | 3.52x | 1.92x |
| [typeclass/generic-eq-ord-show-2000](src/Test/TypeclassGeneric2000/TypeclassGeneric2000.purs) | 278.61 μs | 73.07 μs | 16.09 μs |
| ↳ /C | 14.37x | 3.77x | 0.83x |
| ↳ /JS | 0.88x | 0.23x | 0.051x |
| [typeclass/polymorphic-dispatch-10000](src/Test/TypeclassPolyDispatch10000/TypeclassPolyDispatch10000.purs) | 930.57 μs | 644.40 μs | 7.62 μs |
| ↳ /C | 135.65x | 93.94x | 1.11x |
| ↳ /JS | 2.75x | 1.91x | 0.023x |
| [record/builder-rowops-1000](src/Test/RecordBuilderRowOps1000/RecordBuilderRowOps1000.purs) | 206.08 μs | 156.13 μs | 114.74 μs |
| ↳ /C | 77.76x | 58.92x | 43.30x |
| ↳ /JS | 0.46x | 0.35x | 0.26x |
| [int/bits-hash-10000](src/Test/IntBitsHash10000/IntBitsHash10000.purs) | 332.92 μs | 451.05 μs | 165.23 μs |
| ↳ /C | 3.07x | 4.15x | 1.52x |
| ↳ /JS | 3.24x | 4.39x | 1.61x |
| [string/char-enum-fold-2000](src/Test/StringCharEnumFold2000/StringCharEnumFold2000.purs) | 222.81 μs | 157.30 μs | 18.45 μs |
| ↳ /C | 35.48x | 25.05x | 2.94x |
| ↳ /JS | 2.94x | 2.08x | 0.24x |
| [string/regex-replace-fn-500](src/Test/StringRegexReplaceFn500/StringRegexReplaceFn500.purs) | 602.40 μs | 184.26 μs | 67.50 μs |
| ↳ /C | 1.06x | 0.33x | 0.12x |
| ↳ /JS | 1.99x | 0.61x | 0.22x |
| [foldable/foldM-effect-5000](src/Test/FoldableFoldMEffect5000/FoldableFoldMEffect5000.purs) | 113.98 μs | 171.79 μs | 29.80 μs |
| ↳ /C | 4.11x | 6.20x | 1.07x |
| ↳ /JS | 0.23x | 0.35x | 0.060x |
| [closures/compose-chain-5000](src/Test/ClosuresComposeChain5000/ClosuresComposeChain5000.purs) | 293.48 μs | 371.30 μs | 7.94 μs |
| ↳ /C | 44.13x | 55.83x | 1.19x |
| ↳ /JS | 4.42x | 5.59x | 0.12x |
| [map/union-with-asymmetric-2000](src/Test/MapUnionWithAsymmetric2000/MapUnionWithAsymmetric2000.purs) | 7219.38 μs | 116.21 μs | 104.46 μs |
| ↳ /C | 435.69x | 7.01x | 6.30x |
| ↳ /JS | 4.34x | 0.070x | 0.063x |
| [ast/traverse-state-2000](src/Test/AstTraverseState2000/AstTraverseState2000.purs) | 904.53 μs | 448.87 μs | 327.04 μs |
| ↳ /C | 61.41x | 30.47x | 22.20x |
| ↳ /JS | 2.85x | 1.41x | 1.03x |
| [list/sort-guard-struct-1000](src/Test/ListSortGuardStruct1000/ListSortGuardStruct1000.purs) | 2285.16 μs | 122.17 μs | 85.16 μs |
| ↳ /C | 444.58x | 23.77x | 16.57x |
| ↳ /JS | 2.61x | 0.14x | 0.097x |
| [perceus/rbtree-ck-2000](src/Test/PerceusRBTreeCk2000/PerceusRBTreeCk2000.purs) | 3660.23 μs | 6215.21 μs | 1249.80 μs |
| ↳ /C | 48.56x | 82.46x | 16.58x |
| ↳ /JS | 4.17x | 7.09x | 1.42x |
| [perceus/deriv-6](src/Test/PerceusDeriv6/PerceusDeriv6.purs) | 2015.15 μs | 3608.91 μs | 986.92 μs |
| ↳ /C | 32.05x | 57.40x | 15.70x |
| ↳ /JS | 4.02x | 7.20x | 1.97x |
| [perceus/cfold-12](src/Test/PerceusCFold12/PerceusCFold12.purs) | 2682.93 μs | 5290.50 μs | 1227.17 μs |
| ↳ /C | 15.85x | 31.26x | 7.25x |
| ↳ /JS | 5.10x | 10.06x | 2.33x |
| [perceus/nqueens-9](src/Test/PerceusNQueens9/PerceusNQueens9.purs) | 6051.15 μs | 11792.08 μs | 748.04 μs |
| ↳ /C | 18.28x | 35.63x | 2.26x |
| ↳ /JS | 2.74x | 5.35x | 0.34x |
| [perceus/quicksort-st-4000](src/Test/PerceusQuicksortST4000/PerceusQuicksortST4000.purs) | 1620.71 μs | 15074.75 μs | 272.99 μs |
| ↳ /C | 22.97x | 213.61x | 3.87x |
| ↳ /JS | 0.18x | 1.64x | 0.030x |
| [vm/stack-machine-5000](src/Test/VmStackMachine5000/VmStackMachine5000.purs) | 589.57 μs | 1698.07 μs | 158.06 μs |
| ↳ /C | 103.61x | 298.43x | 27.78x |
| ↳ /JS | 0.62x | 1.78x | 0.17x |
| [vm/brainfuck-interp](src/Test/VmBrainfuckInterp/VmBrainfuckInterp.purs) | 4146.76 μs | 6637.60 μs | 604.62 μs |
| ↳ /C | 112.14x | 179.49x | 16.35x |
| ↳ /JS | 1.42x | 2.27x | 0.21x |
| [dsl/expr-eval-500](src/Test/DslExprEval500/DslExprEval500.purs) | 4849.75 μs | 6799.67 μs | 1133.74 μs |
| ↳ /C | 101.14x | 141.81x | 23.64x |
| ↳ /JS | 3.27x | 4.58x | 0.76x |
| [dsl/regex-deriv-500](src/Test/DslRegexDeriv500/DslRegexDeriv500.purs) | 4043.95 μs | 9530.29 μs | 2069.03 μs |
| ↳ /C | 33.03x | 77.84x | 16.90x |
| ↳ /JS | 2.61x | 6.15x | 1.33x |
| [dsl/free-run-2000](src/Test/DslFreeRun2000/DslFreeRun2000.purs) | 1545.70 μs | 3503.89 μs | 6.64 μs |
| ↳ /C | 286.24x | 648.87x | 1.23x |
| ↳ /JS | 7.66x | 17.35x | 0.033x |
| [dp/edit-distance-80](src/Test/DpEditDistance80/DpEditDistance80.purs) | 697.34 μs | 2845.28 μs | 108.05 μs |
| ↳ /C | 62.21x | 253.82x | 9.64x |
| ↳ /JS | 0.20x | 0.80x | 0.030x |
| [dp/matrix-chain-40](src/Test/DpMatrixChain40/DpMatrixChain40.purs) | 959.86 μs | 5753.00 μs | 41.44 μs |
| ↳ /C | 251.27x | 1506.02x | 10.85x |
| ↳ /JS | 0.56x | 3.36x | 0.024x |
| [dp/wildcard-match-100](src/Test/DpWildcardMatch100/DpWildcardMatch100.purs) | 1799.41 μs | 8712.42 μs | 278.56 μs |
| ↳ /C | 44.88x | 217.32x | 6.95x |
| ↳ /JS | 0.36x | 1.73x | 0.055x |
| [sim/game-of-life-32](src/Test/SimGameOfLife32/SimGameOfLife32.purs) | 2020.94 μs | 1889.40 μs | 190.79 μs |
| ↳ /C | 76.46x | 71.49x | 7.22x |
| ↳ /JS | 0.19x | 0.18x | 0.018x |
| [game/sudoku-solver](src/Test/GameSudokuSolver/GameSudokuSolver.purs) | 2675.59 μs | 4686.26 μs | 363.29 μs |
| ↳ /C | 70.61x | 123.68x | 9.59x |
| ↳ /JS | 0.52x | 0.91x | 0.070x |
| [graph/grid-dijkstra-24](src/Test/GraphGridDijkstra24/GraphGridDijkstra24.purs) | 800.11 μs | 2623.34 μs | 35.47 μs |
| ↳ /C | 138.91x | 455.44x | 6.16x |
| ↳ /JS | 0.72x | 2.37x | 0.032x |
| [graph/kruskal-uf-1000](src/Test/GraphKruskalUf1000/GraphKruskalUf1000.purs) | 809.30 μs | 7916.83 μs | 412.57 μs |
| ↳ /C | 15.03x | 146.99x | 7.66x |
| ↳ /JS | 0.64x | 6.23x | 0.32x |
| [graph/huffman-tree-1000](src/Test/GraphHuffmanTree1000/GraphHuffmanTree1000.purs) | 446.23 μs | 2237.10 μs | 102.99 μs |
| ↳ /C | 105.99x | 531.38x | 24.46x |
| ↳ /JS | 1.15x | 5.79x | 0.27x |
| [graph/word-ladder-bfs](src/Test/GraphWordLadderBfs/GraphWordLadderBfs.purs) | 1318.31 μs | 1518.89 μs | 92.85 μs |
| ↳ /C | 353.43x | 407.21x | 24.89x |
| ↳ /JS | 1.87x | 2.16x | 0.13x |
| [geom/rect-sweep-500](src/Test/GeomRectSweep500/GeomRectSweep500.purs) | 981.70 μs | 2649.24 μs | 567.28 μs |
| ↳ /C | 48.55x | 131.02x | 28.06x |
| ↳ /JS | 0.32x | 0.85x | 0.18x |
| [cache/lru-2000](src/Test/CacheLru2000/CacheLru2000.purs) | 1608.83 μs | 3253.52 μs | 24.45 μs |
| ↳ /C | 404.23x | 817.47x | 6.14x |
| ↳ /JS | 2.97x | 6.00x | 0.045x |
| [cache/lfu-2000](src/Test/CacheLfu2000/CacheLfu2000.purs) | 2020.26 μs | 3538.44 μs | 42.05 μs |
| ↳ /C | 225.22x | 394.47x | 4.69x |
| ↳ /JS | 3.36x | 5.89x | 0.070x |
| [trie/prefix-scores-1000](src/Test/TriePrefixScores1000/TriePrefixScores1000.purs) | 521.07 μs | 1345.97 μs | 222.08 μs |
| ↳ /C | 74.12x | 191.46x | 31.59x |
| ↳ /JS | 0.32x | 0.83x | 0.14x |
| [bits/bloom-filter-5000](src/Test/BitsBloomFilter5000/BitsBloomFilter5000.purs) | 511.60 μs | 2257.14 μs | 191.83 μs |
| ↳ /C | 102.73x | 453.24x | 38.52x |
| ↳ /JS | 0.42x | 1.83x | 0.16x |
| [algo/sliding-window-5000](src/Test/AlgoSlidingWindow5000/AlgoSlidingWindow5000.purs) | 1531.37 μs | 3599.49 μs | 284.11 μs |
| ↳ /C | 84.09x | 197.67x | 15.60x |
| ↳ /JS | 0.52x | 1.23x | 0.097x |
| [num/dot-product-5000](src/Test/NumDotProduct5000/NumDotProduct5000.purs) | 229.35 μs | 1212.81 μs | 175.15 μs |
| ↳ /C | 22.27x | 117.75x | 17.01x |
| ↳ /JS | 0.38x | 1.99x | 0.29x |
| [num/n-body-50](src/Test/NumNBody50/NumNBody50.purs) | 1197.34 μs | 1908.48 μs | 381.42 μs |
| ↳ /C | 60.50x | 96.44x | 19.27x |
| ↳ /JS | 1.87x | 2.99x | 0.60x |
| [num/kmeans-200](src/Test/NumKMeans200/NumKMeans200.purs) | 1031.17 μs | 2530.57 μs | 428.73 μs |
| ↳ /C | 123.05x | 301.98x | 51.16x |
| ↳ /JS | 0.34x | 0.84x | 0.14x |
| [num/image-blur-32](src/Test/NumImageBlur32/NumImageBlur32.purs) | 166.86 μs | 437.31 μs | 98.97 μs |
| ↳ /C | 73.83x | 193.50x | 43.79x |
| ↳ /JS | 0.25x | 0.64x | 0.15x |
| [num/matmul-24](src/Test/NumMatMul24/NumMatMul24.purs) | 315.56 μs | 1170.29 μs | 94.78 μs |
| ↳ /C | 115.17x | 427.11x | 34.59x |
| ↳ /JS | 0.26x | 0.97x | 0.079x |
| [text/json-printer-500](src/Test/TextJsonPrinter500/TextJsonPrinter500.purs) | 346.00 μs | 202.05 μs | 80.92 μs |
| ↳ /C | 13.51x | 7.89x | 3.16x |
| ↳ /JS | 2.88x | 1.68x | 0.67x |
| [text/json-diff-200](src/Test/TextJsonDiff200/TextJsonDiff200.purs) | 872.32 μs | 593.48 μs | 250.25 μs |
| ↳ /C | 61.52x | 41.85x | 17.65x |
| ↳ /JS | 4.01x | 2.73x | 1.15x |
| [text/csv-report-500](src/Test/TextCsvReport500/TextCsvReport500.purs) | 897.70 μs | 678.42 μs | 74.69 μs |
| ↳ /C | 133.79x | 101.11x | 11.13x |
| ↳ /JS | 2.00x | 1.51x | 0.17x |
| [text/markdown-render-200](src/Test/TextMarkdownRender200/TextMarkdownRender200.purs) | 521.14 μs | 293.26 μs | 161.16 μs |
| ↳ /C | 15.02x | 8.45x | 4.64x |
| ↳ /JS | 2.08x | 1.17x | 0.64x |
| [text/lz77-rle-1000](src/Test/TextLz77Rle1000/TextLz77Rle1000.purs) | 335.78 μs | 242.41 μs | 96.21 μs |
| ↳ /C | 49.38x | 35.65x | 14.15x |
| ↳ /JS | 0.57x | 0.41x | 0.16x |
| [app/inventory-reducer-2000](src/Test/AppInventoryReducer2000/AppInventoryReducer2000.purs) | 1733.35 μs | 2782.90 μs | 67.06 μs |
| ↳ /C | 146.89x | 235.84x | 5.68x |
| ↳ /JS | 3.23x | 5.18x | 0.12x |
| [app/order-book-1000](src/Test/AppOrderBook1000/AppOrderBook1000.purs) | 917.60 μs | 1090.45 μs | 72.64 μs |
| ↳ /C | 100.28x | 119.17x | 7.94x |
| ↳ /JS | 3.28x | 3.90x | 0.26x |
| [app/bank-ledger-2000](src/Test/AppBankLedger2000/AppBankLedger2000.purs) | 2556.86 μs | 4091.56 μs | 87.36 μs |
| ↳ /C | 113.39x | 181.44x | 3.87x |
| ↳ /JS | 2.51x | 4.02x | 0.086x |
| [app/sales-join-1000](src/Test/AppSalesJoin1000/AppSalesJoin1000.purs) | 1075.47 μs | 1543.03 μs | 41.21 μs |
| ↳ /C | 446.25x | 640.26x | 17.10x |
| ↳ /JS | 3.23x | 4.64x | 0.12x |
| [app/spreadsheet-eval-200](src/Test/AppSpreadsheetEval200/AppSpreadsheetEval200.purs) | 132.50 μs | 562.61 μs | 32.67 μs |
| ↳ /C | 102.71x | 436.14x | 25.33x |
| ↳ /JS | 1.35x | 5.72x | 0.33x |
| [Array Indexing](src/Test/ArrayIndexing/ArrayIndexing.purs) | 6041.33 μs | 818627.71 μs | 5814.04 μs |
| ↳ /C | 0.92x | 124.24x | 0.88x |
| ↳ /JS | 0.24x | 32.35x | 0.23x |
| [JSON to Typed AST](src/Test/JsonTypedAst/JsonTypedAst.purs) | 65134.58 μs | 76484.08 μs | 84750.29 μs |
| ↳ /C | 6.17x | 7.24x | 8.03x |
| ↳ /JS | 0.81x | 0.95x | 1.05x |
| [JSON Decoding](src/Test/JsonDecoding/JsonDecoding.purs) | 8932.38 μs | 10812.62 μs | 3924.38 μs |
| ↳ /C | 13.58x | 16.44x | 5.97x |
| ↳ /JS | 0.96x | 1.16x | 0.42x |
| **Total Stable** | <strong>215.60 ms</strong> | <strong>2206.78 ms</strong> | <strong>318.57 ms</strong> |
| ↳ /C | <strong>8.73x</strong> | <strong>89.39x</strong> | <strong>12.90x</strong> |
| ↳ μ/C | <strong>81.01x</strong> | <strong>3232086.04x</strong> | <strong>506161.66x</strong> |
| ↳ Q₂/C | <strong>47.51x</strong> | <strong>90.32x</strong> | <strong>9.66x</strong> |
| ↳ Q₄/C | <strong>615.08x</strong> | <strong>360171492.50x</strong> | <strong>73358576.67x</strong> |
| ↳ G/C | <strong>32.58x</strong> | <strong>125.12x</strong> | <strong>14.89x</strong> |
| ↳ /JS | <strong>0.67x</strong> | <strong>6.88x</strong> | <strong>0.99x</strong> |
| ↳ μ/JS | <strong>1.49x</strong> | <strong>8.14x</strong> | <strong>4.68x</strong> |
| ↳ Q₂/JS | <strong>0.77x</strong> | <strong>1.70x</strong> | <strong>0.19x</strong> |
| ↳ Q₄/JS | <strong>10.14x</strong> | <strong>591.96x</strong> | <strong>593.36x</strong> |
| ↳ G/JS | <strong>0.46x</strong> | <strong>1.75x</strong> | <strong>0.21x</strong> |
|  | <div align="center">**WIP**<br>↓</div> |  |  |
| [optics/profunctor-lens-2000](src/Test/OpticsProfunctor2000/OpticsProfunctor2000.purs) | — | — | — |
| [mtl/tagless-appm-2000](src/Test/MtlTaglessAppM2000/MtlTaglessAppM2000.purs) | — | — | — |
| [rowtolist/record-codec-2000](src/Test/RowToListCodec2000/RowToListCodec2000.purs) | — | — | — |
| [variant/open-dispatch-2000](src/Test/VariantDispatch2000/VariantDispatch2000.purs) | — | — | — |
| [fold/existential-stream-2000](src/Test/FoldStream2000/FoldStream2000.purs) | — | — | — |
| **Total WIP** | — | — | — |
| ↳ /C | — | — | — |
| ↳ μ/C | — | — | — |
| ↳ Q₂/C | — | — | — |
| ↳ Q₄/C | — | — | — |
| ↳ G/C | — | — | — |
| ↳ /JS | — | — | — |
| ↳ μ/JS | — | — | — |
| ↳ Q₂/JS | — | — | — |
| ↳ Q₄/JS | — | — | — |
| ↳ G/JS | — | — | — |
| **Total** | <strong>215.60 ms</strong> (n=146/151) | <strong>2206.78 ms</strong> (n=146/151) | <strong>318.57 ms</strong> (n=146/151) |
| ↳ /C | <strong>8.73x</strong> | <strong>89.39x</strong> | <strong>12.90x</strong> |
| ↳ μ/C | <strong>81.01x</strong> | <strong>3232086.04x</strong> | <strong>506161.66x</strong> |
| ↳ Q₂/C | <strong>47.51x</strong> | <strong>90.32x</strong> | <strong>9.66x</strong> |
| ↳ Q₄/C | <strong>615.08x</strong> | <strong>360171492.50x</strong> | <strong>73358576.67x</strong> |
| ↳ G/C | <strong>32.58x</strong> | <strong>125.12x</strong> | <strong>14.89x</strong> |
| ↳ /JS | <strong>0.67x</strong> | <strong>6.88x</strong> | <strong>0.99x</strong> |
| ↳ μ/JS | <strong>1.49x</strong> | <strong>8.14x</strong> | <strong>4.68x</strong> |
| ↳ Q₂/JS | <strong>0.77x</strong> | <strong>1.70x</strong> | <strong>0.19x</strong> |
| ↳ Q₄/JS | <strong>10.14x</strong> | <strong>591.96x</strong> | <strong>593.36x</strong> |
| ↳ G/JS | <strong>0.46x</strong> | <strong>1.75x</strong> | <strong>0.21x</strong> |

#### Rust

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/core-rust-dark.svg?v=9d5f6a0a">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/core-rust-light.svg?v=52815a44">
  <img alt="Rust core benchmarks total (lower is better, log scale)" src="docs/assets/charts/core-rust-light.svg?v=52815a44">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/core-rust-ratio-c-dark.svg?v=0bcc2ca9">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/core-rust-ratio-c-light.svg?v=ab7d32e6">
  <img alt="Rust core benchmarks ratio vs C (lower is better, log scale)" src="docs/assets/charts/core-rust-ratio-c-light.svg?v=ab7d32e6">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/core-rust-ratio-js-dark.svg?v=2328fbb5">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/core-rust-ratio-js-light.svg?v=4256a27a">
  <img alt="Rust core benchmarks ratio vs JS (lower is better, log scale)" src="docs/assets/charts/core-rust-ratio-js-light.svg?v=4256a27a">
</picture>

Rust Benchmark          | Hand-written PureScript<br>↓<br>[purust](https://github.com/0x000000000000000000001/purust) (WIP)<br>↓<br>Rust<br>↓<br>rustc -O3<br>+ thin LTO | Hand-written PureScript<br>↓<br>[sharpurs](https://github.com/0x000000000000000000001/sharpurs) (WIP)<br>↓<br>F# (adapted)<br>↓<br>[Fable (patched)](https://github.com/fable-compiler/fable)<br>↓<br>Rust<br>↓<br>rustc -O3<br>+ thin LTO | Hand-written F#<br>↓<br>[Fable](https://github.com/fable-compiler/fable)<br>↓<br>Rust<br>↓<br>rustc -O3<br>+ thin LTO | Hand-written FP-style Rust FFI<br>↓<br>[purust](https://github.com/0x000000000000000000001/purust) (WIP)<br>↓<br>Rust<br>↓<br>rustc -O3<br>+ thin LTO | Hand-written imperative Rust FFI<br>↓<br>[purust](https://github.com/0x000000000000000000001/purust) (WIP)<br>↓<br>Rust<br>↓<br>rustc -O3<br>+ thin LTO |
----------------------- | ------------------------- | -------------------------- | ------------------------------ | ------------------------ | ------------------------------ |
|  | <div align="center">**Stable**<br>↓</div> |  |  |  |  |
| [AST Evaluation](src/Test/AstTree/AstTree.purs) | 0.011 μs | 3.16 μs | 0.24 μs | 0.21 μs | 0.25 μs |
| ↳ /C | 0.12x | 32.94x | 2.45x | 2.24x | 2.64x |
| ↳ /JS | 0.043x | 12.16x | 0.91x | 0.83x | 0.97x |
| [Fibonacci](src/Test/Fib/Fib.purs) | 0.12 μs | 0.13 μs | 0.087 μs | 0.11 μs | 0.093 μs |
| ↳ /C | 1.51x | 1.72x | 1.11x | 1.45x | 1.19x |
| ↳ /JS | 0.39x | 0.45x | 0.29x | 0.38x | 0.31x |
| [List Processing](src/Test/ListOps/ListOps.purs) | 0.0022 μs | 336.23 μs | 16.73 μs | 10.41 μs | 0.46 μs |
| ↳ /C | 1.86x | 280195.31x | 13944.53x | 8672.79x | 380.16x |
| ↳ /JS | 0.00026x | 38.92x | 1.94x | 1.20x | 0.053x |
| [Tail Call Optimization](src/Test/TCO/TCO.purs) | 15.72 μs | 16.44 μs | 10.52 μs | 33.54 μs | 33.17 μs |
| ↳ /C | 0.48x | 0.51x | 0.32x | 1.03x | 1.02x |
| ↳ /JS | 0.084x | 0.088x | 0.056x | 0.18x | 0.18x |
| [Deep Record Updates](src/Test/Records/Records.purs) | 1.73 μs | 7766.90 μs | 114.34 μs | 104.60 μs | 3.27 μs |
| ↳ /C | 0.54x | 2404.61x | 35.40x | 32.38x | 1.01x |
| ↳ /JS | 0.023x | 104.48x | 1.54x | 1.41x | 0.044x |
| [Ackermann](src/Test/Ackermann/Ackermann.purs) | 16.76 μs | 15.61 μs | 17.78 μs | 17.13 μs | 16.36 μs |
| ↳ /C | 1.03x | 0.96x | 1.09x | 1.05x | 1.00x |
| ↳ /JS | 0.25x | 0.23x | 0.27x | 0.26x | 0.25x |
| [Church Numerals](src/Test/Church/Church.purs) | 0.0019 μs | 10302.62 μs | 2096.20 μs | 1045.05 μs | 0.013 μs |
| ↳ /C | 1.72x | 9366022.73x | 1905639.20x | 950049.72x | 11.91x |
| ↳ /JS | 0.0000015x | 8.11x | 1.65x | 0.82x | 0.000010x |
| [Prime Sieve](src/Test/Primes/Primes.purs) | 0.058 μs | 1916.24 μs | 116.71 μs | 77.34 μs | 0.71 μs |
| ↳ /C | 0.78x | 25895.20x | 1577.10x | 1045.18x | 9.55x |
| ↳ /JS | 0.0010x | 33.03x | 2.01x | 1.33x | 0.012x |
| [Red-Black Tree](src/Test/RBTree/RBTree.purs) | 1484.31 μs | 101435.83 μs | 51753.29 μs | 28341.25 μs | 29267.54 μs |
| ↳ /C | 0.41x | 28.00x | 14.29x | 7.82x | 8.08x |
| ↳ /JS | 0.018x | 1.20x | 0.61x | 0.34x | 0.35x |
| [Polymorphism](src/Test/Polymorphism/Polymorphism.purs) | 0.0018 μs | 1202211.04 μs | 7385.19 μs | 0.013 μs | 0.012 μs |
| ↳ /C | 1.53x | 1001842535.00x | 6154322.92x | 10.43x | 10.36x |
| ↳ /JS | 0.00000015x | 101.56x | 0.62x | 0.0000011x | 0.0000011x |
| [State Monad](src/Test/StateMonad/StateMonad.purs) | 0.0020 μs | 720.18 μs | 82.71 μs | 27.45 μs | 0.012 μs |
| ↳ /C | 1.80x | 654706.48x | 75191.46x | 24953.39x | 11.30x |
| ↳ /JS | 0.000042x | 15.21x | 1.75x | 0.58x | 0.00026x |
| [Lazy Evaluation](src/Test/LazyEvaluation/LazyEvaluation.purs) | 0.0020 μs | 20037.83 μs | 35584.04 μs | 21636.71 μs | 0.012 μs |
| ↳ /C | 1.80x | 18216212.73x | 32349129.09x | 19669734.55x | 11.36x |
| ↳ /JS | 0.00000014x | 1.43x | 2.53x | 1.54x | 0.00000089x |
| [Array Processing](src/Test/ArrayOps/ArrayOps.purs) | 0.0025 μs | 243.77 μs | 3.30 μs | 0.56 μs | 0.23 μs |
| ↳ /C | 1.77x | 174120.17x | 2353.87x | 397.98x | 162.37x |
| ↳ /JS | 0.00035x | 34.48x | 0.47x | 0.079x | 0.032x |
| [RowToList](src/Test/RowToList/RowToList.purs) | 0.0017 μs | 0.83 μs | 0.099 μs | 0.018 μs | 0.012 μs |
| ↳ /C | 1.44x | 692.85x | 82.42x | 14.70x | 10.25x |
| ↳ /JS | 0.049x | 23.75x | 2.83x | 0.50x | 0.35x |
| [array/map-10000](src/Test/ArrayMap10000/ArrayMap10000.purs) | 0.81 μs | 5017.71 μs | 60.80 μs | 2.22 μs | 4.05 μs |
| ↳ /C | 1.80x | 11150.46x | 135.11x | 4.93x | 9.00x |
| ↳ /JS | 0.0066x | 41.15x | 0.50x | 0.018x | 0.033x |
| [array/filter-10000](src/Test/ArrayFilter10000/ArrayFilter10000.purs) | 4.81 μs | 4495.72 μs | 37.50 μs | 5.66 μs | 4.23 μs |
| ↳ /C | 1.04x | 971.00x | 8.10x | 1.22x | 0.91x |
| ↳ /JS | 0.038x | 35.24x | 0.29x | 0.044x | 0.033x |
| [array/foldl-sum-10000](src/Test/ArrayFoldlSum10000/ArrayFoldlSum10000.purs) | 0.30 μs | 757.79 μs | 9.96 μs | 0.62 μs | 0.59 μs |
| ↳ /C | 1.03x | 2613.06x | 34.33x | 2.13x | 2.02x |
| ↳ /JS | 0.0042x | 10.79x | 0.14x | 0.0088x | 0.0084x |
| [array/sort-descending-10000](src/Test/ArraySortDescending10000/ArraySortDescending10000.purs) | 3.29 μs | 5567.62 μs | 56.34 μs | 5.11 μs | 4.91 μs |
| ↳ /C | 1.15x | 1953.55x | 19.77x | 1.79x | 1.72x |
| ↳ /JS | 0.0059x | 9.91x | 0.10x | 0.0091x | 0.0087x |
| [array/eq-neq-last-10000](src/Test/ArrayEqNeqLast10000/ArrayEqNeqLast10000.purs) | 0.69 μs | 571.99 μs | 4.65 μs | 2.57 μs | 4.47 μs |
| ↳ /C | 1.03x | 853.71x | 6.94x | 3.84x | 6.68x |
| ↳ /JS | 0.013x | 11.08x | 0.090x | 0.050x | 0.087x |
| [array/append-1000](src/Test/ArrayAppend1000/ArrayAppend1000.purs) | 0.18 μs | 953.71 μs | 11.42 μs | 0.35 μs | 0.32 μs |
| ↳ /C | 2.10x | 10962.19x | 131.21x | 4.02x | 3.72x |
| ↳ /JS | 0.0061x | 31.58x | 0.38x | 0.012x | 0.011x |
| [foldable/traverse-maybe-1000](src/Test/TraverseMaybe1000/TraverseMaybe1000.purs) | 0.087 μs | 828.30 μs | 37.31 μs | 7.30 μs | 0.44 μs |
| ↳ /C | 1.98x | 18825.05x | 848.05x | 165.82x | 10.08x |
| ↳ /JS | 0.0011x | 10.28x | 0.46x | 0.091x | 0.0055x |
| [foldable/traverse-maybe-fail-first-1000](src/Test/TraverseMaybeFailFirst1000/TraverseMaybeFailFirst1000.purs) | 0.0045 μs | 437.15 μs | 29.96 μs | 7.09 μs | 0.37 μs |
| ↳ /C | 3.47x | 336266.01x | 23045.06x | 5455.04x | 281.85x |
| ↳ /JS | 0.000066x | 6.40x | 0.44x | 0.10x | 0.0054x |
| [foldable/traverse-maybe-fail-last-1000](src/Test/TraverseMaybeFailLast1000/TraverseMaybeFailLast1000.purs) | 0.39 μs | 438.31 μs | 29.97 μs | 7.01 μs | 0.44 μs |
| ↳ /C | 1.16x | 1289.15x | 88.14x | 20.62x | 1.29x |
| ↳ /JS | 0.0058x | 6.44x | 0.44x | 0.10x | 0.0064x |
| [string/cu-length-unicode-1000](src/Test/StringCodeUnitsLengthUnicode1000/StringCodeUnitsLengthUnicode1000.purs) | 0.0029 μs | 3.56 μs | 1.97 μs | 1.56 μs | 1.62 μs |
| ↳ /C | 2.67x | 3238.27x | 1791.47x | 1418.74x | 1469.55x |
| ↳ /JS | 0.29x | 356.21x | 197.06x | 156.06x | 161.65x |
| [string/cp-length-unicode-1000](src/Test/StringCodePointsLengthUnicode1000/StringCodePointsLengthUnicode1000.purs) | 0.62 μs | 48.28 μs | 0.22 μs | 2.24 μs | 0.21 μs |
| ↳ /C | 0.51x | 39.25x | 0.18x | 1.82x | 0.17x |
| ↳ /JS | 0.017x | 1.29x | 0.0058x | 0.060x | 0.0057x |
| [string/indexOf-hit-10000](src/Test/StringIndexOfHit10000/StringIndexOfHit10000.purs) | 0.18 μs | 16.35 μs | 1.16 μs | 0.51 μs | 0.49 μs |
| ↳ /C | 0.17x | 14.73x | 1.05x | 0.46x | 0.44x |
| ↳ /JS | 0.97x | 86.05x | 6.12x | 2.70x | 2.58x |
| [string/indexOf-miss-10000](src/Test/StringIndexOfMiss10000/StringIndexOfMiss10000.purs) | 0.18 μs | 9.48 μs | 8.60 μs | 7.97 μs | 7.84 μs |
| ↳ /C | 0.14x | 7.46x | 6.77x | 6.27x | 6.17x |
| ↳ /JS | 0.0028x | 0.15x | 0.13x | 0.12x | 0.12x |
| [string/cp-take-unicode-1500](src/Test/StringTakeCodePointsUnicode1500/StringTakeCodePointsUnicode1500.purs) | 1.41 μs | 155.13 μs | 3.35 μs | 2.89 μs | 2.88 μs |
| ↳ /C | 2.10x | 231.54x | 5.01x | 4.31x | 4.30x |
| ↳ /JS | 0.031x | 3.43x | 0.074x | 0.064x | 0.064x |
| [string/split-1000](src/Test/StringSplit1000/StringSplit1000.purs) | 3.20 μs | 501.10 μs | 31.27 μs | 10.90 μs | 7.46 μs |
| ↳ /C | 1.35x | 210.54x | 13.14x | 4.58x | 3.13x |
| ↳ /JS | 0.022x | 3.45x | 0.22x | 0.075x | 0.051x |
| [string/concat-1000](src/Test/StringConcat1000/StringConcat1000.purs) | 0.89 μs | 1053.19 μs | 765.86 μs | 2.74 μs | 2.41 μs |
| ↳ /C | 0.93x | 1097.07x | 797.77x | 2.85x | 2.51x |
| ↳ /JS | 0.019x | 22.07x | 16.05x | 0.057x | 0.051x |
| [record/set-small-1000](src/Test/RecordSetSmall1000/RecordSetSmall1000.purs) | 0.0037 μs | 168.51 μs | 3.67 μs | 0.012 μs | 0.012 μs |
| ↳ /C | 3.05x | 140424.26x | 3061.10x | 10.10x | 9.92x |
| ↳ /JS | 0.0015x | 69.06x | 1.51x | 0.0050x | 0.0049x |
| [record/set-medium-1000](src/Test/RecordSetMedium1000/RecordSetMedium1000.purs) | 0.0045 μs | 199.11 μs | 5.80 μs | 0.012 μs | 0.012 μs |
| ↳ /C | 3.74x | 165922.85x | 4831.83x | 9.96x | 10.07x |
| ↳ /JS | 0.00099x | 43.76x | 1.27x | 0.0026x | 0.0027x |
| [record/set-large-1000](src/Test/RecordSetLarge1000/RecordSetLarge1000.purs) | 0.0046 μs | 223.89 μs | 6.39 μs | 0.012 μs | 0.012 μs |
| ↳ /C | 3.26x | 159919.55x | 4567.61x | 8.69x | 8.59x |
| ↳ /JS | 0.00065x | 31.85x | 0.91x | 0.0017x | 0.0017x |
| [st/ref-write-10000](src/Test/STRefWrite10000/STRefWrite10000.purs) | 0.0024 μs | 7804.19 μs | 0.59 μs | 4.73 μs | 4.45 μs |
| ↳ /C | 2.15x | 7094715.91x | 536.99x | 4298.35x | 4048.27x |
| ↳ /JS | 0.0000051x | 16.82x | 0.0013x | 0.010x | 0.0096x |
| [st/ref-modify-10000](src/Test/STRefModify10000/STRefModify10000.purs) | 0.0025 μs | 12103.04 μs | 52.31 μs | 4.75 μs | 4.45 μs |
| ↳ /C | 2.27x | 11002764.55x | 47556.52x | 4322.62x | 4046.44x |
| ↳ /JS | 0.0000049x | 23.58x | 0.10x | 0.0093x | 0.0087x |
| [effect/ref-write-10000](src/Test/EffectRefWrite10000/EffectRefWrite10000.purs) | 0.0023 μs | 7753.56 μs | 0.61 μs | 4.74 μs | 4.45 μs |
| ↳ /C | 2.13x | 7048693.18x | 554.31x | 4308.00x | 4046.02x |
| ↳ /JS | 0.000015x | 49.81x | 0.0039x | 0.030x | 0.029x |
| [effect/ref-modify-10000](src/Test/EffectRefModify10000/EffectRefModify10000.purs) | 0.0025 μs | 11755.79 μs | 50.52 μs | 4.70 μs | 4.45 μs |
| ↳ /C | 2.25x | 10687082.73x | 45929.51x | 4275.65x | 4048.56x |
| ↳ /JS | 0.000012x | 55.49x | 0.24x | 0.022x | 0.021x |
| [pure/pattern-match-10000](src/Test/PurePatternMatch10000/PurePatternMatch10000.purs) | 7.80 μs | 1439.73 μs | 17.43 μs | 4.70 μs | 4.91 μs |
| ↳ /C | 1.66x | 306.98x | 3.72x | 1.00x | 1.05x |
| ↳ /JS | 0.063x | 11.58x | 0.14x | 0.038x | 0.040x |
| [pure/mutual-rec-1000](src/Test/PureMutualRec1000/PureMutualRec1000.purs) | 9.35 μs | 3131.00 μs | 25.78 μs | 30.12 μs | 25.04 μs |
| ↳ /C | 0.31x | 102.45x | 0.84x | 0.99x | 0.82x |
| ↳ /JS | 0.10x | 34.80x | 0.29x | 0.33x | 0.28x |
| [pure/ackermann-cps-3-3](src/Test/PureAckermannCps33/PureAckermannCps33.purs) | 1.38 μs | 206.66 μs | 21.55 μs | 8.32 μs | 2.28 μs |
| ↳ /C | 1.22x | 182.89x | 19.07x | 7.36x | 2.02x |
| ↳ /JS | 0.047x | 7.03x | 0.73x | 0.28x | 0.078x |
| [pure/list-cons-100000](src/Test/PureListCons100000/PureListCons100000.purs) | 69.98 μs | 59885.17 μs | 1464.17 μs | 538.96 μs | 145.63 μs |
| ↳ /C | 0.89x | 757.66x | 18.52x | 6.82x | 1.84x |
| ↳ /JS | 0.092x | 78.60x | 1.92x | 0.71x | 0.19x |
| [array/mapMaybe-10000](src/Test/ArrayMapMaybe10000/ArrayMapMaybe10000.purs) | 3.11 μs | 7261.88 μs | 43.66 μs | 6.30 μs | 5.55 μs |
| ↳ /C | 1.16x | 2699.58x | 16.23x | 2.34x | 2.06x |
| ↳ /JS | 0.013x | 29.37x | 0.18x | 0.025x | 0.022x |
| [array/concat-100x100](src/Test/ArrayConcat100x100/ArrayConcat100x100.purs) | 0.98 μs | 4813.82 μs | 57.67 μs | 2.25 μs | 2.20 μs |
| ↳ /C | 0.78x | 3820.49x | 45.77x | 1.78x | 1.75x |
| ↳ /JS | 0.0065x | 31.88x | 0.38x | 0.015x | 0.015x |
| [array/zip-unzip-10000](src/Test/ArrayZipUnzip10000/ArrayZipUnzip10000.purs) | 0.89 μs | 23889.17 μs | 195.33 μs | 24.62 μs | 24.94 μs |
| ↳ /C | 0.17x | 4611.81x | 37.71x | 4.75x | 4.82x |
| ↳ /JS | 0.00086x | 23.01x | 0.19x | 0.024x | 0.024x |
| [array/st-push-10000](src/Test/ArraySTPush10000/ArraySTPush10000.purs) | 3.24 μs | 12825.50 μs | 64.11 μs | 9.63 μs | 11.63 μs |
| ↳ /C | 0.72x | 2869.24x | 14.34x | 2.15x | 2.60x |
| ↳ /JS | 0.0046x | 18.19x | 0.091x | 0.014x | 0.017x |
| [st/array-peek-poke-10000](src/Test/STArrayPeekPoke10000/STArrayPeekPoke10000.purs) | 1.29 μs | 18482.25 μs | 102.84 μs | 3.05 μs | 2.99 μs |
| ↳ /C | 0.81x | 11551.41x | 64.28x | 1.91x | 1.87x |
| ↳ /JS | 0.0017x | 24.94x | 0.14x | 0.0041x | 0.0040x |
| [foreign-object/fromFoldable-1000](src/Test/ForeignObjectFromFoldable1000/ForeignObjectFromFoldable1000.purs) | 6.69 μs | 819.35 μs | 191.79 μs | 37.22 μs | 11.09 μs |
| ↳ /C | 1.58x | 194.16x | 45.45x | 8.82x | 2.63x |
| ↳ /JS | 0.052x | 6.35x | 1.49x | 0.29x | 0.086x |
| [foreign-object/lookup-loop-1000](src/Test/ForeignObjectLookupLoop1000/ForeignObjectLookupLoop1000.purs) | 4.00 μs | 331.26 μs | 72.80 μs | 6.47 μs | 6.34 μs |
| ↳ /C | 1.38x | 113.84x | 25.02x | 2.22x | 2.18x |
| ↳ /JS | 0.14x | 11.84x | 2.60x | 0.23x | 0.23x |
| [foreign-object/union-1000](src/Test/ForeignObjectUnion1000/ForeignObjectUnion1000.purs) | 8.44 μs | 1138.93 μs | 190.81 μs | 43.16 μs | 28.38 μs |
| ↳ /C | 0.74x | 100.43x | 16.83x | 3.81x | 2.50x |
| ↳ /JS | 0.029x | 3.92x | 0.66x | 0.15x | 0.098x |
| [foreign-object/map-filter-1000](src/Test/ForeignObjectMapFilter1000/ForeignObjectMapFilter1000.purs) | 2.09 μs | 1003.69 μs | 95.49 μs | 39.86 μs | 6.23 μs |
| ↳ /C | 0.51x | 246.00x | 23.40x | 9.77x | 1.53x |
| ↳ /JS | 0.011x | 5.31x | 0.51x | 0.21x | 0.033x |
| [string/uncons-countPrefix-1k](src/Test/StringUnconsCountPrefix1k/StringUnconsCountPrefix1k.purs) | 0.86 μs | 3169.33 μs | 19.64 μs | 1.10 μs | 0.51 μs |
| ↳ /C | 1.72x | 6338.67x | 39.28x | 2.20x | 1.01x |
| ↳ /JS | 0.092x | 336.45x | 2.09x | 0.12x | 0.054x |
| [string/replace-all-1k](src/Test/StringReplaceAll1k/StringReplaceAll1k.purs) | 1.09 μs | 138.10 μs | 3.01 μs | 1.29 μs | 0.63 μs |
| ↳ /C | 0.51x | 64.53x | 1.41x | 0.60x | 0.29x |
| ↳ /JS | 0.044x | 5.60x | 0.12x | 0.052x | 0.026x |
| [string/toLower-1k](src/Test/StringToLower1k/StringToLower1k.purs) | 0.067 μs | 109.44 μs | 1.62 μs | 0.59 μs | 0.059 μs |
| ↳ /C | 1.43x | 2328.58x | 34.53x | 12.56x | 1.25x |
| ↳ /JS | 0.0050x | 8.10x | 0.12x | 0.044x | 0.0043x |
| [string/show-escapes-1k](src/Test/StringShowEscapes1k/StringShowEscapes1k.purs) | 0.55 μs | 145.93 μs | 18.30 μs | 1.80 μs | 0.94 μs |
| ↳ /C | 1.02x | 270.24x | 33.89x | 3.34x | 1.74x |
| ↳ /JS | 0.021x | 5.53x | 0.69x | 0.068x | 0.036x |
| [string/regex-tokenize-1k](src/Test/StringRegexTokenize1k/StringRegexTokenize1k.purs) | 9.85 μs | 1294.73 μs | 68.08 μs | 10.12 μs | 9.35 μs |
| ↳ /C | 0.10x | 13.21x | 0.69x | 0.10x | 0.095x |
| ↳ /JS | 0.40x | 52.29x | 2.75x | 0.41x | 0.38x |
| [foldable/traverse-effect-1000](src/Test/FoldableTraverseEffect1000/FoldableTraverseEffect1000.purs) | 0.30 μs | 1820.52 μs | 10.01 μs | 0.43 μs | 0.43 μs |
| ↳ /C | 1.04x | 6277.66x | 34.53x | 1.49x | 1.48x |
| ↳ /JS | 0.0017x | 10.46x | 0.058x | 0.0025x | 0.0025x |
| [foldable/foldMap-string-100](src/Test/FoldableFoldMapString100/FoldableFoldMapString100.purs) | 0.27 μs | 82.24 μs | 18.90 μs | 2.05 μs | 0.87 μs |
| ↳ /C | 0.099x | 29.69x | 6.82x | 0.74x | 0.31x |
| ↳ /JS | 0.039x | 11.78x | 2.71x | 0.29x | 0.12x |
| [unfoldable/unfoldr-range-10000](src/Test/UnfoldableUnfoldrRange10000/UnfoldableUnfoldrRange10000.purs) | 0.77 μs | 6445.50 μs | 105.09 μs | 10.54 μs | 2.47 μs |
| ↳ /C | 0.66x | 5462.29x | 89.06x | 8.94x | 2.09x |
| ↳ /JS | 0.0026x | 22.08x | 0.36x | 0.036x | 0.0085x |
| [exceptions/try-loop-100](src/Test/ExceptionsTryLoop100/ExceptionsTryLoop100.purs) | 0.042 μs | 165.86 μs | 1.21 μs | 0.051 μs | 0.048 μs |
| ↳ /C | 0.0043x | 17.01x | 0.12x | 0.0052x | 0.0049x |
| ↳ /JS | 0.0065x | 26.00x | 0.19x | 0.0080x | 0.0075x |
| [exceptions/throw-catch-loop-100](src/Test/ExceptionsThrowCatchLoop100/ExceptionsThrowCatchLoop100.purs) | 4.00 μs | 1636.43 μs | 792.25 μs | 537.20 μs | 510.25 μs |
| ↳ /C | 0.13x | 51.75x | 25.06x | 16.99x | 16.14x |
| ↳ /JS | 0.012x | 4.96x | 2.40x | 1.63x | 1.55x |
| [int/fromString-loop-1000](src/Test/IntFromStringLoop1000/IntFromStringLoop1000.purs) | 2.12 μs | 228.45 μs | 10.09 μs | 1.69 μs | 1.51 μs |
| ↳ /C | 0.28x | 29.98x | 1.32x | 0.22x | 0.20x |
| ↳ /JS | 0.072x | 7.73x | 0.34x | 0.057x | 0.051x |
| [number/math-chain-10000](src/Test/NumberMathChain10000/NumberMathChain10000.purs) | 36.93 μs | 10328.50 μs | 36.32 μs | 37.44 μs | 36.00 μs |
| ↳ /C | 1.08x | 301.39x | 1.06x | 1.09x | 1.05x |
| ↳ /JS | 0.25x | 70.60x | 0.25x | 0.26x | 0.25x |
| [record/merge-show-1000](src/Test/RecordMergeShow1000/RecordMergeShow1000.purs) | 34.11 μs | 8982.29 μs | 818.45 μs | 84.88 μs | 56.93 μs |
| ↳ /C | 0.29x | 76.69x | 6.99x | 0.72x | 0.49x |
| ↳ /JS | 0.11x | 29.12x | 2.65x | 0.28x | 0.18x |
| [map/ordered-ops-1000](src/Test/MapOrderedOps1000/MapOrderedOps1000.purs) | 62.49 μs | 8472.83 μs | 188.93 μs | 106.14 μs | 43.62 μs |
| ↳ /C | 1.85x | 250.90x | 5.59x | 3.14x | 1.29x |
| ↳ /JS | 0.17x | 23.36x | 0.52x | 0.29x | 0.12x |
| [ast/rewrite-10000](src/Test/AstRewrite10000/AstRewrite10000.purs) | 32.13 μs | 2170.52 μs | 100.64 μs | 51.18 μs | 26.96 μs |
| ↳ /C | 1.17x | 79.27x | 3.68x | 1.87x | 0.98x |
| ↳ /JS | 0.18x | 11.99x | 0.56x | 0.28x | 0.15x |
| [enum/enumFromTo-10000](src/Test/EnumFromTo10000/EnumFromTo10000.purs) | 0.78 μs | 12228.08 μs | 70.16 μs | 2.10 μs | 2.40 μs |
| ↳ /C | 0.66x | 10275.70x | 58.96x | 1.76x | 2.01x |
| ↳ /JS | 0.0013x | 19.75x | 0.11x | 0.0034x | 0.0039x |
| [functions/curried-5-loop-10000](src/Test/FunctionsCurried5Loop10000/FunctionsCurried5Loop10000.purs) | 31.14 μs | 13378.33 μs | 244.50 μs | 145.72 μs | 28.88 μs |
| ↳ /C | 0.82x | 352.53x | 6.44x | 3.84x | 0.76x |
| ↳ /JS | 0.20x | 87.55x | 1.60x | 0.95x | 0.19x |
| [functions/uncurried-fn5-loop-10000](src/Test/FunctionsUncurriedFn5Loop10000/FunctionsUncurriedFn5Loop10000.purs) | 31.83 μs | 13434.67 μs | 45.84 μs | 39.14 μs | 28.88 μs |
| ↳ /C | 0.84x | 353.08x | 1.20x | 1.03x | 0.76x |
| ↳ /JS | 0.39x | 165.64x | 0.57x | 0.48x | 0.36x |
| [number/fromString-loop-1000](src/Test/NumberFromStringLoop1000/NumberFromStringLoop1000.purs) | 4.71 μs | 545.14 μs | 13.30 μs | 5.61 μs | 5.52 μs |
| ↳ /C | 0.39x | 44.94x | 1.10x | 0.46x | 0.45x |
| ↳ /JS | 0.13x | 15.36x | 0.37x | 0.16x | 0.16x |
| [number/show-loop-1000](src/Test/NumberShowLoop1000/NumberShowLoop1000.purs) | 2.32 μs | 451.33 μs | 59.57 μs | 29.35 μs | 24.39 μs |
| ↳ /C | 0.029x | 5.58x | 0.74x | 0.36x | 0.30x |
| ↳ /JS | 0.034x | 6.66x | 0.88x | 0.43x | 0.36x |
| [foldable/find-last-10000](src/Test/FoldableFindLast10000/FoldableFindLast10000.purs) | 2.49 μs | 2666.62 μs | 80.39 μs | 2.44 μs | 2.33 μs |
| ↳ /C | 0.55x | 595.23x | 17.94x | 0.55x | 0.52x |
| ↳ /JS | 0.011x | 11.75x | 0.35x | 0.011x | 0.010x |
| [foldable/traverseWithIndex-10000](src/Test/FoldableTraverseWithIndex10000/FoldableTraverseWithIndex10000.purs) | 7.18 μs | 10597.04 μs | 35.91 μs | 8.81 μs | 6.57 μs |
| ↳ /C | 1.23x | 1814.56x | 6.15x | 1.51x | 1.13x |
| ↳ /JS | 0.0066x | 9.75x | 0.033x | 0.0081x | 0.0060x |
| [array/nub-1000](src/Test/ArrayNub1000/ArrayNub1000.purs) | 0.58 μs | 3626.14 μs | 17.63 μs | 9.56 μs | 5.01 μs |
| ↳ /C | 1.36x | 8432.87x | 41.01x | 22.22x | 11.66x |
| ↳ /JS | 0.0022x | 13.93x | 0.068x | 0.037x | 0.019x |
| [string/sort-100](src/Test/StringSort100/StringSort100.purs) | 1.34 μs | 158.84 μs | 3.51 μs | 1.91 μs | 1.28 μs |
| ↳ /C | 0.71x | 84.49x | 1.87x | 1.02x | 0.68x |
| ↳ /JS | 0.089x | 10.57x | 0.23x | 0.13x | 0.085x |
| [string/fromCodePointArray-1k](src/Test/StringFromCodePointArray1k/StringFromCodePointArray1k.purs) | 1.29 μs | 107.89 μs | 2.58 μs | 1.38 μs | 1.29 μs |
| ↳ /C | 1.41x | 117.28x | 2.80x | 1.50x | 1.40x |
| ↳ /JS | 0.036x | 2.98x | 0.071x | 0.038x | 0.036x |
| [lazy/chain-100](src/Test/LazyChain100/LazyChain100.purs) | 11.66 μs | 1814.04 μs | 342.47 μs | 116.51 μs | 7.23 μs |
| ↳ /C | 1.24x | 193.60x | 36.55x | 12.43x | 0.77x |
| ↳ /JS | 0.10x | 16.08x | 3.04x | 1.03x | 0.064x |
| [transformers/state-except-eval-1000](src/Test/TransformersStateExceptEval1000/TransformersStateExceptEval1000.purs) | 1.52 μs | 3350.20 μs | 118.68 μs | 2.29 μs | 2.10 μs |
| ↳ /C | 0.68x | 1502.33x | 53.22x | 1.03x | 0.94x |
| ↳ /JS | 0.0092x | 20.26x | 0.72x | 0.014x | 0.013x |
| [transformers/reader-state-effect-1000](src/Test/TransformersReaderStateEffect1000/TransformersReaderStateEffect1000.purs) | 1.72 μs | 4709.61 μs | 187.18 μs | 0.33 μs | 0.35 μs |
| ↳ /C | 1.58x | 4320.75x | 171.72x | 0.30x | 0.32x |
| ↳ /JS | 0.0053x | 14.46x | 0.57x | 0.0010x | 0.0011x |
| [transformers/writer-tell-1000](src/Test/TransformersWriterTell1000/TransformersWriterTell1000.purs) | 3.83 μs | 989.53 μs | 49.45 μs | 5.67 μs | 3.87 μs |
| ↳ /C | 0.94x | 243.73x | 12.18x | 1.40x | 0.95x |
| ↳ /JS | 0.063x | 16.26x | 0.81x | 0.093x | 0.064x |
| [either/traverse-either-1000](src/Test/EitherTraverse1000/EitherTraverse1000.purs) | 1.50 μs | 1165.10 μs | 7.58 μs | 3.54 μs | 3.13 μs |
| ↳ /C | 0.48x | 369.87x | 2.41x | 1.12x | 0.99x |
| ↳ /JS | 0.0095x | 7.39x | 0.048x | 0.022x | 0.020x |
| [tailrec/tailRecM-either-10000](src/Test/TailRecMEither10000/TailRecMEither10000.purs) | 17.27 μs | 10721.46 μs | 100.77 μs | 31.71 μs | 31.79 μs |
| ↳ /C | 0.54x | 333.79x | 3.14x | 0.99x | 0.99x |
| ↳ /JS | 0.15x | 90.63x | 0.85x | 0.27x | 0.27x |
| [tailrec/tailRecM-effect-10000](src/Test/TailRecMEffect10000/TailRecMEffect10000.purs) | 15.99 μs | 20467.58 μs | 58.49 μs | 30.86 μs | 28.91 μs |
| ↳ /C | 0.51x | 656.64x | 1.88x | 0.99x | 0.93x |
| ↳ /JS | 0.026x | 33.35x | 0.095x | 0.050x | 0.047x |
| [map/string-keys-1000](src/Test/MapStringKeys1000/MapStringKeys1000.purs) | 23.73 μs | 8395.54 μs | 522.46 μs | 169.57 μs | 31.83 μs |
| ↳ /C | 1.53x | 539.56x | 33.58x | 10.90x | 2.05x |
| ↳ /JS | 0.047x | 16.80x | 1.05x | 0.34x | 0.064x |
| [map/composite-key-1000](src/Test/MapCompositeKey1000/MapCompositeKey1000.purs) | 15.81 μs | 14478.54 μs | 255.53 μs | 74.83 μs | 29.64 μs |
| ↳ /C | 1.14x | 1042.37x | 18.40x | 5.39x | 2.13x |
| ↳ /JS | 0.020x | 18.01x | 0.32x | 0.093x | 0.037x |
| [set/ops-1000](src/Test/SetOps1000/SetOps1000.purs) | 3.64 μs | 17212.21 μs | 460.68 μs | 44.11 μs | 4.05 μs |
| ↳ /C | 0.49x | 2294.96x | 61.42x | 5.88x | 0.54x |
| ↳ /JS | 0.0042x | 20.07x | 0.54x | 0.051x | 0.0047x |
| [parser/combinator-expr-100](src/Test/ParserCombinatorExpr100/ParserCombinatorExpr100.purs) | 3.03 μs | 10641.25 μs | 774.83 μs | 11.62 μs | 2.34 μs |
| ↳ /C | 1.23x | 4325.71x | 314.97x | 4.73x | 0.95x |
| ↳ /JS | 0.0050x | 17.63x | 1.28x | 0.019x | 0.0039x |
| [graph/bfs-topo-500](src/Test/GraphBfsTopo500/GraphBfsTopo500.purs) | 2.40 μs | 4942.65 μs | 145.27 μs | 21.65 μs | 1.54 μs |
| ↳ /C | 1.45x | 2995.54x | 88.04x | 13.12x | 0.93x |
| ↳ /JS | 0.0071x | 14.75x | 0.43x | 0.065x | 0.0046x |
| [list/pipeline-10000](src/Test/ListPipeline10000/ListPipeline10000.purs) | 7.64 μs | 7455.12 μs | 443.69 μs | 145.36 μs | 14.56 μs |
| ↳ /C | 0.54x | 523.17x | 31.14x | 10.20x | 1.02x |
| ↳ /JS | 0.026x | 25.64x | 1.53x | 0.50x | 0.050x |
| [list/sort-groupby-2000](src/Test/ListSortGroupBy2000/ListSortGroupBy2000.purs) | 13.99 μs | 5624.52 μs | 107.23 μs | 228.61 μs | 9.81 μs |
| ↳ /C | 0.60x | 243.17x | 4.64x | 9.88x | 0.42x |
| ↳ /JS | 0.027x | 10.71x | 0.20x | 0.44x | 0.019x |
| [array/sortWith-records-2000](src/Test/ArraySortWithRecords2000/ArraySortWithRecords2000.purs) | 18.83 μs | 5322.71 μs | 102.76 μs | 24.42 μs | 23.63 μs |
| ↳ /C | 0.43x | 120.78x | 2.33x | 0.55x | 0.54x |
| ↳ /JS | 0.037x | 10.56x | 0.20x | 0.048x | 0.047x |
| [array/partition-span-5000](src/Test/ArrayPartitionSpan5000/ArrayPartitionSpan5000.purs) | 4.01 μs | 1921.64 μs | 25.69 μs | 7.48 μs | 14.53 μs |
| ↳ /C | 0.25x | 119.36x | 1.60x | 0.46x | 0.90x |
| ↳ /JS | 0.050x | 24.01x | 0.32x | 0.093x | 0.18x |
| [array/st-splice-sort-5000](src/Test/ArraySTSpliceSort5000/ArraySTSpliceSort5000.purs) | 43.15 μs | 9995.88 μs | 134.47 μs | 65.79 μs | 54.41 μs |
| ↳ /C | 0.34x | 79.77x | 1.07x | 0.53x | 0.43x |
| ↳ /JS | 0.080x | 18.51x | 0.25x | 0.12x | 0.10x |
| [typeclass/generic-eq-ord-show-2000](src/Test/TypeclassGeneric2000/TypeclassGeneric2000.purs) | 16.03 μs | 4811.96 μs | 54.39 μs | 11.16 μs | 5.56 μs |
| ↳ /C | 0.83x | 248.17x | 2.81x | 0.58x | 0.29x |
| ↳ /JS | 0.050x | 15.12x | 0.17x | 0.035x | 0.017x |
| [typeclass/polymorphic-dispatch-10000](src/Test/TypeclassPolyDispatch10000/TypeclassPolyDispatch10000.purs) | 7.23 μs | 5201.08 μs | 69.03 μs | 7.88 μs | 6.24 μs |
| ↳ /C | 1.05x | 758.18x | 10.06x | 1.15x | 0.91x |
| ↳ /JS | 0.021x | 15.39x | 0.20x | 0.023x | 0.018x |
| [record/builder-rowops-1000](src/Test/RecordBuilderRowOps1000/RecordBuilderRowOps1000.purs) | 1.20 μs | 7091.17 μs | 724.64 μs | 160.92 μs | 2.43 μs |
| ↳ /C | 0.45x | 2675.91x | 273.45x | 60.72x | 0.92x |
| ↳ /JS | 0.0027x | 15.78x | 1.61x | 0.36x | 0.0054x |
| [int/bits-hash-10000](src/Test/IntBitsHash10000/IntBitsHash10000.purs) | 56.42 μs | 8369.19 μs | 121.01 μs | 117.43 μs | 109.08 μs |
| ↳ /C | 0.52x | 77.07x | 1.11x | 1.08x | 1.00x |
| ↳ /JS | 0.55x | 81.54x | 1.18x | 1.14x | 1.06x |
| [string/char-enum-fold-2000](src/Test/StringCharEnumFold2000/StringCharEnumFold2000.purs) | 9.54 μs | 4326.52 μs | 14.66 μs | 10.16 μs | 6.26 μs |
| ↳ /C | 1.52x | 688.94x | 2.34x | 1.62x | 1.00x |
| ↳ /JS | 0.13x | 57.17x | 0.19x | 0.13x | 0.083x |
| [string/regex-replace-fn-500](src/Test/StringRegexReplaceFn500/StringRegexReplaceFn500.purs) | 116.49 μs | 2923.55 μs | 496.12 μs | 188.87 μs | 134.86 μs |
| ↳ /C | 0.21x | 5.16x | 0.88x | 0.33x | 0.24x |
| ↳ /JS | 0.38x | 9.66x | 1.64x | 0.62x | 0.45x |
| [foldable/foldM-effect-5000](src/Test/FoldableFoldMEffect5000/FoldableFoldMEffect5000.purs) | 10.31 μs | 8611.33 μs | 36.50 μs | 26.47 μs | 25.05 μs |
| ↳ /C | 0.37x | 310.54x | 1.32x | 0.95x | 0.90x |
| ↳ /JS | 0.021x | 17.35x | 0.074x | 0.053x | 0.050x |
| [closures/compose-chain-5000](src/Test/ClosuresComposeChain5000/ClosuresComposeChain5000.purs) | 8.57 μs | 2009.64 μs | 101.62 μs | 30.35 μs | 6.66 μs |
| ↳ /C | 1.29x | 302.20x | 15.28x | 4.56x | 1.00x |
| ↳ /JS | 0.13x | 30.27x | 1.53x | 0.46x | 0.10x |
| [map/union-with-asymmetric-2000](src/Test/MapUnionWithAsymmetric2000/MapUnionWithAsymmetric2000.purs) | 17.98 μs | 38912.25 μs | 947.47 μs | 186.70 μs | 44.85 μs |
| ↳ /C | 1.09x | 2348.36x | 57.18x | 11.27x | 2.71x |
| ↳ /JS | 0.011x | 23.41x | 0.57x | 0.11x | 0.027x |
| [ast/traverse-state-2000](src/Test/AstTraverseState2000/AstTraverseState2000.purs) | 18.49 μs | 6423.94 μs | 340.43 μs | 25.82 μs | 23.75 μs |
| ↳ /C | 1.25x | 436.11x | 23.11x | 1.75x | 1.61x |
| ↳ /JS | 0.058x | 20.24x | 1.07x | 0.081x | 0.075x |
| [list/sort-guard-struct-1000](src/Test/ListSortGuardStruct1000/ListSortGuardStruct1000.purs) | 13.47 μs | 13021.96 μs | 469.80 μs | 9.98 μs | 5.51 μs |
| ↳ /C | 2.62x | 2533.45x | 91.40x | 1.94x | 1.07x |
| ↳ /JS | 0.015x | 14.86x | 0.54x | 0.011x | 0.0063x |
| [perceus/rbtree-ck-2000](src/Test/PerceusRBTreeCk2000/PerceusRBTreeCk2000.purs) | 108.33 μs | 79886.83 μs | 663.71 μs | 326.82 μs | 116.72 μs |
| ↳ /C | 1.44x | 1059.93x | 8.81x | 4.34x | 1.55x |
| ↳ /JS | 0.12x | 91.08x | 0.76x | 0.37x | 0.13x |
| [perceus/deriv-6](src/Test/PerceusDeriv6/PerceusDeriv6.purs) | 71.19 μs | 2367.51 μs | 209.49 μs | 160.30 μs | 72.00 μs |
| ↳ /C | 1.13x | 37.66x | 3.33x | 2.55x | 1.15x |
| ↳ /JS | 0.14x | 4.72x | 0.42x | 0.32x | 0.14x |
| [perceus/cfold-12](src/Test/PerceusCFold12/PerceusCFold12.purs) | 237.49 μs | 5182.54 μs | 519.25 μs | 485.70 μs | 176.59 μs |
| ↳ /C | 1.40x | 30.63x | 3.07x | 2.87x | 1.04x |
| ↳ /JS | 0.45x | 9.86x | 0.99x | 0.92x | 0.34x |
| [perceus/nqueens-9](src/Test/PerceusNQueens9/PerceusNQueens9.purs) | 311.53 μs | 511984.42 μs | 944.13 μs | 418.10 μs | 281.35 μs |
| ↳ /C | 0.94x | 1547.06x | 2.85x | 1.26x | 0.85x |
| ↳ /JS | 0.14x | 232.11x | 0.43x | 0.19x | 0.13x |
| [perceus/quicksort-st-4000](src/Test/PerceusQuicksortST4000/PerceusQuicksortST4000.purs) | 71.94 μs | 173801.00 μs | 142.22 μs | 242.08 μs | 52.80 μs |
| ↳ /C | 1.02x | 2462.82x | 2.02x | 3.43x | 0.75x |
| ↳ /JS | 0.0078x | 18.88x | 0.015x | 0.026x | 0.0057x |
| [vm/stack-machine-5000](src/Test/VmStackMachine5000/VmStackMachine5000.purs) | 7.60 μs | 14219.67 μs | 8.81 μs | 46.37 μs | 5.94 μs |
| ↳ /C | 1.33x | 2499.06x | 1.55x | 8.15x | 1.04x |
| ↳ /JS | 0.0080x | 14.90x | 0.0092x | 0.049x | 0.0062x |
| [vm/brainfuck-interp](src/Test/VmBrainfuckInterp/VmBrainfuckInterp.purs) | 26.23 μs | 51543.58 μs | 40.10 μs | 97.34 μs | 20.93 μs |
| ↳ /C | 0.71x | 1393.82x | 1.08x | 2.63x | 0.57x |
| ↳ /JS | 0.0090x | 17.64x | 0.014x | 0.033x | 0.0072x |
| [dsl/expr-eval-500](src/Test/DslExprEval500/DslExprEval500.purs) | 86.61 μs | 38901.79 μs | 1826.20 μs | 171.14 μs | 48.33 μs |
| ↳ /C | 1.81x | 811.30x | 38.09x | 3.57x | 1.01x |
| ↳ /JS | 0.058x | 26.20x | 1.23x | 0.12x | 0.033x |
| [dsl/regex-deriv-500](src/Test/DslRegexDeriv500/DslRegexDeriv500.purs) | 143.57 μs | 14158.38 μs | 480.45 μs | 349.85 μs | 190.73 μs |
| ↳ /C | 1.17x | 115.64x | 3.92x | 2.86x | 1.56x |
| ↳ /JS | 0.093x | 9.13x | 0.31x | 0.23x | 0.12x |
| [dsl/free-run-2000](src/Test/DslFreeRun2000/DslFreeRun2000.purs) | 5.03 μs | 2857.43 μs | 218.31 μs | 77.63 μs | 4.96 μs |
| ↳ /C | 0.93x | 529.15x | 40.43x | 14.38x | 0.92x |
| ↳ /JS | 0.025x | 14.15x | 1.08x | 0.38x | 0.025x |
| [dp/edit-distance-80](src/Test/DpEditDistance80/DpEditDistance80.purs) | 9.50 μs | 62178.92 μs | 22.20 μs | 24.85 μs | 13.88 μs |
| ↳ /C | 0.85x | 5546.74x | 1.98x | 2.22x | 1.24x |
| ↳ /JS | 0.0027x | 17.46x | 0.0062x | 0.0070x | 0.0039x |
| [dp/matrix-chain-40](src/Test/DpMatrixChain40/DpMatrixChain40.purs) | 5.34 μs | 32981.75 μs | 7.21 μs | 504.60 μs | 6.98 μs |
| ↳ /C | 1.40x | 8633.97x | 1.89x | 132.09x | 1.83x |
| ↳ /JS | 0.0031x | 19.24x | 0.0042x | 0.29x | 0.0041x |
| [dp/wildcard-match-100](src/Test/DpWildcardMatch100/DpWildcardMatch100.purs) | 39.60 μs | 120312.92 μs | 74.29 μs | 78.72 μs | 64.81 μs |
| ↳ /C | 0.99x | 3001.07x | 1.85x | 1.96x | 1.62x |
| ↳ /JS | 0.0079x | 23.88x | 0.015x | 0.016x | 0.013x |
| [sim/game-of-life-32](src/Test/SimGameOfLife32/SimGameOfLife32.purs) | 28.52 μs | 192001.88 μs | 53.26 μs | 56.77 μs | 41.41 μs |
| ↳ /C | 1.08x | 7264.54x | 2.02x | 2.15x | 1.57x |
| ↳ /JS | 0.0027x | 17.87x | 0.0050x | 0.0053x | 0.0039x |
| [game/sudoku-solver](src/Test/GameSudokuSolver/GameSudokuSolver.purs) | 53.87 μs | 139383.17 μs | 130.63 μs | 177.93 μs | 49.83 μs |
| ↳ /C | 1.42x | 3678.63x | 3.45x | 4.70x | 1.32x |
| ↳ /JS | 0.010x | 27.04x | 0.025x | 0.035x | 0.0097x |
| [graph/grid-dijkstra-24](src/Test/GraphGridDijkstra24/GraphGridDijkstra24.purs) | 8.93 μs | 20944.67 μs | 18.72 μs | 128.94 μs | 6.44 μs |
| ↳ /C | 1.55x | 3636.23x | 3.25x | 22.39x | 1.12x |
| ↳ /JS | 0.0081x | 18.95x | 0.017x | 0.12x | 0.0058x |
| [graph/kruskal-uf-1000](src/Test/GraphKruskalUf1000/GraphKruskalUf1000.purs) | 25.41 μs | 21838.21 μs | 135.80 μs | 460.03 μs | 37.16 μs |
| ↳ /C | 0.47x | 405.46x | 2.52x | 8.54x | 0.69x |
| ↳ /JS | 0.020x | 17.19x | 0.11x | 0.36x | 0.029x |
| [graph/huffman-tree-1000](src/Test/GraphHuffmanTree1000/GraphHuffmanTree1000.purs) | 8.47 μs | 9347.48 μs | 22.98 μs | 121.32 μs | 5.25 μs |
| ↳ /C | 2.01x | 2220.30x | 5.46x | 28.82x | 1.25x |
| ↳ /JS | 0.022x | 24.18x | 0.059x | 0.31x | 0.014x |
| [graph/word-ladder-bfs](src/Test/GraphWordLadderBfs/GraphWordLadderBfs.purs) | 9.99 μs | 6929.56 μs | 530.85 μs | 182.57 μs | 4.08 μs |
| ↳ /C | 2.68x | 1857.79x | 142.32x | 48.95x | 1.09x |
| ↳ /JS | 0.014x | 9.84x | 0.75x | 0.26x | 0.0058x |
| [geom/rect-sweep-500](src/Test/GeomRectSweep500/GeomRectSweep500.purs) | 13.52 μs | 91857.92 μs | 58.94 μs | 4355.17 μs | 22.82 μs |
| ↳ /C | 0.67x | 4542.92x | 2.91x | 215.39x | 1.13x |
| ↳ /JS | 0.0044x | 29.60x | 0.019x | 1.40x | 0.0074x |
| [cache/lru-2000](src/Test/CacheLru2000/CacheLru2000.purs) | 10.23 μs | 9093.31 μs | 219.73 μs | 113.73 μs | 4.02 μs |
| ↳ /C | 2.57x | 2284.75x | 55.21x | 28.58x | 1.01x |
| ↳ /JS | 0.019x | 16.78x | 0.41x | 0.21x | 0.0074x |
| [cache/lfu-2000](src/Test/CacheLfu2000/CacheLfu2000.purs) | 16.53 μs | 10162.79 μs | 242.61 μs | 114.80 μs | 10.55 μs |
| ↳ /C | 1.84x | 1132.98x | 27.05x | 12.80x | 1.18x |
| ↳ /JS | 0.028x | 16.92x | 0.40x | 0.19x | 0.018x |
| [trie/prefix-scores-1000](src/Test/TriePrefixScores1000/TriePrefixScores1000.purs) | 14.10 μs | 31299.62 μs | 400.24 μs | 122.16 μs | 6.35 μs |
| ↳ /C | 2.01x | 4452.29x | 56.93x | 17.38x | 0.90x |
| ↳ /JS | 0.0087x | 19.28x | 0.25x | 0.075x | 0.0039x |
| [bits/bloom-filter-5000](src/Test/BitsBloomFilter5000/BitsBloomFilter5000.purs) | 7.33 μs | 40184.21 μs | 26.18 μs | 263.14 μs | 5.98 μs |
| ↳ /C | 1.47x | 8069.12x | 5.26x | 52.84x | 1.20x |
| ↳ /JS | 0.0060x | 32.62x | 0.021x | 0.21x | 0.0049x |
| [algo/sliding-window-5000](src/Test/AlgoSlidingWindow5000/AlgoSlidingWindow5000.purs) | 32.47 μs | 62395.71 μs | 50.70 μs | 107.92 μs | 20.70 μs |
| ↳ /C | 1.78x | 3426.45x | 2.78x | 5.93x | 1.14x |
| ↳ /JS | 0.011x | 21.28x | 0.017x | 0.037x | 0.0071x |
| [num/dot-product-5000](src/Test/NumDotProduct5000/NumDotProduct5000.purs) | 18.23 μs | 21364.96 μs | 16.93 μs | 16.53 μs | 10.27 μs |
| ↳ /C | 1.77x | 2074.27x | 1.64x | 1.60x | 1.00x |
| ↳ /JS | 0.030x | 35.01x | 0.028x | 0.027x | 0.017x |
| [num/n-body-50](src/Test/NumNBody50/NumNBody50.purs) | 25.73 μs | 40709.46 μs | 40.49 μs | 17.90 μs | 14.47 μs |
| ↳ /C | 1.30x | 2057.07x | 2.05x | 0.90x | 0.73x |
| ↳ /JS | 0.040x | 63.70x | 0.063x | 0.028x | 0.023x |
| [num/kmeans-200](src/Test/NumKMeans200/NumKMeans200.purs) | 14.60 μs | 71769.50 μs | 20.75 μs | 10.19 μs | 9.32 μs |
| ↳ /C | 1.74x | 8564.38x | 2.48x | 1.22x | 1.11x |
| ↳ /JS | 0.0049x | 23.86x | 0.0069x | 0.0034x | 0.0031x |
| [num/image-blur-32](src/Test/NumImageBlur32/NumImageBlur32.purs) | 3.85 μs | 13156.25 μs | 5.57 μs | 5.16 μs | 3.19 μs |
| ↳ /C | 1.71x | 5821.35x | 2.46x | 2.28x | 1.41x |
| ↳ /JS | 0.0057x | 19.35x | 0.0082x | 0.0076x | 0.0047x |
| [num/matmul-24](src/Test/NumMatMul24/NumMatMul24.purs) | 2.77 μs | 28054.83 μs | 8.36 μs | 5.43 μs | 3.34 μs |
| ↳ /C | 1.01x | 10238.99x | 3.05x | 1.98x | 1.22x |
| ↳ /JS | 0.0023x | 23.33x | 0.0069x | 0.0045x | 0.0028x |
| [text/json-printer-500](src/Test/TextJsonPrinter500/TextJsonPrinter500.purs) | 26.49 μs | 8215.27 μs | 194.37 μs | 73.30 μs | 17.66 μs |
| ↳ /C | 1.03x | 320.78x | 7.59x | 2.86x | 0.69x |
| ↳ /JS | 0.22x | 68.30x | 1.62x | 0.61x | 0.15x |
| [text/json-diff-200](src/Test/TextJsonDiff200/TextJsonDiff200.purs) | 26.62 μs | 2277.07 μs | 94.04 μs | 28.13 μs | 17.97 μs |
| ↳ /C | 1.88x | 160.58x | 6.63x | 1.98x | 1.27x |
| ↳ /JS | 0.12x | 10.48x | 0.43x | 0.13x | 0.083x |
| [text/csv-report-500](src/Test/TextCsvReport500/TextCsvReport500.purs) | 15.72 μs | 12964.46 μs | 567.49 μs | 82.87 μs | 5.21 μs |
| ↳ /C | 2.34x | 1932.11x | 84.57x | 12.35x | 0.78x |
| ↳ /JS | 0.035x | 28.93x | 1.27x | 0.18x | 0.012x |
| [text/markdown-render-200](src/Test/TextMarkdownRender200/TextMarkdownRender200.purs) | 58.93 μs | 16067.79 μs | 322.83 μs | 80.97 μs | 32.38 μs |
| ↳ /C | 1.70x | 463.05x | 9.30x | 2.33x | 0.93x |
| ↳ /JS | 0.24x | 64.09x | 1.29x | 0.32x | 0.13x |
| [text/lz77-rle-1000](src/Test/TextLz77Rle1000/TextLz77Rle1000.purs) | 11.95 μs | 15124.04 μs | 21.45 μs | 45.29 μs | 7.43 μs |
| ↳ /C | 1.76x | 2224.12x | 3.15x | 6.66x | 1.09x |
| ↳ /JS | 0.020x | 25.64x | 0.036x | 0.077x | 0.013x |
| [app/inventory-reducer-2000](src/Test/AppInventoryReducer2000/AppInventoryReducer2000.purs) | 22.74 μs | 7005.04 μs | 225.91 μs | 185.44 μs | 9.68 μs |
| ↳ /C | 1.93x | 593.65x | 19.15x | 15.72x | 0.82x |
| ↳ /JS | 0.042x | 13.05x | 0.42x | 0.35x | 0.018x |
| [app/order-book-1000](src/Test/AppOrderBook1000/AppOrderBook1000.purs) | 19.81 μs | 5733.44 μs | 164.42 μs | 72.00 μs | 6.41 μs |
| ↳ /C | 2.16x | 626.61x | 17.97x | 7.87x | 0.70x |
| ↳ /JS | 0.071x | 20.52x | 0.59x | 0.26x | 0.023x |
| [app/bank-ledger-2000](src/Test/AppBankLedger2000/AppBankLedger2000.purs) | 17.37 μs | 13337.17 μs | 417.63 μs | 355.44 μs | 19.73 μs |
| ↳ /C | 0.77x | 591.45x | 18.52x | 15.76x | 0.87x |
| ↳ /JS | 0.017x | 13.11x | 0.41x | 0.35x | 0.019x |
| [app/sales-join-1000](src/Test/AppSalesJoin1000/AppSalesJoin1000.purs) | 3.53 μs | 5214.67 μs | 128.75 μs | 44.99 μs | 2.52 μs |
| ↳ /C | 1.46x | 2163.76x | 53.42x | 18.67x | 1.05x |
| ↳ /JS | 0.011x | 15.68x | 0.39x | 0.14x | 0.0076x |
| [app/spreadsheet-eval-200](src/Test/AppSpreadsheetEval200/AppSpreadsheetEval200.purs) | 1.70 μs | 1649.88 μs | 50.75 μs | 18.44 μs | 1.47 μs |
| ↳ /C | 1.32x | 1278.97x | 39.34x | 14.29x | 1.14x |
| ↳ /JS | 0.017x | 16.76x | 0.52x | 0.19x | 0.015x |
| [Array Indexing](src/Test/ArrayIndexing/ArrayIndexing.purs) | 2274.96 μs | 3964542.88 μs | 9283.25 μs | 6294.38 μs | 5781.75 μs |
| ↳ /C | 0.35x | 601.69x | 1.41x | 0.96x | 0.88x |
| ↳ /JS | 0.090x | 156.68x | 0.37x | 0.25x | 0.23x |
| [JSON to Typed AST](src/Test/JsonTypedAst/JsonTypedAst.purs) | 8251.67 μs | 772619.12 μs | 47434.04 μs | 27117.33 μs | 11570.62 μs |
| ↳ /C | 0.78x | 73.16x | 4.49x | 2.57x | 1.10x |
| ↳ /JS | 0.10x | 9.58x | 0.59x | 0.34x | 0.14x |
| [JSON Decoding](src/Test/JsonDecoding/JsonDecoding.purs) | 754.33 μs | 64617.92 μs | 3987.75 μs | 2410.92 μs | 909.71 μs |
| ↳ /C | 1.15x | 98.25x | 6.06x | 3.67x | 1.38x |
| ↳ /JS | 0.081x | 6.96x | 0.43x | 0.26x | 0.098x |
| **Total Stable** | <strong>15.29 ms</strong> | <strong>8684.63 ms</strong> | <strong>180.95 ms</strong> | <strong>101.04 ms</strong> | <strong>50.78 ms</strong> |
| ↳ /C | <strong>0.62x</strong> | <strong>351.79x</strong> | <strong>7.33x</strong> | <strong>4.09x</strong> | <strong>2.06x</strong> |
| ↳ μ/C | <strong>1.20x</strong> | <strong>7311398.18x</strong> | <strong>278349.58x</strong> | <strong>141645.95x</strong> | <strong>128.72x</strong> |
| ↳ Q₂/C | <strong>1.14x</strong> | <strong>1006.68x</strong> | <strong>12.66x</strong> | <strong>3.50x</strong> | <strong>1.13x</strong> |
| ↳ Q₄/C | <strong>3.74x</strong> | <strong>1001842535.00x</strong> | <strong>32349129.09x</strong> | <strong>19669734.55x</strong> | <strong>4048.56x</strong> |
| ↳ G/C | <strong>0.92x</strong> | <strong>1213.51x</strong> | <strong>20.63x</strong> | <strong>6.42x</strong> | <strong>1.88x</strong> |
| ↳ /JS | <strong>0.048x</strong> | <strong>27.07x</strong> | <strong>0.56x</strong> | <strong>0.31x</strong> | <strong>0.16x</strong> |
| ↳ μ/JS | <strong>0.066x</strong> | <strong>31.50x</strong> | <strong>2.13x</strong> | <strong>1.33x</strong> | <strong>1.22x</strong> |
| ↳ Q₂/JS | <strong>0.020x</strong> | <strong>17.76x</strong> | <strong>0.40x</strong> | <strong>0.12x</strong> | <strong>0.026x</strong> |
| ↳ Q₄/JS | <strong>0.97x</strong> | <strong>356.21x</strong> | <strong>197.06x</strong> | <strong>156.06x</strong> | <strong>161.65x</strong> |
| ↳ G/JS | <strong>0.013x</strong> | <strong>16.96x</strong> | <strong>0.29x</strong> | <strong>0.090x</strong> | <strong>0.026x</strong> |
|  | <div align="center">**WIP**<br>↓</div> |  |  |  |  |
| [optics/profunctor-lens-2000](src/Test/OpticsProfunctor2000/OpticsProfunctor2000.purs) | — | — | — | — | — |
| [mtl/tagless-appm-2000](src/Test/MtlTaglessAppM2000/MtlTaglessAppM2000.purs) | — | — | — | — | — |
| [rowtolist/record-codec-2000](src/Test/RowToListCodec2000/RowToListCodec2000.purs) | — | — | — | — | — |
| [variant/open-dispatch-2000](src/Test/VariantDispatch2000/VariantDispatch2000.purs) | — | — | — | — | — |
| [fold/existential-stream-2000](src/Test/FoldStream2000/FoldStream2000.purs) | — | — | — | — | — |
| **Total WIP** | — | — | — | — | — |
| ↳ /C | — | — | — | — | — |
| ↳ μ/C | — | — | — | — | — |
| ↳ Q₂/C | — | — | — | — | — |
| ↳ Q₄/C | — | — | — | — | — |
| ↳ G/C | — | — | — | — | — |
| ↳ /JS | — | — | — | — | — |
| ↳ μ/JS | — | — | — | — | — |
| ↳ Q₂/JS | — | — | — | — | — |
| ↳ Q₄/JS | — | — | — | — | — |
| ↳ G/JS | — | — | — | — | — |
| **Total** | <strong>15.29 ms</strong> (n=146/151) | <strong>8684.63 ms</strong> (n=146/151) | <strong>180.95 ms</strong> (n=146/151) | <strong>101.04 ms</strong> (n=146/151) | <strong>50.78 ms</strong> (n=146/151) |
| ↳ /C | <strong>0.62x</strong> | <strong>351.79x</strong> | <strong>7.33x</strong> | <strong>4.09x</strong> | <strong>2.06x</strong> |
| ↳ μ/C | <strong>1.20x</strong> | <strong>7311398.18x</strong> | <strong>278349.58x</strong> | <strong>141645.95x</strong> | <strong>128.72x</strong> |
| ↳ Q₂/C | <strong>1.14x</strong> | <strong>1006.68x</strong> | <strong>12.66x</strong> | <strong>3.50x</strong> | <strong>1.13x</strong> |
| ↳ Q₄/C | <strong>3.74x</strong> | <strong>1001842535.00x</strong> | <strong>32349129.09x</strong> | <strong>19669734.55x</strong> | <strong>4048.56x</strong> |
| ↳ G/C | <strong>0.92x</strong> | <strong>1213.51x</strong> | <strong>20.63x</strong> | <strong>6.42x</strong> | <strong>1.88x</strong> |
| ↳ /JS | <strong>0.048x</strong> | <strong>27.07x</strong> | <strong>0.56x</strong> | <strong>0.31x</strong> | <strong>0.16x</strong> |
| ↳ μ/JS | <strong>0.066x</strong> | <strong>31.50x</strong> | <strong>2.13x</strong> | <strong>1.33x</strong> | <strong>1.22x</strong> |
| ↳ Q₂/JS | <strong>0.020x</strong> | <strong>17.76x</strong> | <strong>0.40x</strong> | <strong>0.12x</strong> | <strong>0.026x</strong> |
| ↳ Q₄/JS | <strong>0.97x</strong> | <strong>356.21x</strong> | <strong>197.06x</strong> | <strong>156.06x</strong> | <strong>161.65x</strong> |
| ↳ G/JS | <strong>0.013x</strong> | <strong>16.96x</strong> | <strong>0.29x</strong> | <strong>0.090x</strong> | <strong>0.026x</strong> |

#### F#/C#

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/core-fsharp-dark.svg?v=d40c884f">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/core-fsharp-light.svg?v=2bc697f0">
  <img alt="F#/C# core benchmarks total (lower is better)" src="docs/assets/charts/core-fsharp-light.svg?v=2bc697f0">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/core-fsharp-ratio-c-dark.svg?v=475ee236">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/core-fsharp-ratio-c-light.svg?v=783f18b7">
  <img alt="F#/C# core benchmarks ratio vs C (lower is better)" src="docs/assets/charts/core-fsharp-ratio-c-light.svg?v=783f18b7">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/core-fsharp-ratio-js-dark.svg?v=42c97b4e">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/core-fsharp-ratio-js-light.svg?v=d40018b0">
  <img alt="F#/C# core benchmarks ratio vs JS (lower is better)" src="docs/assets/charts/core-fsharp-ratio-js-light.svg?v=d40018b0">
</picture>

F#/C# Benchmark         | Hand-written PureScript<br>↓<br>[sharpurs](https://github.com/0x000000000000000000001/sharpurs) (WIP)<br>↓<br>F#/C#<br>↓<br>dotnet -Release | Hand-written FP-style F#/C# FFI<br>↓<br>[sharpurs](https://github.com/0x000000000000000000001/sharpurs) (WIP)<br>↓<br>F#/C#<br>↓<br>dotnet -Release | Hand-written F#/C# FFI<br>↓<br>[sharpurs](https://github.com/0x000000000000000000001/sharpurs) (WIP)<br>↓<br>F#/C#<br>↓<br>dotnet -Release |
----------------------- | ------------------------- | ------------------------- | ------------------------------- |
|  | <div align="center">**Stable**<br>↓<br>Coming soon...</div> |  |  |
|  | <div align="center">**WIP**<br>↓</div> |  |  |
| [AST Evaluation](src/Test/AstTree/AstTree.purs) | 1.10 μs | 0.48 μs | 0.49 μs |
| ↳ /C | 11.46x | 5.05x | 5.06x |
| ↳ /JS | 4.23x | 1.86x | 1.87x |
| [Fibonacci](src/Test/Fib/Fib.purs) | 0.35 μs | 0.11 μs | 0.11 μs |
| ↳ /C | 4.52x | 1.43x | 1.39x |
| ↳ /JS | 1.18x | 0.37x | 0.36x |
| [List Processing](src/Test/ListOps/ListOps.purs) | 71.55 μs | 16.13 μs | 3.09 μs |
| ↳ /C | 59623.48x | 13442.96x | 2578.48x |
| ↳ /JS | 8.28x | 1.87x | 0.36x |
| [Tail Call Optimization](src/Test/TCO/TCO.purs) | 49.92 μs | 39.25 μs | 44.42 μs |
| ↳ /C | 1.54x | 1.21x | 1.37x |
| ↳ /JS | 0.27x | 0.21x | 0.24x |
| [Deep Record Updates](src/Test/Records/Records.purs) | 2452.75 μs | 90.14 μs | 7.46 μs |
| ↳ /C | 759.37x | 27.91x | 2.31x |
| ↳ /JS | 32.99x | 1.21x | 0.10x |
| [Ackermann](src/Test/Ackermann/Ackermann.purs) | 41.17 μs | 39.43 μs | 39.86 μs |
| ↳ /C | 2.52x | 2.42x | 2.44x |
| ↳ /JS | 0.62x | 0.59x | 0.60x |
| [Church Numerals](src/Test/Church/Church.purs) | 2343.81 μs | 310.37 μs | 26.37 μs |
| ↳ /C | 2130738.64x | 282156.73x | 23973.94x |
| ↳ /JS | 1.85x | 0.24x | 0.021x |
| [Prime Sieve](src/Test/Primes/Primes.purs) | 497.19 μs | 147.50 μs | 3.01 μs |
| ↳ /C | 6718.80x | 1993.30x | 40.71x |
| ↳ /JS | 8.57x | 2.54x | 0.052x |
| [Red-Black Tree](src/Test/RBTree/RBTree.purs) | 18896.75 μs | 38022.79 μs | 10650.21 μs |
| ↳ /C | 5.22x | 10.50x | 2.94x |
| ↳ /JS | 0.22x | 0.45x | 0.13x |
| [Polymorphism](src/Test/Polymorphism/Polymorphism.purs) | 2600.31 μs | 23705.29 μs | 2374.76 μs |
| ↳ /C | 2166927.08x | 19754410.00x | 1978966.88x |
| ↳ /JS | 0.22x | 2.00x | 0.20x |
| [State Monad](src/Test/StateMonad/StateMonad.purs) | 176.40 μs | 82.10 μs | 3.31 μs |
| ↳ /C | 160361.63x | 74639.26x | 3012.30x |
| ↳ /JS | 3.73x | 1.73x | 0.070x |
| [Lazy Evaluation](src/Test/LazyEvaluation/LazyEvaluation.purs) | 6704.17 μs | 10552.21 μs | 236.96 μs |
| ↳ /C | 6094697.27x | 9592917.27x | 215414.90x |
| ↳ /JS | 0.48x | 0.75x | 0.017x |
| [Array Processing](src/Test/ArrayOps/ArrayOps.purs) | 63.68 μs | 31.74 μs | 15.86 μs |
| ↳ /C | 45483.28x | 22673.98x | 11326.96x |
| ↳ /JS | 9.01x | 4.49x | 2.24x |
| [RowToList](src/Test/RowToList/RowToList.purs) | 0.25 μs | 0.055 μs | 0.019 μs |
| ↳ /C | 206.17x | 45.72x | 15.53x |
| ↳ /JS | 7.07x | 1.57x | 0.53x |
| [array/map-10000](src/Test/ArrayMap10000/ArrayMap10000.purs) | 1148.79 μs | — | — |
| ↳ /C | 2552.87x | — | — |
| ↳ /JS | 9.42x | — | — |
| [array/filter-10000](src/Test/ArrayFilter10000/ArrayFilter10000.purs) | 1056.47 μs | — | — |
| ↳ /C | 228.18x | — | — |
| ↳ /JS | 8.28x | — | — |
| [array/foldl-sum-10000](src/Test/ArrayFoldlSum10000/ArrayFoldlSum10000.purs) | 101.04 μs | — | — |
| ↳ /C | 348.41x | — | — |
| ↳ /JS | 1.44x | — | — |
| [array/sort-descending-10000](src/Test/ArraySortDescending10000/ArraySortDescending10000.purs) | 4352.52 μs | — | — |
| ↳ /C | 1527.20x | — | — |
| ↳ /JS | 7.75x | — | — |
| [array/eq-neq-last-10000](src/Test/ArrayEqNeqLast10000/ArrayEqNeqLast10000.purs) | 94.19 μs | — | — |
| ↳ /C | 140.59x | — | — |
| ↳ /JS | 1.82x | — | — |
| [array/append-1000](src/Test/ArrayAppend1000/ArrayAppend1000.purs) | 173.09 μs | — | — |
| ↳ /C | 1989.53x | — | — |
| ↳ /JS | 5.73x | — | — |
| [foldable/traverse-maybe-1000](src/Test/TraverseMaybe1000/TraverseMaybe1000.purs) | 163.87 μs | — | — |
| ↳ /C | 3724.25x | — | — |
| ↳ /JS | 2.03x | — | — |
| [foldable/traverse-maybe-fail-first-1000](src/Test/TraverseMaybeFailFirst1000/TraverseMaybeFailFirst1000.purs) | 93.50 μs | — | — |
| ↳ /C | 71924.58x | — | — |
| ↳ /JS | 1.37x | — | — |
| [foldable/traverse-maybe-fail-last-1000](src/Test/TraverseMaybeFailLast1000/TraverseMaybeFailLast1000.purs) | 94.26 μs | — | — |
| ↳ /C | 277.22x | — | — |
| ↳ /JS | 1.39x | — | — |
| [string/cu-length-unicode-1000](src/Test/StringCodeUnitsLengthUnicode1000/StringCodeUnitsLengthUnicode1000.purs) | 0.028 μs | — | — |
| ↳ /C | 25.36x | — | — |
| ↳ /JS | 2.79x | — | — |
| [string/cp-length-unicode-1000](src/Test/StringCodePointsLengthUnicode1000/StringCodePointsLengthUnicode1000.purs) | 21.03 μs | — | — |
| ↳ /C | 17.10x | — | — |
| ↳ /JS | 0.56x | — | — |
| [string/indexOf-hit-10000](src/Test/StringIndexOfHit10000/StringIndexOfHit10000.purs) | 0.91 μs | — | — |
| ↳ /C | 0.82x | — | — |
| ↳ /JS | 4.77x | — | — |
| [string/indexOf-miss-10000](src/Test/StringIndexOfMiss10000/StringIndexOfMiss10000.purs) | 0.91 μs | — | — |
| ↳ /C | 0.71x | — | — |
| ↳ /JS | 0.014x | — | — |
| [string/cp-take-unicode-1500](src/Test/StringTakeCodePointsUnicode1500/StringTakeCodePointsUnicode1500.purs) | 43.80 μs | — | — |
| ↳ /C | 65.37x | — | — |
| ↳ /JS | 0.97x | — | — |
| [string/split-1000](src/Test/StringSplit1000/StringSplit1000.purs) | 128.80 μs | — | — |
| ↳ /C | 54.12x | — | — |
| ↳ /JS | 0.89x | — | — |
| [string/concat-1000](src/Test/StringConcat1000/StringConcat1000.purs) | 150.24 μs | — | — |
| ↳ /C | 156.50x | — | — |
| ↳ /JS | 3.15x | — | — |
| [record/set-small-1000](src/Test/RecordSetSmall1000/RecordSetSmall1000.purs) | 37.14 μs | — | — |
| ↳ /C | 30951.06x | — | — |
| ↳ /JS | 15.22x | — | — |
| [record/set-medium-1000](src/Test/RecordSetMedium1000/RecordSetMedium1000.purs) | 53.54 μs | — | — |
| ↳ /C | 44617.65x | — | — |
| ↳ /JS | 11.77x | — | — |
| [record/set-large-1000](src/Test/RecordSetLarge1000/RecordSetLarge1000.purs) | 69.04 μs | — | — |
| ↳ /C | 49312.46x | — | — |
| ↳ /JS | 9.82x | — | — |
| [st/ref-write-10000](src/Test/STRefWrite10000/STRefWrite10000.purs) | 9432.17 μs | — | — |
| ↳ /C | 8574696.82x | — | — |
| ↳ /JS | 20.33x | — | — |
| [st/ref-modify-10000](src/Test/STRefModify10000/STRefModify10000.purs) | 10433.04 μs | — | — |
| ↳ /C | 9484583.64x | — | — |
| ↳ /JS | 20.33x | — | — |
| [effect/ref-write-10000](src/Test/EffectRefWrite10000/EffectRefWrite10000.purs) | 1872.47 μs | — | — |
| ↳ /C | 1702244.32x | — | — |
| ↳ /JS | 12.03x | — | — |
| [effect/ref-modify-10000](src/Test/EffectRefModify10000/EffectRefModify10000.purs) | 2715.29 μs | — | — |
| ↳ /C | 2468447.05x | — | — |
| ↳ /JS | 12.82x | — | — |
| [pure/pattern-match-10000](src/Test/PurePatternMatch10000/PurePatternMatch10000.purs) | 283.04 μs | — | — |
| ↳ /C | 60.35x | — | — |
| ↳ /JS | 2.28x | — | — |
| [pure/mutual-rec-1000](src/Test/PureMutualRec1000/PureMutualRec1000.purs) | 423.78 μs | — | — |
| ↳ /C | 13.87x | — | — |
| ↳ /JS | 4.71x | — | — |
| [pure/ackermann-cps-3-3](src/Test/PureAckermannCps33/PureAckermannCps33.purs) | 40.57 μs | — | — |
| ↳ /C | 35.90x | — | — |
| ↳ /JS | 1.38x | — | — |
| [pure/list-cons-100000](src/Test/PureListCons100000/PureListCons100000.purs) | 14269.29 μs | — | — |
| ↳ /C | 180.53x | — | — |
| ↳ /JS | 18.73x | — | — |
| [array/mapMaybe-10000](src/Test/ArrayMapMaybe10000/ArrayMapMaybe10000.purs) | 1626.48 μs | — | — |
| ↳ /C | 604.64x | — | — |
| ↳ /JS | 6.58x | — | — |
| [array/concat-100x100](src/Test/ArrayConcat100x100/ArrayConcat100x100.purs) | 1067.60 μs | — | — |
| ↳ /C | 847.30x | — | — |
| ↳ /JS | 7.07x | — | — |
| [array/zip-unzip-10000](src/Test/ArrayZipUnzip10000/ArrayZipUnzip10000.purs) | 18475.75 μs | — | — |
| ↳ /C | 3566.75x | — | — |
| ↳ /JS | 17.79x | — | — |
| [array/st-push-10000](src/Test/ArraySTPush10000/ArraySTPush10000.purs) | 11356.92 μs | — | — |
| ↳ /C | 2540.70x | — | — |
| ↳ /JS | 16.11x | — | — |
| [st/array-peek-poke-10000](src/Test/STArrayPeekPoke10000/STArrayPeekPoke10000.purs) | 16935.46 μs | — | — |
| ↳ /C | 10584.66x | — | — |
| ↳ /JS | 22.85x | — | — |
| [foreign-object/fromFoldable-1000](src/Test/ForeignObjectFromFoldable1000/ForeignObjectFromFoldable1000.purs) | 886.62 μs | — | — |
| ↳ /C | 210.10x | — | — |
| ↳ /JS | 6.87x | — | — |
| [foreign-object/lookup-loop-1000](src/Test/ForeignObjectLookupLoop1000/ForeignObjectLookupLoop1000.purs) | 240.36 μs | — | — |
| ↳ /C | 82.60x | — | — |
| ↳ /JS | 8.59x | — | — |
| [foreign-object/union-1000](src/Test/ForeignObjectUnion1000/ForeignObjectUnion1000.purs) | 1199.11 μs | — | — |
| ↳ /C | 105.74x | — | — |
| ↳ /JS | 4.13x | — | — |
| [foreign-object/map-filter-1000](src/Test/ForeignObjectMapFilter1000/ForeignObjectMapFilter1000.purs) | 927.06 μs | — | — |
| ↳ /C | 227.22x | — | — |
| ↳ /JS | 4.90x | — | — |
| [string/uncons-countPrefix-1k](src/Test/StringUnconsCountPrefix1k/StringUnconsCountPrefix1k.purs) | 790.02 μs | — | — |
| ↳ /C | 1580.04x | — | — |
| ↳ /JS | 83.87x | — | — |
| [string/replace-all-1k](src/Test/StringReplaceAll1k/StringReplaceAll1k.purs) | 35.56 μs | — | — |
| ↳ /C | 16.62x | — | — |
| ↳ /JS | 1.44x | — | — |
| [string/toLower-1k](src/Test/StringToLower1k/StringToLower1k.purs) | 27.61 μs | — | — |
| ↳ /C | 587.48x | — | — |
| ↳ /JS | 2.04x | — | — |
| [string/show-escapes-1k](src/Test/StringShowEscapes1k/StringShowEscapes1k.purs) | 33.47 μs | — | — |
| ↳ /C | 61.98x | — | — |
| ↳ /JS | 1.27x | — | — |
| [string/regex-tokenize-1k](src/Test/StringRegexTokenize1k/StringRegexTokenize1k.purs) | 1709.27 μs | — | — |
| ↳ /C | 17.43x | — | — |
| ↳ /JS | 69.03x | — | — |
| [foldable/traverse-effect-1000](src/Test/FoldableTraverseEffect1000/FoldableTraverseEffect1000.purs) | 441.28 μs | — | — |
| ↳ /C | 1521.65x | — | — |
| ↳ /JS | 2.53x | — | — |
| [foldable/foldMap-string-100](src/Test/FoldableFoldMapString100/FoldableFoldMapString100.purs) | 16.37 μs | — | — |
| ↳ /C | 5.91x | — | — |
| ↳ /JS | 2.35x | — | — |
| [unfoldable/unfoldr-range-10000](src/Test/UnfoldableUnfoldrRange10000/UnfoldableUnfoldrRange10000.purs) | 2257.05 μs | — | — |
| ↳ /C | 1912.76x | — | — |
| ↳ /JS | 7.73x | — | — |
| [exceptions/try-loop-100](src/Test/ExceptionsTryLoop100/ExceptionsTryLoop100.purs) | 72.31 μs | — | — |
| ↳ /C | 7.42x | — | — |
| ↳ /JS | 11.33x | — | — |
| [exceptions/throw-catch-loop-100](src/Test/ExceptionsThrowCatchLoop100/ExceptionsThrowCatchLoop100.purs) | 1198.65 μs | — | — |
| ↳ /C | 37.91x | — | — |
| ↳ /JS | 3.64x | — | — |
| [int/fromString-loop-1000](src/Test/IntFromStringLoop1000/IntFromStringLoop1000.purs) | 2920.41 μs | — | — |
| ↳ /C | 383.26x | — | — |
| ↳ /JS | 98.83x | — | — |
| [number/math-chain-10000](src/Test/NumberMathChain10000/NumberMathChain10000.purs) | 1694.62 μs | — | — |
| ↳ /C | 49.45x | — | — |
| ↳ /JS | 11.58x | — | — |
| [record/merge-show-1000](src/Test/RecordMergeShow1000/RecordMergeShow1000.purs) | 1660.27 μs | — | — |
| ↳ /C | 14.17x | — | — |
| ↳ /JS | 5.38x | — | — |
| [map/ordered-ops-1000](src/Test/MapOrderedOps1000/MapOrderedOps1000.purs) | 1705.64 μs | — | — |
| ↳ /C | 50.51x | — | — |
| ↳ /JS | 4.70x | — | — |
| [ast/rewrite-10000](src/Test/AstRewrite10000/AstRewrite10000.purs) | 464.38 μs | — | — |
| ↳ /C | 16.96x | — | — |
| ↳ /JS | 2.57x | — | — |
| [enum/enumFromTo-10000](src/Test/EnumFromTo10000/EnumFromTo10000.purs) | 3738.30 μs | — | — |
| ↳ /C | 3141.43x | — | — |
| ↳ /JS | 6.04x | — | — |
| [functions/curried-5-loop-10000](src/Test/FunctionsCurried5Loop10000/FunctionsCurried5Loop10000.purs) | 2074.90 μs | — | — |
| ↳ /C | 54.67x | — | — |
| ↳ /JS | 13.58x | — | — |
| [functions/uncurried-fn5-loop-10000](src/Test/FunctionsUncurriedFn5Loop10000/FunctionsUncurriedFn5Loop10000.purs) | 2067.22 μs | — | — |
| ↳ /C | 54.33x | — | — |
| ↳ /JS | 25.49x | — | — |
| [number/fromString-loop-1000](src/Test/NumberFromStringLoop1000/NumberFromStringLoop1000.purs) | 571.48 μs | — | — |
| ↳ /C | 47.11x | — | — |
| ↳ /JS | 16.10x | — | — |
| [number/show-loop-1000](src/Test/NumberShowLoop1000/NumberShowLoop1000.purs) | 163.44 μs | — | — |
| ↳ /C | 2.02x | — | — |
| ↳ /JS | 2.41x | — | — |
| [foldable/find-last-10000](src/Test/FoldableFindLast10000/FoldableFindLast10000.purs) | 575.31 μs | — | — |
| ↳ /C | 128.42x | — | — |
| ↳ /JS | 2.53x | — | — |
| [foldable/traverseWithIndex-10000](src/Test/FoldableTraverseWithIndex10000/FoldableTraverseWithIndex10000.purs) | 2765.21 μs | — | — |
| ↳ /C | 473.49x | — | — |
| ↳ /JS | 2.54x | — | — |
| [array/nub-1000](src/Test/ArrayNub1000/ArrayNub1000.purs) | 1745.28 μs | — | — |
| ↳ /C | 4058.79x | — | — |
| ↳ /JS | 6.71x | — | — |
| [string/sort-100](src/Test/StringSort100/StringSort100.purs) | 50.93 μs | — | — |
| ↳ /C | 27.09x | — | — |
| ↳ /JS | 3.39x | — | — |
| [string/fromCodePointArray-1k](src/Test/StringFromCodePointArray1k/StringFromCodePointArray1k.purs) | 29.31 μs | — | — |
| ↳ /C | 31.86x | — | — |
| ↳ /JS | 0.81x | — | — |
| [lazy/chain-100](src/Test/LazyChain100/LazyChain100.purs) | 536.07 μs | — | — |
| ↳ /C | 57.21x | — | — |
| ↳ /JS | 4.75x | — | — |
| [transformers/state-except-eval-1000](src/Test/TransformersStateExceptEval1000/TransformersStateExceptEval1000.purs) | 1175.33 μs | — | — |
| ↳ /C | 527.05x | — | — |
| ↳ /JS | 7.11x | — | — |
| [transformers/reader-state-effect-1000](src/Test/TransformersReaderStateEffect1000/TransformersReaderStateEffect1000.purs) | 1275.53 μs | — | — |
| ↳ /C | 1170.21x | — | — |
| ↳ /JS | 3.92x | — | — |
| [transformers/writer-tell-1000](src/Test/TransformersWriterTell1000/TransformersWriterTell1000.purs) | 245.52 μs | — | — |
| ↳ /C | 60.47x | — | — |
| ↳ /JS | 4.03x | — | — |
| [either/traverse-either-1000](src/Test/EitherTraverse1000/EitherTraverse1000.purs) | 219.57 μs | — | — |
| ↳ /C | 69.71x | — | — |
| ↳ /JS | 1.39x | — | — |
| [tailrec/tailRecM-either-10000](src/Test/TailRecMEither10000/TailRecMEither10000.purs) | 2318.78 μs | — | — |
| ↳ /C | 72.19x | — | — |
| ↳ /JS | 19.60x | — | — |
| [tailrec/tailRecM-effect-10000](src/Test/TailRecMEffect10000/TailRecMEffect10000.purs) | 4708.92 μs | — | — |
| ↳ /C | 151.07x | — | — |
| ↳ /JS | 7.67x | — | — |
| [map/string-keys-1000](src/Test/MapStringKeys1000/MapStringKeys1000.purs) | 1972.71 μs | — | — |
| ↳ /C | 126.78x | — | — |
| ↳ /JS | 3.95x | — | — |
| [map/composite-key-1000](src/Test/MapCompositeKey1000/MapCompositeKey1000.purs) | 3463.71 μs | — | — |
| ↳ /C | 249.37x | — | — |
| ↳ /JS | 4.31x | — | — |
| [set/ops-1000](src/Test/SetOps1000/SetOps1000.purs) | 3901.32 μs | — | — |
| ↳ /C | 520.18x | — | — |
| ↳ /JS | 4.55x | — | — |
| [parser/combinator-expr-100](src/Test/ParserCombinatorExpr100/ParserCombinatorExpr100.purs) | 3364.10 μs | — | — |
| ↳ /C | 1367.52x | — | — |
| ↳ /JS | 5.57x | — | — |
| [graph/bfs-topo-500](src/Test/GraphBfsTopo500/GraphBfsTopo500.purs) | 1414.45 μs | — | — |
| ↳ /C | 857.24x | — | — |
| ↳ /JS | 4.22x | — | — |
| [list/pipeline-10000](src/Test/ListPipeline10000/ListPipeline10000.purs) | 1944.57 μs | — | — |
| ↳ /C | 136.46x | — | — |
| ↳ /JS | 6.69x | — | — |
| [list/sort-groupby-2000](src/Test/ListSortGroupBy2000/ListSortGroupBy2000.purs) | 1252.75 μs | — | — |
| ↳ /C | 54.16x | — | — |
| ↳ /JS | 2.39x | — | — |
| [array/sortWith-records-2000](src/Test/ArraySortWithRecords2000/ArraySortWithRecords2000.purs) | 1479.10 μs | — | — |
| ↳ /C | 33.56x | — | — |
| ↳ /JS | 2.94x | — | — |
| [array/partition-span-5000](src/Test/ArrayPartitionSpan5000/ArrayPartitionSpan5000.purs) | 407.57 μs | — | — |
| ↳ /C | 25.31x | — | — |
| ↳ /JS | 5.09x | — | — |
| [array/st-splice-sort-5000](src/Test/ArraySTSpliceSort5000/ArraySTSpliceSort5000.purs) | 2476.42 μs | — | — |
| ↳ /C | 19.76x | — | — |
| ↳ /JS | 4.59x | — | — |
| [typeclass/generic-eq-ord-show-2000](src/Test/TypeclassGeneric2000/TypeclassGeneric2000.purs) | 1610.90 μs | — | — |
| ↳ /C | 83.08x | — | — |
| ↳ /JS | 5.06x | — | — |
| [typeclass/polymorphic-dispatch-10000](src/Test/TypeclassPolyDispatch10000/TypeclassPolyDispatch10000.purs) | 1237.05 μs | — | — |
| ↳ /C | 180.33x | — | — |
| ↳ /JS | 3.66x | — | — |
| [record/builder-rowops-1000](src/Test/RecordBuilderRowOps1000/RecordBuilderRowOps1000.purs) | 3217.60 μs | — | — |
| ↳ /C | 1214.19x | — | — |
| ↳ /JS | 7.16x | — | — |
| [int/bits-hash-10000](src/Test/IntBitsHash10000/IntBitsHash10000.purs) | 10156.17 μs | — | — |
| ↳ /C | 93.53x | — | — |
| ↳ /JS | 98.95x | — | — |
| [string/char-enum-fold-2000](src/Test/StringCharEnumFold2000/StringCharEnumFold2000.purs) | 946.81 μs | — | — |
| ↳ /C | 150.77x | — | — |
| ↳ /JS | 12.51x | — | — |
| [string/regex-replace-fn-500](src/Test/StringRegexReplaceFn500/StringRegexReplaceFn500.purs) | 2668.47 μs | — | — |
| ↳ /C | 4.71x | — | — |
| ↳ /JS | 8.81x | — | — |
| [foldable/foldM-effect-5000](src/Test/FoldableFoldMEffect5000/FoldableFoldMEffect5000.purs) | 2065.92 μs | — | — |
| ↳ /C | 74.50x | — | — |
| ↳ /JS | 4.16x | — | — |
| [closures/compose-chain-5000](src/Test/ClosuresComposeChain5000/ClosuresComposeChain5000.purs) | 2095.01 μs | — | — |
| ↳ /C | 315.04x | — | — |
| ↳ /JS | 31.55x | — | — |
| [map/union-with-asymmetric-2000](src/Test/MapUnionWithAsymmetric2000/MapUnionWithAsymmetric2000.purs) | 9261.92 μs | — | — |
| ↳ /C | 558.96x | — | — |
| ↳ /JS | 5.57x | — | — |
| [ast/traverse-state-2000](src/Test/AstTraverseState2000/AstTraverseState2000.purs) | 2904.62 μs | — | — |
| ↳ /C | 197.19x | — | — |
| ↳ /JS | 9.15x | — | — |
| [list/sort-guard-struct-1000](src/Test/ListSortGuardStruct1000/ListSortGuardStruct1000.purs) | 3910.17 μs | — | — |
| ↳ /C | 760.73x | — | — |
| ↳ /JS | 4.46x | — | — |
| [Array Indexing](src/Test/ArrayIndexing/ArrayIndexing.purs) | — | — | — |
| [JSON to Typed AST](src/Test/JsonTypedAst/JsonTypedAst.purs) | — | — | — |
| [JSON Decoding](src/Test/JsonDecoding/JsonDecoding.purs) | — | — | — |
| [perceus/rbtree-ck-2000](src/Test/PerceusRBTreeCk2000/PerceusRBTreeCk2000.purs) | — | — | — |
| [perceus/deriv-6](src/Test/PerceusDeriv6/PerceusDeriv6.purs) | — | — | — |
| [perceus/cfold-12](src/Test/PerceusCFold12/PerceusCFold12.purs) | — | — | — |
| [perceus/nqueens-9](src/Test/PerceusNQueens9/PerceusNQueens9.purs) | — | — | — |
| [perceus/quicksort-st-4000](src/Test/PerceusQuicksortST4000/PerceusQuicksortST4000.purs) | — | — | — |
| [vm/stack-machine-5000](src/Test/VmStackMachine5000/VmStackMachine5000.purs) | — | — | — |
| [vm/brainfuck-interp](src/Test/VmBrainfuckInterp/VmBrainfuckInterp.purs) | — | — | — |
| [dsl/expr-eval-500](src/Test/DslExprEval500/DslExprEval500.purs) | — | — | — |
| [dsl/regex-deriv-500](src/Test/DslRegexDeriv500/DslRegexDeriv500.purs) | — | — | — |
| [dsl/free-run-2000](src/Test/DslFreeRun2000/DslFreeRun2000.purs) | — | — | — |
| [dp/edit-distance-80](src/Test/DpEditDistance80/DpEditDistance80.purs) | — | — | — |
| [dp/matrix-chain-40](src/Test/DpMatrixChain40/DpMatrixChain40.purs) | — | — | — |
| [dp/wildcard-match-100](src/Test/DpWildcardMatch100/DpWildcardMatch100.purs) | — | — | — |
| [sim/game-of-life-32](src/Test/SimGameOfLife32/SimGameOfLife32.purs) | — | — | — |
| [game/sudoku-solver](src/Test/GameSudokuSolver/GameSudokuSolver.purs) | — | — | — |
| [graph/grid-dijkstra-24](src/Test/GraphGridDijkstra24/GraphGridDijkstra24.purs) | — | — | — |
| [graph/kruskal-uf-1000](src/Test/GraphKruskalUf1000/GraphKruskalUf1000.purs) | — | — | — |
| [graph/huffman-tree-1000](src/Test/GraphHuffmanTree1000/GraphHuffmanTree1000.purs) | — | — | — |
| [graph/word-ladder-bfs](src/Test/GraphWordLadderBfs/GraphWordLadderBfs.purs) | — | — | — |
| [geom/rect-sweep-500](src/Test/GeomRectSweep500/GeomRectSweep500.purs) | — | — | — |
| [cache/lru-2000](src/Test/CacheLru2000/CacheLru2000.purs) | — | — | — |
| [cache/lfu-2000](src/Test/CacheLfu2000/CacheLfu2000.purs) | — | — | — |
| [trie/prefix-scores-1000](src/Test/TriePrefixScores1000/TriePrefixScores1000.purs) | — | — | — |
| [bits/bloom-filter-5000](src/Test/BitsBloomFilter5000/BitsBloomFilter5000.purs) | — | — | — |
| [algo/sliding-window-5000](src/Test/AlgoSlidingWindow5000/AlgoSlidingWindow5000.purs) | — | — | — |
| [num/dot-product-5000](src/Test/NumDotProduct5000/NumDotProduct5000.purs) | — | — | — |
| [num/n-body-50](src/Test/NumNBody50/NumNBody50.purs) | — | — | — |
| [num/kmeans-200](src/Test/NumKMeans200/NumKMeans200.purs) | — | — | — |
| [num/image-blur-32](src/Test/NumImageBlur32/NumImageBlur32.purs) | — | — | — |
| [num/matmul-24](src/Test/NumMatMul24/NumMatMul24.purs) | — | — | — |
| [text/json-printer-500](src/Test/TextJsonPrinter500/TextJsonPrinter500.purs) | — | — | — |
| [text/json-diff-200](src/Test/TextJsonDiff200/TextJsonDiff200.purs) | — | — | — |
| [text/csv-report-500](src/Test/TextCsvReport500/TextCsvReport500.purs) | — | — | — |
| [text/markdown-render-200](src/Test/TextMarkdownRender200/TextMarkdownRender200.purs) | — | — | — |
| [text/lz77-rle-1000](src/Test/TextLz77Rle1000/TextLz77Rle1000.purs) | — | — | — |
| [app/inventory-reducer-2000](src/Test/AppInventoryReducer2000/AppInventoryReducer2000.purs) | — | — | — |
| [app/order-book-1000](src/Test/AppOrderBook1000/AppOrderBook1000.purs) | — | — | — |
| [app/bank-ledger-2000](src/Test/AppBankLedger2000/AppBankLedger2000.purs) | — | — | — |
| [app/sales-join-1000](src/Test/AppSalesJoin1000/AppSalesJoin1000.purs) | — | — | — |
| [app/spreadsheet-eval-200](src/Test/AppSpreadsheetEval200/AppSpreadsheetEval200.purs) | — | — | — |
| [optics/profunctor-lens-2000](src/Test/OpticsProfunctor2000/OpticsProfunctor2000.purs) | — | — | — |
| [mtl/tagless-appm-2000](src/Test/MtlTaglessAppM2000/MtlTaglessAppM2000.purs) | — | — | — |
| [rowtolist/record-codec-2000](src/Test/RowToListCodec2000/RowToListCodec2000.purs) | — | — | — |
| [variant/open-dispatch-2000](src/Test/VariantDispatch2000/VariantDispatch2000.purs) | — | — | — |
| [fold/existential-stream-2000](src/Test/FoldStream2000/FoldStream2000.purs) | — | — | — |
| **Total** | <strong>234.91 ms</strong> (n=103/151) | <strong>73.04 ms</strong> (n=14/151) | <strong>13.41 ms</strong> (n=14/151) |
| ↳ /C | <strong>42.53x</strong> | <strong>19.88x</strong> | <strong>3.65x</strong> |
| ↳ μ/C | <strong>321804.87x</strong> | <strong>2124451.98x</strong> | <strong>159667.52x</strong> |
| ↳ Q₂/C | <strong>180.33x</strong> | <strong>1019.51x</strong> | <strong>28.12x</strong> |
| ↳ Q₄/C | <strong>9484583.64x</strong> | <strong>19754410.00x</strong> | <strong>1978966.88x</strong> |
| ↳ G/C | <strong>365.76x</strong> | <strong>973.63x</strong> | <strong>191.79x</strong> |
| ↳ /JS | <strong>1.73x</strong> | <strong>0.65x</strong> | <strong>0.12x</strong> |
| ↳ μ/JS | <strong>9.97x</strong> | <strong>1.42x</strong> | <strong>0.48x</strong> |
| ↳ Q₂/JS | <strong>4.77x</strong> | <strong>1.39x</strong> | <strong>0.22x</strong> |
| ↳ Q₄/JS | <strong>98.95x</strong> | <strong>4.49x</strong> | <strong>2.24x</strong> |
| ↳ G/JS | <strong>4.66x</strong> | <strong>1.00x</strong> | <strong>0.20x</strong> |

#### Java

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/core-java-dark.svg?v=00274f72">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/core-java-light.svg?v=d6b3619e">
  <img alt="Java core benchmarks total (lower is better)" src="docs/assets/charts/core-java-light.svg?v=d6b3619e">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/core-java-ratio-c-dark.svg?v=ca269eac">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/core-java-ratio-c-light.svg?v=3e0ac524">
  <img alt="Java core benchmarks ratio vs C (lower is better)" src="docs/assets/charts/core-java-ratio-c-light.svg?v=3e0ac524">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/core-java-ratio-js-dark.svg?v=a8c94301">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/core-java-ratio-js-light.svg?v=7e44f8b9">
  <img alt="Java core benchmarks ratio vs JS (lower is better)" src="docs/assets/charts/core-java-ratio-js-light.svg?v=7e44f8b9">
</picture>

Java Benchmark          | Hand-written PureScript<br>↓<br>[javapurs](https://github.com/0x000000000000000000001/javapurs) (WIP)<br>↓<br>Java<br>↓<br>HotSpot JIT | Hand-written FP-style Java FFI<br>↓<br>[javapurs](https://github.com/0x000000000000000000001/javapurs) (WIP)<br>↓<br>Java<br>↓<br>HotSpot JIT | Hand-written imperative Java FFI<br>↓<br>[javapurs](https://github.com/0x000000000000000000001/javapurs) (WIP)<br>↓<br>Java<br>↓<br>HotSpot JIT |
----------------------- | ------------------------- | ------------------------ | ------------------------------ |
|  | <div align="center">**Stable**<br>↓<br>Coming soon...</div> |  |  |
|  | <div align="center">**WIP**<br>↓</div> |  |  |
| [AST Evaluation](src/Test/AstTree/AstTree.purs) | 0.14 μs | 0.11 μs | 0.10 μs |
| ↳ /C | 1.49x | 1.10x | 1.05x |
| ↳ /JS | 0.56x | 0.41x | 0.39x |
| [Fibonacci](src/Test/Fib/Fib.purs) | 0.26 μs | 0.099 μs | 0.077 μs |
| ↳ /C | 3.31x | 1.26x | 0.98x |
| ↳ /JS | 0.85x | 0.33x | 0.25x |
| [List Processing](src/Test/ListOps/ListOps.purs) | 5.03 μs | 4.18 μs | 0.57 μs |
| ↳ /C | 4314.99x | 3588.36x | 486.48x |
| ↳ /JS | 0.58x | 0.48x | 0.066x |
| [Tail Call Optimization](src/Test/TCO/TCO.purs) | 45.64 μs | 38.54 μs | 39.83 μs |
| ↳ /C | 1.41x | 1.19x | 1.23x |
| ↳ /JS | 0.24x | 0.21x | 0.21x |
| [Deep Record Updates](src/Test/Records/Records.purs) | 73.28 μs | 38.80 μs | 4.18 μs |
| ↳ /C | 22.66x | 12.00x | 1.29x |
| ↳ /JS | 0.99x | 0.52x | 0.056x |
| [Ackermann](src/Test/Ackermann/Ackermann.purs) | 18.18 μs | 7.60 μs | 5.80 μs |
| ↳ /C | 1.11x | 0.47x | 0.36x |
| ↳ /JS | 0.27x | 0.11x | 0.087x |
| [Church Numerals](src/Test/Church/Church.purs) | 310.51 μs | 375.72 μs | 0.0031 μs |
| ↳ /C | 274891.93x | 332619.33x | 2.76x |
| ↳ /JS | 0.24x | 0.30x | 0.0000025x |
| [Prime Sieve](src/Test/Primes/Primes.purs) | 21.29 μs | 18.40 μs | 0.54 μs |
| ↳ /C | 288.35x | 249.22x | 7.34x |
| ↳ /JS | 0.37x | 0.32x | 0.0093x |
| [Red-Black Tree](src/Test/RBTree/RBTree.purs) | 16788.38 μs | 12065.75 μs | 11828.17 μs |
| ↳ /C | 4.63x | 3.33x | 3.27x |
| ↳ /JS | 0.20x | 0.14x | 0.14x |
| [Polymorphism](src/Test/Polymorphism/Polymorphism.purs) | 0.0054 μs | 14583.08 μs | 0.0034 μs |
| ↳ /C | 4.68x | 12605026.60x | 2.91x |
| ↳ /JS | 0.00000046x | 1.23x | 0.00000028x |
| [State Monad](src/Test/StateMonad/StateMonad.purs) | 6.26 μs | 17.25 μs | 0.0033 μs |
| ↳ /C | 5513.40x | 15199.88x | 2.87x |
| ↳ /JS | 0.13x | 0.36x | 0.000069x |
| [Lazy Evaluation](src/Test/LazyEvaluation/LazyEvaluation.purs) | 5.24 μs | 8062.00 μs | 0.037 μs |
| ↳ /C | 4618.45x | 7102389.11x | 32.51x |
| ↳ /JS | 0.00037x | 0.57x | 0.0000026x |
| [Array Processing](src/Test/ArrayOps/ArrayOps.purs) | 2.96 μs | 3.06 μs | 0.50 μs |
| ↳ /C | 2136.70x | 2212.91x | 359.36x |
| ↳ /JS | 0.42x | 0.43x | 0.070x |
| [RowToList](src/Test/RowToList/RowToList.purs) | 0.013 μs | 0.0062 μs | 0.0023 μs |
| ↳ /C | 11.00x | 5.33x | 2.01x |
| ↳ /JS | 0.36x | 0.17x | 0.066x |
| [array/map-10000](src/Test/ArrayMap10000/ArrayMap10000.purs) | — | — | — |
| [array/filter-10000](src/Test/ArrayFilter10000/ArrayFilter10000.purs) | — | — | — |
| [array/foldl-sum-10000](src/Test/ArrayFoldlSum10000/ArrayFoldlSum10000.purs) | — | — | — |
| [array/sort-descending-10000](src/Test/ArraySortDescending10000/ArraySortDescending10000.purs) | — | — | — |
| [array/eq-neq-last-10000](src/Test/ArrayEqNeqLast10000/ArrayEqNeqLast10000.purs) | — | — | — |
| [array/append-1000](src/Test/ArrayAppend1000/ArrayAppend1000.purs) | — | — | — |
| [foldable/traverse-maybe-1000](src/Test/TraverseMaybe1000/TraverseMaybe1000.purs) | — | — | — |
| [foldable/traverse-maybe-fail-first-1000](src/Test/TraverseMaybeFailFirst1000/TraverseMaybeFailFirst1000.purs) | — | — | — |
| [foldable/traverse-maybe-fail-last-1000](src/Test/TraverseMaybeFailLast1000/TraverseMaybeFailLast1000.purs) | — | — | — |
| [string/cu-length-unicode-1000](src/Test/StringCodeUnitsLengthUnicode1000/StringCodeUnitsLengthUnicode1000.purs) | — | — | — |
| [string/cp-length-unicode-1000](src/Test/StringCodePointsLengthUnicode1000/StringCodePointsLengthUnicode1000.purs) | — | — | — |
| [string/indexOf-hit-10000](src/Test/StringIndexOfHit10000/StringIndexOfHit10000.purs) | — | — | — |
| [string/indexOf-miss-10000](src/Test/StringIndexOfMiss10000/StringIndexOfMiss10000.purs) | — | — | — |
| [string/cp-take-unicode-1500](src/Test/StringTakeCodePointsUnicode1500/StringTakeCodePointsUnicode1500.purs) | — | — | — |
| [string/split-1000](src/Test/StringSplit1000/StringSplit1000.purs) | — | — | — |
| [string/concat-1000](src/Test/StringConcat1000/StringConcat1000.purs) | — | — | — |
| [record/set-small-1000](src/Test/RecordSetSmall1000/RecordSetSmall1000.purs) | — | — | — |
| [record/set-medium-1000](src/Test/RecordSetMedium1000/RecordSetMedium1000.purs) | — | — | — |
| [record/set-large-1000](src/Test/RecordSetLarge1000/RecordSetLarge1000.purs) | — | — | — |
| [st/ref-write-10000](src/Test/STRefWrite10000/STRefWrite10000.purs) | — | — | — |
| [st/ref-modify-10000](src/Test/STRefModify10000/STRefModify10000.purs) | — | — | — |
| [effect/ref-write-10000](src/Test/EffectRefWrite10000/EffectRefWrite10000.purs) | — | — | — |
| [effect/ref-modify-10000](src/Test/EffectRefModify10000/EffectRefModify10000.purs) | — | — | — |
| [Array Indexing](src/Test/ArrayIndexing/ArrayIndexing.purs) | — | — | — |
| [JSON to Typed AST](src/Test/JsonTypedAst/JsonTypedAst.purs) | — | — | — |
| [JSON Decoding](src/Test/JsonDecoding/JsonDecoding.purs) | — | — | — |
| [pure/pattern-match-10000](src/Test/PurePatternMatch10000/PurePatternMatch10000.purs) | — | — | — |
| [pure/mutual-rec-1000](src/Test/PureMutualRec1000/PureMutualRec1000.purs) | — | — | — |
| [pure/ackermann-cps-3-3](src/Test/PureAckermannCps33/PureAckermannCps33.purs) | — | — | — |
| [pure/list-cons-100000](src/Test/PureListCons100000/PureListCons100000.purs) | — | — | — |
| [array/mapMaybe-10000](src/Test/ArrayMapMaybe10000/ArrayMapMaybe10000.purs) | — | — | — |
| [array/concat-100x100](src/Test/ArrayConcat100x100/ArrayConcat100x100.purs) | — | — | — |
| [array/zip-unzip-10000](src/Test/ArrayZipUnzip10000/ArrayZipUnzip10000.purs) | — | — | — |
| [array/st-push-10000](src/Test/ArraySTPush10000/ArraySTPush10000.purs) | — | — | — |
| [st/array-peek-poke-10000](src/Test/STArrayPeekPoke10000/STArrayPeekPoke10000.purs) | — | — | — |
| [foreign-object/fromFoldable-1000](src/Test/ForeignObjectFromFoldable1000/ForeignObjectFromFoldable1000.purs) | — | — | — |
| [foreign-object/lookup-loop-1000](src/Test/ForeignObjectLookupLoop1000/ForeignObjectLookupLoop1000.purs) | — | — | — |
| [foreign-object/union-1000](src/Test/ForeignObjectUnion1000/ForeignObjectUnion1000.purs) | — | — | — |
| [foreign-object/map-filter-1000](src/Test/ForeignObjectMapFilter1000/ForeignObjectMapFilter1000.purs) | — | — | — |
| [string/uncons-countPrefix-1k](src/Test/StringUnconsCountPrefix1k/StringUnconsCountPrefix1k.purs) | — | — | — |
| [string/replace-all-1k](src/Test/StringReplaceAll1k/StringReplaceAll1k.purs) | — | — | — |
| [string/toLower-1k](src/Test/StringToLower1k/StringToLower1k.purs) | — | — | — |
| [string/show-escapes-1k](src/Test/StringShowEscapes1k/StringShowEscapes1k.purs) | — | — | — |
| [string/regex-tokenize-1k](src/Test/StringRegexTokenize1k/StringRegexTokenize1k.purs) | — | — | — |
| [foldable/traverse-effect-1000](src/Test/FoldableTraverseEffect1000/FoldableTraverseEffect1000.purs) | — | — | — |
| [foldable/foldMap-string-100](src/Test/FoldableFoldMapString100/FoldableFoldMapString100.purs) | — | — | — |
| [unfoldable/unfoldr-range-10000](src/Test/UnfoldableUnfoldrRange10000/UnfoldableUnfoldrRange10000.purs) | — | — | — |
| [exceptions/try-loop-100](src/Test/ExceptionsTryLoop100/ExceptionsTryLoop100.purs) | — | — | — |
| [exceptions/throw-catch-loop-100](src/Test/ExceptionsThrowCatchLoop100/ExceptionsThrowCatchLoop100.purs) | — | — | — |
| [int/fromString-loop-1000](src/Test/IntFromStringLoop1000/IntFromStringLoop1000.purs) | — | — | — |
| [number/math-chain-10000](src/Test/NumberMathChain10000/NumberMathChain10000.purs) | — | — | — |
| [record/merge-show-1000](src/Test/RecordMergeShow1000/RecordMergeShow1000.purs) | — | — | — |
| [map/ordered-ops-1000](src/Test/MapOrderedOps1000/MapOrderedOps1000.purs) | — | — | — |
| [ast/rewrite-10000](src/Test/AstRewrite10000/AstRewrite10000.purs) | — | — | — |
| [enum/enumFromTo-10000](src/Test/EnumFromTo10000/EnumFromTo10000.purs) | — | — | — |
| [functions/curried-5-loop-10000](src/Test/FunctionsCurried5Loop10000/FunctionsCurried5Loop10000.purs) | — | — | — |
| [functions/uncurried-fn5-loop-10000](src/Test/FunctionsUncurriedFn5Loop10000/FunctionsUncurriedFn5Loop10000.purs) | — | — | — |
| [number/fromString-loop-1000](src/Test/NumberFromStringLoop1000/NumberFromStringLoop1000.purs) | — | — | — |
| [number/show-loop-1000](src/Test/NumberShowLoop1000/NumberShowLoop1000.purs) | — | — | — |
| [foldable/find-last-10000](src/Test/FoldableFindLast10000/FoldableFindLast10000.purs) | — | — | — |
| [foldable/traverseWithIndex-10000](src/Test/FoldableTraverseWithIndex10000/FoldableTraverseWithIndex10000.purs) | — | — | — |
| [array/nub-1000](src/Test/ArrayNub1000/ArrayNub1000.purs) | — | — | — |
| [string/sort-100](src/Test/StringSort100/StringSort100.purs) | — | — | — |
| [string/fromCodePointArray-1k](src/Test/StringFromCodePointArray1k/StringFromCodePointArray1k.purs) | — | — | — |
| [lazy/chain-100](src/Test/LazyChain100/LazyChain100.purs) | — | — | — |
| [either/traverse-either-1000](src/Test/EitherTraverse1000/EitherTraverse1000.purs) | — | — | — |
| [tailrec/tailRecM-either-10000](src/Test/TailRecMEither10000/TailRecMEither10000.purs) | — | — | — |
| [tailrec/tailRecM-effect-10000](src/Test/TailRecMEffect10000/TailRecMEffect10000.purs) | — | — | — |
| [list/sort-groupby-2000](src/Test/ListSortGroupBy2000/ListSortGroupBy2000.purs) | — | — | — |
| [array/sortWith-records-2000](src/Test/ArraySortWithRecords2000/ArraySortWithRecords2000.purs) | — | — | — |
| [array/partition-span-5000](src/Test/ArrayPartitionSpan5000/ArrayPartitionSpan5000.purs) | — | — | — |
| [array/st-splice-sort-5000](src/Test/ArraySTSpliceSort5000/ArraySTSpliceSort5000.purs) | — | — | — |
| [typeclass/generic-eq-ord-show-2000](src/Test/TypeclassGeneric2000/TypeclassGeneric2000.purs) | — | — | — |
| [typeclass/polymorphic-dispatch-10000](src/Test/TypeclassPolyDispatch10000/TypeclassPolyDispatch10000.purs) | — | — | — |
| [record/builder-rowops-1000](src/Test/RecordBuilderRowOps1000/RecordBuilderRowOps1000.purs) | — | — | — |
| [int/bits-hash-10000](src/Test/IntBitsHash10000/IntBitsHash10000.purs) | — | — | — |
| [foldable/foldM-effect-5000](src/Test/FoldableFoldMEffect5000/FoldableFoldMEffect5000.purs) | — | — | — |
| [closures/compose-chain-5000](src/Test/ClosuresComposeChain5000/ClosuresComposeChain5000.purs) | — | — | — |
| [transformers/state-except-eval-1000](src/Test/TransformersStateExceptEval1000/TransformersStateExceptEval1000.purs) | — | — | — |
| [transformers/reader-state-effect-1000](src/Test/TransformersReaderStateEffect1000/TransformersReaderStateEffect1000.purs) | — | — | — |
| [transformers/writer-tell-1000](src/Test/TransformersWriterTell1000/TransformersWriterTell1000.purs) | — | — | — |
| [map/string-keys-1000](src/Test/MapStringKeys1000/MapStringKeys1000.purs) | — | — | — |
| [map/composite-key-1000](src/Test/MapCompositeKey1000/MapCompositeKey1000.purs) | — | — | — |
| [set/ops-1000](src/Test/SetOps1000/SetOps1000.purs) | — | — | — |
| [parser/combinator-expr-100](src/Test/ParserCombinatorExpr100/ParserCombinatorExpr100.purs) | — | — | — |
| [graph/bfs-topo-500](src/Test/GraphBfsTopo500/GraphBfsTopo500.purs) | — | — | — |
| [list/pipeline-10000](src/Test/ListPipeline10000/ListPipeline10000.purs) | — | — | — |
| [string/char-enum-fold-2000](src/Test/StringCharEnumFold2000/StringCharEnumFold2000.purs) | — | — | — |
| [string/regex-replace-fn-500](src/Test/StringRegexReplaceFn500/StringRegexReplaceFn500.purs) | — | — | — |
| [map/union-with-asymmetric-2000](src/Test/MapUnionWithAsymmetric2000/MapUnionWithAsymmetric2000.purs) | — | — | — |
| [ast/traverse-state-2000](src/Test/AstTraverseState2000/AstTraverseState2000.purs) | — | — | — |
| [list/sort-guard-struct-1000](src/Test/ListSortGuardStruct1000/ListSortGuardStruct1000.purs) | — | — | — |
| [perceus/rbtree-ck-2000](src/Test/PerceusRBTreeCk2000/PerceusRBTreeCk2000.purs) | — | — | — |
| [perceus/deriv-6](src/Test/PerceusDeriv6/PerceusDeriv6.purs) | — | — | — |
| [perceus/cfold-12](src/Test/PerceusCFold12/PerceusCFold12.purs) | — | — | — |
| [perceus/nqueens-9](src/Test/PerceusNQueens9/PerceusNQueens9.purs) | — | — | — |
| [perceus/quicksort-st-4000](src/Test/PerceusQuicksortST4000/PerceusQuicksortST4000.purs) | — | — | — |
| [vm/stack-machine-5000](src/Test/VmStackMachine5000/VmStackMachine5000.purs) | — | — | — |
| [vm/brainfuck-interp](src/Test/VmBrainfuckInterp/VmBrainfuckInterp.purs) | — | — | — |
| [dsl/expr-eval-500](src/Test/DslExprEval500/DslExprEval500.purs) | — | — | — |
| [dsl/regex-deriv-500](src/Test/DslRegexDeriv500/DslRegexDeriv500.purs) | — | — | — |
| [dsl/free-run-2000](src/Test/DslFreeRun2000/DslFreeRun2000.purs) | — | — | — |
| [dp/edit-distance-80](src/Test/DpEditDistance80/DpEditDistance80.purs) | — | — | — |
| [dp/matrix-chain-40](src/Test/DpMatrixChain40/DpMatrixChain40.purs) | — | — | — |
| [dp/wildcard-match-100](src/Test/DpWildcardMatch100/DpWildcardMatch100.purs) | — | — | — |
| [sim/game-of-life-32](src/Test/SimGameOfLife32/SimGameOfLife32.purs) | — | — | — |
| [game/sudoku-solver](src/Test/GameSudokuSolver/GameSudokuSolver.purs) | — | — | — |
| [graph/grid-dijkstra-24](src/Test/GraphGridDijkstra24/GraphGridDijkstra24.purs) | — | — | — |
| [graph/kruskal-uf-1000](src/Test/GraphKruskalUf1000/GraphKruskalUf1000.purs) | — | — | — |
| [graph/huffman-tree-1000](src/Test/GraphHuffmanTree1000/GraphHuffmanTree1000.purs) | — | — | — |
| [graph/word-ladder-bfs](src/Test/GraphWordLadderBfs/GraphWordLadderBfs.purs) | — | — | — |
| [geom/rect-sweep-500](src/Test/GeomRectSweep500/GeomRectSweep500.purs) | — | — | — |
| [cache/lru-2000](src/Test/CacheLru2000/CacheLru2000.purs) | — | — | — |
| [cache/lfu-2000](src/Test/CacheLfu2000/CacheLfu2000.purs) | — | — | — |
| [trie/prefix-scores-1000](src/Test/TriePrefixScores1000/TriePrefixScores1000.purs) | — | — | — |
| [bits/bloom-filter-5000](src/Test/BitsBloomFilter5000/BitsBloomFilter5000.purs) | — | — | — |
| [algo/sliding-window-5000](src/Test/AlgoSlidingWindow5000/AlgoSlidingWindow5000.purs) | — | — | — |
| [num/dot-product-5000](src/Test/NumDotProduct5000/NumDotProduct5000.purs) | — | — | — |
| [num/n-body-50](src/Test/NumNBody50/NumNBody50.purs) | — | — | — |
| [num/kmeans-200](src/Test/NumKMeans200/NumKMeans200.purs) | — | — | — |
| [num/image-blur-32](src/Test/NumImageBlur32/NumImageBlur32.purs) | — | — | — |
| [num/matmul-24](src/Test/NumMatMul24/NumMatMul24.purs) | — | — | — |
| [text/json-printer-500](src/Test/TextJsonPrinter500/TextJsonPrinter500.purs) | — | — | — |
| [text/json-diff-200](src/Test/TextJsonDiff200/TextJsonDiff200.purs) | — | — | — |
| [text/csv-report-500](src/Test/TextCsvReport500/TextCsvReport500.purs) | — | — | — |
| [text/markdown-render-200](src/Test/TextMarkdownRender200/TextMarkdownRender200.purs) | — | — | — |
| [text/lz77-rle-1000](src/Test/TextLz77Rle1000/TextLz77Rle1000.purs) | — | — | — |
| [app/inventory-reducer-2000](src/Test/AppInventoryReducer2000/AppInventoryReducer2000.purs) | — | — | — |
| [app/order-book-1000](src/Test/AppOrderBook1000/AppOrderBook1000.purs) | — | — | — |
| [app/bank-ledger-2000](src/Test/AppBankLedger2000/AppBankLedger2000.purs) | — | — | — |
| [app/sales-join-1000](src/Test/AppSalesJoin1000/AppSalesJoin1000.purs) | — | — | — |
| [app/spreadsheet-eval-200](src/Test/AppSpreadsheetEval200/AppSpreadsheetEval200.purs) | — | — | — |
| [optics/profunctor-lens-2000](src/Test/OpticsProfunctor2000/OpticsProfunctor2000.purs) | — | — | — |
| [mtl/tagless-appm-2000](src/Test/MtlTaglessAppM2000/MtlTaglessAppM2000.purs) | — | — | — |
| [rowtolist/record-codec-2000](src/Test/RowToListCodec2000/RowToListCodec2000.purs) | — | — | — |
| [variant/open-dispatch-2000](src/Test/VariantDispatch2000/VariantDispatch2000.purs) | — | — | — |
| [fold/existential-stream-2000](src/Test/FoldStream2000/FoldStream2000.purs) | — | — | — |
| **Total** | <strong>17.28 ms</strong> (n=14/151) | <strong>35.21 ms</strong> (n=14/151) | <strong>11.88 ms</strong> (n=14/151) |
| ↳ /C | <strong>4.70x</strong> | <strong>9.58x</strong> | <strong>3.23x</strong> |
| ↳ μ/C | <strong>20843.86x</strong> | <strong>1432950.72x</strong> | <strong>64.60x</strong> |
| ↳ Q₂/C | <strong>16.83x</strong> | <strong>130.61x</strong> | <strong>2.82x</strong> |
| ↳ Q₄/C | <strong>274891.93x</strong> | <strong>12605026.60x</strong> | <strong>486.48x</strong> |
| ↳ G/C | <strong>83.33x</strong> | <strong>325.06x</strong> | <strong>4.82x</strong> |
| ↳ /JS | <strong>0.15x</strong> | <strong>0.31x</strong> | <strong>0.11x</strong> |
| ↳ μ/JS | <strong>0.37x</strong> | <strong>0.40x</strong> | <strong>0.097x</strong> |
| ↳ Q₂/JS | <strong>0.32x</strong> | <strong>0.34x</strong> | <strong>0.066x</strong> |
| ↳ Q₄/JS | <strong>0.99x</strong> | <strong>1.23x</strong> | <strong>0.39x</strong> |
| ↳ G/JS | <strong>0.085x</strong> | <strong>0.33x</strong> | <strong>0.0049x</strong> |

#### Koka

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/core-koka-dark.svg?v=87fbdb17">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/core-koka-light.svg?v=d5343e6c">
  <img alt="Koka vs C and purs JS across 14 tests (lower is better)" src="docs/assets/charts/core-koka-light.svg?v=d5343e6c">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/core-koka-ratio-c-dark.svg?v=099fd476">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/core-koka-ratio-c-light.svg?v=d92f46a1">
  <img alt="Koka vs C and purs JS across 14 tests — ratio vs C (lower is better)" src="docs/assets/charts/core-koka-ratio-c-light.svg?v=d92f46a1">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/core-koka-ratio-js-dark.svg?v=b4361f76">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/core-koka-ratio-js-light.svg?v=97839c62">
  <img alt="Koka vs C and purs JS across 14 tests — ratio vs JS (lower is better)" src="docs/assets/charts/core-koka-ratio-js-light.svg?v=97839c62">
</picture>

Koka Benchmark          | Hand-written Koka<br>↓<br>koka -O3 |
----------------------- | ----- |
| [AST Evaluation](src/Test/AstTree/AstTree.purs) | 0.22 μs |
| ↳ /C | 2.27x |
| ↳ /JS | 0.85x |
| [Fibonacci](src/Test/Fib/Fib.purs) | 0.12 μs |
| ↳ /C | 1.58x |
| ↳ /JS | 0.41x |
| [List Processing](src/Test/ListOps/ListOps.purs) | 4.28 μs |
| ↳ /C | 3667.51x |
| ↳ /JS | 0.50x |
| [Tail Call Optimization](src/Test/TCO/TCO.purs) | 80.51 μs |
| ↳ /C | 2.48x |
| ↳ /JS | 0.43x |
| [Deep Record Updates](src/Test/Records/Records.purs) | 158.94 μs |
| ↳ /C | 49.15x |
| ↳ /JS | 2.14x |
| [Ackermann](src/Test/Ackermann/Ackermann.purs) | 19.38 μs |
| ↳ /C | 1.19x |
| ↳ /JS | 0.29x |
| [Church Numerals](src/Test/Church/Church.purs) | 758.69 μs |
| ↳ /C | 671661.64x |
| ↳ /JS | 0.60x |
| [Prime Sieve](src/Test/Primes/Primes.purs) | 12.17 μs |
| ↳ /C | 164.81x |
| ↳ /JS | 0.21x |
| [Red-Black Tree](src/Test/RBTree/RBTree.purs) | 8746.50 μs |
| ↳ /C | 2.41x |
| ↳ /JS | 0.10x |
| [Polymorphism](src/Test/Polymorphism/Polymorphism.purs) | 35687.00 μs |
| ↳ /C | 30846398.13x |
| ↳ /JS | 3.01x |
| [State Monad](src/Test/StateMonad/StateMonad.purs) | 5.21 μs |
| ↳ /C | 4587.59x |
| ↳ /JS | 0.11x |
| [Lazy Evaluation](src/Test/LazyEvaluation/LazyEvaluation.purs) | 8982.00 μs |
| ↳ /C | 7912882.53x |
| ↳ /JS | 0.64x |
| [Array Processing](src/Test/ArrayOps/ArrayOps.purs) | 6.58 μs |
| ↳ /C | 4752.45x |
| ↳ /JS | 0.93x |
| [RowToList](src/Test/RowToList/RowToList.purs) | 0.0010 μs |
| ↳ /C | 0.89x |
| ↳ /JS | 0.029x |
| [array/map-10000](src/Test/ArrayMap10000/ArrayMap10000.purs) | — |
| [array/filter-10000](src/Test/ArrayFilter10000/ArrayFilter10000.purs) | — |
| [array/foldl-sum-10000](src/Test/ArrayFoldlSum10000/ArrayFoldlSum10000.purs) | — |
| [array/sort-descending-10000](src/Test/ArraySortDescending10000/ArraySortDescending10000.purs) | — |
| [array/eq-neq-last-10000](src/Test/ArrayEqNeqLast10000/ArrayEqNeqLast10000.purs) | — |
| [array/append-1000](src/Test/ArrayAppend1000/ArrayAppend1000.purs) | — |
| [foldable/traverse-maybe-1000](src/Test/TraverseMaybe1000/TraverseMaybe1000.purs) | — |
| [foldable/traverse-maybe-fail-first-1000](src/Test/TraverseMaybeFailFirst1000/TraverseMaybeFailFirst1000.purs) | — |
| [foldable/traverse-maybe-fail-last-1000](src/Test/TraverseMaybeFailLast1000/TraverseMaybeFailLast1000.purs) | — |
| [string/cu-length-unicode-1000](src/Test/StringCodeUnitsLengthUnicode1000/StringCodeUnitsLengthUnicode1000.purs) | — |
| [string/cp-length-unicode-1000](src/Test/StringCodePointsLengthUnicode1000/StringCodePointsLengthUnicode1000.purs) | — |
| [string/indexOf-hit-10000](src/Test/StringIndexOfHit10000/StringIndexOfHit10000.purs) | — |
| [string/indexOf-miss-10000](src/Test/StringIndexOfMiss10000/StringIndexOfMiss10000.purs) | — |
| [string/cp-take-unicode-1500](src/Test/StringTakeCodePointsUnicode1500/StringTakeCodePointsUnicode1500.purs) | — |
| [string/split-1000](src/Test/StringSplit1000/StringSplit1000.purs) | — |
| [string/concat-1000](src/Test/StringConcat1000/StringConcat1000.purs) | — |
| [record/set-small-1000](src/Test/RecordSetSmall1000/RecordSetSmall1000.purs) | — |
| [record/set-medium-1000](src/Test/RecordSetMedium1000/RecordSetMedium1000.purs) | — |
| [record/set-large-1000](src/Test/RecordSetLarge1000/RecordSetLarge1000.purs) | — |
| [st/ref-write-10000](src/Test/STRefWrite10000/STRefWrite10000.purs) | — |
| [st/ref-modify-10000](src/Test/STRefModify10000/STRefModify10000.purs) | — |
| [effect/ref-write-10000](src/Test/EffectRefWrite10000/EffectRefWrite10000.purs) | — |
| [effect/ref-modify-10000](src/Test/EffectRefModify10000/EffectRefModify10000.purs) | — |
| [Array Indexing](src/Test/ArrayIndexing/ArrayIndexing.purs) | — |
| [JSON to Typed AST](src/Test/JsonTypedAst/JsonTypedAst.purs) | — |
| [JSON Decoding](src/Test/JsonDecoding/JsonDecoding.purs) | — |
| [pure/pattern-match-10000](src/Test/PurePatternMatch10000/PurePatternMatch10000.purs) | — |
| [pure/mutual-rec-1000](src/Test/PureMutualRec1000/PureMutualRec1000.purs) | — |
| [pure/ackermann-cps-3-3](src/Test/PureAckermannCps33/PureAckermannCps33.purs) | — |
| [pure/list-cons-100000](src/Test/PureListCons100000/PureListCons100000.purs) | — |
| [array/mapMaybe-10000](src/Test/ArrayMapMaybe10000/ArrayMapMaybe10000.purs) | — |
| [array/concat-100x100](src/Test/ArrayConcat100x100/ArrayConcat100x100.purs) | — |
| [array/zip-unzip-10000](src/Test/ArrayZipUnzip10000/ArrayZipUnzip10000.purs) | — |
| [array/st-push-10000](src/Test/ArraySTPush10000/ArraySTPush10000.purs) | — |
| [st/array-peek-poke-10000](src/Test/STArrayPeekPoke10000/STArrayPeekPoke10000.purs) | — |
| [foreign-object/fromFoldable-1000](src/Test/ForeignObjectFromFoldable1000/ForeignObjectFromFoldable1000.purs) | — |
| [foreign-object/lookup-loop-1000](src/Test/ForeignObjectLookupLoop1000/ForeignObjectLookupLoop1000.purs) | — |
| [foreign-object/union-1000](src/Test/ForeignObjectUnion1000/ForeignObjectUnion1000.purs) | — |
| [foreign-object/map-filter-1000](src/Test/ForeignObjectMapFilter1000/ForeignObjectMapFilter1000.purs) | — |
| [string/uncons-countPrefix-1k](src/Test/StringUnconsCountPrefix1k/StringUnconsCountPrefix1k.purs) | — |
| [string/replace-all-1k](src/Test/StringReplaceAll1k/StringReplaceAll1k.purs) | — |
| [string/toLower-1k](src/Test/StringToLower1k/StringToLower1k.purs) | — |
| [string/show-escapes-1k](src/Test/StringShowEscapes1k/StringShowEscapes1k.purs) | — |
| [string/regex-tokenize-1k](src/Test/StringRegexTokenize1k/StringRegexTokenize1k.purs) | — |
| [foldable/traverse-effect-1000](src/Test/FoldableTraverseEffect1000/FoldableTraverseEffect1000.purs) | — |
| [foldable/foldMap-string-100](src/Test/FoldableFoldMapString100/FoldableFoldMapString100.purs) | — |
| [unfoldable/unfoldr-range-10000](src/Test/UnfoldableUnfoldrRange10000/UnfoldableUnfoldrRange10000.purs) | — |
| [exceptions/try-loop-100](src/Test/ExceptionsTryLoop100/ExceptionsTryLoop100.purs) | — |
| [exceptions/throw-catch-loop-100](src/Test/ExceptionsThrowCatchLoop100/ExceptionsThrowCatchLoop100.purs) | — |
| [int/fromString-loop-1000](src/Test/IntFromStringLoop1000/IntFromStringLoop1000.purs) | — |
| [number/math-chain-10000](src/Test/NumberMathChain10000/NumberMathChain10000.purs) | — |
| [record/merge-show-1000](src/Test/RecordMergeShow1000/RecordMergeShow1000.purs) | — |
| [map/ordered-ops-1000](src/Test/MapOrderedOps1000/MapOrderedOps1000.purs) | — |
| [ast/rewrite-10000](src/Test/AstRewrite10000/AstRewrite10000.purs) | — |
| [enum/enumFromTo-10000](src/Test/EnumFromTo10000/EnumFromTo10000.purs) | — |
| [functions/curried-5-loop-10000](src/Test/FunctionsCurried5Loop10000/FunctionsCurried5Loop10000.purs) | — |
| [functions/uncurried-fn5-loop-10000](src/Test/FunctionsUncurriedFn5Loop10000/FunctionsUncurriedFn5Loop10000.purs) | — |
| [number/fromString-loop-1000](src/Test/NumberFromStringLoop1000/NumberFromStringLoop1000.purs) | — |
| [number/show-loop-1000](src/Test/NumberShowLoop1000/NumberShowLoop1000.purs) | — |
| [foldable/find-last-10000](src/Test/FoldableFindLast10000/FoldableFindLast10000.purs) | — |
| [foldable/traverseWithIndex-10000](src/Test/FoldableTraverseWithIndex10000/FoldableTraverseWithIndex10000.purs) | — |
| [array/nub-1000](src/Test/ArrayNub1000/ArrayNub1000.purs) | — |
| [string/sort-100](src/Test/StringSort100/StringSort100.purs) | — |
| [string/fromCodePointArray-1k](src/Test/StringFromCodePointArray1k/StringFromCodePointArray1k.purs) | — |
| [lazy/chain-100](src/Test/LazyChain100/LazyChain100.purs) | — |
| [either/traverse-either-1000](src/Test/EitherTraverse1000/EitherTraverse1000.purs) | — |
| [tailrec/tailRecM-either-10000](src/Test/TailRecMEither10000/TailRecMEither10000.purs) | — |
| [tailrec/tailRecM-effect-10000](src/Test/TailRecMEffect10000/TailRecMEffect10000.purs) | — |
| [list/sort-groupby-2000](src/Test/ListSortGroupBy2000/ListSortGroupBy2000.purs) | — |
| [array/sortWith-records-2000](src/Test/ArraySortWithRecords2000/ArraySortWithRecords2000.purs) | — |
| [array/partition-span-5000](src/Test/ArrayPartitionSpan5000/ArrayPartitionSpan5000.purs) | — |
| [array/st-splice-sort-5000](src/Test/ArraySTSpliceSort5000/ArraySTSpliceSort5000.purs) | — |
| [typeclass/generic-eq-ord-show-2000](src/Test/TypeclassGeneric2000/TypeclassGeneric2000.purs) | — |
| [typeclass/polymorphic-dispatch-10000](src/Test/TypeclassPolyDispatch10000/TypeclassPolyDispatch10000.purs) | — |
| [record/builder-rowops-1000](src/Test/RecordBuilderRowOps1000/RecordBuilderRowOps1000.purs) | — |
| [int/bits-hash-10000](src/Test/IntBitsHash10000/IntBitsHash10000.purs) | — |
| [foldable/foldM-effect-5000](src/Test/FoldableFoldMEffect5000/FoldableFoldMEffect5000.purs) | — |
| [closures/compose-chain-5000](src/Test/ClosuresComposeChain5000/ClosuresComposeChain5000.purs) | — |
| [transformers/state-except-eval-1000](src/Test/TransformersStateExceptEval1000/TransformersStateExceptEval1000.purs) | — |
| [transformers/reader-state-effect-1000](src/Test/TransformersReaderStateEffect1000/TransformersReaderStateEffect1000.purs) | — |
| [transformers/writer-tell-1000](src/Test/TransformersWriterTell1000/TransformersWriterTell1000.purs) | — |
| [map/string-keys-1000](src/Test/MapStringKeys1000/MapStringKeys1000.purs) | — |
| [map/composite-key-1000](src/Test/MapCompositeKey1000/MapCompositeKey1000.purs) | — |
| [set/ops-1000](src/Test/SetOps1000/SetOps1000.purs) | — |
| [parser/combinator-expr-100](src/Test/ParserCombinatorExpr100/ParserCombinatorExpr100.purs) | — |
| [graph/bfs-topo-500](src/Test/GraphBfsTopo500/GraphBfsTopo500.purs) | — |
| [list/pipeline-10000](src/Test/ListPipeline10000/ListPipeline10000.purs) | — |
| [string/char-enum-fold-2000](src/Test/StringCharEnumFold2000/StringCharEnumFold2000.purs) | — |
| [string/regex-replace-fn-500](src/Test/StringRegexReplaceFn500/StringRegexReplaceFn500.purs) | — |
| [map/union-with-asymmetric-2000](src/Test/MapUnionWithAsymmetric2000/MapUnionWithAsymmetric2000.purs) | — |
| [ast/traverse-state-2000](src/Test/AstTraverseState2000/AstTraverseState2000.purs) | — |
| [list/sort-guard-struct-1000](src/Test/ListSortGuardStruct1000/ListSortGuardStruct1000.purs) | — |
| [perceus/rbtree-ck-2000](src/Test/PerceusRBTreeCk2000/PerceusRBTreeCk2000.purs) | — |
| [perceus/deriv-6](src/Test/PerceusDeriv6/PerceusDeriv6.purs) | — |
| [perceus/cfold-12](src/Test/PerceusCFold12/PerceusCFold12.purs) | — |
| [perceus/nqueens-9](src/Test/PerceusNQueens9/PerceusNQueens9.purs) | — |
| [perceus/quicksort-st-4000](src/Test/PerceusQuicksortST4000/PerceusQuicksortST4000.purs) | — |
| [vm/stack-machine-5000](src/Test/VmStackMachine5000/VmStackMachine5000.purs) | — |
| [vm/brainfuck-interp](src/Test/VmBrainfuckInterp/VmBrainfuckInterp.purs) | — |
| [dsl/expr-eval-500](src/Test/DslExprEval500/DslExprEval500.purs) | — |
| [dsl/regex-deriv-500](src/Test/DslRegexDeriv500/DslRegexDeriv500.purs) | — |
| [dsl/free-run-2000](src/Test/DslFreeRun2000/DslFreeRun2000.purs) | — |
| [dp/edit-distance-80](src/Test/DpEditDistance80/DpEditDistance80.purs) | — |
| [dp/matrix-chain-40](src/Test/DpMatrixChain40/DpMatrixChain40.purs) | — |
| [dp/wildcard-match-100](src/Test/DpWildcardMatch100/DpWildcardMatch100.purs) | — |
| [sim/game-of-life-32](src/Test/SimGameOfLife32/SimGameOfLife32.purs) | — |
| [game/sudoku-solver](src/Test/GameSudokuSolver/GameSudokuSolver.purs) | — |
| [graph/grid-dijkstra-24](src/Test/GraphGridDijkstra24/GraphGridDijkstra24.purs) | — |
| [graph/kruskal-uf-1000](src/Test/GraphKruskalUf1000/GraphKruskalUf1000.purs) | — |
| [graph/huffman-tree-1000](src/Test/GraphHuffmanTree1000/GraphHuffmanTree1000.purs) | — |
| [graph/word-ladder-bfs](src/Test/GraphWordLadderBfs/GraphWordLadderBfs.purs) | — |
| [geom/rect-sweep-500](src/Test/GeomRectSweep500/GeomRectSweep500.purs) | — |
| [cache/lru-2000](src/Test/CacheLru2000/CacheLru2000.purs) | — |
| [cache/lfu-2000](src/Test/CacheLfu2000/CacheLfu2000.purs) | — |
| [trie/prefix-scores-1000](src/Test/TriePrefixScores1000/TriePrefixScores1000.purs) | — |
| [bits/bloom-filter-5000](src/Test/BitsBloomFilter5000/BitsBloomFilter5000.purs) | — |
| [algo/sliding-window-5000](src/Test/AlgoSlidingWindow5000/AlgoSlidingWindow5000.purs) | — |
| [num/dot-product-5000](src/Test/NumDotProduct5000/NumDotProduct5000.purs) | — |
| [num/n-body-50](src/Test/NumNBody50/NumNBody50.purs) | — |
| [num/kmeans-200](src/Test/NumKMeans200/NumKMeans200.purs) | — |
| [num/image-blur-32](src/Test/NumImageBlur32/NumImageBlur32.purs) | — |
| [num/matmul-24](src/Test/NumMatMul24/NumMatMul24.purs) | — |
| [text/json-printer-500](src/Test/TextJsonPrinter500/TextJsonPrinter500.purs) | — |
| [text/json-diff-200](src/Test/TextJsonDiff200/TextJsonDiff200.purs) | — |
| [text/csv-report-500](src/Test/TextCsvReport500/TextCsvReport500.purs) | — |
| [text/markdown-render-200](src/Test/TextMarkdownRender200/TextMarkdownRender200.purs) | — |
| [text/lz77-rle-1000](src/Test/TextLz77Rle1000/TextLz77Rle1000.purs) | — |
| [app/inventory-reducer-2000](src/Test/AppInventoryReducer2000/AppInventoryReducer2000.purs) | — |
| [app/order-book-1000](src/Test/AppOrderBook1000/AppOrderBook1000.purs) | — |
| [app/bank-ledger-2000](src/Test/AppBankLedger2000/AppBankLedger2000.purs) | — |
| [app/sales-join-1000](src/Test/AppSalesJoin1000/AppSalesJoin1000.purs) | — |
| [app/spreadsheet-eval-200](src/Test/AppSpreadsheetEval200/AppSpreadsheetEval200.purs) | — |
| [optics/profunctor-lens-2000](src/Test/OpticsProfunctor2000/OpticsProfunctor2000.purs) | — |
| [mtl/tagless-appm-2000](src/Test/MtlTaglessAppM2000/MtlTaglessAppM2000.purs) | — |
| [rowtolist/record-codec-2000](src/Test/RowToListCodec2000/RowToListCodec2000.purs) | — |
| [variant/open-dispatch-2000](src/Test/VariantDispatch2000/VariantDispatch2000.purs) | — |
| [fold/existential-stream-2000](src/Test/FoldStream2000/FoldStream2000.purs) | — |
| **Total** | <strong>54.46 ms</strong> (n=14/151) |
| ↳ /C | <strong>14.82x</strong> |
| ↳ μ/C | <strong>2817441.05x</strong> |
| ↳ Q₂/C | <strong>106.98x</strong> |
| ↳ Q₄/C | <strong>30846398.13x</strong> |
| ↳ G/C | <strong>397.10x</strong> |
| ↳ /JS | <strong>0.49x</strong> |
| ↳ μ/JS | <strong>0.73x</strong> |
| ↳ Q₂/JS | <strong>0.46x</strong> |
| ↳ Q₄/JS | <strong>3.01x</strong> |
| ↳ G/JS | <strong>0.41x</strong> |

#### Haskell

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/core-haskell-dark.svg?v=f546ae4f">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/core-haskell-light.svg?v=04af8575">
  <img alt="Haskell vs C and purs JS across 14 tests (lower is better)" src="docs/assets/charts/core-haskell-light.svg?v=04af8575">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/core-haskell-ratio-c-dark.svg?v=9d7a1316">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/core-haskell-ratio-c-light.svg?v=8a41552f">
  <img alt="Haskell vs C and purs JS across 14 tests — ratio vs C (lower is better)" src="docs/assets/charts/core-haskell-ratio-c-light.svg?v=8a41552f">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/core-haskell-ratio-js-dark.svg?v=1815d07b">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/core-haskell-ratio-js-light.svg?v=dbbb3c40">
  <img alt="Haskell vs C and purs JS across 14 tests — ratio vs JS (lower is better)" src="docs/assets/charts/core-haskell-ratio-js-light.svg?v=dbbb3c40">
</picture>

Haskell Benchmark       | Hand-written Haskell<br>↓<br>GHC -O2 |
----------------------- | ------------------------ |
| [AST Evaluation](src/Test/AstTree/AstTree.purs) | 0.056 μs |
| ↳ /C | 0.58x |
| ↳ /JS | 0.22x |
| [Fibonacci](src/Test/Fib/Fib.purs) | 0.19 μs |
| ↳ /C | 2.49x |
| ↳ /JS | 0.64x |
| [List Processing](src/Test/ListOps/ListOps.purs) | 3.58 μs |
| ↳ /C | 3070.22x |
| ↳ /JS | 0.41x |
| [Tail Call Optimization](src/Test/TCO/TCO.purs) | 62.84 μs |
| ↳ /C | 1.94x |
| ↳ /JS | 0.34x |
| [Deep Record Updates](src/Test/Records/Records.purs) | 7.68 μs |
| ↳ /C | 2.37x |
| ↳ /JS | 0.10x |
| [Ackermann](src/Test/Ackermann/Ackermann.purs) | 6.75 μs |
| ↳ /C | 0.41x |
| ↳ /JS | 0.10x |
| [Church Numerals](src/Test/Church/Church.purs) | 143.90 μs |
| ↳ /C | 127392.45x |
| ↳ /JS | 0.11x |
| [Prime Sieve](src/Test/Primes/Primes.purs) | 21.58 μs |
| ↳ /C | 292.32x |
| ↳ /JS | 0.37x |
| [Red-Black Tree](src/Test/RBTree/RBTree.purs) | 11559.00 μs |
| ↳ /C | 3.19x |
| ↳ /JS | 0.14x |
| [Polymorphism](src/Test/Polymorphism/Polymorphism.purs) | 4883.00 μs |
| ↳ /C | 4220667.53x |
| ↳ /JS | 0.41x |
| [State Monad](src/Test/StateMonad/StateMonad.purs) | 0.016 μs |
| ↳ /C | 13.77x |
| ↳ /JS | 0.00033x |
| [Lazy Evaluation](src/Test/LazyEvaluation/LazyEvaluation.purs) | 0.46 μs |
| ↳ /C | 401.80x |
| ↳ /JS | 0.000032x |
| [Array Processing](src/Test/ArrayOps/ArrayOps.purs) | 4.33 μs |
| ↳ /C | 3125.62x |
| ↳ /JS | 0.61x |
| [RowToList](src/Test/RowToList/RowToList.purs) | 0.0041 μs |
| ↳ /C | 3.52x |
| ↳ /JS | 0.11x |
| [array/map-10000](src/Test/ArrayMap10000/ArrayMap10000.purs) | — |
| [array/filter-10000](src/Test/ArrayFilter10000/ArrayFilter10000.purs) | — |
| [array/foldl-sum-10000](src/Test/ArrayFoldlSum10000/ArrayFoldlSum10000.purs) | — |
| [array/sort-descending-10000](src/Test/ArraySortDescending10000/ArraySortDescending10000.purs) | — |
| [array/eq-neq-last-10000](src/Test/ArrayEqNeqLast10000/ArrayEqNeqLast10000.purs) | — |
| [array/append-1000](src/Test/ArrayAppend1000/ArrayAppend1000.purs) | — |
| [foldable/traverse-maybe-1000](src/Test/TraverseMaybe1000/TraverseMaybe1000.purs) | — |
| [foldable/traverse-maybe-fail-first-1000](src/Test/TraverseMaybeFailFirst1000/TraverseMaybeFailFirst1000.purs) | — |
| [foldable/traverse-maybe-fail-last-1000](src/Test/TraverseMaybeFailLast1000/TraverseMaybeFailLast1000.purs) | — |
| [string/cu-length-unicode-1000](src/Test/StringCodeUnitsLengthUnicode1000/StringCodeUnitsLengthUnicode1000.purs) | — |
| [string/cp-length-unicode-1000](src/Test/StringCodePointsLengthUnicode1000/StringCodePointsLengthUnicode1000.purs) | — |
| [string/indexOf-hit-10000](src/Test/StringIndexOfHit10000/StringIndexOfHit10000.purs) | — |
| [string/indexOf-miss-10000](src/Test/StringIndexOfMiss10000/StringIndexOfMiss10000.purs) | — |
| [string/cp-take-unicode-1500](src/Test/StringTakeCodePointsUnicode1500/StringTakeCodePointsUnicode1500.purs) | — |
| [string/split-1000](src/Test/StringSplit1000/StringSplit1000.purs) | — |
| [string/concat-1000](src/Test/StringConcat1000/StringConcat1000.purs) | — |
| [record/set-small-1000](src/Test/RecordSetSmall1000/RecordSetSmall1000.purs) | — |
| [record/set-medium-1000](src/Test/RecordSetMedium1000/RecordSetMedium1000.purs) | — |
| [record/set-large-1000](src/Test/RecordSetLarge1000/RecordSetLarge1000.purs) | — |
| [st/ref-write-10000](src/Test/STRefWrite10000/STRefWrite10000.purs) | — |
| [st/ref-modify-10000](src/Test/STRefModify10000/STRefModify10000.purs) | — |
| [effect/ref-write-10000](src/Test/EffectRefWrite10000/EffectRefWrite10000.purs) | — |
| [effect/ref-modify-10000](src/Test/EffectRefModify10000/EffectRefModify10000.purs) | — |
| [Array Indexing](src/Test/ArrayIndexing/ArrayIndexing.purs) | — |
| [JSON to Typed AST](src/Test/JsonTypedAst/JsonTypedAst.purs) | — |
| [JSON Decoding](src/Test/JsonDecoding/JsonDecoding.purs) | — |
| [pure/pattern-match-10000](src/Test/PurePatternMatch10000/PurePatternMatch10000.purs) | — |
| [pure/mutual-rec-1000](src/Test/PureMutualRec1000/PureMutualRec1000.purs) | — |
| [pure/ackermann-cps-3-3](src/Test/PureAckermannCps33/PureAckermannCps33.purs) | — |
| [pure/list-cons-100000](src/Test/PureListCons100000/PureListCons100000.purs) | — |
| [array/mapMaybe-10000](src/Test/ArrayMapMaybe10000/ArrayMapMaybe10000.purs) | — |
| [array/concat-100x100](src/Test/ArrayConcat100x100/ArrayConcat100x100.purs) | — |
| [array/zip-unzip-10000](src/Test/ArrayZipUnzip10000/ArrayZipUnzip10000.purs) | — |
| [array/st-push-10000](src/Test/ArraySTPush10000/ArraySTPush10000.purs) | — |
| [st/array-peek-poke-10000](src/Test/STArrayPeekPoke10000/STArrayPeekPoke10000.purs) | — |
| [foreign-object/fromFoldable-1000](src/Test/ForeignObjectFromFoldable1000/ForeignObjectFromFoldable1000.purs) | — |
| [foreign-object/lookup-loop-1000](src/Test/ForeignObjectLookupLoop1000/ForeignObjectLookupLoop1000.purs) | — |
| [foreign-object/union-1000](src/Test/ForeignObjectUnion1000/ForeignObjectUnion1000.purs) | — |
| [foreign-object/map-filter-1000](src/Test/ForeignObjectMapFilter1000/ForeignObjectMapFilter1000.purs) | — |
| [string/uncons-countPrefix-1k](src/Test/StringUnconsCountPrefix1k/StringUnconsCountPrefix1k.purs) | — |
| [string/replace-all-1k](src/Test/StringReplaceAll1k/StringReplaceAll1k.purs) | — |
| [string/toLower-1k](src/Test/StringToLower1k/StringToLower1k.purs) | — |
| [string/show-escapes-1k](src/Test/StringShowEscapes1k/StringShowEscapes1k.purs) | — |
| [string/regex-tokenize-1k](src/Test/StringRegexTokenize1k/StringRegexTokenize1k.purs) | — |
| [foldable/traverse-effect-1000](src/Test/FoldableTraverseEffect1000/FoldableTraverseEffect1000.purs) | — |
| [foldable/foldMap-string-100](src/Test/FoldableFoldMapString100/FoldableFoldMapString100.purs) | — |
| [unfoldable/unfoldr-range-10000](src/Test/UnfoldableUnfoldrRange10000/UnfoldableUnfoldrRange10000.purs) | — |
| [exceptions/try-loop-100](src/Test/ExceptionsTryLoop100/ExceptionsTryLoop100.purs) | — |
| [exceptions/throw-catch-loop-100](src/Test/ExceptionsThrowCatchLoop100/ExceptionsThrowCatchLoop100.purs) | — |
| [int/fromString-loop-1000](src/Test/IntFromStringLoop1000/IntFromStringLoop1000.purs) | — |
| [number/math-chain-10000](src/Test/NumberMathChain10000/NumberMathChain10000.purs) | — |
| [record/merge-show-1000](src/Test/RecordMergeShow1000/RecordMergeShow1000.purs) | — |
| [map/ordered-ops-1000](src/Test/MapOrderedOps1000/MapOrderedOps1000.purs) | — |
| [ast/rewrite-10000](src/Test/AstRewrite10000/AstRewrite10000.purs) | — |
| [enum/enumFromTo-10000](src/Test/EnumFromTo10000/EnumFromTo10000.purs) | — |
| [functions/curried-5-loop-10000](src/Test/FunctionsCurried5Loop10000/FunctionsCurried5Loop10000.purs) | — |
| [functions/uncurried-fn5-loop-10000](src/Test/FunctionsUncurriedFn5Loop10000/FunctionsUncurriedFn5Loop10000.purs) | — |
| [number/fromString-loop-1000](src/Test/NumberFromStringLoop1000/NumberFromStringLoop1000.purs) | — |
| [number/show-loop-1000](src/Test/NumberShowLoop1000/NumberShowLoop1000.purs) | — |
| [foldable/find-last-10000](src/Test/FoldableFindLast10000/FoldableFindLast10000.purs) | — |
| [foldable/traverseWithIndex-10000](src/Test/FoldableTraverseWithIndex10000/FoldableTraverseWithIndex10000.purs) | — |
| [array/nub-1000](src/Test/ArrayNub1000/ArrayNub1000.purs) | — |
| [string/sort-100](src/Test/StringSort100/StringSort100.purs) | — |
| [string/fromCodePointArray-1k](src/Test/StringFromCodePointArray1k/StringFromCodePointArray1k.purs) | — |
| [lazy/chain-100](src/Test/LazyChain100/LazyChain100.purs) | — |
| [either/traverse-either-1000](src/Test/EitherTraverse1000/EitherTraverse1000.purs) | — |
| [tailrec/tailRecM-either-10000](src/Test/TailRecMEither10000/TailRecMEither10000.purs) | — |
| [tailrec/tailRecM-effect-10000](src/Test/TailRecMEffect10000/TailRecMEffect10000.purs) | — |
| [list/sort-groupby-2000](src/Test/ListSortGroupBy2000/ListSortGroupBy2000.purs) | — |
| [array/sortWith-records-2000](src/Test/ArraySortWithRecords2000/ArraySortWithRecords2000.purs) | — |
| [array/partition-span-5000](src/Test/ArrayPartitionSpan5000/ArrayPartitionSpan5000.purs) | — |
| [array/st-splice-sort-5000](src/Test/ArraySTSpliceSort5000/ArraySTSpliceSort5000.purs) | — |
| [typeclass/generic-eq-ord-show-2000](src/Test/TypeclassGeneric2000/TypeclassGeneric2000.purs) | — |
| [typeclass/polymorphic-dispatch-10000](src/Test/TypeclassPolyDispatch10000/TypeclassPolyDispatch10000.purs) | — |
| [record/builder-rowops-1000](src/Test/RecordBuilderRowOps1000/RecordBuilderRowOps1000.purs) | — |
| [int/bits-hash-10000](src/Test/IntBitsHash10000/IntBitsHash10000.purs) | — |
| [foldable/foldM-effect-5000](src/Test/FoldableFoldMEffect5000/FoldableFoldMEffect5000.purs) | — |
| [closures/compose-chain-5000](src/Test/ClosuresComposeChain5000/ClosuresComposeChain5000.purs) | — |
| [transformers/state-except-eval-1000](src/Test/TransformersStateExceptEval1000/TransformersStateExceptEval1000.purs) | — |
| [transformers/reader-state-effect-1000](src/Test/TransformersReaderStateEffect1000/TransformersReaderStateEffect1000.purs) | — |
| [transformers/writer-tell-1000](src/Test/TransformersWriterTell1000/TransformersWriterTell1000.purs) | — |
| [map/string-keys-1000](src/Test/MapStringKeys1000/MapStringKeys1000.purs) | — |
| [map/composite-key-1000](src/Test/MapCompositeKey1000/MapCompositeKey1000.purs) | — |
| [set/ops-1000](src/Test/SetOps1000/SetOps1000.purs) | — |
| [parser/combinator-expr-100](src/Test/ParserCombinatorExpr100/ParserCombinatorExpr100.purs) | — |
| [graph/bfs-topo-500](src/Test/GraphBfsTopo500/GraphBfsTopo500.purs) | — |
| [list/pipeline-10000](src/Test/ListPipeline10000/ListPipeline10000.purs) | — |
| [string/char-enum-fold-2000](src/Test/StringCharEnumFold2000/StringCharEnumFold2000.purs) | — |
| [string/regex-replace-fn-500](src/Test/StringRegexReplaceFn500/StringRegexReplaceFn500.purs) | — |
| [map/union-with-asymmetric-2000](src/Test/MapUnionWithAsymmetric2000/MapUnionWithAsymmetric2000.purs) | — |
| [ast/traverse-state-2000](src/Test/AstTraverseState2000/AstTraverseState2000.purs) | — |
| [list/sort-guard-struct-1000](src/Test/ListSortGuardStruct1000/ListSortGuardStruct1000.purs) | — |
| [perceus/rbtree-ck-2000](src/Test/PerceusRBTreeCk2000/PerceusRBTreeCk2000.purs) | — |
| [perceus/deriv-6](src/Test/PerceusDeriv6/PerceusDeriv6.purs) | — |
| [perceus/cfold-12](src/Test/PerceusCFold12/PerceusCFold12.purs) | — |
| [perceus/nqueens-9](src/Test/PerceusNQueens9/PerceusNQueens9.purs) | — |
| [perceus/quicksort-st-4000](src/Test/PerceusQuicksortST4000/PerceusQuicksortST4000.purs) | — |
| [vm/stack-machine-5000](src/Test/VmStackMachine5000/VmStackMachine5000.purs) | — |
| [vm/brainfuck-interp](src/Test/VmBrainfuckInterp/VmBrainfuckInterp.purs) | — |
| [dsl/expr-eval-500](src/Test/DslExprEval500/DslExprEval500.purs) | — |
| [dsl/regex-deriv-500](src/Test/DslRegexDeriv500/DslRegexDeriv500.purs) | — |
| [dsl/free-run-2000](src/Test/DslFreeRun2000/DslFreeRun2000.purs) | — |
| [dp/edit-distance-80](src/Test/DpEditDistance80/DpEditDistance80.purs) | — |
| [dp/matrix-chain-40](src/Test/DpMatrixChain40/DpMatrixChain40.purs) | — |
| [dp/wildcard-match-100](src/Test/DpWildcardMatch100/DpWildcardMatch100.purs) | — |
| [sim/game-of-life-32](src/Test/SimGameOfLife32/SimGameOfLife32.purs) | — |
| [game/sudoku-solver](src/Test/GameSudokuSolver/GameSudokuSolver.purs) | — |
| [graph/grid-dijkstra-24](src/Test/GraphGridDijkstra24/GraphGridDijkstra24.purs) | — |
| [graph/kruskal-uf-1000](src/Test/GraphKruskalUf1000/GraphKruskalUf1000.purs) | — |
| [graph/huffman-tree-1000](src/Test/GraphHuffmanTree1000/GraphHuffmanTree1000.purs) | — |
| [graph/word-ladder-bfs](src/Test/GraphWordLadderBfs/GraphWordLadderBfs.purs) | — |
| [geom/rect-sweep-500](src/Test/GeomRectSweep500/GeomRectSweep500.purs) | — |
| [cache/lru-2000](src/Test/CacheLru2000/CacheLru2000.purs) | — |
| [cache/lfu-2000](src/Test/CacheLfu2000/CacheLfu2000.purs) | — |
| [trie/prefix-scores-1000](src/Test/TriePrefixScores1000/TriePrefixScores1000.purs) | — |
| [bits/bloom-filter-5000](src/Test/BitsBloomFilter5000/BitsBloomFilter5000.purs) | — |
| [algo/sliding-window-5000](src/Test/AlgoSlidingWindow5000/AlgoSlidingWindow5000.purs) | — |
| [num/dot-product-5000](src/Test/NumDotProduct5000/NumDotProduct5000.purs) | — |
| [num/n-body-50](src/Test/NumNBody50/NumNBody50.purs) | — |
| [num/kmeans-200](src/Test/NumKMeans200/NumKMeans200.purs) | — |
| [num/image-blur-32](src/Test/NumImageBlur32/NumImageBlur32.purs) | — |
| [num/matmul-24](src/Test/NumMatMul24/NumMatMul24.purs) | — |
| [text/json-printer-500](src/Test/TextJsonPrinter500/TextJsonPrinter500.purs) | — |
| [text/json-diff-200](src/Test/TextJsonDiff200/TextJsonDiff200.purs) | — |
| [text/csv-report-500](src/Test/TextCsvReport500/TextCsvReport500.purs) | — |
| [text/markdown-render-200](src/Test/TextMarkdownRender200/TextMarkdownRender200.purs) | — |
| [text/lz77-rle-1000](src/Test/TextLz77Rle1000/TextLz77Rle1000.purs) | — |
| [app/inventory-reducer-2000](src/Test/AppInventoryReducer2000/AppInventoryReducer2000.purs) | — |
| [app/order-book-1000](src/Test/AppOrderBook1000/AppOrderBook1000.purs) | — |
| [app/bank-ledger-2000](src/Test/AppBankLedger2000/AppBankLedger2000.purs) | — |
| [app/sales-join-1000](src/Test/AppSalesJoin1000/AppSalesJoin1000.purs) | — |
| [app/spreadsheet-eval-200](src/Test/AppSpreadsheetEval200/AppSpreadsheetEval200.purs) | — |
| [optics/profunctor-lens-2000](src/Test/OpticsProfunctor2000/OpticsProfunctor2000.purs) | — |
| [mtl/tagless-appm-2000](src/Test/MtlTaglessAppM2000/MtlTaglessAppM2000.purs) | — |
| [rowtolist/record-codec-2000](src/Test/RowToListCodec2000/RowToListCodec2000.purs) | — |
| [variant/open-dispatch-2000](src/Test/VariantDispatch2000/VariantDispatch2000.purs) | — |
| [fold/existential-stream-2000](src/Test/FoldStream2000/FoldStream2000.purs) | — |
| **Total** | <strong>16.69 ms</strong> (n=14/151) |
| ↳ /C | <strong>4.54x</strong> |
| ↳ μ/C | <strong>311069.87x</strong> |
| ↳ Q₂/C | <strong>8.65x</strong> |
| ↳ Q₄/C | <strong>4220667.53x</strong> |
| ↳ G/C | <strong>76.99x</strong> |
| ↳ /JS | <strong>0.15x</strong> |
| ↳ μ/JS | <strong>0.26x</strong> |
| ↳ Q₂/JS | <strong>0.18x</strong> |
| ↳ Q₄/JS | <strong>0.64x</strong> |
| ↳ G/JS | <strong>0.079x</strong> |

#### OCaml

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/core-ocaml-dark.svg?v=027d06c6">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/core-ocaml-light.svg?v=65191d62">
  <img alt="OCaml vs C and purs JS across 14 tests (lower is better)" src="docs/assets/charts/core-ocaml-light.svg?v=65191d62">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/core-ocaml-ratio-c-dark.svg?v=eb61a437">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/core-ocaml-ratio-c-light.svg?v=d98ca4ed">
  <img alt="OCaml vs C and purs JS across 14 tests — ratio vs C (lower is better)" src="docs/assets/charts/core-ocaml-ratio-c-light.svg?v=d98ca4ed">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/core-ocaml-ratio-js-dark.svg?v=c8cb7b81">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/core-ocaml-ratio-js-light.svg?v=457c0a2b">
  <img alt="OCaml vs C and purs JS across 14 tests — ratio vs JS (lower is better)" src="docs/assets/charts/core-ocaml-ratio-js-light.svg?v=457c0a2b">
</picture>

OCaml Benchmark         | Hand-written OCaml<br>↓<br>ocamlopt -O3 |
----------------------- | --------------------------- |
| [AST Evaluation](src/Test/AstTree/AstTree.purs) | 0.049 μs |
| ↳ /C | 0.51x |
| ↳ /JS | 0.19x |
| [Fibonacci](src/Test/Fib/Fib.purs) | 0.12 μs |
| ↳ /C | 1.59x |
| ↳ /JS | 0.41x |
| [List Processing](src/Test/ListOps/ListOps.purs) | 1.98 μs |
| ↳ /C | 1695.53x |
| ↳ /JS | 0.23x |
| [Tail Call Optimization](src/Test/TCO/TCO.purs) | 49.82 μs |
| ↳ /C | 1.54x |
| ↳ /JS | 0.27x |
| [Deep Record Updates](src/Test/Records/Records.purs) | 15.85 μs |
| ↳ /C | 4.90x |
| ↳ /JS | 0.21x |
| [Ackermann](src/Test/Ackermann/Ackermann.purs) | 16.05 μs |
| ↳ /C | 0.98x |
| ↳ /JS | 0.24x |
| [Church Numerals](src/Test/Church/Church.purs) | 140.38 μs |
| ↳ /C | 124273.17x |
| ↳ /JS | 0.11x |
| [Prime Sieve](src/Test/Primes/Primes.purs) | 17.94 μs |
| ↳ /C | 242.96x |
| ↳ /JS | 0.31x |
| [Red-Black Tree](src/Test/RBTree/RBTree.purs) | 10787.00 μs |
| ↳ /C | 2.98x |
| ↳ /JS | 0.13x |
| [Polymorphism](src/Test/Polymorphism/Polymorphism.purs) | 12448.00 μs |
| ↳ /C | 10759547.28x |
| ↳ /JS | 1.05x |
| [State Monad](src/Test/StateMonad/StateMonad.purs) | 10.03 μs |
| ↳ /C | 8835.26x |
| ↳ /JS | 0.21x |
| [Lazy Evaluation](src/Test/LazyEvaluation/LazyEvaluation.purs) | 5690.00 μs |
| ↳ /C | 5012725.63x |
| ↳ /JS | 0.40x |
| [Array Processing](src/Test/ArrayOps/ArrayOps.purs) | 5.89 μs |
| ↳ /C | 4257.20x |
| ↳ /JS | 0.83x |
| [RowToList](src/Test/RowToList/RowToList.purs) | 0.0047 μs |
| ↳ /C | 4.05x |
| ↳ /JS | 0.13x |
| [array/map-10000](src/Test/ArrayMap10000/ArrayMap10000.purs) | — |
| [array/filter-10000](src/Test/ArrayFilter10000/ArrayFilter10000.purs) | — |
| [array/foldl-sum-10000](src/Test/ArrayFoldlSum10000/ArrayFoldlSum10000.purs) | — |
| [array/sort-descending-10000](src/Test/ArraySortDescending10000/ArraySortDescending10000.purs) | — |
| [array/eq-neq-last-10000](src/Test/ArrayEqNeqLast10000/ArrayEqNeqLast10000.purs) | — |
| [array/append-1000](src/Test/ArrayAppend1000/ArrayAppend1000.purs) | — |
| [foldable/traverse-maybe-1000](src/Test/TraverseMaybe1000/TraverseMaybe1000.purs) | — |
| [foldable/traverse-maybe-fail-first-1000](src/Test/TraverseMaybeFailFirst1000/TraverseMaybeFailFirst1000.purs) | — |
| [foldable/traverse-maybe-fail-last-1000](src/Test/TraverseMaybeFailLast1000/TraverseMaybeFailLast1000.purs) | — |
| [string/cu-length-unicode-1000](src/Test/StringCodeUnitsLengthUnicode1000/StringCodeUnitsLengthUnicode1000.purs) | — |
| [string/cp-length-unicode-1000](src/Test/StringCodePointsLengthUnicode1000/StringCodePointsLengthUnicode1000.purs) | — |
| [string/indexOf-hit-10000](src/Test/StringIndexOfHit10000/StringIndexOfHit10000.purs) | — |
| [string/indexOf-miss-10000](src/Test/StringIndexOfMiss10000/StringIndexOfMiss10000.purs) | — |
| [string/cp-take-unicode-1500](src/Test/StringTakeCodePointsUnicode1500/StringTakeCodePointsUnicode1500.purs) | — |
| [string/split-1000](src/Test/StringSplit1000/StringSplit1000.purs) | — |
| [string/concat-1000](src/Test/StringConcat1000/StringConcat1000.purs) | — |
| [record/set-small-1000](src/Test/RecordSetSmall1000/RecordSetSmall1000.purs) | — |
| [record/set-medium-1000](src/Test/RecordSetMedium1000/RecordSetMedium1000.purs) | — |
| [record/set-large-1000](src/Test/RecordSetLarge1000/RecordSetLarge1000.purs) | — |
| [st/ref-write-10000](src/Test/STRefWrite10000/STRefWrite10000.purs) | — |
| [st/ref-modify-10000](src/Test/STRefModify10000/STRefModify10000.purs) | — |
| [effect/ref-write-10000](src/Test/EffectRefWrite10000/EffectRefWrite10000.purs) | — |
| [effect/ref-modify-10000](src/Test/EffectRefModify10000/EffectRefModify10000.purs) | — |
| [Array Indexing](src/Test/ArrayIndexing/ArrayIndexing.purs) | — |
| [JSON to Typed AST](src/Test/JsonTypedAst/JsonTypedAst.purs) | — |
| [JSON Decoding](src/Test/JsonDecoding/JsonDecoding.purs) | — |
| [pure/pattern-match-10000](src/Test/PurePatternMatch10000/PurePatternMatch10000.purs) | — |
| [pure/mutual-rec-1000](src/Test/PureMutualRec1000/PureMutualRec1000.purs) | — |
| [pure/ackermann-cps-3-3](src/Test/PureAckermannCps33/PureAckermannCps33.purs) | — |
| [pure/list-cons-100000](src/Test/PureListCons100000/PureListCons100000.purs) | — |
| [array/mapMaybe-10000](src/Test/ArrayMapMaybe10000/ArrayMapMaybe10000.purs) | — |
| [array/concat-100x100](src/Test/ArrayConcat100x100/ArrayConcat100x100.purs) | — |
| [array/zip-unzip-10000](src/Test/ArrayZipUnzip10000/ArrayZipUnzip10000.purs) | — |
| [array/st-push-10000](src/Test/ArraySTPush10000/ArraySTPush10000.purs) | — |
| [st/array-peek-poke-10000](src/Test/STArrayPeekPoke10000/STArrayPeekPoke10000.purs) | — |
| [foreign-object/fromFoldable-1000](src/Test/ForeignObjectFromFoldable1000/ForeignObjectFromFoldable1000.purs) | — |
| [foreign-object/lookup-loop-1000](src/Test/ForeignObjectLookupLoop1000/ForeignObjectLookupLoop1000.purs) | — |
| [foreign-object/union-1000](src/Test/ForeignObjectUnion1000/ForeignObjectUnion1000.purs) | — |
| [foreign-object/map-filter-1000](src/Test/ForeignObjectMapFilter1000/ForeignObjectMapFilter1000.purs) | — |
| [string/uncons-countPrefix-1k](src/Test/StringUnconsCountPrefix1k/StringUnconsCountPrefix1k.purs) | — |
| [string/replace-all-1k](src/Test/StringReplaceAll1k/StringReplaceAll1k.purs) | — |
| [string/toLower-1k](src/Test/StringToLower1k/StringToLower1k.purs) | — |
| [string/show-escapes-1k](src/Test/StringShowEscapes1k/StringShowEscapes1k.purs) | — |
| [string/regex-tokenize-1k](src/Test/StringRegexTokenize1k/StringRegexTokenize1k.purs) | — |
| [foldable/traverse-effect-1000](src/Test/FoldableTraverseEffect1000/FoldableTraverseEffect1000.purs) | — |
| [foldable/foldMap-string-100](src/Test/FoldableFoldMapString100/FoldableFoldMapString100.purs) | — |
| [unfoldable/unfoldr-range-10000](src/Test/UnfoldableUnfoldrRange10000/UnfoldableUnfoldrRange10000.purs) | — |
| [exceptions/try-loop-100](src/Test/ExceptionsTryLoop100/ExceptionsTryLoop100.purs) | — |
| [exceptions/throw-catch-loop-100](src/Test/ExceptionsThrowCatchLoop100/ExceptionsThrowCatchLoop100.purs) | — |
| [int/fromString-loop-1000](src/Test/IntFromStringLoop1000/IntFromStringLoop1000.purs) | — |
| [number/math-chain-10000](src/Test/NumberMathChain10000/NumberMathChain10000.purs) | — |
| [record/merge-show-1000](src/Test/RecordMergeShow1000/RecordMergeShow1000.purs) | — |
| [map/ordered-ops-1000](src/Test/MapOrderedOps1000/MapOrderedOps1000.purs) | — |
| [ast/rewrite-10000](src/Test/AstRewrite10000/AstRewrite10000.purs) | — |
| [enum/enumFromTo-10000](src/Test/EnumFromTo10000/EnumFromTo10000.purs) | — |
| [functions/curried-5-loop-10000](src/Test/FunctionsCurried5Loop10000/FunctionsCurried5Loop10000.purs) | — |
| [functions/uncurried-fn5-loop-10000](src/Test/FunctionsUncurriedFn5Loop10000/FunctionsUncurriedFn5Loop10000.purs) | — |
| [number/fromString-loop-1000](src/Test/NumberFromStringLoop1000/NumberFromStringLoop1000.purs) | — |
| [number/show-loop-1000](src/Test/NumberShowLoop1000/NumberShowLoop1000.purs) | — |
| [foldable/find-last-10000](src/Test/FoldableFindLast10000/FoldableFindLast10000.purs) | — |
| [foldable/traverseWithIndex-10000](src/Test/FoldableTraverseWithIndex10000/FoldableTraverseWithIndex10000.purs) | — |
| [array/nub-1000](src/Test/ArrayNub1000/ArrayNub1000.purs) | — |
| [string/sort-100](src/Test/StringSort100/StringSort100.purs) | — |
| [string/fromCodePointArray-1k](src/Test/StringFromCodePointArray1k/StringFromCodePointArray1k.purs) | — |
| [lazy/chain-100](src/Test/LazyChain100/LazyChain100.purs) | — |
| [either/traverse-either-1000](src/Test/EitherTraverse1000/EitherTraverse1000.purs) | — |
| [tailrec/tailRecM-either-10000](src/Test/TailRecMEither10000/TailRecMEither10000.purs) | — |
| [tailrec/tailRecM-effect-10000](src/Test/TailRecMEffect10000/TailRecMEffect10000.purs) | — |
| [list/sort-groupby-2000](src/Test/ListSortGroupBy2000/ListSortGroupBy2000.purs) | — |
| [array/sortWith-records-2000](src/Test/ArraySortWithRecords2000/ArraySortWithRecords2000.purs) | — |
| [array/partition-span-5000](src/Test/ArrayPartitionSpan5000/ArrayPartitionSpan5000.purs) | — |
| [array/st-splice-sort-5000](src/Test/ArraySTSpliceSort5000/ArraySTSpliceSort5000.purs) | — |
| [typeclass/generic-eq-ord-show-2000](src/Test/TypeclassGeneric2000/TypeclassGeneric2000.purs) | — |
| [typeclass/polymorphic-dispatch-10000](src/Test/TypeclassPolyDispatch10000/TypeclassPolyDispatch10000.purs) | — |
| [record/builder-rowops-1000](src/Test/RecordBuilderRowOps1000/RecordBuilderRowOps1000.purs) | — |
| [int/bits-hash-10000](src/Test/IntBitsHash10000/IntBitsHash10000.purs) | — |
| [foldable/foldM-effect-5000](src/Test/FoldableFoldMEffect5000/FoldableFoldMEffect5000.purs) | — |
| [closures/compose-chain-5000](src/Test/ClosuresComposeChain5000/ClosuresComposeChain5000.purs) | — |
| [transformers/state-except-eval-1000](src/Test/TransformersStateExceptEval1000/TransformersStateExceptEval1000.purs) | — |
| [transformers/reader-state-effect-1000](src/Test/TransformersReaderStateEffect1000/TransformersReaderStateEffect1000.purs) | — |
| [transformers/writer-tell-1000](src/Test/TransformersWriterTell1000/TransformersWriterTell1000.purs) | — |
| [map/string-keys-1000](src/Test/MapStringKeys1000/MapStringKeys1000.purs) | — |
| [map/composite-key-1000](src/Test/MapCompositeKey1000/MapCompositeKey1000.purs) | — |
| [set/ops-1000](src/Test/SetOps1000/SetOps1000.purs) | — |
| [parser/combinator-expr-100](src/Test/ParserCombinatorExpr100/ParserCombinatorExpr100.purs) | — |
| [graph/bfs-topo-500](src/Test/GraphBfsTopo500/GraphBfsTopo500.purs) | — |
| [list/pipeline-10000](src/Test/ListPipeline10000/ListPipeline10000.purs) | — |
| [string/char-enum-fold-2000](src/Test/StringCharEnumFold2000/StringCharEnumFold2000.purs) | — |
| [string/regex-replace-fn-500](src/Test/StringRegexReplaceFn500/StringRegexReplaceFn500.purs) | — |
| [map/union-with-asymmetric-2000](src/Test/MapUnionWithAsymmetric2000/MapUnionWithAsymmetric2000.purs) | — |
| [ast/traverse-state-2000](src/Test/AstTraverseState2000/AstTraverseState2000.purs) | — |
| [list/sort-guard-struct-1000](src/Test/ListSortGuardStruct1000/ListSortGuardStruct1000.purs) | — |
| [perceus/rbtree-ck-2000](src/Test/PerceusRBTreeCk2000/PerceusRBTreeCk2000.purs) | — |
| [perceus/deriv-6](src/Test/PerceusDeriv6/PerceusDeriv6.purs) | — |
| [perceus/cfold-12](src/Test/PerceusCFold12/PerceusCFold12.purs) | — |
| [perceus/nqueens-9](src/Test/PerceusNQueens9/PerceusNQueens9.purs) | — |
| [perceus/quicksort-st-4000](src/Test/PerceusQuicksortST4000/PerceusQuicksortST4000.purs) | — |
| [vm/stack-machine-5000](src/Test/VmStackMachine5000/VmStackMachine5000.purs) | — |
| [vm/brainfuck-interp](src/Test/VmBrainfuckInterp/VmBrainfuckInterp.purs) | — |
| [dsl/expr-eval-500](src/Test/DslExprEval500/DslExprEval500.purs) | — |
| [dsl/regex-deriv-500](src/Test/DslRegexDeriv500/DslRegexDeriv500.purs) | — |
| [dsl/free-run-2000](src/Test/DslFreeRun2000/DslFreeRun2000.purs) | — |
| [dp/edit-distance-80](src/Test/DpEditDistance80/DpEditDistance80.purs) | — |
| [dp/matrix-chain-40](src/Test/DpMatrixChain40/DpMatrixChain40.purs) | — |
| [dp/wildcard-match-100](src/Test/DpWildcardMatch100/DpWildcardMatch100.purs) | — |
| [sim/game-of-life-32](src/Test/SimGameOfLife32/SimGameOfLife32.purs) | — |
| [game/sudoku-solver](src/Test/GameSudokuSolver/GameSudokuSolver.purs) | — |
| [graph/grid-dijkstra-24](src/Test/GraphGridDijkstra24/GraphGridDijkstra24.purs) | — |
| [graph/kruskal-uf-1000](src/Test/GraphKruskalUf1000/GraphKruskalUf1000.purs) | — |
| [graph/huffman-tree-1000](src/Test/GraphHuffmanTree1000/GraphHuffmanTree1000.purs) | — |
| [graph/word-ladder-bfs](src/Test/GraphWordLadderBfs/GraphWordLadderBfs.purs) | — |
| [geom/rect-sweep-500](src/Test/GeomRectSweep500/GeomRectSweep500.purs) | — |
| [cache/lru-2000](src/Test/CacheLru2000/CacheLru2000.purs) | — |
| [cache/lfu-2000](src/Test/CacheLfu2000/CacheLfu2000.purs) | — |
| [trie/prefix-scores-1000](src/Test/TriePrefixScores1000/TriePrefixScores1000.purs) | — |
| [bits/bloom-filter-5000](src/Test/BitsBloomFilter5000/BitsBloomFilter5000.purs) | — |
| [algo/sliding-window-5000](src/Test/AlgoSlidingWindow5000/AlgoSlidingWindow5000.purs) | — |
| [num/dot-product-5000](src/Test/NumDotProduct5000/NumDotProduct5000.purs) | — |
| [num/n-body-50](src/Test/NumNBody50/NumNBody50.purs) | — |
| [num/kmeans-200](src/Test/NumKMeans200/NumKMeans200.purs) | — |
| [num/image-blur-32](src/Test/NumImageBlur32/NumImageBlur32.purs) | — |
| [num/matmul-24](src/Test/NumMatMul24/NumMatMul24.purs) | — |
| [text/json-printer-500](src/Test/TextJsonPrinter500/TextJsonPrinter500.purs) | — |
| [text/json-diff-200](src/Test/TextJsonDiff200/TextJsonDiff200.purs) | — |
| [text/csv-report-500](src/Test/TextCsvReport500/TextCsvReport500.purs) | — |
| [text/markdown-render-200](src/Test/TextMarkdownRender200/TextMarkdownRender200.purs) | — |
| [text/lz77-rle-1000](src/Test/TextLz77Rle1000/TextLz77Rle1000.purs) | — |
| [app/inventory-reducer-2000](src/Test/AppInventoryReducer2000/AppInventoryReducer2000.purs) | — |
| [app/order-book-1000](src/Test/AppOrderBook1000/AppOrderBook1000.purs) | — |
| [app/bank-ledger-2000](src/Test/AppBankLedger2000/AppBankLedger2000.purs) | — |
| [app/sales-join-1000](src/Test/AppSalesJoin1000/AppSalesJoin1000.purs) | — |
| [app/spreadsheet-eval-200](src/Test/AppSpreadsheetEval200/AppSpreadsheetEval200.purs) | — |
| [optics/profunctor-lens-2000](src/Test/OpticsProfunctor2000/OpticsProfunctor2000.purs) | — |
| [mtl/tagless-appm-2000](src/Test/MtlTaglessAppM2000/MtlTaglessAppM2000.purs) | — |
| [rowtolist/record-codec-2000](src/Test/RowToListCodec2000/RowToListCodec2000.purs) | — |
| [variant/open-dispatch-2000](src/Test/VariantDispatch2000/VariantDispatch2000.purs) | — |
| [fold/existential-stream-2000](src/Test/FoldStream2000/FoldStream2000.purs) | — |
| **Total** | <strong>29.18 ms</strong> (n=14/151) |
| ↳ /C | <strong>7.94x</strong> |
| ↳ μ/C | <strong>1136542.40x</strong> |
| ↳ Q₂/C | <strong>123.93x</strong> |
| ↳ Q₄/C | <strong>10759547.28x</strong> |
| ↳ G/C | <strong>262.97x</strong> |
| ↳ /JS | <strong>0.26x</strong> |
| ↳ μ/JS | <strong>0.34x</strong> |
| ↳ Q₂/JS | <strong>0.23x</strong> |
| ↳ Q₄/JS | <strong>1.05x</strong> |
| ↳ G/JS | <strong>0.27x</strong> |

#### C++

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/core-cpp-dark.svg?v=87ad3c71">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/core-cpp-light.svg?v=169f4d7d">
  <img alt="C++ pscpp vs C and purs JS across 14 tests (lower is better, log scale)" src="docs/assets/charts/core-cpp-light.svg?v=169f4d7d">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/core-cpp-ratio-c-dark.svg?v=2cc18527">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/core-cpp-ratio-c-light.svg?v=8e48ce2e">
  <img alt="C++ pscpp vs C and purs JS across 14 tests — ratio vs C (lower is better, log scale)" src="docs/assets/charts/core-cpp-ratio-c-light.svg?v=8e48ce2e">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/core-cpp-ratio-js-dark.svg?v=6cd9ba3c">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/core-cpp-ratio-js-light.svg?v=267166ac">
  <img alt="C++ pscpp vs C and purs JS across 14 tests — ratio vs JS (lower is better, log scale)" src="docs/assets/charts/core-cpp-ratio-js-light.svg?v=267166ac">
</picture>

C++ Benchmark           | Hand-written PureScript<br>↓<br>[pscpp](https://github.com/purescript-native/purescript)<br>↓<br>C++<br>↓<br>clang++ -O3 |
----------------------- | ------------------------- |
| [AST Evaluation](src/Test/AstTree/AstTree.purs) | 2.71 μs |
| ↳ /C | 28.15x |
| ↳ /JS | 10.53x |
| [Fibonacci](src/Test/Fib/Fib.purs) | 0.31 μs |
| ↳ /C | 4.03x |
| ↳ /JS | 1.04x |
| [List Processing](src/Test/ListOps/ListOps.purs) | 154.89 μs |
| ↳ /C | 132868.02x |
| ↳ /JS | 17.94x |
| [Tail Call Optimization](src/Test/TCO/TCO.purs) | 2844.59 μs |
| ↳ /C | 87.75x |
| ↳ /JS | 15.20x |
| [Deep Record Updates](src/Test/Records/Records.purs) | 1453.15 μs |
| ↳ /C | 449.38x |
| ↳ /JS | 19.55x |
| [Ackermann](src/Test/Ackermann/Ackermann.purs) | 221.50 μs |
| ↳ /C | 13.58x |
| ↳ /JS | 3.32x |
| [Church Numerals](src/Test/Church/Church.purs) | 2630.26 μs |
| ↳ /C | 2328554.15x |
| ↳ /JS | 2.07x |
| [Prime Sieve](src/Test/Primes/Primes.purs) | 974.45 μs |
| ↳ /C | 13198.67x |
| ↳ /JS | 16.80x |
| [Red-Black Tree](src/Test/RBTree/RBTree.purs) | 613388.67 μs |
| ↳ /C | 169.33x |
| ↳ /JS | 7.28x |
| [Polymorphism](src/Test/Polymorphism/Polymorphism.purs) | 265261.00 μs |
| ↳ /C | 229280870.17x |
| ↳ /JS | 22.41x |
| [State Monad](src/Test/StateMonad/StateMonad.purs) | 293.30 μs |
| ↳ /C | 258453.93x |
| ↳ /JS | 6.20x |
| [Lazy Evaluation](src/Test/LazyEvaluation/LazyEvaluation.purs) | 36615.58 μs |
| ↳ /C | 32257271.76x |
| ↳ /JS | 2.60x |
| [Array Processing](src/Test/ArrayOps/ArrayOps.purs) | 36.57 μs |
| ↳ /C | 26420.94x |
| ↳ /JS | 5.17x |
| [RowToList](src/Test/RowToList/RowToList.purs) | 0.48 μs |
| ↳ /C | 417.08x |
| ↳ /JS | 13.61x |
| [array/map-10000](src/Test/ArrayMap10000/ArrayMap10000.purs) | — |
| [array/filter-10000](src/Test/ArrayFilter10000/ArrayFilter10000.purs) | — |
| [array/foldl-sum-10000](src/Test/ArrayFoldlSum10000/ArrayFoldlSum10000.purs) | — |
| [array/sort-descending-10000](src/Test/ArraySortDescending10000/ArraySortDescending10000.purs) | — |
| [array/eq-neq-last-10000](src/Test/ArrayEqNeqLast10000/ArrayEqNeqLast10000.purs) | — |
| [array/append-1000](src/Test/ArrayAppend1000/ArrayAppend1000.purs) | — |
| [foldable/traverse-maybe-1000](src/Test/TraverseMaybe1000/TraverseMaybe1000.purs) | — |
| [foldable/traverse-maybe-fail-first-1000](src/Test/TraverseMaybeFailFirst1000/TraverseMaybeFailFirst1000.purs) | — |
| [foldable/traverse-maybe-fail-last-1000](src/Test/TraverseMaybeFailLast1000/TraverseMaybeFailLast1000.purs) | — |
| [string/cu-length-unicode-1000](src/Test/StringCodeUnitsLengthUnicode1000/StringCodeUnitsLengthUnicode1000.purs) | — |
| [string/cp-length-unicode-1000](src/Test/StringCodePointsLengthUnicode1000/StringCodePointsLengthUnicode1000.purs) | — |
| [string/indexOf-hit-10000](src/Test/StringIndexOfHit10000/StringIndexOfHit10000.purs) | — |
| [string/indexOf-miss-10000](src/Test/StringIndexOfMiss10000/StringIndexOfMiss10000.purs) | — |
| [string/cp-take-unicode-1500](src/Test/StringTakeCodePointsUnicode1500/StringTakeCodePointsUnicode1500.purs) | — |
| [string/split-1000](src/Test/StringSplit1000/StringSplit1000.purs) | — |
| [string/concat-1000](src/Test/StringConcat1000/StringConcat1000.purs) | — |
| [record/set-small-1000](src/Test/RecordSetSmall1000/RecordSetSmall1000.purs) | — |
| [record/set-medium-1000](src/Test/RecordSetMedium1000/RecordSetMedium1000.purs) | — |
| [record/set-large-1000](src/Test/RecordSetLarge1000/RecordSetLarge1000.purs) | — |
| [st/ref-write-10000](src/Test/STRefWrite10000/STRefWrite10000.purs) | — |
| [st/ref-modify-10000](src/Test/STRefModify10000/STRefModify10000.purs) | — |
| [effect/ref-write-10000](src/Test/EffectRefWrite10000/EffectRefWrite10000.purs) | — |
| [effect/ref-modify-10000](src/Test/EffectRefModify10000/EffectRefModify10000.purs) | — |
| [Array Indexing](src/Test/ArrayIndexing/ArrayIndexing.purs) | — |
| [JSON to Typed AST](src/Test/JsonTypedAst/JsonTypedAst.purs) | — |
| [JSON Decoding](src/Test/JsonDecoding/JsonDecoding.purs) | — |
| [pure/pattern-match-10000](src/Test/PurePatternMatch10000/PurePatternMatch10000.purs) | — |
| [pure/mutual-rec-1000](src/Test/PureMutualRec1000/PureMutualRec1000.purs) | — |
| [pure/ackermann-cps-3-3](src/Test/PureAckermannCps33/PureAckermannCps33.purs) | — |
| [pure/list-cons-100000](src/Test/PureListCons100000/PureListCons100000.purs) | — |
| [array/mapMaybe-10000](src/Test/ArrayMapMaybe10000/ArrayMapMaybe10000.purs) | — |
| [array/concat-100x100](src/Test/ArrayConcat100x100/ArrayConcat100x100.purs) | — |
| [array/zip-unzip-10000](src/Test/ArrayZipUnzip10000/ArrayZipUnzip10000.purs) | — |
| [array/st-push-10000](src/Test/ArraySTPush10000/ArraySTPush10000.purs) | — |
| [st/array-peek-poke-10000](src/Test/STArrayPeekPoke10000/STArrayPeekPoke10000.purs) | — |
| [foreign-object/fromFoldable-1000](src/Test/ForeignObjectFromFoldable1000/ForeignObjectFromFoldable1000.purs) | — |
| [foreign-object/lookup-loop-1000](src/Test/ForeignObjectLookupLoop1000/ForeignObjectLookupLoop1000.purs) | — |
| [foreign-object/union-1000](src/Test/ForeignObjectUnion1000/ForeignObjectUnion1000.purs) | — |
| [foreign-object/map-filter-1000](src/Test/ForeignObjectMapFilter1000/ForeignObjectMapFilter1000.purs) | — |
| [string/uncons-countPrefix-1k](src/Test/StringUnconsCountPrefix1k/StringUnconsCountPrefix1k.purs) | — |
| [string/replace-all-1k](src/Test/StringReplaceAll1k/StringReplaceAll1k.purs) | — |
| [string/toLower-1k](src/Test/StringToLower1k/StringToLower1k.purs) | — |
| [string/show-escapes-1k](src/Test/StringShowEscapes1k/StringShowEscapes1k.purs) | — |
| [string/regex-tokenize-1k](src/Test/StringRegexTokenize1k/StringRegexTokenize1k.purs) | — |
| [foldable/traverse-effect-1000](src/Test/FoldableTraverseEffect1000/FoldableTraverseEffect1000.purs) | — |
| [foldable/foldMap-string-100](src/Test/FoldableFoldMapString100/FoldableFoldMapString100.purs) | — |
| [unfoldable/unfoldr-range-10000](src/Test/UnfoldableUnfoldrRange10000/UnfoldableUnfoldrRange10000.purs) | — |
| [exceptions/try-loop-100](src/Test/ExceptionsTryLoop100/ExceptionsTryLoop100.purs) | — |
| [exceptions/throw-catch-loop-100](src/Test/ExceptionsThrowCatchLoop100/ExceptionsThrowCatchLoop100.purs) | — |
| [int/fromString-loop-1000](src/Test/IntFromStringLoop1000/IntFromStringLoop1000.purs) | — |
| [number/math-chain-10000](src/Test/NumberMathChain10000/NumberMathChain10000.purs) | — |
| [record/merge-show-1000](src/Test/RecordMergeShow1000/RecordMergeShow1000.purs) | — |
| [map/ordered-ops-1000](src/Test/MapOrderedOps1000/MapOrderedOps1000.purs) | — |
| [ast/rewrite-10000](src/Test/AstRewrite10000/AstRewrite10000.purs) | — |
| [enum/enumFromTo-10000](src/Test/EnumFromTo10000/EnumFromTo10000.purs) | — |
| [functions/curried-5-loop-10000](src/Test/FunctionsCurried5Loop10000/FunctionsCurried5Loop10000.purs) | — |
| [functions/uncurried-fn5-loop-10000](src/Test/FunctionsUncurriedFn5Loop10000/FunctionsUncurriedFn5Loop10000.purs) | — |
| [number/fromString-loop-1000](src/Test/NumberFromStringLoop1000/NumberFromStringLoop1000.purs) | — |
| [number/show-loop-1000](src/Test/NumberShowLoop1000/NumberShowLoop1000.purs) | — |
| [foldable/find-last-10000](src/Test/FoldableFindLast10000/FoldableFindLast10000.purs) | — |
| [foldable/traverseWithIndex-10000](src/Test/FoldableTraverseWithIndex10000/FoldableTraverseWithIndex10000.purs) | — |
| [array/nub-1000](src/Test/ArrayNub1000/ArrayNub1000.purs) | — |
| [string/sort-100](src/Test/StringSort100/StringSort100.purs) | — |
| [string/fromCodePointArray-1k](src/Test/StringFromCodePointArray1k/StringFromCodePointArray1k.purs) | — |
| [lazy/chain-100](src/Test/LazyChain100/LazyChain100.purs) | — |
| [either/traverse-either-1000](src/Test/EitherTraverse1000/EitherTraverse1000.purs) | — |
| [tailrec/tailRecM-either-10000](src/Test/TailRecMEither10000/TailRecMEither10000.purs) | — |
| [tailrec/tailRecM-effect-10000](src/Test/TailRecMEffect10000/TailRecMEffect10000.purs) | — |
| [list/sort-groupby-2000](src/Test/ListSortGroupBy2000/ListSortGroupBy2000.purs) | — |
| [array/sortWith-records-2000](src/Test/ArraySortWithRecords2000/ArraySortWithRecords2000.purs) | — |
| [array/partition-span-5000](src/Test/ArrayPartitionSpan5000/ArrayPartitionSpan5000.purs) | — |
| [array/st-splice-sort-5000](src/Test/ArraySTSpliceSort5000/ArraySTSpliceSort5000.purs) | — |
| [typeclass/generic-eq-ord-show-2000](src/Test/TypeclassGeneric2000/TypeclassGeneric2000.purs) | — |
| [typeclass/polymorphic-dispatch-10000](src/Test/TypeclassPolyDispatch10000/TypeclassPolyDispatch10000.purs) | — |
| [record/builder-rowops-1000](src/Test/RecordBuilderRowOps1000/RecordBuilderRowOps1000.purs) | — |
| [int/bits-hash-10000](src/Test/IntBitsHash10000/IntBitsHash10000.purs) | — |
| [foldable/foldM-effect-5000](src/Test/FoldableFoldMEffect5000/FoldableFoldMEffect5000.purs) | — |
| [closures/compose-chain-5000](src/Test/ClosuresComposeChain5000/ClosuresComposeChain5000.purs) | — |
| [transformers/state-except-eval-1000](src/Test/TransformersStateExceptEval1000/TransformersStateExceptEval1000.purs) | — |
| [transformers/reader-state-effect-1000](src/Test/TransformersReaderStateEffect1000/TransformersReaderStateEffect1000.purs) | — |
| [transformers/writer-tell-1000](src/Test/TransformersWriterTell1000/TransformersWriterTell1000.purs) | — |
| [map/string-keys-1000](src/Test/MapStringKeys1000/MapStringKeys1000.purs) | — |
| [map/composite-key-1000](src/Test/MapCompositeKey1000/MapCompositeKey1000.purs) | — |
| [set/ops-1000](src/Test/SetOps1000/SetOps1000.purs) | — |
| [parser/combinator-expr-100](src/Test/ParserCombinatorExpr100/ParserCombinatorExpr100.purs) | — |
| [graph/bfs-topo-500](src/Test/GraphBfsTopo500/GraphBfsTopo500.purs) | — |
| [list/pipeline-10000](src/Test/ListPipeline10000/ListPipeline10000.purs) | — |
| [string/char-enum-fold-2000](src/Test/StringCharEnumFold2000/StringCharEnumFold2000.purs) | — |
| [string/regex-replace-fn-500](src/Test/StringRegexReplaceFn500/StringRegexReplaceFn500.purs) | — |
| [map/union-with-asymmetric-2000](src/Test/MapUnionWithAsymmetric2000/MapUnionWithAsymmetric2000.purs) | — | — | — |
| [ast/traverse-state-2000](src/Test/AstTraverseState2000/AstTraverseState2000.purs) | — | — | — |
| [list/sort-guard-struct-1000](src/Test/ListSortGuardStruct1000/ListSortGuardStruct1000.purs) | — | — | — |
| [perceus/rbtree-ck-2000](src/Test/PerceusRBTreeCk2000/PerceusRBTreeCk2000.purs) | — |
| [perceus/deriv-6](src/Test/PerceusDeriv6/PerceusDeriv6.purs) | — |
| [perceus/cfold-12](src/Test/PerceusCFold12/PerceusCFold12.purs) | — |
| [perceus/nqueens-9](src/Test/PerceusNQueens9/PerceusNQueens9.purs) | — |
| [perceus/quicksort-st-4000](src/Test/PerceusQuicksortST4000/PerceusQuicksortST4000.purs) | — |
| [vm/stack-machine-5000](src/Test/VmStackMachine5000/VmStackMachine5000.purs) | — |
| [vm/brainfuck-interp](src/Test/VmBrainfuckInterp/VmBrainfuckInterp.purs) | — |
| [dsl/expr-eval-500](src/Test/DslExprEval500/DslExprEval500.purs) | — |
| [dsl/regex-deriv-500](src/Test/DslRegexDeriv500/DslRegexDeriv500.purs) | — |
| [dsl/free-run-2000](src/Test/DslFreeRun2000/DslFreeRun2000.purs) | — |
| [dp/edit-distance-80](src/Test/DpEditDistance80/DpEditDistance80.purs) | — |
| [dp/matrix-chain-40](src/Test/DpMatrixChain40/DpMatrixChain40.purs) | — |
| [dp/wildcard-match-100](src/Test/DpWildcardMatch100/DpWildcardMatch100.purs) | — |
| [sim/game-of-life-32](src/Test/SimGameOfLife32/SimGameOfLife32.purs) | — |
| [game/sudoku-solver](src/Test/GameSudokuSolver/GameSudokuSolver.purs) | — |
| [graph/grid-dijkstra-24](src/Test/GraphGridDijkstra24/GraphGridDijkstra24.purs) | — |
| [graph/kruskal-uf-1000](src/Test/GraphKruskalUf1000/GraphKruskalUf1000.purs) | — |
| [graph/huffman-tree-1000](src/Test/GraphHuffmanTree1000/GraphHuffmanTree1000.purs) | — |
| [graph/word-ladder-bfs](src/Test/GraphWordLadderBfs/GraphWordLadderBfs.purs) | — |
| [geom/rect-sweep-500](src/Test/GeomRectSweep500/GeomRectSweep500.purs) | — |
| [cache/lru-2000](src/Test/CacheLru2000/CacheLru2000.purs) | — |
| [cache/lfu-2000](src/Test/CacheLfu2000/CacheLfu2000.purs) | — |
| [trie/prefix-scores-1000](src/Test/TriePrefixScores1000/TriePrefixScores1000.purs) | — |
| [bits/bloom-filter-5000](src/Test/BitsBloomFilter5000/BitsBloomFilter5000.purs) | — |
| [algo/sliding-window-5000](src/Test/AlgoSlidingWindow5000/AlgoSlidingWindow5000.purs) | — |
| [num/dot-product-5000](src/Test/NumDotProduct5000/NumDotProduct5000.purs) | — |
| [num/n-body-50](src/Test/NumNBody50/NumNBody50.purs) | — |
| [num/kmeans-200](src/Test/NumKMeans200/NumKMeans200.purs) | — |
| [num/image-blur-32](src/Test/NumImageBlur32/NumImageBlur32.purs) | — |
| [num/matmul-24](src/Test/NumMatMul24/NumMatMul24.purs) | — |
| [text/json-printer-500](src/Test/TextJsonPrinter500/TextJsonPrinter500.purs) | — |
| [text/json-diff-200](src/Test/TextJsonDiff200/TextJsonDiff200.purs) | — |
| [text/csv-report-500](src/Test/TextCsvReport500/TextCsvReport500.purs) | — |
| [text/markdown-render-200](src/Test/TextMarkdownRender200/TextMarkdownRender200.purs) | — |
| [text/lz77-rle-1000](src/Test/TextLz77Rle1000/TextLz77Rle1000.purs) | — |
| [app/inventory-reducer-2000](src/Test/AppInventoryReducer2000/AppInventoryReducer2000.purs) | — |
| [app/order-book-1000](src/Test/AppOrderBook1000/AppOrderBook1000.purs) | — |
| [app/bank-ledger-2000](src/Test/AppBankLedger2000/AppBankLedger2000.purs) | — |
| [app/sales-join-1000](src/Test/AppSalesJoin1000/AppSalesJoin1000.purs) | — |
| [app/spreadsheet-eval-200](src/Test/AppSpreadsheetEval200/AppSpreadsheetEval200.purs) | — |
| [optics/profunctor-lens-2000](src/Test/OpticsProfunctor2000/OpticsProfunctor2000.purs) | — |
| [mtl/tagless-appm-2000](src/Test/MtlTaglessAppM2000/MtlTaglessAppM2000.purs) | — |
| [rowtolist/record-codec-2000](src/Test/RowToListCodec2000/RowToListCodec2000.purs) | — |
| [variant/open-dispatch-2000](src/Test/VariantDispatch2000/VariantDispatch2000.purs) | — |
| [fold/existential-stream-2000](src/Test/FoldStream2000/FoldStream2000.purs) | — |
| **Total** | <strong>923.88 ms</strong> (n=14/151) |
| ↳ /C | <strong>251.41x</strong> |
| ↳ μ/C | <strong>18878486.21x</strong> |
| ↳ Q₂/C | <strong>6824.03x</strong> |
| ↳ Q₄/C | <strong>229280870.17x</strong> |
| ↳ G/C | <strong>7134.31x</strong> |
| ↳ /JS | <strong>8.26x</strong> |
| ↳ μ/JS | <strong>10.27x</strong> |
| ↳ Q₂/JS | <strong>8.91x</strong> |
| ↳ Q₄/JS | <strong>22.41x</strong> |
| ↳ G/JS | <strong>7.31x</strong> |

#### C (reference)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/core-c-ref-dark.svg?v=28e95ea5">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/core-c-ref-light.svg?v=3218893a">
  <img alt="C reference vs full-suite 146-test targets (lower is better)" src="docs/assets/charts/core-c-ref-light.svg?v=3218893a">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/core-c-ref-ratio-c-dark.svg?v=e2a95b7a">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/core-c-ref-ratio-c-light.svg?v=9d3ae92e">
  <img alt="C reference vs full-suite 146-test targets — ratio vs C (lower is better)" src="docs/assets/charts/core-c-ref-ratio-c-light.svg?v=9d3ae92e">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/core-c-ref-ratio-js-dark.svg?v=d34c99f3">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/core-c-ref-ratio-js-light.svg?v=ca330545">
  <img alt="C reference vs full-suite 146-test targets — ratio vs JS (lower is better)" src="docs/assets/charts/core-c-ref-ratio-js-light.svg?v=ca330545">
</picture>

C Benchmark             | [Hand-written imperative C](tmp/bench_native.c)<br>↓<br>clang -O3 |
----------------------- | -------------------- |
| [AST Evaluation](src/Test/AstTree/AstTree.purs) | 0.096 μs |
| ↳ /C | — |
| ↳ /JS | 0.37x |
| [Fibonacci](src/Test/Fib/Fib.purs) | 0.078 μs |
| ↳ /C | — |
| ↳ /JS | 0.26x |
| [List Processing](src/Test/ListOps/ListOps.purs) | 0.0012 μs |
| ↳ /C | — |
| ↳ /JS | 0.00013x |
| [Tail Call Optimization](src/Test/TCO/TCO.purs) | 32.42 μs |
| ↳ /C | — |
| ↳ /JS | 0.17x |
| [Deep Record Updates](src/Test/Records/Records.purs) | 3.23 μs |
| ↳ /C | — |
| ↳ /JS | 0.043x |
| [Ackermann](src/Test/Ackermann/Ackermann.purs) | 16.31 μs |
| ↳ /C | — |
| ↳ /JS | 0.24x |
| [Church Numerals](src/Test/Church/Church.purs) | 0.0011 μs |
| ↳ /C | — |
| ↳ /JS | 0.00000089x |
| [Prime Sieve](src/Test/Primes/Primes.purs) | 0.074 μs |
| ↳ /C | — |
| ↳ /JS | 0.0013x |
| [Red-Black Tree](src/Test/RBTree/RBTree.purs) | 3622.50 μs |
| ↳ /C | — |
| ↳ /JS | 0.043x |
| [Polymorphism](src/Test/Polymorphism/Polymorphism.purs) | 0.0012 μs |
| ↳ /C | — |
| ↳ /JS | 0.000000098x |
| [State Monad](src/Test/StateMonad/StateMonad.purs) | 0.0011 μs |
| ↳ /C | — |
| ↳ /JS | 0.000024x |
| [Lazy Evaluation](src/Test/LazyEvaluation/LazyEvaluation.purs) | 0.0011 μs |
| ↳ /C | — |
| ↳ /JS | 0.000000081x |
| [Array Processing](src/Test/ArrayOps/ArrayOps.purs) | 0.0014 μs |
| ↳ /C | — |
| ↳ /JS | 0.00020x |
| [RowToList](src/Test/RowToList/RowToList.purs) | 0.0012 μs |
| ↳ /C | — |
| ↳ /JS | 0.033x |
| [array/map-10000](src/Test/ArrayMap10000/ArrayMap10000.purs) | 0.45 μs |
| ↳ /C | — |
| ↳ /JS | 0.0037x |
| [array/filter-10000](src/Test/ArrayFilter10000/ArrayFilter10000.purs) | 4.63 μs |
| ↳ /C | — |
| ↳ /JS | 0.036x |
| [array/foldl-sum-10000](src/Test/ArrayFoldlSum10000/ArrayFoldlSum10000.purs) | 0.29 μs |
| ↳ /C | — |
| ↳ /JS | 0.0041x |
| [array/sort-descending-10000](src/Test/ArraySortDescending10000/ArraySortDescending10000.purs) | 2.85 μs |
| ↳ /C | — |
| ↳ /JS | 0.0051x |
| [array/eq-neq-last-10000](src/Test/ArrayEqNeqLast10000/ArrayEqNeqLast10000.purs) | 0.67 μs |
| ↳ /C | — |
| ↳ /JS | 0.013x |
| [array/append-1000](src/Test/ArrayAppend1000/ArrayAppend1000.purs) | 0.087 μs |
| ↳ /C | — |
| ↳ /JS | 0.0029x |
| [foldable/traverse-maybe-1000](src/Test/TraverseMaybe1000/TraverseMaybe1000.purs) | 0.044 μs |
| ↳ /C | — |
| ↳ /JS | 0.00055x |
| [foldable/traverse-maybe-fail-first-1000](src/Test/TraverseMaybeFailFirst1000/TraverseMaybeFailFirst1000.purs) | 0.0013 μs |
| ↳ /C | — |
| ↳ /JS | 0.000020x |
| [foldable/traverse-maybe-fail-last-1000](src/Test/TraverseMaybeFailLast1000/TraverseMaybeFailLast1000.purs) | 0.34 μs |
| ↳ /C | — |
| ↳ /JS | 0.0050x |
| [string/cu-length-unicode-1000](src/Test/StringCodeUnitsLengthUnicode1000/StringCodeUnitsLengthUnicode1000.purs) | 0.0011 μs |
| ↳ /C | — |
| ↳ /JS | 0.11x |
| [string/cp-length-unicode-1000](src/Test/StringCodePointsLengthUnicode1000/StringCodePointsLengthUnicode1000.purs) | 1.23 μs |
| ↳ /C | — |
| ↳ /JS | 0.033x |
| [string/indexOf-hit-10000](src/Test/StringIndexOfHit10000/StringIndexOfHit10000.purs) | 1.11 μs |
| ↳ /C | — |
| ↳ /JS | 5.79x |
| [string/indexOf-miss-10000](src/Test/StringIndexOfMiss10000/StringIndexOfMiss10000.purs) | 1.27 μs |
| ↳ /C | — |
| ↳ /JS | 0.020x |
| [string/cp-take-unicode-1500](src/Test/StringTakeCodePointsUnicode1500/StringTakeCodePointsUnicode1500.purs) | 0.67 μs |
| ↳ /C | — |
| ↳ /JS | 0.015x |
| [string/split-1000](src/Test/StringSplit1000/StringSplit1000.purs) | 2.38 μs |
| ↳ /C | — |
| ↳ /JS | 0.016x |
| [string/concat-1000](src/Test/StringConcat1000/StringConcat1000.purs) | 0.96 μs |
| ↳ /C | — |
| ↳ /JS | 0.020x |
| [record/set-small-1000](src/Test/RecordSetSmall1000/RecordSetSmall1000.purs) | 0.0012 μs |
| ↳ /C | — |
| ↳ /JS | 0.00047x |
| [record/set-medium-1000](src/Test/RecordSetMedium1000/RecordSetMedium1000.purs) | 0.0012 μs |
| ↳ /C | — |
| ↳ /JS | 0.00025x |
| [record/set-large-1000](src/Test/RecordSetLarge1000/RecordSetLarge1000.purs) | 0.0014 μs |
| ↳ /C | — |
| ↳ /JS | 0.00020x |
| [st/ref-write-10000](src/Test/STRefWrite10000/STRefWrite10000.purs) | 0.0011 μs |
| ↳ /C | — |
| ↳ /JS | 0.0000024x |
| [st/ref-modify-10000](src/Test/STRefModify10000/STRefModify10000.purs) | 0.0011 μs |
| ↳ /C | — |
| ↳ /JS | 0.0000022x |
| [effect/ref-write-10000](src/Test/EffectRefWrite10000/EffectRefWrite10000.purs) | 0.0011 μs |
| ↳ /C | — |
| ↳ /JS | 0.0000072x |
| [effect/ref-modify-10000](src/Test/EffectRefModify10000/EffectRefModify10000.purs) | 0.0011 μs |
| ↳ /C | — |
| ↳ /JS | 0.0000053x |
| [Array Indexing](src/Test/ArrayIndexing/ArrayIndexing.purs) | 6589.00 μs |
| ↳ /C | — |
| ↳ /JS | 0.26x |
| [JSON to Typed AST](src/Test/JsonTypedAst/JsonTypedAst.purs) | 10560.13 μs |
| ↳ /C | — |
| ↳ /JS | 0.13x |
| [JSON Decoding](src/Test/JsonDecoding/JsonDecoding.purs) | 657.69 μs |
| ↳ /C | — |
| ↳ /JS | 0.071x |
| [pure/pattern-match-10000](src/Test/PurePatternMatch10000/PurePatternMatch10000.purs) | 4.69 μs |
| ↳ /C | — |
| ↳ /JS | 0.038x |
| [pure/mutual-rec-1000](src/Test/PureMutualRec1000/PureMutualRec1000.purs) | 30.56 μs |
| ↳ /C | — |
| ↳ /JS | 0.34x |
| [pure/ackermann-cps-3-3](src/Test/PureAckermannCps33/PureAckermannCps33.purs) | 1.13 μs |
| ↳ /C | — |
| ↳ /JS | 0.038x |
| [pure/list-cons-100000](src/Test/PureListCons100000/PureListCons100000.purs) | 79.04 μs |
| ↳ /C | — |
| ↳ /JS | 0.10x |
| [array/mapMaybe-10000](src/Test/ArrayMapMaybe10000/ArrayMapMaybe10000.purs) | 2.69 μs |
| ↳ /C | — |
| ↳ /JS | 0.011x |
| [array/concat-100x100](src/Test/ArrayConcat100x100/ArrayConcat100x100.purs) | 1.26 μs |
| ↳ /C | — |
| ↳ /JS | 0.0083x |
| [array/zip-unzip-10000](src/Test/ArrayZipUnzip10000/ArrayZipUnzip10000.purs) | 5.18 μs |
| ↳ /C | — |
| ↳ /JS | 0.0050x |
| [array/st-push-10000](src/Test/ArraySTPush10000/ArraySTPush10000.purs) | 4.47 μs |
| ↳ /C | — |
| ↳ /JS | 0.0063x |
| [st/array-peek-poke-10000](src/Test/STArrayPeekPoke10000/STArrayPeekPoke10000.purs) | 1.60 μs |
| ↳ /C | — |
| ↳ /JS | 0.0022x |
| [foreign-object/fromFoldable-1000](src/Test/ForeignObjectFromFoldable1000/ForeignObjectFromFoldable1000.purs) | 4.22 μs |
| ↳ /C | — |
| ↳ /JS | 0.033x |
| [foreign-object/lookup-loop-1000](src/Test/ForeignObjectLookupLoop1000/ForeignObjectLookupLoop1000.purs) | 2.91 μs |
| ↳ /C | — |
| ↳ /JS | 0.10x |
| [foreign-object/union-1000](src/Test/ForeignObjectUnion1000/ForeignObjectUnion1000.purs) | 11.34 μs |
| ↳ /C | — |
| ↳ /JS | 0.039x |
| [foreign-object/map-filter-1000](src/Test/ForeignObjectMapFilter1000/ForeignObjectMapFilter1000.purs) | 4.08 μs |
| ↳ /C | — |
| ↳ /JS | 0.022x |
| [string/uncons-countPrefix-1k](src/Test/StringUnconsCountPrefix1k/StringUnconsCountPrefix1k.purs) | 0.50 μs |
| ↳ /C | — |
| ↳ /JS | 0.053x |
| [string/replace-all-1k](src/Test/StringReplaceAll1k/StringReplaceAll1k.purs) | 2.14 μs |
| ↳ /C | — |
| ↳ /JS | 0.087x |
| [string/toLower-1k](src/Test/StringToLower1k/StringToLower1k.purs) | 0.047 μs |
| ↳ /C | — |
| ↳ /JS | 0.0035x |
| [string/show-escapes-1k](src/Test/StringShowEscapes1k/StringShowEscapes1k.purs) | 0.54 μs |
| ↳ /C | — |
| ↳ /JS | 0.021x |
| [string/regex-tokenize-1k](src/Test/StringRegexTokenize1k/StringRegexTokenize1k.purs) | 98.04 μs |
| ↳ /C | — |
| ↳ /JS | 3.96x |
| [foldable/traverse-effect-1000](src/Test/FoldableTraverseEffect1000/FoldableTraverseEffect1000.purs) | 0.29 μs |
| ↳ /C | — |
| ↳ /JS | 0.0017x |
| [foldable/foldMap-string-100](src/Test/FoldableFoldMapString100/FoldableFoldMapString100.purs) | 2.77 μs |
| ↳ /C | — |
| ↳ /JS | 0.40x |
| [unfoldable/unfoldr-range-10000](src/Test/UnfoldableUnfoldrRange10000/UnfoldableUnfoldrRange10000.purs) | 1.18 μs |
| ↳ /C | — |
| ↳ /JS | 0.0041x |
| [exceptions/try-loop-100](src/Test/ExceptionsTryLoop100/ExceptionsTryLoop100.purs) | 9.75 μs |
| ↳ /C | — |
| ↳ /JS | 1.53x |
| [exceptions/throw-catch-loop-100](src/Test/ExceptionsThrowCatchLoop100/ExceptionsThrowCatchLoop100.purs) | 31.62 μs |
| ↳ /C | — |
| ↳ /JS | 0.096x |
| [int/fromString-loop-1000](src/Test/IntFromStringLoop1000/IntFromStringLoop1000.purs) | 7.62 μs |
| ↳ /C | — |
| ↳ /JS | 0.26x |
| [number/math-chain-10000](src/Test/NumberMathChain10000/NumberMathChain10000.purs) | 34.27 μs |
| ↳ /C | — |
| ↳ /JS | 0.23x |
| [record/merge-show-1000](src/Test/RecordMergeShow1000/RecordMergeShow1000.purs) | 117.13 μs |
| ↳ /C | — |
| ↳ /JS | 0.38x |
| [map/ordered-ops-1000](src/Test/MapOrderedOps1000/MapOrderedOps1000.purs) | 33.77 μs |
| ↳ /C | — |
| ↳ /JS | 0.093x |
| [ast/rewrite-10000](src/Test/AstRewrite10000/AstRewrite10000.purs) | 27.38 μs |
| ↳ /C | — |
| ↳ /JS | 0.15x |
| [enum/enumFromTo-10000](src/Test/EnumFromTo10000/EnumFromTo10000.purs) | 1.19 μs |
| ↳ /C | — |
| ↳ /JS | 0.0019x |
| [functions/curried-5-loop-10000](src/Test/FunctionsCurried5Loop10000/FunctionsCurried5Loop10000.purs) | 37.95 μs |
| ↳ /C | — |
| ↳ /JS | 0.25x |
| [functions/uncurried-fn5-loop-10000](src/Test/FunctionsUncurriedFn5Loop10000/FunctionsUncurriedFn5Loop10000.purs) | 38.05 μs |
| ↳ /C | — |
| ↳ /JS | 0.47x |
| [number/fromString-loop-1000](src/Test/NumberFromStringLoop1000/NumberFromStringLoop1000.purs) | 12.13 μs |
| ↳ /C | — |
| ↳ /JS | 0.34x |
| [number/show-loop-1000](src/Test/NumberShowLoop1000/NumberShowLoop1000.purs) | 80.88 μs |
| ↳ /C | — |
| ↳ /JS | 1.19x |
| [foldable/find-last-10000](src/Test/FoldableFindLast10000/FoldableFindLast10000.purs) | 4.48 μs |
| ↳ /C | — |
| ↳ /JS | 0.020x |
| [foldable/traverseWithIndex-10000](src/Test/FoldableTraverseWithIndex10000/FoldableTraverseWithIndex10000.purs) | 5.84 μs |
| ↳ /C | — |
| ↳ /JS | 0.0054x |
| [array/nub-1000](src/Test/ArrayNub1000/ArrayNub1000.purs) | 0.43 μs |
| ↳ /C | — |
| ↳ /JS | 0.0016x |
| [string/sort-100](src/Test/StringSort100/StringSort100.purs) | 1.88 μs |
| ↳ /C | — |
| ↳ /JS | 0.13x |
| [string/fromCodePointArray-1k](src/Test/StringFromCodePointArray1k/StringFromCodePointArray1k.purs) | 0.92 μs |
| ↳ /C | — |
| ↳ /JS | 0.026x |
| [lazy/chain-100](src/Test/LazyChain100/LazyChain100.purs) | 9.37 μs |
| ↳ /C | — |
| ↳ /JS | 0.083x |
| [either/traverse-either-1000](src/Test/EitherTraverse1000/EitherTraverse1000.purs) | 3.15 μs |
| ↳ /C | — |
| ↳ /JS | 0.020x |
| [tailrec/tailRecM-either-10000](src/Test/TailRecMEither10000/TailRecMEither10000.purs) | 32.12 μs |
| ↳ /C | — |
| ↳ /JS | 0.27x |
| [tailrec/tailRecM-effect-10000](src/Test/TailRecMEffect10000/TailRecMEffect10000.purs) | 31.17 μs |
| ↳ /C | — |
| ↳ /JS | 0.051x |
| [list/sort-groupby-2000](src/Test/ListSortGroupBy2000/ListSortGroupBy2000.purs) | 23.13 μs |
| ↳ /C | — |
| ↳ /JS | 0.044x |
| [array/sortWith-records-2000](src/Test/ArraySortWithRecords2000/ArraySortWithRecords2000.purs) | 44.07 μs |
| ↳ /C | — |
| ↳ /JS | 0.087x |
| [array/partition-span-5000](src/Test/ArrayPartitionSpan5000/ArrayPartitionSpan5000.purs) | 16.10 μs |
| ↳ /C | — |
| ↳ /JS | 0.20x |
| [array/st-splice-sort-5000](src/Test/ArraySTSpliceSort5000/ArraySTSpliceSort5000.purs) | 125.31 μs |
| ↳ /C | — |
| ↳ /JS | 0.23x |
| [typeclass/generic-eq-ord-show-2000](src/Test/TypeclassGeneric2000/TypeclassGeneric2000.purs) | 19.39 μs |
| ↳ /C | — |
| ↳ /JS | 0.061x |
| [typeclass/polymorphic-dispatch-10000](src/Test/TypeclassPolyDispatch10000/TypeclassPolyDispatch10000.purs) | 6.86 μs |
| ↳ /C | — |
| ↳ /JS | 0.020x |
| [record/builder-rowops-1000](src/Test/RecordBuilderRowOps1000/RecordBuilderRowOps1000.purs) | 2.65 μs |
| ↳ /C | — |
| ↳ /JS | 0.0059x |
| [int/bits-hash-10000](src/Test/IntBitsHash10000/IntBitsHash10000.purs) | 108.59 μs |
| ↳ /C | — |
| ↳ /JS | 1.06x |
| [foldable/foldM-effect-5000](src/Test/FoldableFoldMEffect5000/FoldableFoldMEffect5000.purs) | 27.73 μs |
| ↳ /C | — |
| ↳ /JS | 0.056x |
| [closures/compose-chain-5000](src/Test/ClosuresComposeChain5000/ClosuresComposeChain5000.purs) | 6.65 μs |
| ↳ /C | — |
| ↳ /JS | 0.10x |
| [transformers/state-except-eval-1000](src/Test/TransformersStateExceptEval1000/TransformersStateExceptEval1000.purs) | 2.23 μs |
| ↳ /C | — |
| ↳ /JS | 0.013x |
| [transformers/reader-state-effect-1000](src/Test/TransformersReaderStateEffect1000/TransformersReaderStateEffect1000.purs) | 1.09 μs |
| ↳ /C | — |
| ↳ /JS | 0.0033x |
| [transformers/writer-tell-1000](src/Test/TransformersWriterTell1000/TransformersWriterTell1000.purs) | 4.06 μs |
| ↳ /C | — |
| ↳ /JS | 0.067x |
| [map/string-keys-1000](src/Test/MapStringKeys1000/MapStringKeys1000.purs) | 15.56 μs |
| ↳ /C | — |
| ↳ /JS | 0.031x |
| [map/composite-key-1000](src/Test/MapCompositeKey1000/MapCompositeKey1000.purs) | 13.89 μs |
| ↳ /C | — |
| ↳ /JS | 0.017x |
| [set/ops-1000](src/Test/SetOps1000/SetOps1000.purs) | 7.50 μs |
| ↳ /C | — |
| ↳ /JS | 0.0087x |
| [parser/combinator-expr-100](src/Test/ParserCombinatorExpr100/ParserCombinatorExpr100.purs) | 2.46 μs |
| ↳ /C | — |
| ↳ /JS | 0.0041x |
| [graph/bfs-topo-500](src/Test/GraphBfsTopo500/GraphBfsTopo500.purs) | 1.65 μs |
| ↳ /C | — |
| ↳ /JS | 0.0049x |
| [list/pipeline-10000](src/Test/ListPipeline10000/ListPipeline10000.purs) | 14.25 μs |
| ↳ /C | — |
| ↳ /JS | 0.049x |
| [string/char-enum-fold-2000](src/Test/StringCharEnumFold2000/StringCharEnumFold2000.purs) | 6.28 μs |
| ↳ /C | — |
| ↳ /JS | 0.083x |
| [string/regex-replace-fn-500](src/Test/StringRegexReplaceFn500/StringRegexReplaceFn500.purs) | 566.41 μs |
| ↳ /C | — |
| ↳ /JS | 1.87x |
| [map/union-with-asymmetric-2000](src/Test/MapUnionWithAsymmetric2000/MapUnionWithAsymmetric2000.purs) | 16.57 μs |
| ↳ /C | — |
| ↳ /JS | 0.010x |
| [ast/traverse-state-2000](src/Test/AstTraverseState2000/AstTraverseState2000.purs) | 14.73 μs |
| ↳ /C | — |
| ↳ /JS | 0.046x |
| [list/sort-guard-struct-1000](src/Test/ListSortGuardStruct1000/ListSortGuardStruct1000.purs) | 5.14 μs |
| ↳ /C | — |
| ↳ /JS | 0.0059x |
| [perceus/rbtree-ck-2000](src/Test/PerceusRBTreeCk2000/PerceusRBTreeCk2000.purs) | 75.37 μs |
| ↳ /C | — |
| ↳ /JS | 0.086x |
| [perceus/deriv-6](src/Test/PerceusDeriv6/PerceusDeriv6.purs) | 62.87 μs |
| ↳ /C | — |
| ↳ /JS | 0.13x |
| [perceus/cfold-12](src/Test/PerceusCFold12/PerceusCFold12.purs) | 169.22 μs |
| ↳ /C | — |
| ↳ /JS | 0.32x |
| [perceus/nqueens-9](src/Test/PerceusNQueens9/PerceusNQueens9.purs) | 330.94 μs |
| ↳ /C | — |
| ↳ /JS | 0.15x |
| [perceus/quicksort-st-4000](src/Test/PerceusQuicksortST4000/PerceusQuicksortST4000.purs) | 70.57 μs |
| ↳ /C | — |
| ↳ /JS | 0.0077x |
| [vm/stack-machine-5000](src/Test/VmStackMachine5000/VmStackMachine5000.purs) | 5.69 μs |
| ↳ /C | — |
| ↳ /JS | 0.0060x |
| [vm/brainfuck-interp](src/Test/VmBrainfuckInterp/VmBrainfuckInterp.purs) | 36.98 μs |
| ↳ /C | — |
| ↳ /JS | 0.013x |
| [dsl/expr-eval-500](src/Test/DslExprEval500/DslExprEval500.purs) | 47.95 μs |
| ↳ /C | — |
| ↳ /JS | 0.032x |
| [dsl/regex-deriv-500](src/Test/DslRegexDeriv500/DslRegexDeriv500.purs) | 122.44 μs |
| ↳ /C | — |
| ↳ /JS | 0.079x |
| [dsl/free-run-2000](src/Test/DslFreeRun2000/DslFreeRun2000.purs) | 5.40 μs |
| ↳ /C | — |
| ↳ /JS | 0.027x |
| [dp/edit-distance-80](src/Test/DpEditDistance80/DpEditDistance80.purs) | 11.21 μs |
| ↳ /C | — |
| ↳ /JS | 0.0031x |
| [dp/matrix-chain-40](src/Test/DpMatrixChain40/DpMatrixChain40.purs) | 3.82 μs |
| ↳ /C | — |
| ↳ /JS | 0.0022x |
| [dp/wildcard-match-100](src/Test/DpWildcardMatch100/DpWildcardMatch100.purs) | 40.09 μs |
| ↳ /C | — |
| ↳ /JS | 0.0080x |
| [sim/game-of-life-32](src/Test/SimGameOfLife32/SimGameOfLife32.purs) | 26.43 μs |
| ↳ /C | — |
| ↳ /JS | 0.0025x |
| [game/sudoku-solver](src/Test/GameSudokuSolver/GameSudokuSolver.purs) | 37.89 μs |
| ↳ /C | — |
| ↳ /JS | 0.0074x |
| [graph/grid-dijkstra-24](src/Test/GraphGridDijkstra24/GraphGridDijkstra24.purs) | 5.76 μs |
| ↳ /C | — |
| ↳ /JS | 0.0052x |
| [graph/kruskal-uf-1000](src/Test/GraphKruskalUf1000/GraphKruskalUf1000.purs) | 53.86 μs |
| ↳ /C | — |
| ↳ /JS | 0.042x |
| [graph/huffman-tree-1000](src/Test/GraphHuffmanTree1000/GraphHuffmanTree1000.purs) | 4.21 μs |
| ↳ /C | — |
| ↳ /JS | 0.011x |
| [graph/word-ladder-bfs](src/Test/GraphWordLadderBfs/GraphWordLadderBfs.purs) | 3.73 μs |
| ↳ /C | — |
| ↳ /JS | 0.0053x |
| [geom/rect-sweep-500](src/Test/GeomRectSweep500/GeomRectSweep500.purs) | 20.22 μs |
| ↳ /C | — |
| ↳ /JS | 0.0065x |
| [cache/lru-2000](src/Test/CacheLru2000/CacheLru2000.purs) | 3.98 μs |
| ↳ /C | — |
| ↳ /JS | 0.0074x |
| [cache/lfu-2000](src/Test/CacheLfu2000/CacheLfu2000.purs) | 8.97 μs |
| ↳ /C | — |
| ↳ /JS | 0.015x |
| [trie/prefix-scores-1000](src/Test/TriePrefixScores1000/TriePrefixScores1000.purs) | 7.03 μs |
| ↳ /C | — |
| ↳ /JS | 0.0043x |
| [bits/bloom-filter-5000](src/Test/BitsBloomFilter5000/BitsBloomFilter5000.purs) | 4.98 μs |
| ↳ /C | — |
| ↳ /JS | 0.0040x |
| [algo/sliding-window-5000](src/Test/AlgoSlidingWindow5000/AlgoSlidingWindow5000.purs) | 18.21 μs |
| ↳ /C | — |
| ↳ /JS | 0.0062x |
| [num/dot-product-5000](src/Test/NumDotProduct5000/NumDotProduct5000.purs) | 10.30 μs |
| ↳ /C | — |
| ↳ /JS | 0.017x |
| [num/n-body-50](src/Test/NumNBody50/NumNBody50.purs) | 19.79 μs |
| ↳ /C | — |
| ↳ /JS | 0.031x |
| [num/kmeans-200](src/Test/NumKMeans200/NumKMeans200.purs) | 8.38 μs |
| ↳ /C | — |
| ↳ /JS | 0.0028x |
| [num/image-blur-32](src/Test/NumImageBlur32/NumImageBlur32.purs) | 2.26 μs |
| ↳ /C | — |
| ↳ /JS | 0.0033x |
| [num/matmul-24](src/Test/NumMatMul24/NumMatMul24.purs) | 2.74 μs |
| ↳ /C | — |
| ↳ /JS | 0.0023x |
| [text/json-printer-500](src/Test/TextJsonPrinter500/TextJsonPrinter500.purs) | 25.61 μs |
| ↳ /C | — |
| ↳ /JS | 0.21x |
| [text/json-diff-200](src/Test/TextJsonDiff200/TextJsonDiff200.purs) | 14.18 μs |
| ↳ /C | — |
| ↳ /JS | 0.065x |
| [text/csv-report-500](src/Test/TextCsvReport500/TextCsvReport500.purs) | 6.71 μs |
| ↳ /C | — |
| ↳ /JS | 0.015x |
| [text/markdown-render-200](src/Test/TextMarkdownRender200/TextMarkdownRender200.purs) | 34.70 μs |
| ↳ /C | — |
| ↳ /JS | 0.14x |
| [text/lz77-rle-1000](src/Test/TextLz77Rle1000/TextLz77Rle1000.purs) | 6.80 μs |
| ↳ /C | — |
| ↳ /JS | 0.012x |
| [app/inventory-reducer-2000](src/Test/AppInventoryReducer2000/AppInventoryReducer2000.purs) | 11.80 μs |
| ↳ /C | — |
| ↳ /JS | 0.022x |
| [app/order-book-1000](src/Test/AppOrderBook1000/AppOrderBook1000.purs) | 9.15 μs |
| ↳ /C | — |
| ↳ /JS | 0.033x |
| [app/bank-ledger-2000](src/Test/AppBankLedger2000/AppBankLedger2000.purs) | 22.55 μs |
| ↳ /C | — |
| ↳ /JS | 0.022x |
| [app/sales-join-1000](src/Test/AppSalesJoin1000/AppSalesJoin1000.purs) | 2.41 μs |
| ↳ /C | — |
| ↳ /JS | 0.0073x |
| [app/spreadsheet-eval-200](src/Test/AppSpreadsheetEval200/AppSpreadsheetEval200.purs) | 1.29 μs |
| ↳ /C | — |
| ↳ /JS | 0.013x |
| [optics/profunctor-lens-2000](src/Test/OpticsProfunctor2000/OpticsProfunctor2000.purs) | 24.16 μs |
| ↳ /C | — |
| ↳ /JS | 0.0024x |
| [mtl/tagless-appm-2000](src/Test/MtlTaglessAppM2000/MtlTaglessAppM2000.purs) | 8.72 μs |
| ↳ /C | — |
| ↳ /JS | 0.011x |
| [rowtolist/record-codec-2000](src/Test/RowToListCodec2000/RowToListCodec2000.purs) | 62.75 μs |
| ↳ /C | — |
| ↳ /JS | 0.026x |
| [variant/open-dispatch-2000](src/Test/VariantDispatch2000/VariantDispatch2000.purs) | 32.86 μs |
| ↳ /C | — |
| ↳ /JS | 0.017x |
| [fold/existential-stream-2000](src/Test/FoldStream2000/FoldStream2000.purs) | 218.50 μs |
| ↳ /C | — |
| ↳ /JS | 0.048x |
| **Total** | <strong>25.03 ms</strong> |
| ↳ /C | — |
| ↳ μ/C | — |
| ↳ Q₂/C | — |
| ↳ Q₄/C | — |
| ↳ G/C | — |
| ↳ /JS | <strong>0.073x</strong> |
| ↳ μ/JS | <strong>0.16x</strong> |
| ↳ Q₂/JS | <strong>0.020x</strong> |
| ↳ Q₄/JS | <strong>5.84x</strong> |
| ↳ G/JS | <strong>0.014x</strong> |

### Extended benchmark results (I/O, mutability, async)

**Extended tests (`srx/`)** cover features shared by a smaller subset of targets (`./bin/run --x`). For example, `Aff` is supported by the JavaScript, Go, Rust and PHP backends, but not the Scheme backend.

#### Extended Results

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/extended-dark.svg?v=af3e08d9">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/extended-light.svg?v=290470c3">
  <img alt="Extended benchmarks (I/O, mutability, async) total execution time (lower is better)" src="docs/assets/charts/extended-light.svg?v=290470c3">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/extended-ratio-js-dark.svg?v=6222fae1">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/extended-ratio-js-light.svg?v=674e0a3d">
  <img alt="Extended benchmarks (I/O, mutability, async) ratio vs JS (lower is better)" src="docs/assets/charts/extended-ratio-js-light.svg?v=674e0a3d">
</picture>

Benchmark               | Hand-written PureScript<br>↓<br>[official](https://github.com/purescript/purescript)<br>↓<br>JS<br>↓<br>V8 JIT | Hand-written PureScript<br>↓<br>[Arista](https://github.com/aristanetworks/purescript-backend-optimizer)<br>↓<br>JS<br>↓<br>V8 JIT | Hand-written PureScript<br>↓<br>[gopurs](https://github.com/0x000000000000000000001/gopurs)<br>↓<br>Go<br>↓<br>go-build | Hand-written PureScript<br>↓<br>[purust](https://github.com/0x000000000000000000001/purust) (WIP)<br>↓<br>Rust<br>↓<br>rustc -O3<br>+ thin LTO | Hand-written PureScript<br>↓<br>[phpurs](https://github.com/0x000000000000000000001/phpurs)<br>↓<br>PHP 8.5<br>↓<br>Zend JIT
----------------------- | ------------- | -------------- | --------------- | --------------- | ---------------
| | | | <div align="center">**Stable**<br>↓</div> | <div align="center">**WIP**<br>↓</div> | <div align="center">**Stable**<br>↓</div> |
[File I/O](srx/Test/FileOps/FileOps.purs) | 466899.83 μs | 477117.79 μs | 471353.92 μs | 542377.75 μs | 600872.63 μs |
↳ /C | — | — | — | — | — |
↳ /JS | — | 1.02x | 1.01x | 1.16x | 1.29x |
[STArray Operations](srx/Test/STArray.purs) | 0.92 μs | 0.54 μs | 0.083 μs | 0.29 μs | 0.38 μs |
↳ /C | — | — | — | — | — |
↳ /JS | — | 0.59x | 0.090x | 0.32x | 0.41x |
[String Operations](srx/Test/StringOps.purs) | 256.71 μs | 232.50 μs | 85.83 μs | 414.58 μs | 132.25 μs |
↳ /C | — | — | — | — | — |
↳ /JS | — | 0.91x | 0.33x | 1.61x | 0.52x |
[Aff Operations](srx/Test/AffOperations.purs) | 10125.21 μs | 11581.83 μs | 10254.04 μs | 10903.21 μs | 14504.33 μs |
↳ /C | — | — | — | — | — |
↳ /JS | — | 1.14x | 1.01x | 1.08x | 1.43x |
[Parallelism](srx/Test/Parallelism.purs) | 14275052.04 μs | 14278260.46 μs | 655923.33 μs | 478303.67 μs | 51498132.79 μs |
↳ /C | — | — | — | — | — |
↳ /JS | — | 1.00x | 0.046x | 0.030x | 3.61x |
**Total Execution Time** | <strong>14752.33 ms</strong> | <strong>14767.19 ms</strong> | <strong>1137.62 ms</strong> | <strong>1032.00 ms</strong> | <strong>52113.64 ms</strong> |
↳ /C | — | — | — | — | — |
↳ μ/C | — | — | — | — | — |
↳ Q₂/C | — | — | — | — | — |
↳ Q₄/C | — | — | — | — | — |
↳ G/C | — | — | — | — | — |
↳ /JS | — | <strong>1.00x</strong> | <strong>0.077x</strong> | <strong>0.070x</strong> | <strong>3.53x</strong> |
↳ μ/JS | — | <strong>0.93x</strong> | <strong>0.50x</strong> | <strong>0.84x</strong> | <strong>1.45x</strong> |
↳ Q₂/JS | — | <strong>1.00x</strong> | <strong>0.33x</strong> | <strong>1.08x</strong> | <strong>1.29x</strong> |
↳ Q₄/JS | — | <strong>1.14x</strong> | <strong>1.01x</strong> | <strong>1.61x</strong> | <strong>3.61x</strong> |
↳ G/JS | — | <strong>0.91x</strong> | <strong>0.27x</strong> | <strong>0.46x</strong> | <strong>1.07x</strong> |

> [!NOTE]
> **Hardware Context**
> Measurements ran on an **Apple M4 Pro with 10 performance cores and 4 efficiency cores**, without explicit CPU affinity. The extended *Parallelism* row compares JavaScript's and PHP's single-thread schedulers (Node.js V8 / PHP NTS + Revolt) with the Go/Rust multicore runtimes.

### Application benchmark results

#### ... to Go (instead of JS)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/apps-go-dark.svg?v=eabea888">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/apps-go-light.svg?v=75148cac">
  <img alt="Application benchmarks: PureScript to Go vs JS (lower is better)" src="docs/assets/charts/apps-go-light.svg?v=75148cac">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/apps-go-ratio-js-dark.svg?v=278a784e">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/apps-go-ratio-js-light.svg?v=b776cac9">
  <img alt="Application benchmarks: PureScript to Go vs JS — ratio vs JS (lower is better)" src="docs/assets/charts/apps-go-ratio-js-light.svg?v=b776cac9">
</picture>

App scenario | Hand-written PureScript<br>↓<br>[official](https://github.com/purescript/purescript)<br>↓<br>JS<br>↓<br>V8 JIT | Hand-written PureScript<br>↓<br>[gopurs](https://github.com/0x000000000000000000001/gopurs)<br>↓<br>Go<br>↓<br>go-build
--- | --- | --- |
| | | <div align="center">**WIP**<br>↓</div> |
[CST](https://github.com/natefaubion/purescript-language-cst-parser) (corpus parsing) | 65.46 ms | 76.62 ms |
↳ /JS | — | 1.17x |
[CST](https://github.com/natefaubion/purescript-language-cst-parser) (fixture parsing) | 9.51 ms | 10.75 ms |
↳ /JS | — | 1.13x |
[tidy](https://github.com/natefaubion/purescript-tidy) (parsing + formatting) | 15.65 ms | 17.02 ms |
↳ /JS | — | 1.09x |
[tidy](https://github.com/natefaubion/purescript-tidy) (10 iterations) | 333.91 ms | 176.95 ms |
↳ /JS | — | 0.53x |
[b8x](https://github.com/0x000000000000000000001/b8x.pub) (287 tests) | 10.43 s | 12.39 s |
↳ /JS | — | 1.19x |
[gopurs](https://github.com/0x000000000000000000001/gopurs) (gopurs-aff) | 45.75 s | 8.28 s |
↳ /JS | — | 0.18x |
**Total** | <strong>56.60 s</strong> | <strong>20.95 s</strong> |
↳ /JS | — | <strong>0.37x</strong> |
↳ μ/JS | — | <strong>0.88x</strong> |
↳ Q₂/JS | — | <strong>1.11x</strong> |
↳ Q₄/JS | — | <strong>1.19x</strong> |
↳ G/JS | — | <strong>0.74x</strong> |

### Rewrite benchmark results

#### From PHP

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/rewrites-php-dark.svg?v=da2f372d">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/rewrites-php-light.svg?v=3c3974db">
  <img alt="Rewrite benchmarks: PureScript Go extension vs PHP (lower is better)" src="docs/assets/charts/rewrites-php-light.svg?v=3c3974db">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/rewrites-php-ratio-php-dark.svg?v=f45d3fdd">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/rewrites-php-ratio-php-light.svg?v=174b3264">
  <img alt="Rewrite benchmarks: PureScript Go extension vs PHP — ratio vs PHP (lower is better)" src="docs/assets/charts/rewrites-php-ratio-php-light.svg?v=174b3264">
</picture>

Tool | Hand-written PHP<br>↓<br>Zend / FrankenPHP | Hand-written PureScript<br>↓<br>[gopurs](https://github.com/0x000000000000000000001/gopurs)<br>↓<br>Go (FrankenPHP ext)<br>↓<br>go-build
--- | --- | --- |
| | | <div align="center">**Stable**<br>↓<br>Coming soon...</div> |
| | | <div align="center">**WIP**<br>↓</div> |
[symfony/expression-language](https://github.com/symfony/expression-language) → [sfpurs-expression-language](https://github.com/0x000000000000000000001/sfpurs-expression-language):<br>8 ops, JIT OFF | 237.71 μs | 68.97 μs |
↳ /PHP | — | 0.29x |
[symfony/expression-language](https://github.com/symfony/expression-language) → [sfpurs-expression-language](https://github.com/0x000000000000000000001/sfpurs-expression-language):<br>8 ops, JIT ON | 164.85 μs | 63.57 μs |
↳ /PHP | — | 0.39x |
**Total** | <strong>0.40 ms</strong> | <strong>0.13 ms</strong> |
↳ /PHP | — | <strong>0.33x</strong> |
↳ μ/PHP | — | <strong>0.34x</strong> |
↳ Q₂/PHP | — | <strong>0.34x</strong> |
↳ Q₄/PHP | — | <strong>0.39x</strong> |
↳ G/PHP | — | <strong>0.33x</strong> |

### Compilation times...

#### ... to anything

##### Frontend (`PureScript → CoreFn / TAST`, target-agnostic)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/compile-frontend-dark.svg?v=e32a0948">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/compile-frontend-light.svg?v=badc633c">
  <img alt="Frontend compilation time: mu vs iris TAST fork vs purs TAST fork vs purs official (lower is better)" src="docs/assets/charts/compile-frontend-light.svg?v=badc633c">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/compile-frontend-ratio-purs-dark.svg?v=05262021">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/compile-frontend-ratio-purs-light.svg?v=6cbabc32">
  <img alt="Frontend compilation: mu vs iris TAST fork vs purs TAST fork vs purs official — ratio vs purs (lower is better)" src="docs/assets/charts/compile-frontend-ratio-purs-light.svg?v=6cbabc32">
</picture>

Scenario | PS → IR,<br>`purs` official | PS → IR,<br>`purs` TAST fork | PS → IR,<br>[iris](https://github.com/purefunctor/purescript-iris) TAST fork | PS → IR,<br>[mu](https://github.com/0x000000000000000000001/mu)
--- | --- | --- | --- | ---
`altbak.pub` `App` (300 modules) — Cold | **2.52 s** | **1.85 s** | **0.16 s** | **0.28 s**
↳ /purs | — | 0.73x | 0.06x <sub>(0.15)</sub><br>0.08x <sub>(0.16)</sub> | 0.11x <sub>(0.15)</sub><br>0.15x <sub>(0.16)</sub>
`altbak.pub` `AppAll` (414 modules) — Cold | **2.68 s** | **2.00 s** | **0.18 s** | **0.28 s**
↳ /purs | — | 0.75x | 0.07x <sub>(0.15)</sub><br>0.09x <sub>(0.16)</sub> | 0.11x <sub>(0.15)</sub><br>0.14x <sub>(0.16)</sub>
[b8x](https://github.com/0x000000000000000000001/b8x.pub) (2,711 modules) — Cold | **36.26 s** | **29.20 s** | **4.64 s** | **3.55 s**
↳ /purs | — | 0.81x | 0.13x <sub>(0.15)</sub><br>0.16x <sub>(0.16)</sub> | 0.10x <sub>(0.15)</sub><br>0.12x <sub>(0.16)</sub>
[b8x](https://github.com/0x000000000000000000001/b8x.pub) — Inc 1-file (`Test.Main`) | **1.66 s** | **1.28 s** | **1.25 s** | **0.21 s**
↳ /purs | — | 0.77x | 0.75x <sub>(0.15)</sub><br>0.97x <sub>(0.16)</sub> | 0.13x <sub>(0.15)</sub><br>0.17x <sub>(0.16)</sub>
[b8x](https://github.com/0x000000000000000000001/b8x.pub) — Inc shared (`Util.Json.String`) | **28.82 s** | **23.38 s** | **4.51 s** | **0.19 s**
↳ /purs | — | 0.81x | 0.16x <sub>(0.15)</sub><br>0.19x <sub>(0.16)</sub> | 0.01x <sub>(0.15)</sub><br>0.01x <sub>(0.16)</sub>
**Total** | <strong>71.94 s</strong> | <strong>57.72 s</strong> | <strong>10.74 s</strong> | <strong>4.52 s</strong>
↳ /purs | — | <strong>0.80x</strong> | <strong>0.15x</strong> <sub>(0.15)</sub><br><strong>0.19x</strong> <sub>(0.16)</sub> | <strong>0.06x</strong> <sub>(0.15)</sub><br><strong>0.08x</strong> <sub>(0.16)</sub>
↳ μ/purs | — | <strong>0.77x</strong> | <strong>0.23x</strong> <sub>(0.15)</sub><br><strong>0.30x</strong> <sub>(0.16)</sub> | <strong>0.09x</strong> <sub>(0.15)</sub><br><strong>0.12x</strong> <sub>(0.16)</sub>
↳ Q₂/purs | — | <strong>0.77x</strong> | <strong>0.13x</strong> <sub>(0.15)</sub><br><strong>0.16x</strong> <sub>(0.16)</sub> | <strong>0.11x</strong> <sub>(0.15)</sub><br><strong>0.14x</strong> <sub>(0.16)</sub>
↳ Q₄/purs | — | <strong>0.81x</strong> | <strong>0.75x</strong> <sub>(0.15)</sub><br><strong>0.97x</strong> <sub>(0.16)</sub> | <strong>0.13x</strong> <sub>(0.15)</sub><br><strong>0.17x</strong> <sub>(0.16)</sub>
↳ G/purs | — | <strong>0.77x</strong> | <strong>0.14x</strong> <sub>(0.15)</sub><br><strong>0.19x</strong> <sub>(0.16)</sub> | <strong>0.06x</strong> <sub>(0.15)</sub><br><strong>0.08x</strong> <sub>(0.16)</sub>

##### Focus on [b8x](https://github.com/0x000000000000000000001/b8x.pub): JS vs Go vs PHP end-to-end compilation (2,711 modules, `Test.Main`)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/compile-b8x-dark.svg?v=02bbe0ec">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/compile-b8x-light.svg?v=17c00963">
  <img alt="b8x end-to-end compilation time: JS vs Go vs PHP across 2,711 modules (lower is better)" src="docs/assets/charts/compile-b8x-light.svg?v=17c00963">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/compile-b8x-ratio-js-dark.svg?v=43db7d5e">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/compile-b8x-ratio-js-light.svg?v=043c569d">
  <img alt="b8x end-to-end compilation: JS vs Go vs PHP across 2,711 modules, ratio vs JS (lower is better)" src="docs/assets/charts/compile-b8x-ratio-js-light.svg?v=043c569d">
</picture>

Scenario (`fe + be [+ go build]`) | PS → JS,<br>`purs`<br>(unoptimized) | PS → JS,<br>[iris](https://github.com/purefunctor/purescript-iris)<br>(unoptimized) | PS → IR,<br>[mu](https://github.com/0x000000000000000000001/mu)<br>(TAST) | PS → Go,<br>[gopurs](https://github.com/0x000000000000000000001/gopurs) (Release)<br>+ `go build` | PS → Go,<br>[gopurs](https://github.com/0x000000000000000000001/gopurs) `--dev`<br>+ `go build -N -l` | PS → PHP,<br>[phpurs](https://github.com/0x000000000000000000001/phpurs) (Release) | PS → PHP,<br>[phpurs](https://github.com/0x000000000000000000001/phpurs) `--dev`
--- | --- | --- | --- | --- | --- | --- | ---
Cold (fresh `output/` & `GOCACHE`) | **25.92 s** | **2.72 s** | **3.55 s** | **23.56 s**<br><sub>2.17 s + 13.77 s + 7.63 s</sub> | **7.22 s**<br><sub>2.18 s + 2.40 s + 2.64 s</sub> | **9.79 s**<br><sub>1.57 s + 8.22 s</sub> | **4.41 s**<br><sub>1.59 s + 2.83 s</sub>
↳ /JS | — | 0.10x | 0.14x | 0.91x | 0.28x | 0.38x | 0.17x
Inc 1-file — entry literal (`Test.Main`) | **1.13 s** | **2.39 s** | **0.21 s** | **1.36 s**<br><sub>0.11 s + 0.37 s + 0.86 s</sub> | **0.84 s**<br><sub>0.12 s + 0.32 s + 0.42 s</sub> | **0.34 s**<br><sub>0.08 s + 0.26 s</sub> | **0.33 s**<br><sub>0.08 s + 0.25 s</sub>
↳ /JS | — | 2.12x | 0.19x | 1.20x | 0.75x | 0.30x | 0.29x
Inc 1-file — entry structural export (`Test.Main`) | **1.14 s** | **2.33 s** | **0.21 s** | **0.53 s**<br><sub>0.10 s + 0.43 s + 0.00 s</sub> | **0.39 s**<br><sub>0.11 s + 0.29 s + 0.00 s</sub> | **0.34 s**<br><sub>0.08 s + 0.26 s</sub> | **0.33 s**<br><sub>0.08 s + 0.25 s</sub>
↳ /JS | — | 2.05x | 0.19x | 0.47x | 0.35x | 0.30x | 0.29x
Inc 1-file — shared utility (`Util.Json.String`) | **20.02 s** | **2.35 s** | **0.19 s** | **2.72 s**<br><sub>0.09 s + 0.71 s + 1.95 s</sub> | **0.93 s**<br><sub>0.09 s + 0.34 s + 0.51 s</sub> | **2.03 s**<br><sub>0.07 s + 1.96 s</sub> | **0.36 s**<br><sub>0.06 s + 0.29 s</sub>
↳ /JS | — | 0.12x | 0.01x | 0.14x | 0.05x | 0.10x | 0.02x
**Total** | <strong>48.21 s</strong> | <strong>9.80 s</strong> | <strong>4.16 s</strong> | <strong>28.17 s</strong> | <strong>9.39 s</strong> | <strong>12.50 s</strong> | <strong>5.42 s</strong>
↳ /JS | — | <strong>0.20x</strong> | <strong>0.09x</strong> | <strong>0.58x</strong> | <strong>0.19x</strong> | <strong>0.26x</strong> | <strong>0.11x</strong>
↳ μ/JS | — | <strong>1.10x</strong> | <strong>0.13x</strong> | <strong>0.68x</strong> | <strong>0.35x</strong> | <strong>0.27x</strong> | <strong>0.19x</strong>
↳ Q₂/JS | — | <strong>1.08x</strong> | <strong>0.16x</strong> | <strong>0.69x</strong> | <strong>0.31x</strong> | <strong>0.30x</strong> | <strong>0.23x</strong>
↳ Q₄/JS | — | <strong>2.12x</strong> | <strong>0.19x</strong> | <strong>1.20x</strong> | <strong>0.75x</strong> | <strong>0.38x</strong> | <strong>0.29x</strong>
↳ G/JS | — | <strong>0.48x</strong> | <strong>0.08x</strong> | <strong>0.51x</strong> | <strong>0.24x</strong> | <strong>0.24x</strong> | <strong>0.13x</strong>

#### ... to Go

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/compile-go-dark.svg?v=f601bed6">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/compile-go-light.svg?v=b9f0e9d2">
  <img alt="Go backend cold compilation time across projects (lower is better)" src="docs/assets/charts/compile-go-light.svg?v=b9f0e9d2">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/compile-go-ratio-js-dark.svg?v=96df9e9d">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/compile-go-ratio-js-light.svg?v=60cd52d0">
  <img alt="Go backend cold compilation across projects — ratio vs JS host (lower is better)" src="docs/assets/charts/compile-go-ratio-js-light.svg?v=60cd52d0">
</picture>

Benchmark   | [gopurs](https://github.com/0x000000000000000000001/gopurs) JS binary<br>(compiled by `purs`)<br>(WIP) | [gopurs](https://github.com/0x000000000000000000001/gopurs) Go binary<br>(compiled by [gopurs](https://github.com/0x000000000000000000001/gopurs))<br>(WIP) | [gopurs](https://github.com/0x000000000000000000001/gopurs) Go binary<br>with `--dev`<br>(compiled by [gopurs](https://github.com/0x000000000000000000001/gopurs))<br>(WIP) | [gopurs](https://github.com/0x000000000000000000001/gopurs) Rust binary<br>(compiled by [purust](https://github.com/0x000000000000000000001/purust) (WIP))<br>(WIP)
----------- | --------- | ------------------ | --------------------- | ---------------------
[b8x](https://github.com/0x000000000000000000001/b8x.pub) | 187.85 s | 42.67 s | 10.91 s | 28.93 s
↳ /JS | — | 0.23x | 0.06x | 0.15x
[gopurs-aff](https://github.com/0x000000000000000000001/gopurs-aff) | 4681.00 ms | 722.00 ms | 451.00 ms | 572.00 ms
↳ /JS | — | 0.15x | 0.10x | 0.12x
[gopurs-argonaut-core](https://github.com/0x000000000000000000001/gopurs-argonaut-core) | 3325.00 ms | 440.00 ms | 273.00 ms | 356.00 ms
↳ /JS | — | 0.13x | 0.08x | 0.11x
[gopurs-arrays](https://github.com/0x000000000000000000001/gopurs-arrays) | 8533.00 ms | 2321.00 ms | 732.00 ms | 1831.00 ms
↳ /JS | — | 0.27x | 0.09x | 0.21x
[gopurs-assert](https://github.com/0x000000000000000000001/gopurs-assert) | 2101.00 ms | 240.00 ms | 139.00 ms | 170.00 ms
↳ /JS | — | 0.11x | 0.07x | 0.08x
[gopurs-avar](https://github.com/0x000000000000000000001/gopurs-avar) | 1696.00 ms | 229.00 ms | 154.00 ms | 186.00 ms
↳ /JS | — | 0.14x | 0.09x | 0.11x
[gopurs-catenable-lists](https://github.com/0x000000000000000000001/gopurs-catenable-lists) | 2502.00 ms | 329.00 ms | 199.00 ms | 254.00 ms
↳ /JS | — | 0.13x | 0.08x | 0.10x
[gopurs-console](https://github.com/0x000000000000000000001/gopurs-console) | 1093.00 ms | 94.00 ms | 77.00 ms | 74.00 ms
↳ /JS | — | 0.09x | 0.07x | 0.07x
[gopurs-datetime](https://github.com/0x000000000000000000001/gopurs-datetime) | 4668.00 ms | 904.00 ms | 430.00 ms | 703.00 ms
↳ /JS | — | 0.19x | 0.09x | 0.15x
[gopurs-effect](https://github.com/0x000000000000000000001/gopurs-effect) | 1162.00 ms | 89.00 ms | 74.00 ms | 64.00 ms
↳ /JS | — | 0.08x | 0.06x | 0.05x
[gopurs-enums](https://github.com/0x000000000000000000001/gopurs-enums) | 3153.00 ms | 602.00 ms | 228.00 ms | 478.00 ms
↳ /JS | — | 0.19x | 0.07x | 0.15x
[gopurs-exceptions](https://github.com/0x000000000000000000001/gopurs-exceptions) | 1646.00 ms | 94.00 ms | 84.00 ms | 67.00 ms
↳ /JS | — | 0.06x | 0.05x | 0.04x
[gopurs-foldable-traversable](https://github.com/0x000000000000000000001/gopurs-foldable-traversable) | 3314.00 ms | 712.00 ms | 348.00 ms | 567.00 ms
↳ /JS | — | 0.21x | 0.11x | 0.17x
[gopurs-foreign](https://github.com/0x000000000000000000001/gopurs-foreign) | 2255.00 ms | 236.00 ms | 182.00 ms | 193.00 ms
↳ /JS | — | 0.10x | 0.08x | 0.09x
[gopurs-foreign-object](https://github.com/0x000000000000000000001/gopurs-foreign-object) | 5570.00 ms | 1219.00 ms | 384.00 ms | 1005.00 ms
↳ /JS | — | 0.22x | 0.07x | 0.18x
[gopurs-free](https://github.com/0x000000000000000000001/gopurs-free) | 1677.00 ms | 141.00 ms | 112.00 ms | 113.00 ms
↳ /JS | — | 0.08x | 0.07x | 0.07x
[gopurs-functions](https://github.com/0x000000000000000000001/gopurs-functions) | 1143.00 ms | 127.00 ms | 93.00 ms | 86.00 ms
↳ /JS | — | 0.11x | 0.08x | 0.08x
[gopurs-integers](https://github.com/0x000000000000000000001/gopurs-integers) | 2069.00 ms | 413.00 ms | 210.00 ms | 322.00 ms
↳ /JS | — | 0.20x | 0.10x | 0.16x
[gopurs-js-bigints](https://github.com/0x000000000000000000001/gopurs-js-bigints) | 1380.00 ms | 96.00 ms | 88.00 ms | 71.00 ms
↳ /JS | — | 0.07x | 0.06x | 0.05x
[gopurs-js-date](https://github.com/0x000000000000000000001/gopurs-js-date) | 2548.00 ms | 309.00 ms | 251.00 ms | 248.00 ms
↳ /JS | — | 0.12x | 0.10x | 0.10x
[gopurs-js-promise](https://github.com/0x000000000000000000001/gopurs-js-promise) | 1691.00 ms | 250.00 ms | 150.00 ms | 197.00 ms
↳ /JS | — | 0.15x | 0.09x | 0.12x
[gopurs-js-promise-aff](https://github.com/0x000000000000000000001/gopurs-js-promise-aff) | 3071.00 ms | 348.00 ms | 211.00 ms | 279.00 ms
↳ /JS | — | 0.11x | 0.07x | 0.09x
[gopurs-js-uri](https://github.com/0x000000000000000000001/gopurs-js-uri) | 1200.00 ms | 103.00 ms | 90.00 ms | 81.00 ms
↳ /JS | — | 0.09x | 0.07x | 0.07x
[gopurs-lazy](https://github.com/0x000000000000000000001/gopurs-lazy) | 1686.00 ms | 128.00 ms | 118.00 ms | 101.00 ms
↳ /JS | — | 0.08x | 0.07x | 0.06x
[gopurs-node-buffer](https://github.com/0x000000000000000000001/gopurs-node-buffer) | 2387.00 ms | 278.00 ms | 211.00 ms | 227.00 ms
↳ /JS | — | 0.12x | 0.09x | 0.10x
[gopurs-node-event-emitter](https://github.com/0x000000000000000000001/gopurs-node-event-emitter) | 5250.00 ms | 681.00 ms | 357.00 ms | 580.00 ms
↳ /JS | — | 0.13x | 0.07x | 0.11x
[gopurs-node-fs](https://github.com/0x000000000000000000001/gopurs-node-fs) | 3378.00 ms | 456.00 ms | 294.00 ms | 370.00 ms
↳ /JS | — | 0.13x | 0.09x | 0.11x
[gopurs-node-http](https://github.com/0x000000000000000000001/gopurs-node-http) | 2803.00 ms | 326.00 ms | 248.00 ms | 269.00 ms
↳ /JS | — | 0.12x | 0.09x | 0.10x
[gopurs-node-net](https://github.com/0x000000000000000000001/gopurs-node-net) | 2208.00 ms | 229.00 ms | 178.00 ms | 186.00 ms
↳ /JS | — | 0.10x | 0.08x | 0.08x
[gopurs-node-path](https://github.com/0x000000000000000000001/gopurs-node-path) | 1335.00 ms | 92.00 ms | 79.00 ms | 65.00 ms
↳ /JS | — | 0.07x | 0.06x | 0.05x
[gopurs-node-process](https://github.com/0x000000000000000000001/gopurs-node-process) | 2461.00 ms | 221.00 ms | 189.00 ms | 178.00 ms
↳ /JS | — | 0.09x | 0.08x | 0.07x
[gopurs-node-streams](https://github.com/0x000000000000000000001/gopurs-node-streams) | 2256.00 ms | 252.00 ms | 189.00 ms | 217.00 ms
↳ /JS | — | 0.11x | 0.08x | 0.10x
[gopurs-now](https://github.com/0x000000000000000000001/gopurs-now) | 2616.00 ms | 270.00 ms | 216.00 ms | 219.00 ms
↳ /JS | — | 0.10x | 0.08x | 0.08x
[gopurs-nullable](https://github.com/0x000000000000000000001/gopurs-nullable) | 2001.00 ms | 168.00 ms | 141.00 ms | 138.00 ms
↳ /JS | — | 0.08x | 0.07x | 0.07x
[gopurs-numbers](https://github.com/0x000000000000000000001/gopurs-numbers) | 2643.00 ms | 347.00 ms | 230.00 ms | 272.00 ms
↳ /JS | — | 0.13x | 0.09x | 0.10x
[gopurs-ordered-collections](https://github.com/0x000000000000000000001/gopurs-ordered-collections) | 8857.00 ms | 2610.00 ms | 530.00 ms | 2042.00 ms
↳ /JS | — | 0.29x | 0.06x | 0.23x
[gopurs-partial](https://github.com/0x000000000000000000001/gopurs-partial) | 1246.00 ms | 39.00 ms | 39.00 ms | 30.00 ms
↳ /JS | — | 0.03x | 0.03x | 0.02x
[gopurs-prelude](https://github.com/0x000000000000000000001/gopurs-prelude) | 2470.00 ms | 456.00 ms | 235.00 ms | 358.00 ms
↳ /JS | — | 0.18x | 0.10x | 0.14x
[gopurs-random](https://github.com/0x000000000000000000001/gopurs-random) | 1295.00 ms | 109.00 ms | 93.00 ms | 85.00 ms
↳ /JS | — | 0.08x | 0.07x | 0.07x
[gopurs-record](https://github.com/0x000000000000000000001/gopurs-record) | 1284.00 ms | 123.00 ms | 110.00 ms | 96.00 ms
↳ /JS | — | 0.10x | 0.09x | 0.07x
[gopurs-refs](https://github.com/0x000000000000000000001/gopurs-refs) | 1236.00 ms | 92.00 ms | 79.00 ms | 72.00 ms
↳ /JS | — | 0.07x | 0.06x | 0.06x
[gopurs-run](https://github.com/0x000000000000000000001/gopurs-run) | 3279.00 ms | 351.00 ms | 242.00 ms | 281.00 ms
↳ /JS | — | 0.11x | 0.07x | 0.09x
[gopurs-spec](https://github.com/0x000000000000000000001/gopurs-spec) | 12142.00 ms | 1932.00 ms | 847.00 ms | 1651.00 ms
↳ /JS | — | 0.16x | 0.07x | 0.14x
[gopurs-st](https://github.com/0x000000000000000000001/gopurs-st) | 1516.00 ms | 130.00 ms | 109.00 ms | 102.00 ms
↳ /JS | — | 0.09x | 0.07x | 0.07x
[gopurs-strings](https://github.com/0x000000000000000000001/gopurs-strings) | 4815.00 ms | 722.00 ms | 386.00 ms | 612.00 ms
↳ /JS | — | 0.15x | 0.08x | 0.13x
[gopurs-strings-extra](https://github.com/0x000000000000000000001/gopurs-strings-extra) | 1437.00 ms | 160.00 ms | 131.00 ms | 110.00 ms
↳ /JS | — | 0.11x | 0.09x | 0.08x
[gopurs-unfoldable](https://github.com/0x000000000000000000001/gopurs-unfoldable) | 1818.00 ms | 187.00 ms | 135.00 ms | 147.00 ms
↳ /JS | — | 0.10x | 0.07x | 0.08x
[gopurs-unsafe-coerce](https://github.com/0x000000000000000000001/gopurs-unsafe-coerce) | 1268.00 ms | 99.00 ms | 87.00 ms | 77.00 ms
↳ /JS | — | 0.08x | 0.07x | 0.06x
[gopurs-uuid](https://github.com/0x000000000000000000001/gopurs-uuid) | 5136.00 ms | 702.00 ms | 363.00 ms | 589.00 ms
↳ /JS | — | 0.14x | 0.07x | 0.11x
[gopurs-variant](https://github.com/0x000000000000000000001/gopurs-variant) | 5529.00 ms | 2274.00 ms | 476.00 ms | 1675.00 ms
↳ /JS | — | 0.41x | 0.09x | 0.30x
[gopurs-yoga-json](https://github.com/0x000000000000000000001/gopurs-yoga-json) | 14143.00 ms | 2694.00 ms | 854.00 ms | 2135.00 ms
↳ /JS | — | 0.19x | 0.06x | 0.15x
**Total gopurs-*** | <strong>158.97 s</strong> | <strong>26.15 s</strong> | <strong>12.13 s</strong> | <strong>20.80 s</strong>
↳ /JS | — | <strong>0.16x</strong> | <strong>0.08x</strong> | <strong>0.13x</strong>
↳ μ/JS | — | <strong>0.13x</strong> | <strong>0.08x</strong> | <strong>0.10x</strong>
↳ Q₂/JS | — | <strong>0.11x</strong> | <strong>0.08x</strong> | <strong>0.09x</strong>
↳ Q₄/JS | — | <strong>0.41x</strong> | <strong>0.11x</strong> | <strong>0.30x</strong>
↳ G/JS | — | <strong>0.12x</strong> | <strong>0.08x</strong> | <strong>0.09x</strong>
**Total** | <strong>346.83 s</strong> | <strong>68.81 s</strong> | <strong>23.03 s</strong> | <strong>49.74 s</strong>
↳ /JS | — | <strong>0.20x</strong> | <strong>0.07x</strong> | <strong>0.14x</strong>
↳ μ/JS | — | <strong>0.13x</strong> | <strong>0.08x</strong> | <strong>0.10x</strong>
↳ Q₂/JS | — | <strong>0.11x</strong> | <strong>0.07x</strong> | <strong>0.10x</strong>
↳ Q₄/JS | — | <strong>0.41x</strong> | <strong>0.11x</strong> | <strong>0.30x</strong>
↳ G/JS | — | <strong>0.12x</strong> | <strong>0.08x</strong> | <strong>0.09x</strong>

##### Focus on [gopurs](https://github.com/0x000000000000000000001/gopurs) & [googoo](https://github.com/i-am-the-slime/iris-go-backend) (where compilation works on both sides)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/compile-gopurs-googoo-dark.svg?v=42e126b4">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/compile-gopurs-googoo-light.svg?v=d8ce52db">
  <img alt="Go compilation focus: googoo vs gopurs (lower is better)" src="docs/assets/charts/compile-gopurs-googoo-light.svg?v=d8ce52db">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/compile-gopurs-googoo-ratio-googoo-dark.svg?v=5cbbaca4">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/compile-gopurs-googoo-ratio-googoo-light.svg?v=d0d4fda4">
  <img alt="Go compilation focus: googoo vs gopurs — ratio vs googoo (lower is better)" src="docs/assets/charts/compile-gopurs-googoo-ratio-googoo-light.svg?v=d0d4fda4">
</picture>

Scenario (`fe + be + go build`) | [gopurs](https://github.com/0x000000000000000000001/gopurs) (Release)<br>+ `go build` | [gopurs](https://github.com/0x000000000000000000001/gopurs) `--dev`<br>+ `go build -N -l` | [googoo](https://github.com/i-am-the-slime/iris-go-backend) ([iris](https://github.com/purefunctor/purescript-iris) fork)<br>+ `go build`
--- | --- | --- | ---
`App` (14 core) — Cold (fresh `GOCACHE`) | **1.65 s**<br><sub>0.15 s + 1.26 s + 0.26 s</sub> | **1.38 s**<br><sub>0.16 s + 0.99 s + 0.23 s</sub> | **1.60 s**<br><sub>0.12 s + 1.49 s</sub>
↳ gopurs/googoo | 1.03x | 0.86x | —
↳ googoo/gopurs | — | — | 0.97x <sub>(Rel)</sub><br>1.16x <sub>(--dev)</sub>
`App` (14 core) — Inc 1-file (literal edit) | **0.25 s**<br><sub>0.01 s + 0.10 s + 0.13 s</sub> | **0.20 s**<br><sub>0.01 s + 0.09 s + 0.10 s</sub> | **0.22 s**<br><sub>0.11 s + 0.11 s</sub>
↳ gopurs/googoo | 1.13x | 0.93x | —
↳ googoo/gopurs | — | — | 0.88x <sub>(Rel)</sub><br>1.08x <sub>(--dev)</sub>
`App` (14 core) — Inc 1-file (structural export) | **0.12 s**<br><sub>0.01 s + 0.11 s + 0.00 s</sub> | **0.09 s**<br><sub>0.01 s + 0.08 s + 0.00 s</sub> | **0.16 s**<br><sub>0.12 s + 0.05 s</sub>
↳ gopurs/googoo | 0.74x | 0.57x | —
↳ googoo/gopurs | — | — | 1.35x <sub>(Rel)</sub><br>1.76x <sub>(--dev)</sub>
`AppAll` (106 total) — Cold (fresh `GOCACHE`) | **2.47 s**<br><sub>0.25 s + 1.45 s + 0.77 s</sub> | **1.83 s**<br><sub>0.25 s + 0.99 s + 0.57 s</sub> | **1.96 s**<br><sub>0.28 s + 1.69 s</sub>
↳ gopurs/googoo | 1.26x | 0.93x | —
↳ googoo/gopurs | — | — | 0.79x <sub>(Rel)</sub><br>1.07x <sub>(--dev)</sub>
`AppAll` (106 total) — Inc 1-file (literal edit) | **0.27 s**<br><sub>0.02 s + 0.10 s + 0.15 s</sub> | **0.23 s**<br><sub>0.02 s + 0.10 s + 0.11 s</sub> | **0.43 s**<br><sub>0.27 s + 0.16 s</sub>
↳ gopurs/googoo | 0.63x | 0.54x | —
↳ googoo/gopurs | — | — | 1.59x <sub>(Rel)</sub><br>1.86x <sub>(--dev)</sub>
`AppAll` (106 total) — Inc 1-file (structural export) | **0.13 s**<br><sub>0.02 s + 0.11 s + 0.00 s</sub> | **0.11 s**<br><sub>0.02 s + 0.09 s + 0.00 s</sub> | **0.35 s**<br><sub>0.27 s + 0.07 s</sub>
↳ gopurs/googoo | 0.36x | 0.31x | —
↳ googoo/gopurs | — | — | 2.78x <sub>(Rel)</sub><br>3.20x <sub>(--dev)</sub>
**Total** | <strong>4.89 s</strong> | <strong>3.84 s</strong> | <strong>4.73 s</strong>
↳ gopurs/googoo | <strong>1.03x</strong> | <strong>0.81x</strong> | —
↳ μ(gopurs/googoo) | <strong>0.86x</strong> | <strong>0.69x</strong> | —
↳ Q₂(gopurs/googoo) | <strong>0.89x</strong> | <strong>0.71x</strong> | —
↳ Q₄(gopurs/googoo) | <strong>1.26x</strong> | <strong>0.93x</strong> | —
↳ G(gopurs/googoo) | <strong>0.79x</strong> | <strong>0.64x</strong> | —
↳ googoo/gopurs | — | — | <strong>0.97x</strong> <sub>(Rel)</sub><br><strong>1.23x</strong> <sub>(--dev)</sub>
↳ μ(googoo/gopurs) | — | — | <strong>1.39x</strong> <sub>(Rel)</sub><br><strong>1.69x</strong> <sub>(--dev)</sub>
↳ Q₂(googoo/gopurs) | — | — | <strong>1.16x</strong> <sub>(Rel)</sub><br><strong>1.46x</strong> <sub>(--dev)</sub>
↳ Q₄(googoo/gopurs) | — | — | <strong>2.78x</strong> <sub>(Rel)</sub><br><strong>3.20x</strong> <sub>(--dev)</sub>
↳ G(googoo/gopurs) | — | — | <strong>1.26x</strong> <sub>(Rel)</sub><br><strong>1.55x</strong> <sub>(--dev)</sub>

#### ... to Rust

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/compile-rust-dark.svg?v=b769eb83">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/compile-rust-light.svg?v=a49719a4">
  <img alt="Rust backend cold compilation time across projects (lower is better)" src="docs/assets/charts/compile-rust-light.svg?v=a49719a4">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/compile-rust-ratio-js-dark.svg?v=88bc7033">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/compile-rust-ratio-js-light.svg?v=f44b7163">
  <img alt="Rust backend cold compilation across projects — ratio vs JS host (lower is better)" src="docs/assets/charts/compile-rust-ratio-js-light.svg?v=f44b7163">
</picture>

Benchmark   | [purust](https://github.com/0x000000000000000000001/purust) (WIP) JS binary<br>(compiled by `purs`)<br>(WIP) | [purust](https://github.com/0x000000000000000000001/purust) (WIP) Rust binary<br>(compiled by [purust](https://github.com/0x000000000000000000001/purust) (WIP))<br>(WIP)
----------- | --------- | ---------------------
[b8x](https://github.com/0x000000000000000000001/b8x.pub) | 44.31 s | 20.62 s
↳ /JS | — | 0.47x
[purust-aff](https://github.com/0x000000000000000000001/purust-aff) | 6218.00 ms | 2076.00 ms
↳ /JS | — | 0.33x
[purust-argonaut-codecs](https://github.com/0x000000000000000000001/purust-argonaut-codecs) | 6090.00 ms | 2120.00 ms
↳ /JS | — | 0.35x
[purust-argonaut-core](https://github.com/0x000000000000000000001/purust-argonaut-core) | 5122.00 ms | 1682.00 ms
↳ /JS | — | 0.33x
[purust-arraybuffer-types](https://github.com/0x000000000000000000001/purust-arraybuffer-types) | 591.00 ms | 158.00 ms
↳ /JS | — | 0.27x
[purust-arrays](https://github.com/0x000000000000000000001/purust-arrays) | 15134.00 ms | 4291.00 ms
↳ /JS | — | 0.28x
[purust-assert](https://github.com/0x000000000000000000001/purust-assert) | 631.00 ms | 170.00 ms
↳ /JS | — | 0.27x
[purust-avar](https://github.com/0x000000000000000000001/purust-avar) | 5942.00 ms | 1938.00 ms
↳ /JS | — | 0.33x
[purust-catenable-lists](https://github.com/0x000000000000000000001/purust-catenable-lists) | 3474.00 ms | 1177.00 ms
↳ /JS | — | 0.34x
[purust-console](https://github.com/0x000000000000000000001/purust-console) | 664.00 ms | 183.00 ms
↳ /JS | — | 0.28x
[purust-datetime](https://github.com/0x000000000000000000001/purust-datetime) | 5659.00 ms | 1902.00 ms
↳ /JS | — | 0.34x
[purust-effect](https://github.com/0x000000000000000000001/purust-effect) | 1240.00 ms | 475.00 ms
↳ /JS | — | 0.38x
[purust-enums](https://github.com/0x000000000000000000001/purust-enums) | 2950.00 ms | 923.00 ms
↳ /JS | — | 0.31x
[purust-exceptions](https://github.com/0x000000000000000000001/purust-exceptions) | 924.00 ms | 276.00 ms
↳ /JS | — | 0.30x
[purust-exists](https://github.com/0x000000000000000000001/purust-exists) | 629.00 ms | 171.00 ms
↳ /JS | — | 0.27x
[purust-foldable-traversable](https://github.com/0x000000000000000000001/purust-foldable-traversable) | 3593.00 ms | 1220.00 ms
↳ /JS | — | 0.34x
[purust-foreign](https://github.com/0x000000000000000000001/purust-foreign) | 4949.00 ms | 1647.00 ms
↳ /JS | — | 0.33x
[purust-foreign-object](https://github.com/0x000000000000000000001/purust-foreign-object) | 6320.00 ms | 2217.00 ms
↳ /JS | — | 0.35x
[purust-free](https://github.com/0x000000000000000000001/purust-free) | 4570.00 ms | 1520.00 ms
↳ /JS | — | 0.33x
[purust-functions](https://github.com/0x000000000000000000001/purust-functions) | 1365.00 ms | 508.00 ms
↳ /JS | — | 0.37x
[purust-integers](https://github.com/0x000000000000000000001/purust-integers) | 4359.00 ms | 1398.00 ms
↳ /JS | — | 0.32x
[purust-js-bigints](https://github.com/0x000000000000000000001/purust-js-bigints) | 6620.00 ms | 2336.00 ms
↳ /JS | — | 0.35x
[purust-js-date](https://github.com/0x000000000000000000001/purust-js-date) | 5642.00 ms | 1933.00 ms
↳ /JS | — | 0.34x
[purust-js-promise](https://github.com/0x000000000000000000001/purust-js-promise) | 6029.00 ms | 2018.00 ms
↳ /JS | — | 0.33x
[purust-js-promise-aff](https://github.com/0x000000000000000000001/purust-js-promise-aff) | 6165.00 ms | 2078.00 ms
↳ /JS | — | 0.34x
[purust-lazy](https://github.com/0x000000000000000000001/purust-lazy) | 2140.00 ms | 693.00 ms
↳ /JS | — | 0.32x
[purust-node-buffer](https://github.com/0x000000000000000000001/purust-node-buffer) | 4894.00 ms | 1601.00 ms
↳ /JS | — | 0.33x
[purust-node-child-process](https://github.com/0x000000000000000000001/purust-node-child-process) | 7651.00 ms | 2609.00 ms
↳ /JS | — | 0.34x
[purust-node-event-emitter](https://github.com/0x000000000000000000001/purust-node-event-emitter) | 8202.00 ms | 2809.00 ms
↳ /JS | — | 0.34x
[purust-node-fs](https://github.com/0x000000000000000000001/purust-node-fs) | 7430.00 ms | 2508.00 ms
↳ /JS | — | 0.34x
[purust-node-http](https://github.com/0x000000000000000000001/purust-node-http) | 7105.00 ms | 2452.00 ms
↳ /JS | — | 0.35x
[purust-node-net](https://github.com/0x000000000000000000001/purust-node-net) | 6805.00 ms | 2310.00 ms
↳ /JS | — | 0.34x
[purust-node-os](https://github.com/0x000000000000000000001/purust-node-os) | 6032.00 ms | 2086.00 ms
↳ /JS | — | 0.35x
[purust-node-path](https://github.com/0x000000000000000000001/purust-node-path) | 650.00 ms | 175.00 ms
↳ /JS | — | 0.27x
[purust-node-process](https://github.com/0x000000000000000000001/purust-node-process) | 7196.00 ms | 2443.00 ms
↳ /JS | — | 0.34x
[purust-node-streams](https://github.com/0x000000000000000000001/purust-node-streams) | 9197.00 ms | 3489.00 ms
↳ /JS | — | 0.38x
[purust-now](https://github.com/0x000000000000000000001/purust-now) | 6780.00 ms | 2310.00 ms
↳ /JS | — | 0.34x
[purust-nullable](https://github.com/0x000000000000000000001/purust-nullable) | 4653.00 ms | 1557.00 ms
↳ /JS | — | 0.33x
[purust-numbers](https://github.com/0x000000000000000000001/purust-numbers) | 4401.00 ms | 1408.00 ms
↳ /JS | — | 0.32x
[purust-ordered-collections](https://github.com/0x000000000000000000001/purust-ordered-collections) | 8217.00 ms | 2986.00 ms
↳ /JS | — | 0.36x
[purust-partial](https://github.com/0x000000000000000000001/purust-partial) | 871.00 ms | 268.00 ms
↳ /JS | — | 0.31x
[purust-prelude](https://github.com/0x000000000000000000001/purust-prelude) | 2793.00 ms | 985.00 ms
↳ /JS | — | 0.35x
[purust-quickcheck](https://github.com/0x000000000000000000001/purust-quickcheck) | 4753.00 ms | 1624.00 ms
↳ /JS | — | 0.34x
[purust-random](https://github.com/0x000000000000000000001/purust-random) | 2660.00 ms | 898.00 ms
↳ /JS | — | 0.34x
[purust-record](https://github.com/0x000000000000000000001/purust-record) | 2641.00 ms | 896.00 ms
↳ /JS | — | 0.34x
[purust-refs](https://github.com/0x000000000000000000001/purust-refs) | 718.00 ms | 196.00 ms
↳ /JS | — | 0.27x
[purust-run](https://github.com/0x000000000000000000001/purust-run) | 6914.00 ms | 2262.00 ms
↳ /JS | — | 0.33x
[purust-spec](https://github.com/0x000000000000000000001/purust-spec) | 12717.00 ms | 4633.00 ms
↳ /JS | — | 0.36x
[purust-spec-discovery](https://github.com/0x000000000000000000001/purust-spec-discovery) | 11401.00 ms | 4318.00 ms
↳ /JS | — | 0.38x
[purust-spec-node](https://github.com/0x000000000000000000001/purust-spec-node) | 11931.00 ms | 4307.00 ms
↳ /JS | — | 0.36x
[purust-st](https://github.com/0x000000000000000000001/purust-st) | 2554.00 ms | 866.00 ms
↳ /JS | — | 0.34x
[purust-strings](https://github.com/0x000000000000000000001/purust-strings) | 6589.00 ms | 1851.00 ms
↳ /JS | — | 0.28x
[purust-strings-extra](https://github.com/0x000000000000000000001/purust-strings-extra) | 7666.00 ms | 11028.00 ms
↳ /JS | — | 1.44x
[purust-unfoldable](https://github.com/0x000000000000000000001/purust-unfoldable) | 2651.00 ms | 920.00 ms
↳ /JS | — | 0.35x
[purust-unsafe-coerce](https://github.com/0x000000000000000000001/purust-unsafe-coerce) | 2089.00 ms | 669.00 ms
↳ /JS | — | 0.32x
[purust-uuid](https://github.com/0x000000000000000000001/purust-uuid) | 7613.00 ms | 2588.00 ms
↳ /JS | — | 0.34x
[purust-variant](https://github.com/0x000000000000000000001/purust-variant) | 4537.00 ms | 1405.00 ms
↳ /JS | — | 0.31x
[purust-yoga-json](https://github.com/0x000000000000000000001/purust-yoga-json) | 16694.00 ms | 14548.00 ms
↳ /JS | — | 0.87x
**Total purust-*** | <strong>304.03 s</strong> | <strong>120.12 s</strong>
↳ /JS | — | <strong>0.40x</strong>
↳ μ/JS | — | <strong>0.36x</strong>
↳ Q₂/JS | — | <strong>0.34x</strong>
↳ Q₄/JS | — | <strong>1.44x</strong>
↳ G/JS | — | <strong>0.34x</strong>
**Total** | <strong>348.34 s</strong> | <strong>140.73 s</strong>
↳ /JS | — | <strong>0.40x</strong>
↳ μ/JS | — | <strong>0.36x</strong>
↳ Q₂/JS | — | <strong>0.34x</strong>
↳ Q₄/JS | — | <strong>1.44x</strong>
↳ G/JS | — | <strong>0.35x</strong>

#### ... to PHP

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/compile-php-dark.svg?v=02c39630">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/compile-php-light.svg?v=1d5f389f">
  <img alt="PHP backend cold end-to-end compilation time across projects (lower is better)" src="docs/assets/charts/compile-php-light.svg?v=1d5f389f">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/charts/compile-php-ratio-js-dark.svg?v=94082643">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/charts/compile-php-ratio-js-light.svg?v=d946354e">
  <img alt="PHP backend cold end-to-end compilation across projects — ratio vs JS host (lower is better)" src="docs/assets/charts/compile-php-ratio-js-light.svg?v=d946354e">
</picture>

Benchmark   | [phpurs](https://github.com/0x000000000000000000001/phpurs) JS binary<br>(Node.js V8) | [phpurs](https://github.com/0x000000000000000000001/phpurs) Go binary<br>(compiled by [gopurs](https://github.com/0x000000000000000000001/gopurs)) | [phpurs](https://github.com/0x000000000000000000001/phpurs) Go binary<br>with `--dev`<br>(compiled by [gopurs](https://github.com/0x000000000000000000001/gopurs))
----------- | --------- | ------------------ | ---------------------
[altbak.pub App (core)](https://github.com/0x000000000000000000001/altbak.pub) | 1844.70 ms | 350.60 ms | 292.00 ms
↳ /JS | — | 0.19x | 0.16x
[altbak.pub AppAll (143)](https://github.com/0x000000000000000000001/altbak.pub) | 5426.30 ms | 1083.70 ms | 712.30 ms
↳ /JS | — | 0.20x | 0.13x
[phpurs-avar](https://github.com/0x000000000000000000001/phpurs-avar) | 1160.80 ms | 254.50 ms | 204.80 ms
↳ /JS | — | 0.22x | 0.18x
[phpurs-console](https://github.com/0x000000000000000000001/phpurs-console) | 551.10 ms | 90.20 ms | 84.80 ms
↳ /JS | — | 0.16x | 0.15x
[phpurs-enums](https://github.com/0x000000000000000000001/phpurs-enums) | 2389.60 ms | 510.40 ms | 285.40 ms
↳ /JS | — | 0.21x | 0.12x
[phpurs-foldable-traversable](https://github.com/0x000000000000000000001/phpurs-foldable-traversable) | 10855.10 ms | 1773.20 ms | 396.50 ms
↳ /JS | — | 0.16x | 0.04x
[phpurs-js-promise-aff](https://github.com/0x000000000000000000001/phpurs-js-promise-aff) | 2766.20 ms | 538.90 ms | 417.70 ms
↳ /JS | — | 0.19x | 0.15x
[phpurs-node-fs](https://github.com/0x000000000000000000001/phpurs-node-fs) | 4963.70 ms | 890.70 ms | 514.50 ms
↳ /JS | — | 0.18x | 0.10x
[phpurs-node-http](https://github.com/0x000000000000000000001/phpurs-node-http) | 3064.50 ms | 568.70 ms | 448.90 ms
↳ /JS | — | 0.19x | 0.15x
[phpurs-now](https://github.com/0x000000000000000000001/phpurs-now) | 2878.60 ms | 585.80 ms | 423.50 ms
↳ /JS | — | 0.20x | 0.15x
[phpurs-nullable](https://github.com/0x000000000000000000001/phpurs-nullable) | 710.80 ms | 111.50 ms | 97.60 ms
↳ /JS | — | 0.16x | 0.14x
[phpurs-partial](https://github.com/0x000000000000000000001/phpurs-partial) | 517.00 ms | 77.30 ms | 72.30 ms
↳ /JS | — | 0.15x | 0.14x
[phpurs-record](https://github.com/0x000000000000000000001/phpurs-record) | 598.80 ms | 106.20 ms | 95.80 ms
↳ /JS | — | 0.18x | 0.16x
[phpurs-refs](https://github.com/0x000000000000000000001/phpurs-refs) | 544.10 ms | 86.00 ms | 78.30 ms
↳ /JS | — | 0.16x | 0.14x
[phpurs-run](https://github.com/0x000000000000000000001/phpurs-run) | 2951.30 ms | 555.70 ms | 415.70 ms
↳ /JS | — | 0.19x | 0.14x
[phpurs-simple-json](https://github.com/0x000000000000000000001/phpurs-simple-json) | 2809.50 ms | 612.80 ms | 444.70 ms
↳ /JS | — | 0.22x | 0.16x
[phpurs-st](https://github.com/0x000000000000000000001/phpurs-st) | 845.90 ms | 136.40 ms | 126.10 ms
↳ /JS | — | 0.16x | 0.15x
[phpurs-strings-extra](https://github.com/0x000000000000000000001/phpurs-strings-extra) | 3004.90 ms | 773.60 ms | 689.50 ms
↳ /JS | — | 0.26x | 0.23x
[phpurs-unfoldable](https://github.com/0x000000000000000000001/phpurs-unfoldable) | 1195.90 ms | 243.60 ms | 204.30 ms
↳ /JS | — | 0.20x | 0.17x
[phpurs-unsafe-coerce](https://github.com/0x000000000000000000001/phpurs-unsafe-coerce) | 509.90 ms | 77.30 ms | 71.10 ms
↳ /JS | — | 0.15x | 0.14x
[phpurs-uuid](https://github.com/0x000000000000000000001/phpurs-uuid) | 1643.30 ms | 312.00 ms | 275.60 ms
↳ /JS | — | 0.19x | 0.17x
**Total phpurs-*** | <strong>43.96 s</strong> | <strong>8.30 s</strong> | <strong>5.35 s</strong>
↳ /JS | — | <strong>0.19x</strong> | <strong>0.12x</strong>
↳ μ/JS | — | <strong>0.19x</strong> | <strong>0.15x</strong>
↳ Q₂/JS | — | <strong>0.19x</strong> | <strong>0.15x</strong>
↳ Q₄/JS | — | <strong>0.26x</strong> | <strong>0.23x</strong>
↳ G/JS | — | <strong>0.18x</strong> | <strong>0.14x</strong>
**Total** | <strong>51.23 s</strong> | <strong>9.74 s</strong> | <strong>6.35 s</strong>
↳ /JS | — | <strong>0.19x</strong> | <strong>0.12x</strong>
↳ μ/JS | — | <strong>0.19x</strong> | <strong>0.15x</strong>
↳ Q₂/JS | — | <strong>0.19x</strong> | <strong>0.15x</strong>
↳ Q₄/JS | — | <strong>0.26x</strong> | <strong>0.23x</strong>
↳ G/JS | — | <strong>0.19x</strong> | <strong>0.14x</strong>
