# 🌈 PureScript universal multi-runtime benchmark

## Project goal
This project is a **proof of concept** demonstrating the power of abstraction and portability offered by **PureScript**. The goal is to show how the exact same pure functional code (without any manual FFI) can be compiled and executed natively on radically different ecosystems.

![polypurs prism: one pure PureScript codebase refracted through CoreFn / TAST into Rust, Go, C / C++, PHP, JavaScript, Java / C#, Erlang, and Scheme](docs/assets/polypurs-prism.png)

## Contents

- [Core stresstest (pure computational)](#core-stresstest-benchmark-results-pure-computational)
  - [JavaScript](#javascript)
  - [Go](#go)
  - [Scheme](#scheme)
  - [Erlang](#erlang)
  - [PHP](#php)
  - [Python](#python)
  - [Rust](#rust)
  - [F#/C#](#fc)
  - [Java](#java)
  - [Koka](#koka)
  - [Haskell](#haskell)
  - [OCaml](#ocaml)
  - [C++](#c)
  - [C (reference)](#c-reference)
- [Adaptive Multi-Core & GPU Scaling](#adaptive-multi-core--gpu-scaling)
  - [Scaling results](#scaling-results)
  - [Bend 2 GPU comparison](#bend-2-gpu-comparison)
  - [Bend 2 full suite (16/16)](#bend-2-full-suite-1616)
  - [SHA3-256 (0-FFI)](#sha3-256-0-ffi)
  - [Linear algebra & vectors](#linear-algebra--vectors)
- [Extended (I/O, mutability, async)](#extended-benchmark-results-io-mutability-async)
  - [Extended results](#extended-results)
- [Applications (runtime)](#application-runtime-benchmark-results)
  - [Application results](#application-results)
- [Rewrites](#rewrite-benchmark-results)
  - [From PHP](#from-php)
  - [From Go](#from-go)
  - [From JavaScript / TypeScript](#from-javascript--typescript)
  - [From Rust](#from-rust)
  - [From C / C++](#from-c--c)
  - [From Python](#from-python)
- [Compilation times](#compilation-times)
  - [... to anything](#-to-anything)
    - [Frontend (`purs` vs `iris` vs `mu`)](#frontend-purescript--corefn--tast-target-agnostic)
    - [Focus on `b8x` (JS vs Go vs PHP vs Rust vs Python)](#focus-on-b8x-js-vs-go-vs-php-vs-rust-vs-python-end-to-end-compilation-2711-modules-testmain)
  - [... to JS](#-to-js)
  - [... to Go](#-to-go)
    - [Focus on `gopurs` & `googoo`](#focus-on-gopurs--googoo-where-compilation-works-on-both-sides)
  - [... to Rust](#-to-rust)
  - [... to PHP](#-to-php)
  - [... to Python](#-to-python)
  - [... to Multi-tier (`octopurs`)](#-to-multi-tier-octopurs)
    - [Focus on `b8x` (multi-tier slicing & 0ms early cutoff)](#focus-on-b8x-multi-tier-slicing--0ms-early-cutoff-2711-modules-js-go-rust-php)

## Comprehensive benchmarks
The benchmark suite runs a **wide variety** of computationally intensive tasks: AST evaluation, massive list processing, tail call optimization, deep record updates... These tests apply massive **pressure** on the call stack, garbage collector, disk I/O, event loops, and runtime execution engines to measure the raw ability of the compiler and the underlying virtual machine.

![polypurs five empirical benchmark layers: Core CPU, Adaptive Scaling, Extended, Applications, and Compilation](docs/assets/polypurs-layers.png)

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

> [!NOTE]
> **Hardware Context**
> Measurements run on an **Apple M4 Pro with 10 performance cores and 4 efficiency cores**, without explicit CPU affinity. 

### Core stresstest benchmark results (pure computational)

**Pure computational tests (`src/core/`)** run each target's **Stable** benchmarks by default (`./bin/<target>/run`), or **Stable + WIP** with `--wip-included`.

#### JavaScript

![JavaScript core benchmarks total (lower is better)](docs/assets/charts/core-javascript.svg?v=7592e665)

![JavaScript core benchmarks ratio vs C (lower is better)](docs/assets/charts/core-javascript-ratio-c.svg?v=a109b6d3)

![JavaScript core benchmarks ratio vs JS (lower is better)](docs/assets/charts/core-javascript-ratio-js.svg?v=5a323b44)

<details>
<summary>Detailed results</summary>

JS Benchmark | Hand-written PureScript<br>↓<br>[official](https://github.com/purescript/purescript)<br>↓<br>JS<br>↓<br>V8 JIT | Hand-written PureScript<br>↓<br>[Arista](https://github.com/aristanetworks/purescript-backend-optimizer)<br>↓<br>JS<br>↓<br>V8 JIT | Hand-written PureScript<br>↓<br>[iris](https://github.com/purefunctor/purescript-iris)<br>↓<br>JS<br>↓<br>V8 JIT | Hand-written PureScript<br>↓<br>[bpurs](https://github.com/arazorda/bpurs)<br>↓<br>JS<br>↓<br>V8 JIT | Hand-written PureScript<br>↓<br>[purjs](https://github.com/0x000000000000000000001/purjs)<br>↓<br>JS<br>↓<br>V8 JIT | Hand-written FP-style JS FFI<br>↓<br>[official](https://github.com/purescript/purescript)<br>↓<br>JS<br>↓<br>V8 JIT | Hand-written imperative JS FFI<br>↓<br>[official](https://github.com/purescript/purescript)<br>↓<br>JS<br>↓<br>V8 JIT |
--- | --- | --- | --- | --- | --- | --- | --- |
| [AST Evaluation](src/core/Test/AstTree/AstTree.purs) | 0.26 μs | 0.20 μs | 0.20 μs | 0.25 μs | 0.19 μs | 0.20 μs | 0.23 μs |
| ↳ /C | 2.67x | 2.09x | 2.05x | 2.63x | 1.96x | 2.07x | 2.36x |
| ↳ /JS | — | 0.78x | 0.77x | 0.97x | 0.74x | 0.78x | 0.88x |
| [Fibonacci](src/core/Test/Fib/Fib.purs) | 0.30 μs | 0.31 μs | 0.32 μs | 0.32 μs | 0.34 μs | 0.32 μs | 0.38 μs |
| ↳ /C | 3.88x | 4.07x | 4.19x | 4.13x | 4.36x | 4.08x | 4.92x |
| ↳ /JS | — | 1.05x | 1.08x | 1.07x | 1.12x | 1.05x | 1.27x |
| [List Processing](src/core/Test/ListOps/ListOps.purs) | 8.64 μs | 5.07 μs | 4.86 μs | 2.49 μs | 2.47 μs | 20.77 μs | 0.52 μs |
| ↳ /C | 7407.51x | 4349.56x | 4164.74x | 2072.48x | 2113.65x | 17808.73x | 444.43x |
| ↳ /JS | — | 0.59x | 0.56x | 0.29x | 0.29x | 2.40x | 0.060x |
| [Tail Call Optimization](src/core/Test/TCO/TCO.purs) | 187.10 μs | 207.49 μs | 112.64 μs | 98.73 μs | 101.40 μs | 68.46 μs | 69.31 μs |
| ↳ /C | 5.77x | 6.40x | 3.47x | 3.05x | 3.13x | 2.11x | 2.14x |
| ↳ /JS | — | 1.11x | 0.60x | 0.53x | 0.54x | 0.37x | 0.37x |
| [Deep Record Updates](src/core/Test/Records/Records.purs) | 74.34 μs | 145.74 μs | 136.71 μs | 39.30 μs | 8.29 μs | 44.87 μs | 8.01 μs |
| ↳ /C | 22.99x | 45.07x | 42.28x | 12.17x | 2.56x | 13.88x | 2.48x |
| ↳ /JS | — | 1.96x | 1.84x | 0.53x | 0.11x | 0.60x | 0.11x |
| [Ackermann](src/core/Test/Ackermann/Ackermann.purs) | 66.77 μs | 69.93 μs | 42.61 μs | 29.99 μs | 40.33 μs | 41.08 μs | 41.12 μs |
| ↳ /C | 4.09x | 4.28x | 2.61x | 1.84x | 2.47x | 2.52x | 2.52x |
| ↳ /JS | — | 1.05x | 0.64x | 0.45x | 0.60x | 0.62x | 0.62x |
| [Church Numerals](src/core/Test/Church/Church.purs) | 1269.89 μs | 1300.01 μs | 1201.13 μs | 1251.99 μs | 0.017 μs | 1372.82 μs | 51.68 μs |
| ↳ /C | 1124222.16x | 1150882.92x | 1063347.45x | 1138177.16x | 14.87x | 1215343.17x | 45748.32x |
| ↳ /JS | — | 1.02x | 0.95x | 0.99x | 0.000013x | 1.08x | 0.041x |
| [Prime Sieve](src/core/Test/Primes/Primes.purs) | 58.01 μs | 28.70 μs | 37.16 μs | 24.93 μs | 20.30 μs | 93.40 μs | 0.69 μs |
| ↳ /C | 785.72x | 388.76x | 503.31x | 336.83x | 274.91x | 1265.01x | 9.40x |
| ↳ /JS | — | 0.49x | 0.64x | 0.43x | 0.35x | 1.61x | 0.012x |
| [Red-Black Tree](src/core/Test/RBTree/RBTree.purs) | 84263.21 μs | 52836.71 μs | 51475.04 μs | 37150.54 μs | 20477.71 μs | 25584.83 μs | 28251.67 μs |
| ↳ /C | 23.26x | 14.59x | 14.21x | 10.26x | 5.65x | 7.06x | 7.80x |
| ↳ /JS | — | 0.63x | 0.61x | 0.44x | 0.24x | 0.30x | 0.34x |
| [Polymorphism](src/core/Test/Polymorphism/Polymorphism.purs) | 11836.88 μs | 7651.19 μs | 2495.50 μs | 2352.65 μs | 0.017 μs | 5337.27 μs | 3028.24 μs |
| ↳ /C | 10231315.57x | 6613373.95x | 2157008.27x | 1960542.60x | 14.76x | 4613318.61x | 2617486.53x |
| ↳ /JS | — | 0.65x | 0.21x | 0.20x | 0.0000014x | 0.45x | 0.26x |
| [State Monad](src/core/Test/StateMonad/StateMonad.purs) | 47.34 μs | 11.91 μs | 49.00 μs | 11.46 μs | 0.20 μs | 49.85 μs | 0.44 μs |
| ↳ /C | 41715.85x | 10494.40x | 43176.49x | 10417.30x | 179.66x | 43926.45x | 387.98x |
| ↳ /JS | — | 0.25x | 1.04x | 0.24x | 0.0043x | 1.05x | 0.0093x |
| [Lazy Evaluation](src/core/Test/LazyEvaluation/LazyEvaluation.purs) | 14058.08 μs | 12622.50 μs | 12086.58 μs | 10955.62 μs | 0.28 μs | 19174.04 μs | 355.01 μs |
| ↳ /C | 12384765.90x | 11120061.03x | 10647933.50x | 9959659.09x | 242.57x | 16891781.92x | 312754.03x |
| ↳ /JS | — | 0.90x | 0.86x | 0.78x | 0.000020x | 1.36x | 0.025x |
| [Array Processing](src/core/Test/ArrayOps/ArrayOps.purs) | 7.07 μs | 6.27 μs | 9.27 μs | 8.88 μs | 0.42 μs | 3.29 μs | 0.51 μs |
| ↳ /C | 5108.96x | 4531.40x | 6695.21x | 6345.08x | 300.50x | 2374.75x | 366.81x |
| ↳ /JS | — | 0.89x | 1.31x | 1.26x | 0.059x | 0.46x | 0.072x |
| [RowToList](src/core/Test/RowToList/RowToList.purs) | 0.035 μs | 0.018 μs | 0.054 μs | 0.036 μs | 0.017 μs | 0.063 μs | 0.021 μs |
| ↳ /C | 30.66x | 15.37x | 47.20x | 29.66x | 15.09x | 55.49x | 18.18x |
| ↳ /JS | — | 0.50x | 1.54x | 1.02x | 0.49x | 1.81x | 0.59x |
| [array/map-10000](src/core/Test/ArrayMap10000/ArrayMap10000.purs) | 121.94 μs | 369.42 μs | 340.57 μs | 327.02 μs | 11.34 μs | 96.26 μs | 15.11 μs |
| ↳ /C | 271.66x | 823.01x | 758.72x | 726.72x | 25.25x | 214.45x | 33.66x |
| ↳ /JS | — | 3.03x | 2.79x | 2.68x | 0.093x | 0.79x | 0.12x |
| [array/filter-10000](src/core/Test/ArrayFilter10000/ArrayFilter10000.purs) | 127.59 μs | 197.62 μs | 183.52 μs | 171.82 μs | 14.77 μs | 77.91 μs | 18.99 μs |
| ↳ /C | 27.55x | 42.67x | 39.63x | 37.11x | 3.19x | 16.82x | 4.10x |
| ↳ /JS | — | 1.55x | 1.44x | 1.35x | 0.12x | 0.61x | 0.15x |
| [array/foldl-sum-10000](src/core/Test/ArrayFoldlSum10000/ArrayFoldlSum10000.purs) | 70.25 μs | 76.66 μs | 71.98 μs | 70.65 μs | 5.03 μs | 45.96 μs | 3.42 μs |
| ↳ /C | 243.58x | 265.82x | 249.59x | 243.61x | 17.45x | 159.37x | 11.87x |
| ↳ /JS | — | 1.09x | 1.02x | 1.01x | 0.072x | 0.65x | 0.049x |
| [array/sort-descending-10000](src/core/Test/ArraySortDescending10000/ArraySortDescending10000.purs) | 561.69 μs | 1237.82 μs | 1180.21 μs | 1359.28 μs | 84.63 μs | 118.00 μs | 83.08 μs |
| ↳ /C | 197.40x | 435.02x | 414.77x | 476.94x | 29.74x | 41.47x | 29.20x |
| ↳ /JS | — | 2.20x | 2.10x | 2.42x | 0.15x | 0.21x | 0.15x |
| [array/eq-neq-last-10000](src/core/Test/ArrayEqNeqLast10000/ArrayEqNeqLast10000.purs) | 51.63 μs | 61.32 μs | 61.00 μs | 56.75 μs | 7.77 μs | 42.41 μs | 5.22 μs |
| ↳ /C | 77.00x | 91.45x | 90.97x | 84.70x | 11.58x | 63.26x | 7.79x |
| ↳ /JS | — | 1.19x | 1.18x | 1.10x | 0.15x | 0.82x | 0.10x |
| [array/append-1000](src/core/Test/ArrayAppend1000/ArrayAppend1000.purs) | 30.20 μs | 34.60 μs | 23.20 μs | 49.69 μs | 2.01 μs | 1.96 μs | 2.52 μs |
| ↳ /C | 346.69x | 397.22x | 266.31x | 571.19x | 23.04x | 22.54x | 28.96x |
| ↳ /JS | — | 1.15x | 0.77x | 1.65x | 0.066x | 0.065x | 0.084x |
| [foldable/traverse-maybe-1000](src/core/Test/TraverseMaybe1000/TraverseMaybe1000.purs) | 80.61 μs | 96.61 μs | 105.27 μs | 90.62 μs | 1.17 μs | 53.12 μs | 1.45 μs |
| ↳ /C | 1822.20x | 2183.96x | 2379.60x | 2059.56x | 26.52x | 1200.73x | 32.81x |
| ↳ /JS | — | 1.20x | 1.31x | 1.12x | 0.015x | 0.66x | 0.018x |
| [foldable/traverse-maybe-fail-first-1000](src/core/Test/TraverseMaybeFailFirst1000/TraverseMaybeFailFirst1000.purs) | 68.35 μs | 68.12 μs | 72.93 μs | 65.82 μs | 0.54 μs | 45.30 μs | 1.17 μs |
| ↳ /C | 50737.46x | 50567.66x | 54138.01x | 50629.01x | 400.95x | 33623.61x | 869.36x |
| ↳ /JS | — | 1.00x | 1.07x | 0.96x | 0.0079x | 0.66x | 0.017x |
| [foldable/traverse-maybe-fail-last-1000](src/core/Test/TraverseMaybeFailLast1000/TraverseMaybeFailLast1000.purs) | 68.01 μs | 68.41 μs | 71.25 μs | 65.64 μs | 1.20 μs | 45.42 μs | 1.17 μs |
| ↳ /C | 198.60x | 199.76x | 208.07x | 193.06x | 3.50x | 132.62x | 3.43x |
| ↳ /JS | — | 1.01x | 1.05x | 0.97x | 0.018x | 0.67x | 0.017x |
| [string/cu-length-unicode-1000](src/core/Test/StringCodeUnitsLengthUnicode1000/StringCodeUnitsLengthUnicode1000.purs) | 0.010 μs | 0.0090 μs | 0.0090 μs | 0.0088 μs | 0.0083 μs | 0.021 μs | 0.021 μs |
| ↳ /C | 8.99x | 8.11x | 8.07x | 8.03x | 7.44x | 18.62x | 18.73x |
| ↳ /JS | — | 0.90x | 0.90x | 0.88x | 0.83x | 2.07x | 2.08x |
| [string/cp-length-unicode-1000](src/core/Test/StringCodePointsLengthUnicode1000/StringCodePointsLengthUnicode1000.purs) | 37.44 μs | 38.03 μs | 38.84 μs | 36.85 μs | 3.01 μs | 38.53 μs | 9.02 μs |
| ↳ /C | 30.56x | 31.04x | 31.71x | 29.96x | 2.46x | 31.45x | 7.36x |
| ↳ /JS | — | 1.02x | 1.04x | 0.98x | 0.081x | 1.03x | 0.24x |
| [string/indexOf-hit-10000](src/core/Test/StringIndexOfHit10000/StringIndexOfHit10000.purs) | 0.19 μs | 0.20 μs | 0.20 μs | 0.19 μs | 0.20 μs | 0.21 μs | 0.21 μs |
| ↳ /C | 0.17x | 0.18x | 0.18x | 0.17x | 0.17x | 0.19x | 0.19x |
| ↳ /JS | — | 1.06x | 1.06x | 0.98x | 1.03x | 1.10x | 1.10x |
| [string/indexOf-miss-10000](src/core/Test/StringIndexOfMiss10000/StringIndexOfMiss10000.purs) | 63.80 μs | 72.07 μs | 71.89 μs | 64.52 μs | 70.86 μs | 72.46 μs | 72.73 μs |
| ↳ /C | 50.22x | 56.73x | 56.59x | 50.80x | 55.78x | 57.04x | 57.25x |
| ↳ /JS | — | 1.13x | 1.13x | 1.01x | 1.11x | 1.14x | 1.14x |
| [string/cp-take-unicode-1500](src/core/Test/StringTakeCodePointsUnicode1500/StringTakeCodePointsUnicode1500.purs) | 45.28 μs | 47.84 μs | 50.70 μs | 47.56 μs | 5.29 μs | 43.97 μs | 22.20 μs |
| ↳ /C | 67.62x | 71.44x | 75.72x | 70.99x | 7.90x | 65.67x | 33.16x |
| ↳ /JS | — | 1.06x | 1.12x | 1.05x | 0.12x | 0.97x | 0.49x |
| [string/split-1000](src/core/Test/StringSplit1000/StringSplit1000.purs) | 145.33 μs | 152.63 μs | 152.23 μs | 146.65 μs | 22.99 μs | 143.14 μs | 26.05 μs |
| ↳ /C | 61.12x | 64.19x | 64.02x | 61.62x | 9.67x | 60.20x | 10.96x |
| ↳ /JS | — | 1.05x | 1.05x | 1.01x | 0.16x | 0.98x | 0.18x |
| [string/concat-1000](src/core/Test/StringConcat1000/StringConcat1000.purs) | 47.71 μs | 49.14 μs | 50.99 μs | 51.22 μs | 8.21 μs | 44.25 μs | 12.76 μs |
| ↳ /C | 49.52x | 51.00x | 52.92x | 53.36x | 8.52x | 45.93x | 13.25x |
| ↳ /JS | — | 1.03x | 1.07x | 1.07x | 0.17x | 0.93x | 0.27x |
| [record/set-small-1000](src/core/Test/RecordSetSmall1000/RecordSetSmall1000.purs) | 2.44 μs | 4.64 μs | 4.41 μs | 2.28 μs | 0.28 μs | 4.62 μs | 0.79 μs |
| ↳ /C | 2115.43x | 4024.90x | 3821.96x | 1897.73x | 242.90x | 4009.31x | 684.21x |
| ↳ /JS | — | 1.90x | 1.81x | 0.93x | 0.11x | 1.90x | 0.32x |
| [record/set-medium-1000](src/core/Test/RecordSetMedium1000/RecordSetMedium1000.purs) | 4.55 μs | 9.95 μs | 9.79 μs | 3.63 μs | 0.28 μs | 9.78 μs | 0.79 μs |
| ↳ /C | 3925.98x | 8582.92x | 8451.08x | 3022.67x | 243.51x | 8440.83x | 683.93x |
| ↳ /JS | — | 2.19x | 2.15x | 0.80x | 0.062x | 2.15x | 0.17x |
| [record/set-large-1000](src/core/Test/RecordSetLarge1000/RecordSetLarge1000.purs) | 7.03 μs | 16.34 μs | 15.72 μs | 6.09 μs | 0.28 μs | 15.66 μs | 0.80 μs |
| ↳ /C | 5082.04x | 11809.73x | 11363.41x | 4353.23x | 205.50x | 11318.14x | 575.96x |
| ↳ /JS | — | 2.32x | 2.24x | 0.87x | 0.040x | 2.23x | 0.11x |
| [st/ref-write-10000](src/core/Test/STRefWrite10000/STRefWrite10000.purs) | 463.87 μs | 113.96 μs | 293.55 μs | 555.62 μs | 2.58 μs | 2.58 μs | 2.76 μs |
| ↳ /C | 411880.79x | 101190.26x | 260650.46x | 505106.53x | 2289.14x | 2290.12x | 2446.45x |
| ↳ /JS | — | 0.25x | 0.63x | 1.20x | 0.0056x | 0.0056x | 0.0059x |
| [st/ref-modify-10000](src/core/Test/STRefModify10000/STRefModify10000.purs) | 513.20 μs | 112.43 μs | 288.46 μs | 643.99 μs | 2.63 μs | 34.04 μs | 3.59 μs |
| ↳ /C | 456430.14x | 99991.92x | 256555.05x | 585449.83x | 2341.88x | 30272.74x | 3191.00x |
| ↳ /JS | — | 0.22x | 0.56x | 1.25x | 0.0051x | 0.066x | 0.0070x |
| [effect/ref-write-10000](src/core/Test/EffectRefWrite10000/EffectRefWrite10000.purs) | 155.67 μs | 112.49 μs | 99.66 μs | 345.84 μs | 2.53 μs | 2.63 μs | 2.72 μs |
| ↳ /C | 138936.00x | 100399.36x | 88944.12x | 314396.31x | 2261.69x | 2351.74x | 2428.69x |
| ↳ /JS | — | 0.72x | 0.64x | 2.22x | 0.016x | 0.017x | 0.017x |
| [effect/ref-modify-10000](src/core/Test/EffectRefModify10000/EffectRefModify10000.purs) | 211.84 μs | 121.38 μs | 97.40 μs | 348.14 μs | 2.65 μs | 33.25 μs | 3.48 μs |
| ↳ /C | 189492.19x | 108576.22x | 87125.25x | 316492.64x | 2366.46x | 29738.25x | 3113.05x |
| ↳ /JS | — | 0.57x | 0.46x | 1.64x | 0.012x | 0.16x | 0.016x |
| [Array Indexing](src/core/Test/ArrayIndexing/ArrayIndexing.purs) | 25303.33 μs | 13027.00 μs | 14392.67 μs | 41341.42 μs | 3208.92 μs | 5986.71 μs | 3899.42 μs |
| ↳ /C | 3.84x | 1.98x | 2.18x | 6.27x | 0.49x | 0.91x | 0.59x |
| ↳ /JS | — | 0.51x | 0.57x | 1.63x | 0.13x | 0.24x | 0.15x |
| [JSON to Typed AST](src/core/Test/JsonTypedAst/JsonTypedAst.purs) | 80646.58 μs | 63267.67 μs | 77270.71 μs | 72173.54 μs | 29915.33 μs | 24223.88 μs | 23845.50 μs |
| ↳ /C | 7.64x | 5.99x | 7.32x | 6.83x | 2.83x | 2.29x | 2.26x |
| ↳ /JS | — | 0.78x | 0.96x | 0.89x | 0.37x | 0.30x | 0.30x |
| [JSON Decoding](src/core/Test/JsonDecoding/JsonDecoding.purs) | 9283.94 μs | 6252.79 μs | 8333.00 μs | 8004.21 μs | 2794.83 μs | 2210.58 μs | 1733.83 μs |
| ↳ /C | 14.12x | 9.51x | 12.67x | 12.17x | 4.25x | 3.36x | 2.64x |
| ↳ /JS | — | 0.67x | 0.90x | 0.86x | 0.30x | 0.24x | 0.19x |
| [pure/pattern-match-10000](src/core/Test/PurePatternMatch10000/PurePatternMatch10000.purs) | 124.32 μs | 82.39 μs | 86.03 μs | 126.44 μs | 14.86 μs | 96.53 μs | 10.84 μs |
| ↳ /C | 26.51x | 17.57x | 18.35x | 26.96x | 3.17x | 20.58x | 2.31x |
| ↳ /JS | — | 0.66x | 0.69x | 1.02x | 0.12x | 0.78x | 0.087x |
| [pure/mutual-rec-1000](src/core/Test/PureMutualRec1000/PureMutualRec1000.purs) | 89.97 μs | 79.28 μs | 69.43 μs | 61.83 μs | 69.03 μs | 49.77 μs | 34.77 μs |
| ↳ /C | 2.94x | 2.59x | 2.27x | 2.02x | 2.26x | 1.63x | 1.14x |
| ↳ /JS | — | 0.88x | 0.77x | 0.69x | 0.77x | 0.55x | 0.39x |
| [pure/ackermann-cps-3-3](src/core/Test/PureAckermannCps33/PureAckermannCps33.purs) | 29.39 μs | 36.21 μs | 20.48 μs | 14.87 μs | 24.80 μs | 24.46 μs | 3.18 μs |
| ↳ /C | 26.12x | 32.18x | 18.20x | 13.16x | 22.04x | 21.74x | 2.82x |
| ↳ /JS | — | 1.23x | 0.70x | 0.51x | 0.84x | 0.83x | 0.11x |
| [pure/list-cons-100000](src/core/Test/PureListCons100000/PureListCons100000.purs) | 761.86 μs | 538.41 μs | 479.09 μs | 247.82 μs | 278.34 μs | 288.66 μs | 289.96 μs |
| ↳ /C | 9.64x | 6.81x | 6.06x | 3.14x | 3.52x | 3.65x | 3.67x |
| ↳ /JS | — | 0.71x | 0.63x | 0.33x | 0.37x | 0.38x | 0.38x |
| [array/mapMaybe-10000](src/core/Test/ArrayMapMaybe10000/ArrayMapMaybe10000.purs) | 247.29 μs | 366.79 μs | 358.54 μs | 329.47 μs | 102.71 μs | 133.92 μs | 19.12 μs |
| ↳ /C | 91.96x | 136.40x | 133.33x | 122.48x | 38.19x | 49.80x | 7.11x |
| ↳ /JS | — | 1.48x | 1.45x | 1.33x | 0.42x | 0.54x | 0.077x |
| [array/concat-100x100](src/core/Test/ArrayConcat100x100/ArrayConcat100x100.purs) | 151.01 μs | 334.24 μs | 298.57 μs | 251.10 μs | 10.58 μs | 102.05 μs | 12.97 μs |
| ↳ /C | 119.77x | 265.09x | 236.81x | 199.29x | 8.39x | 80.94x | 10.28x |
| ↳ /JS | — | 2.21x | 1.98x | 1.66x | 0.070x | 0.68x | 0.086x |
| [array/zip-unzip-10000](src/core/Test/ArrayZipUnzip10000/ArrayZipUnzip10000.purs) | 1038.28 μs | 826.92 μs | 1293.05 μs | 1462.15 μs | 75.56 μs | 261.98 μs | 57.44 μs |
| ↳ /C | 200.60x | 159.76x | 249.82x | 282.27x | 14.60x | 50.62x | 11.10x |
| ↳ /JS | — | 0.80x | 1.25x | 1.41x | 0.073x | 0.25x | 0.055x |
| [array/st-push-10000](src/core/Test/ArraySTPush10000/ArraySTPush10000.purs) | 704.91 μs | 453.45 μs | 736.20 μs | 919.88 μs | 21.06 μs | 108.30 μs | 25.84 μs |
| ↳ /C | 157.73x | 101.46x | 164.73x | 205.79x | 4.71x | 24.23x | 5.78x |
| ↳ /JS | — | 0.64x | 1.04x | 1.30x | 0.030x | 0.15x | 0.037x |
| [st/array-peek-poke-10000](src/core/Test/STArrayPeekPoke10000/STArrayPeekPoke10000.purs) | 741.14 μs | 539.19 μs | 822.20 μs | 1104.05 μs | 10.14 μs | 77.70 μs | 12.98 μs |
| ↳ /C | 462.13x | 336.21x | 512.68x | 690.03x | 6.32x | 48.45x | 8.10x |
| ↳ /JS | — | 0.73x | 1.11x | 1.49x | 0.014x | 0.10x | 0.018x |
| [foreign-object/fromFoldable-1000](src/core/Test/ForeignObjectFromFoldable1000/ForeignObjectFromFoldable1000.purs) | 129.13 μs | 119.82 μs | 143.55 μs | 141.95 μs | 77.33 μs | 78.38 μs | 43.25 μs |
| ↳ /C | 30.61x | 28.40x | 34.03x | 33.64x | 18.33x | 18.58x | 10.25x |
| ↳ /JS | — | 0.93x | 1.11x | 1.10x | 0.60x | 0.61x | 0.33x |
| [foreign-object/lookup-loop-1000](src/core/Test/ForeignObjectLookupLoop1000/ForeignObjectLookupLoop1000.purs) | 27.97 μs | 23.15 μs | 29.50 μs | 15.94 μs | 19.67 μs | 28.04 μs | 5.28 μs |
| ↳ /C | 9.62x | 7.96x | 10.14x | 5.48x | 6.76x | 9.65x | 1.82x |
| ↳ /JS | — | 0.83x | 1.05x | 0.57x | 0.70x | 1.00x | 0.19x |
| [foreign-object/union-1000](src/core/Test/ForeignObjectUnion1000/ForeignObjectUnion1000.purs) | 290.60 μs | 380.37 μs | 299.17 μs | 285.19 μs | 163.19 μs | 149.44 μs | 131.21 μs |
| ↳ /C | 25.63x | 33.55x | 26.39x | 25.15x | 14.39x | 13.18x | 11.57x |
| ↳ /JS | — | 1.31x | 1.03x | 0.98x | 0.56x | 0.51x | 0.45x |
| [foreign-object/map-filter-1000](src/core/Test/ForeignObjectMapFilter1000/ForeignObjectMapFilter1000.purs) | 189.01 μs | 202.42 μs | 197.33 μs | 188.98 μs | 111.89 μs | 150.54 μs | 43.39 μs |
| ↳ /C | 46.36x | 49.65x | 48.40x | 46.32x | 27.44x | 36.92x | 10.64x |
| ↳ /JS | — | 1.07x | 1.04x | 1.00x | 0.59x | 0.80x | 0.23x |
| [string/uncons-countPrefix-1k](src/core/Test/StringUnconsCountPrefix1k/StringUnconsCountPrefix1k.purs) | 9.42 μs | 8.47 μs | 8.34 μs | 7.20 μs | 8.04 μs | 4.35 μs | 2.75 μs |
| ↳ /C | 18.89x | 16.99x | 16.72x | 14.39x | 16.12x | 8.72x | 5.52x |
| ↳ /JS | — | 0.90x | 0.89x | 0.76x | 0.85x | 0.46x | 0.29x |
| [string/replace-all-1k](src/core/Test/StringReplaceAll1k/StringReplaceAll1k.purs) | 24.66 μs | 26.65 μs | 28.47 μs | 27.29 μs | 4.65 μs | 7.95 μs | 4.44 μs |
| ↳ /C | 11.52x | 12.45x | 13.30x | 12.75x | 2.17x | 3.71x | 2.08x |
| ↳ /JS | — | 1.08x | 1.15x | 1.11x | 0.19x | 0.32x | 0.18x |
| [string/toLower-1k](src/core/Test/StringToLower1k/StringToLower1k.purs) | 13.51 μs | 14.36 μs | 20.54 μs | 19.65 μs | 1.13 μs | 3.00 μs | 0.90 μs |
| ↳ /C | 285.94x | 303.96x | 434.75x | 418.07x | 23.82x | 63.59x | 19.03x |
| ↳ /JS | — | 1.06x | 1.52x | 1.45x | 0.083x | 0.22x | 0.067x |
| [string/show-escapes-1k](src/core/Test/StringShowEscapes1k/StringShowEscapes1k.purs) | 26.37 μs | 28.49 μs | 30.00 μs | 28.54 μs | 7.75 μs | 4.88 μs | 2.26 μs |
| ↳ /C | 48.70x | 52.61x | 55.41x | 52.85x | 14.31x | 9.01x | 4.17x |
| ↳ /JS | — | 1.08x | 1.14x | 1.08x | 0.29x | 0.19x | 0.086x |
| [string/regex-tokenize-1k](src/core/Test/StringRegexTokenize1k/StringRegexTokenize1k.purs) | 24.76 μs | 23.20 μs | 26.83 μs | 26.43 μs | 20.21 μs | 17.03 μs | 14.43 μs |
| ↳ /C | 0.25x | 0.23x | 0.27x | 0.27x | 0.20x | 0.17x | 0.15x |
| ↳ /JS | — | 0.94x | 1.08x | 1.07x | 0.82x | 0.69x | 0.58x |
| [foldable/traverse-effect-1000](src/core/Test/FoldableTraverseEffect1000/FoldableTraverseEffect1000.purs) | 174.12 μs | 115.39 μs | 234.02 μs | 241.98 μs | 4.16 μs | 9.77 μs | 1.48 μs |
| ↳ /C | 604.73x | 400.75x | 812.75x | 834.42x | 14.44x | 33.93x | 5.13x |
| ↳ /JS | — | 0.66x | 1.34x | 1.39x | 0.024x | 0.056x | 0.0085x |
| [foldable/foldMap-string-100](src/core/Test/FoldableFoldMapString100/FoldableFoldMapString100.purs) | 6.98 μs | 6.65 μs | 7.43 μs | 6.22 μs | 1.70 μs | 2.69 μs | 1.32 μs |
| ↳ /C | 2.52x | 2.40x | 2.68x | 2.24x | 0.61x | 0.97x | 0.48x |
| ↳ /JS | — | 0.95x | 1.06x | 0.89x | 0.24x | 0.39x | 0.19x |
| [unfoldable/unfoldr-range-10000](src/core/Test/UnfoldableUnfoldrRange10000/UnfoldableUnfoldrRange10000.purs) | 291.97 μs | 417.35 μs | 405.88 μs | 381.67 μs | 106.31 μs | 87.35 μs | 23.20 μs |
| ↳ /C | 246.73x | 352.68x | 342.99x | 323.45x | 89.84x | 73.82x | 19.60x |
| ↳ /JS | — | 1.43x | 1.39x | 1.31x | 0.36x | 0.30x | 0.079x |
| [exceptions/try-loop-100](src/core/Test/ExceptionsTryLoop100/ExceptionsTryLoop100.purs) | 6.38 μs | 2.71 μs | 2.99 μs | 3.61 μs | 1.55 μs | 0.37 μs | 0.053 μs |
| ↳ /C | 0.65x | 0.28x | 0.30x | 0.37x | 0.16x | 0.038x | 0.0054x |
| ↳ /JS | — | 0.42x | 0.47x | 0.57x | 0.24x | 0.058x | 0.0083x |
| [exceptions/throw-catch-loop-100](src/core/Test/ExceptionsThrowCatchLoop100/ExceptionsThrowCatchLoop100.purs) | 329.75 μs | 346.63 μs | 359.82 μs | 318.40 μs | 293.86 μs | 344.15 μs | 343.53 μs |
| ↳ /C | 10.43x | 10.96x | 11.38x | 10.07x | 9.29x | 10.89x | 10.87x |
| ↳ /JS | — | 1.05x | 1.09x | 0.97x | 0.89x | 1.04x | 1.04x |
| [int/fromString-loop-1000](src/core/Test/IntFromStringLoop1000/IntFromStringLoop1000.purs) | 29.55 μs | 24.51 μs | 29.66 μs | 23.67 μs | 16.89 μs | 20.08 μs | 5.66 μs |
| ↳ /C | 3.88x | 3.22x | 3.89x | 3.11x | 2.22x | 2.64x | 0.74x |
| ↳ /JS | — | 0.83x | 1.00x | 0.80x | 0.57x | 0.68x | 0.19x |
| [number/math-chain-10000](src/core/Test/NumberMathChain10000/NumberMathChain10000.purs) | 146.29 μs | 144.59 μs | 143.85 μs | 108.01 μs | 111.12 μs | 117.49 μs | 112.58 μs |
| ↳ /C | 4.27x | 4.22x | 4.20x | 3.15x | 3.24x | 3.43x | 3.29x |
| ↳ /JS | — | 0.99x | 0.98x | 0.74x | 0.76x | 0.80x | 0.77x |
| [record/merge-show-1000](src/core/Test/RecordMergeShow1000/RecordMergeShow1000.purs) | 308.48 μs | 146.44 μs | 400.26 μs | 301.82 μs | 78.46 μs | 115.05 μs | 6.69 μs |
| ↳ /C | 2.63x | 1.25x | 3.41x | 2.58x | 0.67x | 0.98x | 0.057x |
| ↳ /JS | — | 0.47x | 1.30x | 0.98x | 0.25x | 0.37x | 0.022x |
| [map/ordered-ops-1000](src/core/Test/MapOrderedOps1000/MapOrderedOps1000.purs) | 362.73 μs | 400.87 μs | 498.02 μs | 233.71 μs | 133.44 μs | 125.08 μs | 18.46 μs |
| ↳ /C | 10.74x | 11.87x | 14.75x | 6.92x | 3.95x | 3.70x | 0.55x |
| ↳ /JS | — | 1.11x | 1.37x | 0.64x | 0.37x | 0.34x | 0.051x |
| [ast/rewrite-10000](src/core/Test/AstRewrite10000/AstRewrite10000.purs) | 180.96 μs | 112.45 μs | 76.54 μs | 156.21 μs | 89.87 μs | 81.75 μs | 158.96 μs |
| ↳ /C | 6.61x | 4.11x | 2.80x | 5.71x | 3.28x | 2.99x | 5.81x |
| ↳ /JS | — | 0.62x | 0.42x | 0.86x | 0.50x | 0.45x | 0.88x |
| [enum/enumFromTo-10000](src/core/Test/EnumFromTo10000/EnumFromTo10000.purs) | 619.27 μs | 461.78 μs | 698.80 μs | 600.95 μs | 80.73 μs | 64.82 μs | 22.72 μs |
| ↳ /C | 521.73x | 389.05x | 588.74x | 505.00x | 68.01x | 54.61x | 19.14x |
| ↳ /JS | — | 0.75x | 1.13x | 0.97x | 0.13x | 0.10x | 0.037x |
| [functions/curried-5-loop-10000](src/core/Test/FunctionsCurried5Loop10000/FunctionsCurried5Loop10000.purs) | 152.80 μs | 228.76 μs | 87.23 μs | 84.27 μs | 126.58 μs | 160.53 μs | 49.89 μs |
| ↳ /C | 4.03x | 6.03x | 2.30x | 2.22x | 3.34x | 4.23x | 1.32x |
| ↳ /JS | — | 1.50x | 0.57x | 0.55x | 0.83x | 1.05x | 0.33x |
| [functions/uncurried-fn5-loop-10000](src/core/Test/FunctionsUncurriedFn5Loop10000/FunctionsUncurriedFn5Loop10000.purs) | 81.11 μs | 108.58 μs | 86.14 μs | 71.38 μs | 75.22 μs | 72.22 μs | 49.74 μs |
| ↳ /C | 2.13x | 2.85x | 2.26x | 1.88x | 1.98x | 1.90x | 1.31x |
| ↳ /JS | — | 1.34x | 1.06x | 0.88x | 0.93x | 0.89x | 0.61x |
| [number/fromString-loop-1000](src/core/Test/NumberFromStringLoop1000/NumberFromStringLoop1000.purs) | 35.50 μs | 30.49 μs | 36.00 μs | 30.02 μs | 19.94 μs | 29.91 μs | 23.74 μs |
| ↳ /C | 2.93x | 2.52x | 2.97x | 2.48x | 1.65x | 2.47x | 1.96x |
| ↳ /JS | — | 0.86x | 1.01x | 0.85x | 0.56x | 0.84x | 0.67x |
| [number/show-loop-1000](src/core/Test/NumberShowLoop1000/NumberShowLoop1000.purs) | 67.76 μs | 70.66 μs | 69.80 μs | 69.05 μs | 41.15 μs | 49.50 μs | 44.25 μs |
| ↳ /C | 0.84x | 0.88x | 0.87x | 0.85x | 0.51x | 0.61x | 0.55x |
| ↳ /JS | — | 1.04x | 1.03x | 1.02x | 0.61x | 0.73x | 0.65x |
| [foldable/find-last-10000](src/core/Test/FoldableFindLast10000/FoldableFindLast10000.purs) | 227.00 μs | 213.74 μs | 202.34 μs | 211.68 μs | 15.74 μs | 80.64 μs | 9.37 μs |
| ↳ /C | 50.72x | 47.76x | 45.21x | 47.25x | 3.52x | 18.02x | 2.09x |
| ↳ /JS | — | 0.94x | 0.89x | 0.93x | 0.069x | 0.36x | 0.041x |
| [foldable/traverseWithIndex-10000](src/core/Test/FoldableTraverseWithIndex10000/FoldableTraverseWithIndex10000.purs) | 1087.21 μs | 1132.16 μs | 1121.66 μs | 1069.43 μs | 26.36 μs | 71.08 μs | 17.81 μs |
| ↳ /C | 186.14x | 193.84x | 192.04x | 183.12x | 4.51x | 12.17x | 3.05x |
| ↳ /JS | — | 1.04x | 1.03x | 0.98x | 0.024x | 0.065x | 0.016x |
| [array/nub-1000](src/core/Test/ArrayNub1000/ArrayNub1000.purs) | 260.27 μs | 203.63 μs | 260.19 μs | 278.73 μs | 85.47 μs | 80.46 μs | 5.99 μs |
| ↳ /C | 611.97x | 478.80x | 611.77x | 648.20x | 200.97x | 189.18x | 14.07x |
| ↳ /JS | — | 0.78x | 1.00x | 1.07x | 0.33x | 0.31x | 0.023x |
| [string/sort-100](src/core/Test/StringSort100/StringSort100.purs) | 15.03 μs | 14.36 μs | 14.23 μs | 14.88 μs | 6.56 μs | 4.75 μs | 4.64 μs |
| ↳ /C | 7.99x | 7.63x | 7.57x | 7.91x | 3.49x | 2.52x | 2.47x |
| ↳ /JS | — | 0.96x | 0.95x | 0.99x | 0.44x | 0.32x | 0.31x |
| [string/fromCodePointArray-1k](src/core/Test/StringFromCodePointArray1k/StringFromCodePointArray1k.purs) | 36.25 μs | 33.59 μs | 36.87 μs | 38.20 μs | 5.73 μs | 10.09 μs | 6.00 μs |
| ↳ /C | 39.19x | 36.32x | 39.86x | 41.53x | 6.20x | 10.91x | 6.48x |
| ↳ /JS | — | 0.93x | 1.02x | 1.05x | 0.16x | 0.28x | 0.17x |
| [lazy/chain-100](src/core/Test/LazyChain100/LazyChain100.purs) | 112.80 μs | 110.39 μs | 117.28 μs | 93.03 μs | 99.10 μs | 126.57 μs | 9.82 μs |
| ↳ /C | 12.04x | 11.78x | 12.52x | 9.93x | 10.58x | 13.51x | 1.05x |
| ↳ /JS | — | 0.98x | 1.04x | 0.82x | 0.88x | 1.12x | 0.087x |
| [either/traverse-either-1000](src/core/Test/EitherTraverse1000/EitherTraverse1000.purs) | 157.59 μs | 149.21 μs | 144.35 μs | 143.93 μs | 10.73 μs | 7.87 μs | 4.49 μs |
| ↳ /C | 49.96x | 47.30x | 45.76x | 45.69x | 3.40x | 2.49x | 1.42x |
| ↳ /JS | — | 0.95x | 0.92x | 0.91x | 0.068x | 0.050x | 0.028x |
| [tailrec/tailRecM-either-10000](src/core/Test/TailRecMEither10000/TailRecMEither10000.purs) | 118.30 μs | 112.50 μs | 103.13 μs | 95.50 μs | 69.60 μs | 73.17 μs | 40.89 μs |
| ↳ /C | 3.68x | 3.50x | 3.21x | 2.97x | 2.17x | 2.28x | 1.27x |
| ↳ /JS | — | 0.95x | 0.87x | 0.81x | 0.59x | 0.62x | 0.35x |
| [tailrec/tailRecM-effect-10000](src/core/Test/TailRecMEffect10000/TailRecMEffect10000.purs) | 613.78 μs | 118.72 μs | 102.40 μs | 1102.54 μs | 68.62 μs | 50.77 μs | 43.56 μs |
| ↳ /C | 19.69x | 3.81x | 3.29x | 35.37x | 2.20x | 1.63x | 1.40x |
| ↳ /JS | — | 0.19x | 0.17x | 1.80x | 0.11x | 0.083x | 0.071x |
| [list/sort-groupby-2000](src/core/Test/ListSortGroupBy2000/ListSortGroupBy2000.purs) | 524.98 μs | 378.95 μs | 430.94 μs | 436.33 μs | 194.69 μs | 134.32 μs | 12.50 μs |
| ↳ /C | 22.69x | 16.38x | 18.63x | 18.86x | 8.41x | 5.81x | 0.54x |
| ↳ /JS | — | 0.72x | 0.82x | 0.83x | 0.37x | 0.26x | 0.024x |
| [array/sortWith-records-2000](src/core/Test/ArraySortWithRecords2000/ArraySortWithRecords2000.purs) | 503.84 μs | 489.71 μs | 480.27 μs | 520.10 μs | 158.66 μs | 151.82 μs | 133.92 μs |
| ↳ /C | 11.43x | 11.11x | 10.90x | 11.80x | 3.60x | 3.44x | 3.04x |
| ↳ /JS | — | 0.97x | 0.95x | 1.03x | 0.31x | 0.30x | 0.27x |
| [array/partition-span-5000](src/core/Test/ArrayPartitionSpan5000/ArrayPartitionSpan5000.purs) | 80.04 μs | 83.06 μs | 61.68 μs | 38.95 μs | 28.01 μs | 31.14 μs | 5.66 μs |
| ↳ /C | 4.97x | 5.16x | 3.83x | 2.42x | 1.74x | 1.93x | 0.35x |
| ↳ /JS | — | 1.04x | 0.77x | 0.49x | 0.35x | 0.39x | 0.071x |
| [array/st-splice-sort-5000](src/core/Test/ArraySTSpliceSort5000/ArraySTSpliceSort5000.purs) | 539.96 μs | 485.57 μs | 471.35 μs | 445.70 μs | 272.58 μs | 365.07 μs | 363.19 μs |
| ↳ /C | 4.31x | 3.88x | 3.76x | 3.56x | 2.18x | 2.91x | 2.90x |
| ↳ /JS | — | 0.90x | 0.87x | 0.83x | 0.50x | 0.68x | 0.67x |
| [typeclass/generic-eq-ord-show-2000](src/core/Test/TypeclassGeneric2000/TypeclassGeneric2000.purs) | 318.20 μs | 202.82 μs | 218.51 μs | 585.95 μs | 45.23 μs | 20.49 μs | 7.87 μs |
| ↳ /C | 16.41x | 10.46x | 11.27x | 30.22x | 2.33x | 1.06x | 0.41x |
| ↳ /JS | — | 0.64x | 0.69x | 1.84x | 0.14x | 0.064x | 0.025x |
| [typeclass/polymorphic-dispatch-10000](src/core/Test/TypeclassPolyDispatch10000/TypeclassPolyDispatch10000.purs) | 337.90 μs | 328.30 μs | 359.26 μs | 321.19 μs | 50.20 μs | 124.47 μs | 8.56 μs |
| ↳ /C | 49.25x | 47.85x | 52.36x | 46.82x | 7.32x | 18.14x | 1.25x |
| ↳ /JS | — | 0.97x | 1.06x | 0.95x | 0.15x | 0.37x | 0.025x |
| [record/builder-rowops-1000](src/core/Test/RecordBuilderRowOps1000/RecordBuilderRowOps1000.purs) | 449.40 μs | 361.31 μs | 557.68 μs | 449.60 μs | 6.68 μs | 177.84 μs | 3.84 μs |
| ↳ /C | 169.90x | 136.60x | 210.84x | 169.66x | 2.53x | 67.24x | 1.45x |
| ↳ /JS | — | 0.80x | 1.24x | 1.00x | 0.015x | 0.40x | 0.0085x |
| [int/bits-hash-10000](src/core/Test/IntBitsHash10000/IntBitsHash10000.purs) | 102.64 μs | 97.10 μs | 92.99 μs | 92.68 μs | 64.29 μs | 85.45 μs | 65.11 μs |
| ↳ /C | 0.95x | 0.90x | 0.86x | 0.85x | 0.60x | 0.79x | 0.60x |
| ↳ /JS | — | 0.95x | 0.91x | 0.90x | 0.63x | 0.83x | 0.63x |
| [foldable/foldM-effect-5000](src/core/Test/FoldableFoldMEffect5000/FoldableFoldMEffect5000.purs) | 496.20 μs | 269.35 μs | 291.27 μs | 575.80 μs | 87.57 μs | 36.49 μs | 33.92 μs |
| ↳ /C | 17.90x | 9.72x | 10.51x | 20.76x | 3.16x | 1.32x | 1.22x |
| ↳ /JS | — | 0.54x | 0.59x | 1.16x | 0.18x | 0.074x | 0.068x |
| [closures/compose-chain-5000](src/core/Test/ClosuresComposeChain5000/ClosuresComposeChain5000.purs) | 66.40 μs | 64.26 μs | 71.30 μs | 53.05 μs | 46.92 μs | 69.34 μs | 7.88 μs |
| ↳ /C | 9.99x | 9.67x | 10.73x | 7.98x | 7.06x | 10.43x | 1.19x |
| ↳ /JS | — | 0.97x | 1.07x | 0.80x | 0.71x | 1.04x | 0.12x |
| [transformers/state-except-eval-1000](src/core/Test/TransformersStateExceptEval1000/TransformersStateExceptEval1000.purs) | 165.33 μs | 158.14 μs | 218.74 μs | 183.02 μs | 8.15 μs | 5.96 μs | 2.74 μs |
| ↳ /C | 74.29x | 71.06x | 98.29x | 82.07x | 3.66x | 2.68x | 1.23x |
| ↳ /JS | — | 0.96x | 1.32x | 1.11x | 0.049x | 0.036x | 0.017x |
| [transformers/reader-state-effect-1000](src/core/Test/TransformersReaderStateEffect1000/TransformersReaderStateEffect1000.purs) | 325.73 μs | 352.82 μs | 394.28 μs | 340.06 μs | 7.75 μs | 1.54 μs | 1.53 μs |
| ↳ /C | 298.83x | 323.68x | 361.72x | 311.98x | 7.11x | 1.41x | 1.41x |
| ↳ /JS | — | 1.08x | 1.21x | 1.04x | 0.024x | 0.0047x | 0.0047x |
| [transformers/writer-tell-1000](src/core/Test/TransformersWriterTell1000/TransformersWriterTell1000.purs) | 60.86 μs | 86.74 μs | 64.29 μs | 57.79 μs | 20.35 μs | 11.57 μs | 10.05 μs |
| ↳ /C | 15.00x | 21.38x | 15.85x | 14.23x | 5.02x | 2.85x | 2.48x |
| ↳ /JS | — | 1.43x | 1.06x | 0.95x | 0.33x | 0.19x | 0.17x |
| [map/string-keys-1000](src/core/Test/MapStringKeys1000/MapStringKeys1000.purs) | 499.69 μs | 387.55 μs | 524.29 μs | 314.48 μs | 206.71 μs | 85.16 μs | 33.74 μs |
| ↳ /C | 32.12x | 24.91x | 33.70x | 20.21x | 13.29x | 5.47x | 2.17x |
| ↳ /JS | — | 0.78x | 1.05x | 0.63x | 0.41x | 0.17x | 0.068x |
| [map/composite-key-1000](src/core/Test/MapCompositeKey1000/MapCompositeKey1000.purs) | 804.10 μs | 636.60 μs | 977.82 μs | 598.14 μs | 241.94 μs | 117.10 μs | 53.09 μs |
| ↳ /C | 57.90x | 45.84x | 70.41x | 43.06x | 17.42x | 8.43x | 3.82x |
| ↳ /JS | — | 0.79x | 1.22x | 0.74x | 0.30x | 0.15x | 0.066x |
| [set/ops-1000](src/core/Test/SetOps1000/SetOps1000.purs) | 857.80 μs | 727.64 μs | 829.38 μs | 521.07 μs | 274.25 μs | 54.25 μs | 5.34 μs |
| ↳ /C | 114.30x | 96.96x | 110.51x | 69.48x | 36.54x | 7.23x | 0.71x |
| ↳ /JS | — | 0.85x | 0.97x | 0.61x | 0.32x | 0.063x | 0.0062x |
| [parser/combinator-expr-100](src/core/Test/ParserCombinatorExpr100/ParserCombinatorExpr100.purs) | 603.61 μs | 242.28 μs | 706.64 μs | 494.35 μs | 63.85 μs | 20.30 μs | 10.95 μs |
| ↳ /C | 245.28x | 98.45x | 287.15x | 200.95x | 25.95x | 8.25x | 4.45x |
| ↳ /JS | — | 0.40x | 1.17x | 0.82x | 0.11x | 0.034x | 0.018x |
| [graph/bfs-topo-500](src/core/Test/GraphBfsTopo500/GraphBfsTopo500.purs) | 335.17 μs | 298.17 μs | 353.71 μs | 183.38 μs | 76.94 μs | 18.40 μs | 2.27 μs |
| ↳ /C | 203.69x | 181.20x | 214.96x | 111.14x | 46.76x | 11.19x | 1.38x |
| ↳ /JS | — | 0.89x | 1.06x | 0.55x | 0.23x | 0.055x | 0.0068x |
| [list/pipeline-10000](src/core/Test/ListPipeline10000/ListPipeline10000.purs) | 290.75 μs | 198.54 μs | 216.02 μs | 205.31 μs | 103.71 μs | 65.53 μs | 21.49 μs |
| ↳ /C | 20.40x | 13.93x | 15.16x | 14.41x | 7.28x | 4.60x | 1.51x |
| ↳ /JS | — | 0.68x | 0.74x | 0.71x | 0.36x | 0.23x | 0.074x |
| [string/char-enum-fold-2000](src/core/Test/StringCharEnumFold2000/StringCharEnumFold2000.purs) | 75.68 μs | 51.62 μs | 65.20 μs | 54.51 μs | 39.74 μs | 55.19 μs | 12.80 μs |
| ↳ /C | 12.06x | 8.23x | 10.39x | 8.68x | 6.33x | 8.80x | 2.04x |
| ↳ /JS | — | 0.68x | 0.86x | 0.72x | 0.53x | 0.73x | 0.17x |
| [string/regex-replace-fn-500](src/core/Test/StringRegexReplaceFn500/StringRegexReplaceFn500.purs) | 302.78 μs | 256.14 μs | 324.84 μs | 266.80 μs | 243.77 μs | 212.37 μs | 138.56 μs |
| ↳ /C | 0.53x | 0.45x | 0.57x | 0.47x | 0.43x | 0.37x | 0.24x |
| ↳ /JS | — | 0.85x | 1.07x | 0.88x | 0.81x | 0.70x | 0.46x |
| [map/union-with-asymmetric-2000](src/core/Test/MapUnionWithAsymmetric2000/MapUnionWithAsymmetric2000.purs) | 1662.02 μs | 1696.30 μs | 2011.62 μs | 1498.45 μs | 783.52 μs | 87.72 μs | 89.35 μs |
| ↳ /C | 100.32x | 102.39x | 121.42x | 90.43x | 47.29x | 5.29x | 5.39x |
| ↳ /JS | — | 1.02x | 1.21x | 0.90x | 0.47x | 0.053x | 0.054x |
| [ast/traverse-state-2000](src/core/Test/AstTraverseState2000/AstTraverseState2000.purs) | 317.38 μs | 377.08 μs | 586.69 μs | 555.36 μs | 129.59 μs | 47.39 μs | 30.27 μs |
| ↳ /C | 21.54x | 25.59x | 39.82x | 37.70x | 8.80x | 3.22x | 2.05x |
| ↳ /JS | — | 1.19x | 1.85x | 1.75x | 0.41x | 0.15x | 0.095x |
| [list/sort-guard-struct-1000](src/core/Test/ListSortGuardStruct1000/ListSortGuardStruct1000.purs) | 876.41 μs | 712.14 μs | 921.38 μs | 467.35 μs | 213.31 μs | 21.98 μs | 16.38 μs |
| ↳ /C | 170.60x | 138.62x | 179.35x | 90.92x | 41.52x | 4.28x | 3.19x |
| ↳ /JS | — | 0.81x | 1.05x | 0.53x | 0.24x | 0.025x | 0.019x |
| [perceus/rbtree-ck-2000](src/core/Test/PerceusRBTreeCk2000/PerceusRBTreeCk2000.purs) | 877.12 μs | 677.46 μs | 756.90 μs | 318.39 μs | 220.69 μs | 404.18 μs | 315.55 μs |
| ↳ /C | 11.64x | 8.99x | 10.04x | 4.22x | 2.93x | 5.36x | 4.19x |
| ↳ /JS | — | 0.77x | 0.86x | 0.36x | 0.25x | 0.46x | 0.36x |
| [perceus/deriv-6](src/core/Test/PerceusDeriv6/PerceusDeriv6.purs) | 501.17 μs | 306.91 μs | 258.92 μs | 392.24 μs | 175.45 μs | 182.01 μs | 245.74 μs |
| ↳ /C | 7.97x | 4.88x | 4.12x | 6.24x | 2.79x | 2.89x | 3.91x |
| ↳ /JS | — | 0.61x | 0.52x | 0.78x | 0.35x | 0.36x | 0.49x |
| [perceus/cfold-12](src/core/Test/PerceusCFold12/PerceusCFold12.purs) | 525.79 μs | 484.22 μs | 469.73 μs | 389.86 μs | 296.58 μs | 330.48 μs | 255.72 μs |
| ↳ /C | 3.11x | 2.86x | 2.78x | 2.30x | 1.75x | 1.95x | 1.51x |
| ↳ /JS | — | 0.92x | 0.89x | 0.74x | 0.56x | 0.63x | 0.49x |
| [perceus/nqueens-9](src/core/Test/PerceusNQueens9/PerceusNQueens9.purs) | 2205.83 μs | 2089.39 μs | 1804.66 μs | 270.82 μs | 610.21 μs | 833.52 μs | 499.82 μs |
| ↳ /C | 6.67x | 6.32x | 5.46x | 0.82x | 1.85x | 2.52x | 1.51x |
| ↳ /JS | — | 0.95x | 0.82x | 0.12x | 0.28x | 0.38x | 0.23x |
| [perceus/quicksort-st-4000](src/core/Test/PerceusQuicksortST4000/PerceusQuicksortST4000.purs) | 9204.96 μs | 3106.39 μs | 8268.56 μs | 10488.54 μs | 213.51 μs | 354.89 μs | 87.30 μs |
| ↳ /C | 130.44x | 44.02x | 117.17x | 148.63x | 3.03x | 5.03x | 1.24x |
| ↳ /JS | — | 0.34x | 0.90x | 1.14x | 0.023x | 0.039x | 0.0095x |
| [vm/stack-machine-5000](src/core/Test/VmStackMachine5000/VmStackMachine5000.purs) | 954.27 μs | 280.32 μs | 854.88 μs | 1147.45 μs | 21.25 μs | 154.71 μs | 11.29 μs |
| ↳ /C | 167.67x | 49.25x | 150.21x | 201.66x | 3.73x | 27.18x | 1.98x |
| ↳ /JS | — | 0.29x | 0.90x | 1.20x | 0.022x | 0.16x | 0.012x |
| [vm/brainfuck-interp](src/core/Test/VmBrainfuckInterp/VmBrainfuckInterp.purs) | 2922.11 μs | 834.42 μs | 2254.95 μs | 3139.58 μs | 61.58 μs | 341.12 μs | 38.99 μs |
| ↳ /C | 79.01x | 22.56x | 60.97x | 84.90x | 1.67x | 9.22x | 1.05x |
| ↳ /JS | — | 0.29x | 0.77x | 1.07x | 0.021x | 0.12x | 0.013x |
| [dsl/expr-eval-500](src/core/Test/DslExprEval500/DslExprEval500.purs) | 1484.86 μs | 1414.66 μs | 1167.27 μs | 1217.70 μs | 327.70 μs | 447.29 μs | 169.92 μs |
| ↳ /C | 30.96x | 29.50x | 24.34x | 25.40x | 6.83x | 9.33x | 3.54x |
| ↳ /JS | — | 0.95x | 0.79x | 0.82x | 0.22x | 0.30x | 0.11x |
| [dsl/regex-deriv-500](src/core/Test/DslRegexDeriv500/DslRegexDeriv500.purs) | 1550.20 μs | 962.12 μs | 1013.53 μs | 828.83 μs | 305.91 μs | 590.02 μs | 469.19 μs |
| ↳ /C | 12.66x | 7.86x | 8.28x | 6.77x | 2.50x | 4.82x | 3.83x |
| ↳ /JS | — | 0.62x | 0.65x | 0.53x | 0.20x | 0.38x | 0.30x |
| [dsl/free-run-2000](src/core/Test/DslFreeRun2000/DslFreeRun2000.purs) | 201.90 μs | 103.46 μs | 87.73 μs | 112.39 μs | 80.58 μs | 90.37 μs | 7.29 μs |
| ↳ /C | 37.38x | 19.15x | 16.24x | 20.81x | 14.92x | 16.73x | 1.35x |
| ↳ /JS | — | 0.51x | 0.43x | 0.56x | 0.40x | 0.45x | 0.036x |
| [dp/edit-distance-80](src/core/Test/DpEditDistance80/DpEditDistance80.purs) | 3560.36 μs | 1404.01 μs | 3527.79 μs | 2869.05 μs | 96.87 μs | 3433.16 μs | 22.35 μs |
| ↳ /C | 317.69x | 125.28x | 314.78x | 255.94x | 8.64x | 306.34x | 1.99x |
| ↳ /JS | — | 0.39x | 0.99x | 0.81x | 0.027x | 0.96x | 0.0063x |
| [dp/matrix-chain-40](src/core/Test/DpMatrixChain40/DpMatrixChain40.purs) | 1714.62 μs | 634.01 μs | 1789.72 μs | 1038.11 μs | 53.40 μs | 633.22 μs | 19.15 μs |
| ↳ /C | 448.76x | 165.94x | 468.42x | 271.76x | 13.98x | 165.73x | 5.01x |
| ↳ /JS | — | 0.37x | 1.04x | 0.61x | 0.031x | 0.37x | 0.011x |
| [dp/wildcard-match-100](src/core/Test/DpWildcardMatch100/DpWildcardMatch100.purs) | 5037.71 μs | 2431.76 μs | 5808.58 μs | 4977.73 μs | 275.05 μs | 11783.25 μs | 75.47 μs |
| ↳ /C | 125.67x | 60.66x | 144.90x | 124.16x | 6.86x | 293.94x | 1.88x |
| ↳ /JS | — | 0.48x | 1.15x | 0.99x | 0.055x | 2.34x | 0.015x |
| [sim/game-of-life-32](src/core/Test/SimGameOfLife32/SimGameOfLife32.purs) | 10743.79 μs | 3996.26 μs | 10019.83 μs | 8243.62 μs | 241.96 μs | 232.69 μs | 52.76 μs |
| ↳ /C | 406.44x | 151.18x | 379.05x | 311.90x | 9.15x | 8.80x | 2.00x |
| ↳ /JS | — | 0.37x | 0.93x | 0.77x | 0.023x | 0.022x | 0.0049x |
| [game/sudoku-solver](src/core/Test/GameSudokuSolver/GameSudokuSolver.purs) | 5154.54 μs | 3095.08 μs | 5106.25 μs | 5637.81 μs | 459.79 μs | 618.33 μs | 103.58 μs |
| ↳ /C | 136.05x | 81.69x | 134.78x | 148.79x | 12.14x | 16.32x | 2.73x |
| ↳ /JS | — | 0.60x | 0.99x | 1.09x | 0.089x | 0.12x | 0.020x |
| [graph/grid-dijkstra-24](src/core/Test/GraphGridDijkstra24/GraphGridDijkstra24.purs) | 1105.29 μs | 407.00 μs | 1248.34 μs | 1248.90 μs | 41.19 μs | 102.98 μs | 11.84 μs |
| ↳ /C | 191.91x | 70.67x | 216.75x | 216.82x | 7.15x | 17.88x | 2.06x |
| ↳ /JS | — | 0.37x | 1.13x | 1.13x | 0.037x | 0.093x | 0.011x |
| [graph/kruskal-uf-1000](src/core/Test/GraphKruskalUf1000/GraphKruskalUf1000.purs) | 1270.10 μs | 815.43 μs | 1227.02 μs | 1480.74 μs | 307.40 μs | 621.71 μs | 29.26 μs |
| ↳ /C | 23.58x | 15.14x | 22.78x | 27.49x | 5.71x | 11.54x | 0.54x |
| ↳ /JS | — | 0.64x | 0.97x | 1.17x | 0.24x | 0.49x | 0.023x |
| [graph/huffman-tree-1000](src/core/Test/GraphHuffmanTree1000/GraphHuffmanTree1000.purs) | 386.54 μs | 202.43 μs | 476.39 μs | 488.73 μs | 51.89 μs | 78.80 μs | 8.56 μs |
| ↳ /C | 91.72x | 48.03x | 113.04x | 116.09x | 12.31x | 18.70x | 2.03x |
| ↳ /JS | — | 0.52x | 1.23x | 1.26x | 0.13x | 0.20x | 0.022x |
| [graph/word-ladder-bfs](src/core/Test/GraphWordLadderBfs/GraphWordLadderBfs.purs) | 704.49 μs | 604.88 μs | 681.15 μs | 520.31 μs | 320.84 μs | 209.63 μs | 10.28 μs |
| ↳ /C | 188.81x | 162.11x | 182.56x | 139.49x | 85.99x | 56.18x | 2.76x |
| ↳ /JS | — | 0.86x | 0.97x | 0.74x | 0.46x | 0.30x | 0.015x |
| [geom/rect-sweep-500](src/core/Test/GeomRectSweep500/GeomRectSweep500.purs) | 3103.27 μs | 1837.62 μs | 3467.56 μs | 3640.92 μs | 146.80 μs | 197.45 μs | 50.65 μs |
| ↳ /C | 153.46x | 90.87x | 171.47x | 180.07x | 7.26x | 9.76x | 2.50x |
| ↳ /JS | — | 0.59x | 1.12x | 1.17x | 0.047x | 0.064x | 0.016x |
| [cache/lru-2000](src/core/Test/CacheLru2000/CacheLru2000.purs) | 541.86 μs | 421.90 μs | 552.86 μs | 243.75 μs | 147.13 μs | 105.38 μs | 6.05 μs |
| ↳ /C | 136.01x | 105.90x | 138.77x | 61.24x | 36.93x | 26.45x | 1.52x |
| ↳ /JS | — | 0.78x | 1.02x | 0.45x | 0.27x | 0.19x | 0.011x |
| [cache/lfu-2000](src/core/Test/CacheLfu2000/CacheLfu2000.purs) | 600.68 μs | 507.49 μs | 640.23 μs | 359.82 μs | 152.78 μs | 119.32 μs | 20.27 μs |
| ↳ /C | 66.98x | 56.59x | 71.39x | 40.11x | 17.04x | 13.31x | 2.26x |
| ↳ /JS | — | 0.84x | 1.07x | 0.60x | 0.25x | 0.20x | 0.034x |
| [trie/prefix-scores-1000](src/core/Test/TriePrefixScores1000/TriePrefixScores1000.purs) | 1623.12 μs | 769.42 μs | 1552.90 μs | 1444.29 μs | 170.53 μs | 152.12 μs | 32.56 μs |
| ↳ /C | 230.78x | 109.40x | 220.80x | 205.45x | 24.25x | 21.63x | 4.63x |
| ↳ /JS | — | 0.47x | 0.96x | 0.89x | 0.11x | 0.094x | 0.020x |
| [bits/bloom-filter-5000](src/core/Test/BitsBloomFilter5000/BitsBloomFilter5000.purs) | 1231.91 μs | 493.21 μs | 1037.34 μs | 1147.70 μs | 14.66 μs | 45.16 μs | 9.70 μs |
| ↳ /C | 247.23x | 98.98x | 208.18x | 230.46x | 2.94x | 9.06x | 1.95x |
| ↳ /JS | — | 0.40x | 0.84x | 0.93x | 0.012x | 0.037x | 0.0079x |
| [algo/sliding-window-5000](src/core/Test/AlgoSlidingWindow5000/AlgoSlidingWindow5000.purs) | 2931.85 μs | 1024.51 μs | 2815.20 μs | 2549.30 μs | 108.18 μs | 125.80 μs | 39.17 μs |
| ↳ /C | 160.96x | 56.25x | 154.56x | 139.99x | 5.94x | 6.91x | 2.15x |
| ↳ /JS | — | 0.35x | 0.96x | 0.87x | 0.037x | 0.043x | 0.013x |
| [num/dot-product-5000](src/core/Test/NumDotProduct5000/NumDotProduct5000.purs) | 610.30 μs | 81.30 μs | 522.46 μs | 144.69 μs | 28.15 μs | 63.98 μs | 19.33 μs |
| ↳ /C | 59.27x | 7.90x | 50.74x | 14.05x | 2.73x | 6.21x | 1.88x |
| ↳ /JS | — | 0.13x | 0.86x | 0.24x | 0.046x | 0.10x | 0.032x |
| [num/n-body-50](src/core/Test/NumNBody50/NumNBody50.purs) | 639.08 μs | 472.32 μs | 840.97 μs | 746.60 μs | 147.63 μs | 153.54 μs | 18.11 μs |
| ↳ /C | 32.29x | 23.86x | 42.49x | 37.73x | 7.46x | 7.76x | 0.92x |
| ↳ /JS | — | 0.74x | 1.32x | 1.17x | 0.23x | 0.24x | 0.028x |
| [num/kmeans-200](src/core/Test/NumKMeans200/NumKMeans200.purs) | 3008.24 μs | 1386.51 μs | 2763.53 μs | 2692.40 μs | 58.37 μs | 148.49 μs | 27.42 μs |
| ↳ /C | 359.19x | 165.55x | 329.97x | 321.29x | 6.97x | 17.73x | 3.27x |
| ↳ /JS | — | 0.46x | 0.92x | 0.90x | 0.019x | 0.049x | 0.0091x |
| [num/image-blur-32](src/core/Test/NumImageBlur32/NumImageBlur32.purs) | 679.91 μs | 267.58 μs | 617.07 μs | 525.16 μs | 15.88 μs | 19.90 μs | 6.19 μs |
| ↳ /C | 300.81x | 118.39x | 273.01x | 232.37x | 7.02x | 8.81x | 2.74x |
| ↳ /JS | — | 0.39x | 0.91x | 0.77x | 0.023x | 0.029x | 0.0091x |
| [num/matmul-24](src/core/Test/NumMatMul24/NumMatMul24.purs) | 1202.70 μs | 504.31 μs | 1369.57 μs | 1232.36 μs | 33.54 μs | 66.15 μs | 8.82 μs |
| ↳ /C | 439.65x | 184.35x | 500.65x | 449.77x | 12.26x | 24.18x | 3.22x |
| ↳ /JS | — | 0.42x | 1.14x | 1.02x | 0.028x | 0.055x | 0.0073x |
| [text/json-printer-500](src/core/Test/TextJsonPrinter500/TextJsonPrinter500.purs) | 120.29 μs | 115.00 μs | 100.67 μs | 113.27 μs | 84.79 μs | 70.60 μs | 35.83 μs |
| ↳ /C | 4.70x | 4.49x | 3.93x | 4.42x | 3.31x | 2.76x | 1.40x |
| ↳ /JS | — | 0.96x | 0.84x | 0.94x | 0.70x | 0.59x | 0.30x |
| [text/json-diff-200](src/core/Test/TextJsonDiff200/TextJsonDiff200.purs) | 217.30 μs | 149.02 μs | 175.93 μs | 147.12 μs | 93.47 μs | 59.82 μs | 32.28 μs |
| ↳ /C | 15.33x | 10.51x | 12.41x | 10.38x | 6.59x | 4.22x | 2.28x |
| ↳ /JS | — | 0.69x | 0.81x | 0.68x | 0.43x | 0.28x | 0.15x |
| [text/csv-report-500](src/core/Test/TextCsvReport500/TextCsvReport500.purs) | 448.06 μs | 348.90 μs | 348.13 μs | 352.05 μs | 138.66 μs | 89.79 μs | 23.89 μs |
| ↳ /C | 66.76x | 51.98x | 51.87x | 52.47x | 20.66x | 13.38x | 3.56x |
| ↳ /JS | — | 0.78x | 0.78x | 0.79x | 0.31x | 0.20x | 0.053x |
| [text/markdown-render-200](src/core/Test/TextMarkdownRender200/TextMarkdownRender200.purs) | 250.72 μs | 221.19 μs | 195.67 μs | 210.45 μs | 137.05 μs | 96.30 μs | 65.52 μs |
| ↳ /C | 7.23x | 6.38x | 5.64x | 6.06x | 3.95x | 2.78x | 1.89x |
| ↳ /JS | — | 0.88x | 0.78x | 0.84x | 0.55x | 0.38x | 0.26x |
| [text/lz77-rle-1000](src/core/Test/TextLz77Rle1000/TextLz77Rle1000.purs) | 589.80 μs | 119.14 μs | 472.78 μs | 183.54 μs | 34.43 μs | 16.73 μs | 13.29 μs |
| ↳ /C | 86.72x | 17.52x | 69.51x | 26.99x | 5.06x | 2.46x | 1.95x |
| ↳ /JS | — | 0.20x | 0.80x | 0.31x | 0.058x | 0.028x | 0.023x |
| [app/inventory-reducer-2000](src/core/Test/AppInventoryReducer2000/AppInventoryReducer2000.purs) | 536.84 μs | 381.01 μs | 466.85 μs | 253.02 μs | 162.69 μs | 127.87 μs | 15.56 μs |
| ↳ /C | 45.50x | 32.29x | 39.57x | 21.44x | 13.79x | 10.84x | 1.32x |
| ↳ /JS | — | 0.71x | 0.87x | 0.47x | 0.30x | 0.24x | 0.029x |
| [app/order-book-1000](src/core/Test/AppOrderBook1000/AppOrderBook1000.purs) | 279.34 μs | 225.17 μs | 266.50 μs | 148.49 μs | 85.25 μs | 72.83 μs | 18.03 μs |
| ↳ /C | 30.53x | 24.61x | 29.13x | 16.23x | 9.32x | 7.96x | 1.97x |
| ↳ /JS | — | 0.81x | 0.95x | 0.53x | 0.31x | 0.26x | 0.065x |
| [app/bank-ledger-2000](src/core/Test/AppBankLedger2000/AppBankLedger2000.purs) | 1017.52 μs | 765.84 μs | 947.71 μs | 497.21 μs | 318.84 μs | 300.14 μs | 47.50 μs |
| ↳ /C | 45.12x | 33.96x | 42.02x | 22.05x | 14.14x | 13.31x | 2.11x |
| ↳ /JS | — | 0.75x | 0.93x | 0.49x | 0.31x | 0.29x | 0.047x |
| [app/sales-join-1000](src/core/Test/AppSalesJoin1000/AppSalesJoin1000.purs) | 332.49 μs | 256.07 μs | 354.09 μs | 212.56 μs | 61.75 μs | 50.61 μs | 17.89 μs |
| ↳ /C | 137.76x | 106.10x | 146.71x | 88.20x | 25.59x | 20.97x | 7.41x |
| ↳ /JS | — | 0.77x | 1.06x | 0.64x | 0.19x | 0.15x | 0.054x |
| [app/spreadsheet-eval-200](src/core/Test/AppSpreadsheetEval200/AppSpreadsheetEval200.purs) | 98.42 μs | 51.80 μs | 86.37 μs | 101.47 μs | 7.72 μs | 25.41 μs | 3.79 μs |
| ↳ /C | 76.06x | 40.03x | 66.75x | 78.66x | 5.96x | 19.64x | 2.93x |
| ↳ /JS | — | 0.53x | 0.88x | 1.03x | 0.078x | 0.26x | 0.038x |
| [optics/profunctor-lens-2000](src/core/Test/OpticsProfunctor2000/OpticsProfunctor2000.purs) | 10243.17 μs | 9090.50 μs | 14326.29 μs | 12313.50 μs | 357.38 μs | 288.55 μs | 31.76 μs |
| ↳ /C | 423.94x | 376.23x | 592.93x | 509.66x | 14.79x | 11.94x | 1.31x |
| ↳ /JS | — | 0.89x | 1.40x | 1.20x | 0.035x | 0.028x | 0.0031x |
| [mtl/tagless-appm-2000](src/core/Test/MtlTaglessAppM2000/MtlTaglessAppM2000.purs) | 828.24 μs | 1030.54 μs | 1285.67 μs | 1073.96 μs | 19.49 μs | 185.99 μs | 8.37 μs |
| ↳ /C | 94.98x | 118.18x | 147.44x | 123.16x | 2.24x | 21.33x | 0.96x |
| ↳ /JS | — | 1.24x | 1.55x | 1.30x | 0.024x | 0.22x | 0.010x |
| [rowtolist/record-codec-2000](src/core/Test/RowToListCodec2000/RowToListCodec2000.purs) | 2397.57 μs | 1793.71 μs | 3509.44 μs | 2058.52 μs | 123.13 μs | 82.78 μs | 51.60 μs |
| ↳ /C | 38.21x | 28.59x | 55.93x | 32.81x | 1.96x | 1.32x | 0.82x |
| ↳ /JS | — | 0.75x | 1.46x | 0.86x | 0.051x | 0.035x | 0.022x |
| [variant/open-dispatch-2000](src/core/Test/VariantDispatch2000/VariantDispatch2000.purs) | 1927.87 μs | 298.60 μs | 2890.52 μs | 2127.17 μs | 199.80 μs | 118.71 μs | 14.31 μs |
| ↳ /C | 58.67x | 9.09x | 87.97x | 64.73x | 6.08x | 3.61x | 0.44x |
| ↳ /JS | — | 0.15x | 1.50x | 1.10x | 0.10x | 0.062x | 0.0074x |
| [fold/existential-stream-2000](src/core/Test/FoldStream2000/FoldStream2000.purs) | 4513.71 μs | 1679.67 μs | 4783.70 μs | 3994.04 μs | 464.10 μs | 562.57 μs | 244.67 μs |
| ↳ /C | 20.66x | 7.69x | 21.90x | 18.28x | 2.12x | 2.57x | 1.12x |
| ↳ /JS | — | 0.37x | 1.06x | 0.88x | 0.10x | 0.12x | 0.054x |
| **Total Stable** | <strong>340.71 ms</strong> | <strong>226.37 ms</strong> | <strong>285.56 ms</strong> | <strong>281.48 ms</strong> | <strong>70.25 ms</strong> | <strong>115.35 ms</strong> | <strong>67.66 ms</strong> |
| ↳ /C | <strong>13.61x</strong> | <strong>9.04x</strong> | <strong>11.41x</strong> | <strong>11.24x</strong> | <strong>2.81x</strong> | <strong>4.61x</strong> | <strong>2.70x</strong> |
| ↳ μ/C | <strong>166592.10x</strong> | <strong>128490.13x</strong> | <strong>97425.55x</strong> | <strong>98510.24x</strong> | <strong>100.74x</strong> | <strong>151738.15x</strong> | <strong>19813.90x</strong> |
| ↳ Q₂/C | <strong>49.70x</strong> | <strong>42.67x</strong> | <strong>51.87x</strong> | <strong>43.06x</strong> | <strong>7.06x</strong> | <strong>10.84x</strong> | <strong>2.52x</strong> |
| ↳ Q₄/C | <strong>12780072.73x</strong> | <strong>11120061.03x</strong> | <strong>10647933.50x</strong> | <strong>9959659.09x</strong> | <strong>2366.46x</strong> | <strong>16891781.92x</strong> | <strong>2617486.53x</strong> |
| ↳ G/C | <strong>71.54x</strong> | <strong>54.97x</strong> | <strong>69.02x</strong> | <strong>61.58x</strong> | <strong>9.09x</strong> | <strong>19.80x</strong> | <strong>4.96x</strong> |
| ↳ /JS | — | <strong>0.66x</strong> | <strong>0.84x</strong> | <strong>0.83x</strong> | <strong>0.21x</strong> | <strong>0.34x</strong> | <strong>0.20x</strong> |
| ↳ μ/JS | — | <strong>0.87x</strong> | <strong>1.03x</strong> | <strong>0.94x</strong> | <strong>0.29x</strong> | <strong>0.49x</strong> | <strong>0.19x</strong> |
| ↳ Q₂/JS | — | <strong>0.85x</strong> | <strong>1.02x</strong> | <strong>0.93x</strong> | <strong>0.22x</strong> | <strong>0.34x</strong> | <strong>0.068x</strong> |
| ↳ Q₄/JS | — | <strong>3.03x</strong> | <strong>2.79x</strong> | <strong>2.68x</strong> | <strong>1.12x</strong> | <strong>2.40x</strong> | <strong>2.08x</strong> |
| ↳ G/JS | — | <strong>0.77x</strong> | <strong>0.96x</strong> | <strong>0.86x</strong> | <strong>0.13x</strong> | <strong>0.28x</strong> | <strong>0.069x</strong> |
|  | <div align="center">**WIP**<br>↓</div> |  |  |  |  |  |  |
| [array/record-pipeline](src/core/Test/ArrayRecordPipeline/ArrayRecordPipeline.purs) | — | — | — | — | — | — | — |
| [crypto/sha3-256](src/core/Test/CryptoSha3256/CryptoSha3256.purs) | — | — | — | — | — | — | — |
| **Total** | <strong>340.71 ms</strong> (n=151/153) | <strong>226.37 ms</strong> (n=151/153) | <strong>285.56 ms</strong> (n=151/153) | <strong>281.48 ms</strong> (n=151/153) | <strong>70.25 ms</strong> (n=151/153) | <strong>115.35 ms</strong> (n=151/153) | <strong>67.66 ms</strong> (n=151/153) |
| ↳ /C | <strong>13.61x</strong> | <strong>9.04x</strong> | <strong>11.41x</strong> | <strong>11.24x</strong> | <strong>2.81x</strong> | <strong>4.61x</strong> | <strong>2.70x</strong> |
| ↳ μ/C | <strong>166592.10x</strong> | <strong>128490.13x</strong> | <strong>97425.55x</strong> | <strong>98510.24x</strong> | <strong>100.74x</strong> | <strong>151738.15x</strong> | <strong>19813.90x</strong> |
| ↳ Q₂/C | <strong>49.70x</strong> | <strong>42.67x</strong> | <strong>51.87x</strong> | <strong>43.06x</strong> | <strong>7.06x</strong> | <strong>10.84x</strong> | <strong>2.52x</strong> |
| ↳ Q₄/C | <strong>12780072.73x</strong> | <strong>11120061.03x</strong> | <strong>10647933.50x</strong> | <strong>9959659.09x</strong> | <strong>2366.46x</strong> | <strong>16891781.92x</strong> | <strong>2617486.53x</strong> |
| ↳ G/C | <strong>71.54x</strong> | <strong>54.97x</strong> | <strong>69.02x</strong> | <strong>61.58x</strong> | <strong>9.09x</strong> | <strong>19.80x</strong> | <strong>4.96x</strong> |
| ↳ /JS | — | <strong>0.66x</strong> | <strong>0.84x</strong> | <strong>0.83x</strong> | <strong>0.21x</strong> | <strong>0.34x</strong> | <strong>0.20x</strong> |
| ↳ μ/JS | — | <strong>0.87x</strong> | <strong>1.03x</strong> | <strong>0.94x</strong> | <strong>0.29x</strong> | <strong>0.49x</strong> | <strong>0.19x</strong> |
| ↳ Q₂/JS | — | <strong>0.85x</strong> | <strong>1.02x</strong> | <strong>0.93x</strong> | <strong>0.22x</strong> | <strong>0.34x</strong> | <strong>0.068x</strong> |
| ↳ Q₄/JS | — | <strong>3.03x</strong> | <strong>2.79x</strong> | <strong>2.68x</strong> | <strong>1.12x</strong> | <strong>2.40x</strong> | <strong>2.08x</strong> |
| ↳ G/JS | — | <strong>0.77x</strong> | <strong>0.96x</strong> | <strong>0.86x</strong> | <strong>0.13x</strong> | <strong>0.28x</strong> | <strong>0.069x</strong> |

</details>

#### Go

![Go core benchmarks total (lower is better, log scale)](docs/assets/charts/core-go.svg?v=0b37b461)

![Go core benchmarks ratio vs C (lower is better, log scale)](docs/assets/charts/core-go-ratio-c.svg?v=18d654a4)

![Go core benchmarks ratio vs JS (lower is better, log scale)](docs/assets/charts/core-go-ratio-js.svg?v=16e63169)

<details>
<summary>Detailed results</summary>

Go Benchmark            | Hand-written PureScript<br>↓<br>[gopurs](https://github.com/0x000000000000000000001/gopurs)<br>↓<br>Go<br>↓<br>go-build | Hand-written PureScript<br>↓<br>[gopurs](https://github.com/0x000000000000000000001/gopurs) <br>`--dev`<br>↓<br>Go<br>↓<br>go-build<br>`-N -l` | Hand-written PureScript<br>↓<br>[psgo](https://github.com/i-am-the-slime/purescript-native)<br>↓<br>Go<br>↓<br>go-build | Hand-written PureScript<br>↓<br>[googoo](https://github.com/i-am-the-slime/iris-go-backend)<br>↓<br>Go<br>↓<br>go-build | Hand-written FP-style Go FFI<br>↓<br>[gopurs](https://github.com/0x000000000000000000001/gopurs)<br>↓<br>Go<br>↓<br>go-build | Hand-written imperative Go FFI<br>↓<br>[gopurs](https://github.com/0x000000000000000000001/gopurs)<br>↓<br>Go<br>↓<br>go-build |
----------------------- | -------------------------------- | -------------------------------- | ------------------------------------- | ------------------------------------- | ---------------------- | ---------------------------- |
|  | <div align="center">**Stable**<br>↓</div> |  |  | <div align="center">**WIP**<br>↓</div> |  |  |
| [AST Evaluation](src/core/Test/AstTree/AstTree.purs) | 0.0042 μs | 0.66 μs | 4.33 μs | 0.30 μs | 0.30 μs | 0.29 μs |
| ↳ /C | 0.044x | 6.75x | 44.49x | 3.04x | 3.08x | 3.01x |
| ↳ /JS | 0.016x | 2.53x | 16.66x | 1.14x | 1.15x | 1.13x |
| [Fibonacci](src/core/Test/Fib/Fib.purs) | 0.11 μs | 0.18 μs | 5.53 μs | 0.13 μs | 0.14 μs | 0.16 μs |
| ↳ /C | 1.44x | 2.36x | 71.49x | 1.66x | 1.83x | 2.03x |
| ↳ /JS | 0.38x | 0.61x | 18.43x | 0.43x | 0.47x | 0.52x |
| [List Processing](src/core/Test/ListOps/ListOps.purs) | 0.0020 μs | 21.30 μs | 251.58 μs | 4.01 μs | 24.73 μs | 0.47 μs |
| ↳ /C | 1.64x | 18265.24x | 215692.92x | 3434.26x | 21204.29x | 401.99x |
| ↳ /JS | 0.00023x | 2.47x | 29.12x | 0.46x | 2.86x | 0.054x |
| [Tail Call Optimization](src/core/Test/TCO/TCO.purs) | 37.03 μs | 174.95 μs | 6127.17 μs | 58.33 μs | 36.58 μs | 37.20 μs |
| ↳ /C | 1.14x | 5.40x | 188.99x | 1.80x | 1.13x | 1.15x |
| ↳ /JS | 0.20x | 0.94x | 32.75x | 0.31x | 0.20x | 0.20x |
| [Deep Record Updates](src/core/Test/Records/Records.purs) | 4.30 μs | 3343.08 μs | 5579.60 μs | 6.74 μs | 43.85 μs | 18.24 μs |
| ↳ /C | 1.33x | 1035.01x | 1727.43x | 2.09x | 13.57x | 5.65x |
| ↳ /JS | 0.058x | 44.97x | 75.06x | 0.091x | 0.59x | 0.25x |
| [Ackermann](src/core/Test/Ackermann/Ackermann.purs) | 15.77 μs | 28.61 μs | 405.93 μs | 17.86 μs | 20.73 μs | 22.16 μs |
| ↳ /C | 0.97x | 1.75x | 24.89x | 1.09x | 1.27x | 1.36x |
| ↳ /JS | 0.24x | 0.43x | 6.08x | 0.27x | 0.31x | 0.33x |
| [Church Numerals](src/core/Test/Church/Church.purs) | 0.0022 μs | 0.40 μs | 3866.01 μs | 145.70 μs | 988.44 μs | 25.51 μs |
| ↳ /C | 1.99x | 350.06x | 3422544.22x | 128986.20x | 875057.12x | 22584.50x |
| ↳ /JS | 0.0000017x | 0.00031x | 3.04x | 0.11x | 0.78x | 0.020x |
| [Prime Sieve](src/core/Test/Primes/Primes.purs) | 0.16 μs | 59.90 μs | 1361.11 μs | 10.49 μs | 110.20 μs | 0.65 μs |
| ↳ /C | 2.21x | 811.27x | 18435.63x | 142.07x | 1492.56x | 8.75x |
| ↳ /JS | 0.0028x | 1.03x | 23.46x | 0.18x | 1.90x | 0.011x |
| [Red-Black Tree](src/core/Test/RBTree/RBTree.purs) | 1577.98 μs | 31864.54 μs | 872564.17 μs | 10012.33 μs | 23937.08 μs | 9599.90 μs |
| ↳ /C | 0.44x | 8.80x | 240.87x | 2.76x | 6.61x | 2.65x |
| ↳ /JS | 0.019x | 0.38x | 10.36x | 0.12x | 0.28x | 0.11x |
| [Polymorphism](src/core/Test/Polymorphism/Polymorphism.purs) | 0.0015 μs | 0.018 μs | 517945.92 μs | 2540.03 μs | 48689.75 μs | 2549.82 μs |
| ↳ /C | 1.23x | 15.38x | 447691294.08x | 2195499.26x | 42085431.07x | 2203962.63x |
| ↳ /JS | 0.00000012x | 0.0000015x | 43.76x | 0.21x | 4.11x | 0.22x |
| [State Monad](src/core/Test/StateMonad/StateMonad.purs) | 0.0015 μs | 92.93 μs | 297.26 μs | 0.34 μs | 51.30 μs | 0.35 μs |
| ↳ /C | 1.33x | 81889.90x | 261942.03x | 295.69x | 45204.21x | 306.03x |
| ↳ /JS | 0.000031x | 1.96x | 6.28x | 0.0071x | 1.08x | 0.0073x |
| [Lazy Evaluation](src/core/Test/LazyEvaluation/LazyEvaluation.purs) | 0.0015 μs | 25829.58 μs | 73919.71 μs | 10452.12 μs | 14463.88 μs | 0.28 μs |
| ↳ /C | 1.33x | 22755122.94x | 65121146.80x | 9208022.81x | 12742259.67x | 248.95x |
| ↳ /JS | 0.00000010x | 1.84x | 5.26x | 0.74x | 1.03x | 0.000020x |
| [Array Processing](src/core/Test/ArrayOps/ArrayOps.purs) | 0.0027 μs | 5.26 μs | 45.79 μs | 0.45 μs | 4.93 μs | 0.47 μs |
| ↳ /C | 1.93x | 3803.19x | 33091.62x | 326.61x | 3559.07x | 340.77x |
| ↳ /JS | 0.00038x | 0.74x | 6.48x | 0.064x | 0.70x | 0.067x |
| [RowToList](src/core/Test/RowToList/RowToList.purs) | 0.0012 μs | 0.22 μs | 0.53 μs | 0.0013 μs | 0.055 μs | 0.014 μs |
| ↳ /C | 1.02x | 193.57x | 464.07x | 1.11x | 48.49x | 12.50x |
| ↳ /JS | 0.035x | 6.31x | 15.14x | 0.036x | 1.58x | 0.41x |
| [array/map-10000](src/core/Test/ArrayMap10000/ArrayMap10000.purs) | 1.07 μs | 53.32 μs | 2230.92 μs | 5.74 μs | 82.22 μs | 6.70 μs |
| ↳ /C | 2.39x | 118.49x | 4957.59x | 12.77x | 182.70x | 14.89x |
| ↳ /JS | 0.0088x | 0.44x | 18.30x | 0.047x | 0.67x | 0.055x |
| [array/filter-10000](src/core/Test/ArrayFilter10000/ArrayFilter10000.purs) | 2.79 μs | 37.72 μs | 1372.80 μs | 10.96 μs | 72.40 μs | 7.27 μs |
| ↳ /C | 0.60x | 8.15x | 296.50x | 2.37x | 15.64x | 1.57x |
| ↳ /JS | 0.022x | 0.30x | 10.76x | 0.086x | 0.57x | 0.057x |
| [array/foldl-sum-10000](src/core/Test/ArrayFoldlSum10000/ArrayFoldlSum10000.purs) | 0.24 μs | 0.27 μs | 135.78 μs | 0.74 μs | 51.86 μs | 2.57 μs |
| ↳ /C | 0.82x | 0.93x | 468.22x | 2.56x | 178.84x | 8.87x |
| ↳ /JS | 0.0034x | 0.0038x | 1.93x | 0.011x | 0.74x | 0.037x |
| [array/sort-descending-10000](src/core/Test/ArraySortDescending10000/ArraySortDescending10000.purs) | 1.25 μs | 74.06 μs | 12026.12 μs | 10.69 μs | 855.82 μs | 10.64 μs |
| ↳ /C | 0.44x | 25.99x | 4219.69x | 3.75x | 300.29x | 3.73x |
| ↳ /JS | 0.0022x | 0.13x | 21.41x | 0.019x | 1.52x | 0.019x |
| [array/eq-neq-last-10000](src/core/Test/ArrayEqNeqLast10000/ArrayEqNeqLast10000.purs) | 0.48 μs | 0.53 μs | 100.86 μs | 2.62 μs | 50.41 μs | 2.66 μs |
| ↳ /C | 0.71x | 0.80x | 150.53x | 3.92x | 75.24x | 3.97x |
| ↳ /JS | 0.0092x | 0.010x | 1.95x | 0.051x | 0.98x | 0.051x |
| [array/append-1000](src/core/Test/ArrayAppend1000/ArrayAppend1000.purs) | 0.18 μs | 17.20 μs | 385.05 μs | 1.25 μs | 14.78 μs | 1.20 μs |
| ↳ /C | 2.01x | 197.42x | 4420.29x | 14.38x | 169.68x | 13.83x |
| ↳ /JS | 0.0058x | 0.57x | 12.75x | 0.041x | 0.49x | 0.040x |
| [foldable/traverse-maybe-1000](src/core/Test/TraverseMaybe1000/TraverseMaybe1000.purs) | 0.11 μs | 9.23 μs | 512.05 μs | 0.85 μs | 20.36 μs | 0.88 μs |
| ↳ /C | 2.60x | 208.58x | 11574.89x | 19.18x | 460.18x | 19.91x |
| ↳ /JS | 0.0014x | 0.11x | 6.35x | 0.011x | 0.25x | 0.011x |
| [foldable/traverse-maybe-fail-first-1000](src/core/Test/TraverseMaybeFailFirst1000/TraverseMaybeFailFirst1000.purs) | 0.0032 μs | 0.53 μs | 333.66 μs | 0.30 μs | 11.90 μs | 0.77 μs |
| ↳ /C | 2.44x | 390.12x | 247682.06x | 221.05x | 8832.85x | 570.61x |
| ↳ /JS | 0.000046x | 0.0077x | 4.88x | 0.0044x | 0.17x | 0.011x |
| [foldable/traverse-maybe-fail-last-1000](src/core/Test/TraverseMaybeFailLast1000/TraverseMaybeFailLast1000.purs) | 0.38 μs | 5.12 μs | 328.91 μs | 0.57 μs | 11.73 μs | 0.79 μs |
| ↳ /C | 1.11x | 15.06x | 967.39x | 1.69x | 34.50x | 2.33x |
| ↳ /JS | 0.0055x | 0.075x | 4.84x | 0.0084x | 0.17x | 0.012x |
| [string/cu-length-unicode-1000](src/core/Test/StringCodeUnitsLengthUnicode1000/StringCodeUnitsLengthUnicode1000.purs) | 0.0015 μs | 0.017 μs | 3.59 μs | 0.84 μs | 3.60 μs | 3.64 μs |
| ↳ /C | 1.34x | 15.21x | 3226.60x | 753.18x | 3232.77x | 3274.35x |
| ↳ /JS | 0.15x | 1.69x | 358.91x | 83.78x | 359.60x | 364.22x |
| [string/cp-length-unicode-1000](src/core/Test/StringCodePointsLengthUnicode1000/StringCodePointsLengthUnicode1000.purs) | 0.55 μs | 0.61 μs | 67.08 μs | 4.43 μs | 7.34 μs | 3.64 μs |
| ↳ /C | 0.44x | 0.50x | 54.54x | 3.60x | 5.97x | 2.96x |
| ↳ /JS | 0.015x | 0.016x | 1.79x | 0.12x | 0.20x | 0.097x |
| [string/indexOf-hit-10000](src/core/Test/StringIndexOfHit10000/StringIndexOfHit10000.purs) | 0.16 μs | 0.29 μs | 2.93 μs | 0.37 μs | 0.12 μs | 0.12 μs |
| ↳ /C | 0.15x | 0.26x | 2.64x | 0.33x | 0.11x | 0.11x |
| ↳ /JS | 0.86x | 1.54x | 15.40x | 1.93x | 0.63x | 0.62x |
| [string/indexOf-miss-10000](src/core/Test/StringIndexOfMiss10000/StringIndexOfMiss10000.purs) | 0.17 μs | 0.31 μs | 2.69 μs | 2.57 μs | 2.61 μs | 2.62 μs |
| ↳ /C | 0.14x | 0.24x | 2.12x | 2.03x | 2.05x | 2.06x |
| ↳ /JS | 0.0027x | 0.0048x | 0.042x | 0.040x | 0.041x | 0.041x |
| [string/cp-take-unicode-1500](src/core/Test/StringTakeCodePointsUnicode1500/StringTakeCodePointsUnicode1500.purs) | 1.23 μs | 40.92 μs | 111.36 μs | 9.82 μs | 151.66 μs | 3.91 μs |
| ↳ /C | 1.84x | 61.08x | 166.21x | 14.66x | 226.35x | 5.83x |
| ↳ /JS | 0.027x | 0.90x | 2.46x | 0.22x | 3.35x | 0.086x |
| [string/split-1000](src/core/Test/StringSplit1000/StringSplit1000.purs) | 1.87 μs | 163.09 μs | 319.54 μs | 22.96 μs | 34.99 μs | 10.44 μs |
| ↳ /C | 0.79x | 68.53x | 134.26x | 9.65x | 14.70x | 4.38x |
| ↳ /JS | 0.013x | 1.12x | 2.20x | 0.16x | 0.24x | 0.072x |
| [string/concat-1000](src/core/Test/StringConcat1000/StringConcat1000.purs) | 0.95 μs | 76.73 μs | 187.87 μs | 5.11 μs | 79.61 μs | 3.89 μs |
| ↳ /C | 0.99x | 79.93x | 195.70x | 5.33x | 82.93x | 4.06x |
| ↳ /JS | 0.020x | 1.61x | 3.94x | 0.11x | 1.67x | 0.082x |
| [record/set-small-1000](src/core/Test/RecordSetSmall1000/RecordSetSmall1000.purs) | 0.0029 μs | 43.30 μs | 156.88 μs | 0.26 μs | 0.79 μs | 0.27 μs |
| ↳ /C | 2.43x | 37535.95x | 136013.06x | 227.76x | 681.03x | 234.32x |
| ↳ /JS | 0.0012x | 17.74x | 64.30x | 0.11x | 0.32x | 0.11x |
| [record/set-medium-1000](src/core/Test/RecordSetMedium1000/RecordSetMedium1000.purs) | 0.0027 μs | 70.41 μs | 202.14 μs | 0.26 μs | 7.86 μs | 0.28 μs |
| ↳ /C | 2.27x | 60755.28x | 174416.47x | 226.60x | 6783.87x | 237.94x |
| ↳ /JS | 0.00060x | 15.48x | 44.43x | 0.058x | 1.73x | 0.061x |
| [record/set-large-1000](src/core/Test/RecordSetLarge1000/RecordSetLarge1000.purs) | 0.0027 μs | 116.76 μs | 726.61 μs | 0.27 μs | 13.81 μs | 0.31 μs |
| ↳ /C | 1.95x | 84403.69x | 525275.15x | 197.89x | 9981.16x | 226.96x |
| ↳ /JS | 0.00039x | 16.61x | 103.36x | 0.039x | 1.96x | 0.045x |
| [st/ref-write-10000](src/core/Test/STRefWrite10000/STRefWrite10000.purs) | 0.0015 μs | 85.94 μs | 3418.21 μs | 2.53 μs | 2.54 μs | 2.56 μs |
| ↳ /C | 1.34x | 76306.45x | 3035105.56x | 2242.85x | 2255.86x | 2274.13x |
| ↳ /JS | 0.0000032x | 0.19x | 7.37x | 0.0054x | 0.0055x | 0.0055x |
| [st/ref-modify-10000](src/core/Test/STRefModify10000/STRefModify10000.purs) | 0.0015 μs | 167.32 μs | 4482.29 μs | 2.53 μs | 2.78 μs | 2.80 μs |
| ↳ /C | 1.32x | 148808.54x | 3986463.24x | 2253.82x | 2476.25x | 2487.14x |
| ↳ /JS | 0.0000028x | 0.33x | 8.73x | 0.0049x | 0.0054x | 0.0054x |
| [effect/ref-write-10000](src/core/Test/EffectRefWrite10000/EffectRefWrite10000.purs) | 0.0015 μs | 315.50 μs | 3390.36 μs | 2.54 μs | 2.53 μs | 2.55 μs |
| ↳ /C | 1.34x | 281588.30x | 3025911.97x | 2267.08x | 2259.61x | 2279.77x |
| ↳ /JS | 0.0000095x | 2.03x | 21.78x | 0.016x | 0.016x | 0.016x |
| [effect/ref-modify-10000](src/core/Test/EffectRefModify10000/EffectRefModify10000.purs) | 0.0015 μs | 117.86 μs | 4488.08 μs | 2.52 μs | 2.62 μs | 2.70 μs |
| ↳ /C | 1.34x | 105430.31x | 4014618.22x | 2252.97x | 2347.09x | 2417.76x |
| ↳ /JS | 0.0000069x | 0.56x | 21.19x | 0.012x | 0.012x | 0.013x |
| [Array Indexing](src/core/Test/ArrayIndexing/ArrayIndexing.purs) | 4705.62 μs | 583895.08 μs | 1595438.29 μs | — | 3827.17 μs | 3241.50 μs |
| ↳ /C | 0.71x | 88.62x | 242.14x | — | 0.58x | 0.49x |
| ↳ /JS | 0.19x | 23.08x | 63.05x | — | 0.15x | 0.13x |
| [JSON to Typed AST](src/core/Test/JsonTypedAst/JsonTypedAst.purs) | 12182.88 μs | 51932.58 μs | 1509892.75 μs | — | 98639.50 μs | 15878.58 μs |
| ↳ /C | 1.15x | 4.92x | 142.98x | — | 9.34x | 1.50x |
| ↳ /JS | 0.15x | 0.64x | 18.72x | — | 1.22x | 0.20x |
| [JSON Decoding](src/core/Test/JsonDecoding/JsonDecoding.purs) | 847.38 μs | 9196.50 μs | 116940.08 μs | 4573.96 μs | 7035.00 μs | 3924.25 μs |
| ↳ /C | 1.29x | 13.98x | 177.80x | 6.95x | 10.70x | 5.97x |
| ↳ /JS | 0.091x | 0.99x | 12.60x | 0.49x | 0.76x | 0.42x |
| [pure/mutual-rec-1000](src/core/Test/PureMutualRec1000/PureMutualRec1000.purs) | 16.00 μs | 58.67 μs | 1191.84 μs | 37.92 μs | 46.94 μs | 32.87 μs |
| ↳ /C | 0.52x | 1.92x | 39.00x | 1.24x | 1.54x | 1.08x |
| ↳ /JS | 0.18x | 0.65x | 13.25x | 0.42x | 0.52x | 0.37x |
| [pure/ackermann-cps-3-3](src/core/Test/PureAckermannCps33/PureAckermannCps33.purs) | 1.70 μs | 43.63 μs | 161.74 μs | 19.16 μs | 19.47 μs | 1.91 μs |
| ↳ /C | 1.50x | 38.61x | 143.13x | 16.96x | 17.23x | 1.69x |
| ↳ /JS | 0.058x | 1.48x | 5.50x | 0.65x | 0.66x | 0.065x |
| [pure/list-cons-100000](src/core/Test/PureListCons100000/PureListCons100000.purs) | 189.59 μs | 1380.01 μs | 28731.96 μs | 384.56 μs | 1674.01 μs | 137.07 μs |
| ↳ /C | 2.40x | 17.46x | 363.51x | 4.87x | 21.18x | 1.73x |
| ↳ /JS | 0.25x | 1.81x | 37.71x | 0.50x | 2.20x | 0.18x |
| [array/mapMaybe-10000](src/core/Test/ArrayMapMaybe10000/ArrayMapMaybe10000.purs) | 5.01 μs | 39.51 μs | 2770.10 μs | 9.89 μs | 77.23 μs | 9.60 μs |
| ↳ /C | 1.86x | 14.69x | 1029.78x | 3.68x | 28.71x | 3.57x |
| ↳ /JS | 0.020x | 0.16x | 11.20x | 0.040x | 0.31x | 0.039x |
| [array/concat-100x100](src/core/Test/ArrayConcat100x100/ArrayConcat100x100.purs) | 0.96 μs | 8.43 μs | 1968.82 μs | 6.13 μs | 73.54 μs | 5.84 μs |
| ↳ /C | 0.77x | 6.69x | 1562.55x | 4.86x | 58.36x | 4.64x |
| ↳ /JS | 0.0064x | 0.056x | 13.04x | 0.041x | 0.49x | 0.039x |
| [array/zip-unzip-10000](src/core/Test/ArrayZipUnzip10000/ArrayZipUnzip10000.purs) | 1.54 μs | 11.04 μs | 10278.54 μs | 25.85 μs | 26.32 μs | 22.50 μs |
| ↳ /C | 0.30x | 2.13x | 1984.27x | 4.99x | 5.08x | 4.34x |
| ↳ /JS | 0.0015x | 0.011x | 9.90x | 0.025x | 0.025x | 0.022x |
| [foreign-object/fromFoldable-1000](src/core/Test/ForeignObjectFromFoldable1000/ForeignObjectFromFoldable1000.purs) | 7.62 μs | 26.24 μs | 223.09 μs | 48.52 μs | 51.02 μs | 13.86 μs |
| ↳ /C | 1.81x | 6.22x | 52.87x | 11.50x | 12.09x | 3.29x |
| ↳ /JS | 0.059x | 0.20x | 1.73x | 0.38x | 0.40x | 0.11x |
| [foreign-object/lookup-loop-1000](src/core/Test/ForeignObjectLookupLoop1000/ForeignObjectLookupLoop1000.purs) | 5.00 μs | 35.58 μs | 168.57 μs | 5.76 μs | 14.12 μs | 6.30 μs |
| ↳ /C | 1.72x | 12.23x | 57.93x | 1.98x | 4.85x | 2.16x |
| ↳ /JS | 0.18x | 1.27x | 6.03x | 0.21x | 0.50x | 0.23x |
| [foreign-object/union-1000](src/core/Test/ForeignObjectUnion1000/ForeignObjectUnion1000.purs) | 6.55 μs | 14.23 μs | 286.95 μs | 45.55 μs | 47.14 μs | 46.26 μs |
| ↳ /C | 0.58x | 1.25x | 25.30x | 4.02x | 4.16x | 4.08x |
| ↳ /JS | 0.023x | 0.049x | 0.99x | 0.16x | 0.16x | 0.16x |
| [foreign-object/map-filter-1000](src/core/Test/ForeignObjectMapFilter1000/ForeignObjectMapFilter1000.purs) | 3.47 μs | 10.38 μs | 296.57 μs | 53.27 μs | 48.80 μs | 14.19 μs |
| ↳ /C | 0.85x | 2.55x | 72.69x | 13.06x | 11.96x | 3.48x |
| ↳ /JS | 0.018x | 0.055x | 1.57x | 0.28x | 0.26x | 0.075x |
| [string/replace-all-1k](src/core/Test/StringReplaceAll1k/StringReplaceAll1k.purs) | 2.38 μs | 31.12 μs | 79.00 μs | 3.47 μs | 2.47 μs | 2.45 μs |
| ↳ /C | 1.11x | 14.54x | 36.92x | 1.62x | 1.16x | 1.14x |
| ↳ /JS | 0.096x | 1.26x | 3.20x | 0.14x | 0.10x | 0.099x |
| [string/toLower-1k](src/core/Test/StringToLower1k/StringToLower1k.purs) | 0.031 μs | 25.15 μs | 62.36 μs | 2.77 μs | 1.79 μs | 1.73 μs |
| ↳ /C | 0.67x | 532.40x | 1319.75x | 58.53x | 37.98x | 36.60x |
| ↳ /JS | 0.0023x | 1.86x | 4.62x | 0.20x | 0.13x | 0.13x |
| [string/show-escapes-1k](src/core/Test/StringShowEscapes1k/StringShowEscapes1k.purs) | 0.18 μs | 31.59 μs | 72.43 μs | 4.78 μs | 3.16 μs | 3.20 μs |
| ↳ /C | 0.34x | 58.51x | 134.12x | 8.85x | 5.86x | 5.93x |
| ↳ /JS | 0.0070x | 1.20x | 2.75x | 0.18x | 0.12x | 0.12x |
| [string/regex-tokenize-1k](src/core/Test/StringRegexTokenize1k/StringRegexTokenize1k.purs) | 5.44 μs | 212.99 μs | 2073.71 μs | 70.66 μs | 47.84 μs | 49.94 μs |
| ↳ /C | 0.055x | 2.17x | 21.15x | 0.72x | 0.49x | 0.51x |
| ↳ /JS | 0.22x | 8.60x | 83.75x | 2.85x | 1.93x | 2.02x |
| [foldable/foldMap-string-100](src/core/Test/FoldableFoldMapString100/FoldableFoldMapString100.purs) | 0.74 μs | 8.04 μs | 31.97 μs | 3.12 μs | 3.87 μs | 0.68 μs |
| ↳ /C | 0.27x | 2.90x | 11.54x | 1.13x | 1.40x | 0.24x |
| ↳ /JS | 0.11x | 1.15x | 4.58x | 0.45x | 0.56x | 0.097x |
| [unfoldable/unfoldr-range-10000](src/core/Test/UnfoldableUnfoldrRange10000/UnfoldableUnfoldrRange10000.purs) | 0.90 μs | 110.61 μs | 4558.90 μs | 43.72 μs | 19.62 μs | 6.40 μs |
| ↳ /C | 0.77x | 93.74x | 3863.47x | 37.05x | 16.63x | 5.42x |
| ↳ /JS | 0.0031x | 0.38x | 15.61x | 0.15x | 0.067x | 0.022x |
| [exceptions/try-loop-100](src/core/Test/ExceptionsTryLoop100/ExceptionsTryLoop100.purs) | 1.67 μs | 44.93 μs | 69.29 μs | 2.64 μs | 0.38 μs | 0.32 μs |
| ↳ /C | 0.17x | 4.61x | 7.11x | 0.27x | 0.039x | 0.033x |
| ↳ /JS | 0.26x | 7.04x | 10.86x | 0.41x | 0.059x | 0.050x |
| [exceptions/throw-catch-loop-100](src/core/Test/ExceptionsThrowCatchLoop100/ExceptionsThrowCatchLoop100.purs) | 28.19 μs | 51.32 μs | 78.93 μs | 15.15 μs | 13.37 μs | 11.75 μs |
| ↳ /C | 0.89x | 1.62x | 2.50x | 0.48x | 0.42x | 0.37x |
| ↳ /JS | 0.085x | 0.16x | 0.24x | 0.046x | 0.041x | 0.036x |
| [int/fromString-loop-1000](src/core/Test/IntFromStringLoop1000/IntFromStringLoop1000.purs) | 2.63 μs | 23.37 μs | 244.66 μs | 8.12 μs | 17.23 μs | 12.28 μs |
| ↳ /C | 0.34x | 3.07x | 32.11x | 1.07x | 2.26x | 1.61x |
| ↳ /JS | 0.089x | 0.79x | 8.28x | 0.27x | 0.58x | 0.42x |
| [number/math-chain-10000](src/core/Test/NumberMathChain10000/NumberMathChain10000.purs) | 48.99 μs | 71.29 μs | 2493.44 μs | 49.51 μs | 54.08 μs | 49.89 μs |
| ↳ /C | 1.43x | 2.08x | 72.76x | 1.44x | 1.58x | 1.46x |
| ↳ /JS | 0.33x | 0.49x | 17.04x | 0.34x | 0.37x | 0.34x |
| [record/merge-show-1000](src/core/Test/RecordMergeShow1000/RecordMergeShow1000.purs) | 73.34 μs | 627.11 μs | 3470.50 μs | 84.41 μs | 111.50 μs | 62.45 μs |
| ↳ /C | 0.63x | 5.35x | 29.63x | 0.72x | 0.95x | 0.53x |
| ↳ /JS | 0.24x | 2.03x | 11.25x | 0.27x | 0.36x | 0.20x |
| [map/ordered-ops-1000](src/core/Test/MapOrderedOps1000/MapOrderedOps1000.purs) | 68.85 μs | 747.86 μs | 10713.79 μs | 68.92 μs | 142.07 μs | 43.74 μs |
| ↳ /C | 2.04x | 22.15x | 317.26x | 2.04x | 4.21x | 1.30x |
| ↳ /JS | 0.19x | 2.06x | 29.54x | 0.19x | 0.39x | 0.12x |
| [enum/enumFromTo-10000](src/core/Test/EnumFromTo10000/EnumFromTo10000.purs) | 0.90 μs | 31.19 μs | 7735.27 μs | 61.51 μs | 7.23 μs | 6.38 μs |
| ↳ /C | 0.76x | 26.21x | 6500.23x | 51.69x | 6.08x | 5.36x |
| ↳ /JS | 0.0015x | 0.050x | 12.49x | 0.099x | 0.012x | 0.010x |
| [functions/curried-5-loop-10000](src/core/Test/FunctionsCurried5Loop10000/FunctionsCurried5Loop10000.purs) | 51.48 μs | 390.06 μs | 3950.64 μs | 253.88 μs | 252.87 μs | 50.74 μs |
| ↳ /C | 1.36x | 10.28x | 104.10x | 6.69x | 6.66x | 1.34x |
| ↳ /JS | 0.34x | 2.55x | 25.85x | 1.66x | 1.65x | 0.33x |
| [functions/uncurried-fn5-loop-10000](src/core/Test/FunctionsUncurriedFn5Loop10000/FunctionsUncurriedFn5Loop10000.purs) | 37.17 μs | 358.89 μs | 4723.57 μs | 248.46 μs | 41.63 μs | 51.20 μs |
| ↳ /C | 0.98x | 9.43x | 124.14x | 6.53x | 1.09x | 1.35x |
| ↳ /JS | 0.46x | 4.42x | 58.24x | 3.06x | 0.51x | 0.63x |
| [number/fromString-loop-1000](src/core/Test/NumberFromStringLoop1000/NumberFromStringLoop1000.purs) | 5.60 μs | 37.43 μs | 273.58 μs | 26.80 μs | 23.74 μs | 19.61 μs |
| ↳ /C | 0.46x | 3.09x | 22.55x | 2.21x | 1.96x | 1.62x |
| ↳ /JS | 0.16x | 1.05x | 7.71x | 0.76x | 0.67x | 0.55x |
| [number/show-loop-1000](src/core/Test/NumberShowLoop1000/NumberShowLoop1000.purs) | 1.74 μs | 6.92 μs | 123.59 μs | 39.43 μs | 54.52 μs | 26.58 μs |
| ↳ /C | 0.021x | 0.086x | 1.53x | 0.49x | 0.67x | 0.33x |
| ↳ /JS | 0.026x | 0.10x | 1.82x | 0.58x | 0.80x | 0.39x |
| [foldable/find-last-10000](src/core/Test/FoldableFindLast10000/FoldableFindLast10000.purs) | 4.59 μs | 14.87 μs | 753.58 μs | 10.16 μs | 15.56 μs | 5.21 μs |
| ↳ /C | 1.03x | 3.32x | 168.21x | 2.27x | 3.47x | 1.16x |
| ↳ /JS | 0.020x | 0.066x | 3.32x | 0.045x | 0.069x | 0.023x |
| [array/nub-1000](src/core/Test/ArrayNub1000/ArrayNub1000.purs) | 1.05 μs | 3.22 μs | 2528.95 μs | 10.74 μs | 66.38 μs | 6.16 μs |
| ↳ /C | 2.44x | 7.48x | 5881.27x | 24.97x | 154.36x | 14.32x |
| ↳ /JS | 0.0040x | 0.012x | 9.72x | 0.041x | 0.26x | 0.024x |
| [string/fromCodePointArray-1k](src/core/Test/StringFromCodePointArray1k/StringFromCodePointArray1k.purs) | 0.22 μs | 27.32 μs | 69.89 μs | 5.48 μs | 4.53 μs | 5.31 μs |
| ↳ /C | 0.24x | 29.70x | 75.97x | 5.96x | 4.92x | 5.77x |
| ↳ /JS | 0.0060x | 0.75x | 1.93x | 0.15x | 0.12x | 0.15x |
| [pure/pattern-match-10000](src/core/Test/PurePatternMatch10000/PurePatternMatch10000.purs) | 8.28 μs | 45.37 μs | 969.93 μs | 6.79 μs | 67.18 μs | 7.69 μs |
| ↳ /C | 1.77x | 9.67x | 206.81x | 1.45x | 14.32x | 1.64x |
| ↳ /JS | 0.067x | 0.36x | 7.80x | 0.055x | 0.54x | 0.062x |
| [array/st-push-10000](src/core/Test/ArraySTPush10000/ArraySTPush10000.purs) | 3.67 μs | 25.31 μs | 5574.67 μs | 17.36 μs | 31.86 μs | 16.67 μs |
| ↳ /C | 0.82x | 5.66x | 1247.13x | 3.88x | 7.13x | 3.73x |
| ↳ /JS | 0.0052x | 0.036x | 7.91x | 0.025x | 0.045x | 0.024x |
| [st/array-peek-poke-10000](src/core/Test/STArrayPeekPoke10000/STArrayPeekPoke10000.purs) | 2.26 μs | 8.45 μs | 7724.19 μs | 7.75 μs | 169.18 μs | 8.04 μs |
| ↳ /C | 1.41x | 5.28x | 4827.62x | 4.85x | 105.74x | 5.02x |
| ↳ /JS | 0.0030x | 0.011x | 10.42x | 0.010x | 0.23x | 0.011x |
| [string/uncons-countPrefix-1k](src/core/Test/StringUnconsCountPrefix1k/StringUnconsCountPrefix1k.purs) | 0.73 μs | 4.02 μs | 2271.17 μs | 3.20 μs | 1.72 μs | 0.61 μs |
| ↳ /C | 1.45x | 8.05x | 4542.33x | 6.40x | 3.44x | 1.23x |
| ↳ /JS | 0.077x | 0.43x | 241.10x | 0.34x | 0.18x | 0.065x |
| [foldable/traverse-effect-1000](src/core/Test/FoldableTraverseEffect1000/FoldableTraverseEffect1000.purs) | 0.34 μs | 12.84 μs | 611.18 μs | 0.84 μs | 8.50 μs | 0.85 μs |
| ↳ /C | 1.16x | 44.29x | 2107.52x | 2.90x | 29.29x | 2.91x |
| ↳ /JS | 0.0019x | 0.074x | 3.51x | 0.0048x | 0.049x | 0.0049x |
| [ast/rewrite-10000](src/core/Test/AstRewrite10000/AstRewrite10000.purs) | 35.52 μs | 89.16 μs | 1634.25 μs | 71.33 μs | 95.54 μs | 34.30 μs |
| ↳ /C | 1.30x | 3.26x | 59.69x | 2.61x | 3.49x | 1.25x |
| ↳ /JS | 0.20x | 0.49x | 9.03x | 0.39x | 0.53x | 0.19x |
| [foldable/traverseWithIndex-10000](src/core/Test/FoldableTraverseWithIndex10000/FoldableTraverseWithIndex10000.purs) | 6.09 μs | 101.09 μs | 6266.04 μs | 9.54 μs | 17.72 μs | 9.03 μs |
| ↳ /C | 1.04x | 17.31x | 1072.95x | 1.63x | 3.03x | 1.55x |
| ↳ /JS | 0.0056x | 0.093x | 5.76x | 0.0088x | 0.016x | 0.0083x |
| [string/sort-100](src/core/Test/StringSort100/StringSort100.purs) | 2.18 μs | 10.70 μs | 99.31 μs | 3.52 μs | 1.84 μs | 1.82 μs |
| ↳ /C | 1.16x | 5.69x | 52.82x | 1.87x | 0.98x | 0.97x |
| ↳ /JS | 0.14x | 0.71x | 6.61x | 0.23x | 0.12x | 0.12x |
| [lazy/chain-100](src/core/Test/LazyChain100/LazyChain100.purs) | 13.95 μs | 30.36 μs | 669.42 μs | 110.03 μs | 142.97 μs | 9.40 μs |
| ↳ /C | 1.49x | 3.24x | 71.44x | 11.74x | 15.26x | 1.00x |
| ↳ /JS | 0.12x | 0.27x | 5.93x | 0.98x | 1.27x | 0.083x |
| [either/traverse-either-1000](src/core/Test/EitherTraverse1000/EitherTraverse1000.purs) | 4.69 μs | 19.19 μs | 912.56 μs | 4.39 μs | 4.10 μs | 3.61 μs |
| ↳ /C | 1.49x | 6.09x | 289.70x | 1.39x | 1.30x | 1.15x |
| ↳ /JS | 0.030x | 0.12x | 5.79x | 0.028x | 0.026x | 0.023x |
| [tailrec/tailRecM-either-10000](src/core/Test/TailRecMEither10000/TailRecMEither10000.purs) | 22.21 μs | 748.49 μs | 6362.85 μs | 153.19 μs | 42.47 μs | 40.82 μs |
| ↳ /C | 0.69x | 23.30x | 198.10x | 4.77x | 1.32x | 1.27x |
| ↳ /JS | 0.19x | 6.33x | 53.79x | 1.29x | 0.36x | 0.35x |
| [tailrec/tailRecM-effect-10000](src/core/Test/TailRecMEffect10000/TailRecMEffect10000.purs) | 41.16 μs | 167.18 μs | 7053.06 μs | 45.46 μs | 41.53 μs | 40.23 μs |
| ↳ /C | 1.32x | 5.36x | 226.28x | 1.46x | 1.33x | 1.29x |
| ↳ /JS | 0.067x | 0.27x | 11.49x | 0.074x | 0.068x | 0.066x |
| [list/sort-groupby-2000](src/core/Test/ListSortGroupBy2000/ListSortGroupBy2000.purs) | 27.21 μs | 1259.59 μs | 4628.91 μs | 221.66 μs | 30.96 μs | 16.48 μs |
| ↳ /C | 1.18x | 54.46x | 200.13x | 9.58x | 1.34x | 0.71x |
| ↳ /JS | 0.052x | 2.40x | 8.82x | 0.42x | 0.059x | 0.031x |
| [array/sortWith-records-2000](src/core/Test/ArraySortWithRecords2000/ArraySortWithRecords2000.purs) | 25.28 μs | 1840.98 μs | 4104.34 μs | 38.61 μs | 140.97 μs | 136.14 μs |
| ↳ /C | 0.57x | 41.77x | 93.13x | 0.88x | 3.20x | 3.09x |
| ↳ /JS | 0.050x | 3.65x | 8.15x | 0.077x | 0.28x | 0.27x |
| [array/partition-span-5000](src/core/Test/ArrayPartitionSpan5000/ArrayPartitionSpan5000.purs) | 14.17 μs | 43.57 μs | 477.96 μs | 15.85 μs | 13.51 μs | 4.91 μs |
| ↳ /C | 0.88x | 2.71x | 29.69x | 0.98x | 0.84x | 0.30x |
| ↳ /JS | 0.18x | 0.54x | 5.97x | 0.20x | 0.17x | 0.061x |
| [array/st-splice-sort-5000](src/core/Test/ArraySTSpliceSort5000/ArraySTSpliceSort5000.purs) | 71.55 μs | 497.30 μs | 5991.44 μs | 90.31 μs | 218.69 μs | 84.90 μs |
| ↳ /C | 0.57x | 3.97x | 47.81x | 0.72x | 1.75x | 0.68x |
| ↳ /JS | 0.13x | 0.92x | 11.10x | 0.17x | 0.41x | 0.16x |
| [typeclass/generic-eq-ord-show-2000](src/core/Test/TypeclassGeneric2000/TypeclassGeneric2000.purs) | 28.92 μs | 897.54 μs | 3942.78 μs | 148.32 μs | 19.01 μs | 7.32 μs |
| ↳ /C | 1.49x | 46.29x | 203.34x | 7.65x | 0.98x | 0.38x |
| ↳ /JS | 0.091x | 2.82x | 12.39x | 0.47x | 0.060x | 0.023x |
| [typeclass/polymorphic-dispatch-10000](src/core/Test/TypeclassPolyDispatch10000/TypeclassPolyDispatch10000.purs) | 9.29 μs | 1067.21 μs | 1544.08 μs | 13.49 μs | 34.57 μs | 7.12 μs |
| ↳ /C | 1.35x | 155.57x | 225.08x | 1.97x | 5.04x | 1.04x |
| ↳ /JS | 0.027x | 3.16x | 4.57x | 0.040x | 0.10x | 0.021x |
| [record/builder-rowops-1000](src/core/Test/RecordBuilderRowOps1000/RecordBuilderRowOps1000.purs) | 4.18 μs | 1910.40 μs | 3029.84 μs | 4.54 μs | 142.81 μs | 5.29 μs |
| ↳ /C | 1.58x | 720.90x | 1143.34x | 1.71x | 53.89x | 2.00x |
| ↳ /JS | 0.0093x | 4.25x | 6.74x | 0.010x | 0.32x | 0.012x |
| [int/bits-hash-10000](src/core/Test/IntBitsHash10000/IntBitsHash10000.purs) | 73.73 μs | 187.46 μs | 1754.11 μs | — | 125.30 μs | 122.70 μs |
| ↳ /C | 0.68x | 1.73x | 16.15x | — | 1.15x | 1.13x |
| ↳ /JS | 0.72x | 1.83x | 17.09x | — | 1.22x | 1.20x |
| [foldable/foldM-effect-5000](src/core/Test/FoldableFoldMEffect5000/FoldableFoldMEffect5000.purs) | 16.23 μs | 42.39 μs | 2977.97 μs | 33.71 μs | 29.08 μs | 28.42 μs |
| ↳ /C | 0.59x | 1.53x | 107.39x | 1.22x | 1.05x | 1.02x |
| ↳ /JS | 0.033x | 0.085x | 6.00x | 0.068x | 0.059x | 0.057x |
| [closures/compose-chain-5000](src/core/Test/ClosuresComposeChain5000/ClosuresComposeChain5000.purs) | 8.29 μs | 79.87 μs | 578.04 μs | 29.99 μs | 30.29 μs | 7.72 μs |
| ↳ /C | 1.25x | 12.01x | 86.92x | 4.51x | 4.56x | 1.16x |
| ↳ /JS | 0.12x | 1.20x | 8.71x | 0.45x | 0.46x | 0.12x |
| [transformers/state-except-eval-1000](src/core/Test/TransformersStateExceptEval1000/TransformersStateExceptEval1000.purs) | 2.74 μs | 6361.85 μs | 3011.86 μs | 14.64 μs | 6.20 μs | 2.34 μs |
| ↳ /C | 1.23x | 2852.85x | 1350.61x | 6.56x | 2.78x | 1.05x |
| ↳ /JS | 0.017x | 38.48x | 18.22x | 0.089x | 0.037x | 0.014x |
| [transformers/reader-state-effect-1000](src/core/Test/TransformersReaderStateEffect1000/TransformersReaderStateEffect1000.purs) | 1.94 μs | 10236.71 μs | 13660.12 μs | 1.49 μs | 1.80 μs | 1.81 μs |
| ↳ /C | 1.78x | 9391.48x | 12532.22x | 1.37x | 1.65x | 1.66x |
| ↳ /JS | 0.0060x | 31.43x | 41.94x | 0.0046x | 0.0055x | 0.0055x |
| [map/string-keys-1000](src/core/Test/MapStringKeys1000/MapStringKeys1000.purs) | 36.70 μs | 142.53 μs | 9882.29 μs | 143.18 μs | 54.81 μs | 31.34 μs |
| ↳ /C | 2.36x | 9.16x | 635.11x | 9.20x | 3.52x | 2.01x |
| ↳ /JS | 0.073x | 0.29x | 19.78x | 0.29x | 0.11x | 0.063x |
| [map/composite-key-1000](src/core/Test/MapCompositeKey1000/MapCompositeKey1000.purs) | 35.15 μs | 168.10 μs | 17630.17 μs | 177.43 μs | 35.68 μs | 34.73 μs |
| ↳ /C | 2.53x | 12.10x | 1269.27x | 12.77x | 2.57x | 2.50x |
| ↳ /JS | 0.044x | 0.21x | 21.93x | 0.22x | 0.044x | 0.043x |
| [set/ops-1000](src/core/Test/SetOps1000/SetOps1000.purs) | 11.93 μs | 1402.70 μs | 22146.12 μs | 128.08 μs | 73.83 μs | 3.56 μs |
| ↳ /C | 1.59x | 187.03x | 2952.82x | 17.08x | 9.84x | 0.47x |
| ↳ /JS | 0.014x | 1.64x | 25.82x | 0.15x | 0.086x | 0.0042x |
| [list/pipeline-10000](src/core/Test/ListPipeline10000/ListPipeline10000.purs) | 16.36 μs | 494.66 μs | 5852.27 μs | 93.39 μs | 193.35 μs | 18.60 μs |
| ↳ /C | 1.15x | 34.71x | 410.69x | 6.55x | 13.57x | 1.31x |
| ↳ /JS | 0.056x | 1.70x | 20.13x | 0.32x | 0.67x | 0.064x |
| [string/char-enum-fold-2000](src/core/Test/StringCharEnumFold2000/StringCharEnumFold2000.purs) | 7.57 μs | 80.88 μs | 1436.44 μs | 25.24 μs | 16.92 μs | 6.76 μs |
| ↳ /C | 1.21x | 12.88x | 228.73x | 4.02x | 2.69x | 1.08x |
| ↳ /JS | 0.10x | 1.07x | 18.98x | 0.33x | 0.22x | 0.089x |
| [string/regex-replace-fn-500](src/core/Test/StringRegexReplaceFn500/StringRegexReplaceFn500.purs) | 191.58 μs | 592.25 μs | 2259.41 μs | 410.81 μs | 365.72 μs | 360.77 μs |
| ↳ /C | 0.34x | 1.05x | 3.99x | 0.73x | 0.65x | 0.64x |
| ↳ /JS | 0.63x | 1.96x | 7.46x | 1.36x | 1.21x | 1.19x |
| [transformers/writer-tell-1000](src/core/Test/TransformersWriterTell1000/TransformersWriterTell1000.purs) | 6.66 μs | 1197.38 μs | 2015.62 μs | 18.81 μs | 9.47 μs | 4.63 μs |
| ↳ /C | 1.64x | 294.92x | 496.46x | 4.63x | 2.33x | 1.14x |
| ↳ /JS | 0.11x | 19.67x | 33.12x | 0.31x | 0.16x | 0.076x |
| [graph/bfs-topo-500](src/core/Test/GraphBfsTopo500/GraphBfsTopo500.purs) | 3.97 μs | 673.10 μs | 5299.62 μs | 36.35 μs | 39.09 μs | 2.01 μs |
| ↳ /C | 2.40x | 407.94x | 3211.89x | 22.03x | 23.69x | 1.22x |
| ↳ /JS | 0.012x | 2.01x | 15.81x | 0.11x | 0.12x | 0.0060x |
| [map/union-with-asymmetric-2000](src/core/Test/MapUnionWithAsymmetric2000/MapUnionWithAsymmetric2000.purs) | 31.02 μs | 74.85 μs | 55360.83 μs | 906.32 μs | 39.03 μs | 38.39 μs |
| ↳ /C | 1.87x | 4.52x | 3341.03x | 54.70x | 2.36x | 2.32x |
| ↳ /JS | 0.019x | 0.045x | 33.31x | 0.55x | 0.023x | 0.023x |
| [ast/traverse-state-2000](src/core/Test/AstTraverseState2000/AstTraverseState2000.purs) | 19.72 μs | 1264.29 μs | 5577.15 μs | 129.11 μs | 44.79 μs | 38.65 μs |
| ↳ /C | 1.34x | 85.83x | 378.62x | 8.76x | 3.04x | 2.62x |
| ↳ /JS | 0.062x | 3.98x | 17.57x | 0.41x | 0.14x | 0.12x |
| [parser/combinator-expr-100](src/core/Test/ParserCombinatorExpr100/ParserCombinatorExpr100.purs) | 5.07 μs | 591.55 μs | 6404.44 μs | 57.19 μs | 16.71 μs | 4.49 μs |
| ↳ /C | 2.06x | 240.47x | 2603.43x | 23.25x | 6.79x | 1.82x |
| ↳ /JS | 0.0084x | 0.98x | 10.61x | 0.095x | 0.028x | 0.0074x |
| [list/sort-guard-struct-1000](src/core/Test/ListSortGuardStruct1000/ListSortGuardStruct1000.purs) | 13.54 μs | 187.60 μs | 13504.04 μs | 445.74 μs | 40.55 μs | 27.56 μs |
| ↳ /C | 2.63x | 36.50x | 2627.25x | 86.72x | 7.89x | 5.36x |
| ↳ /JS | 0.015x | 0.21x | 15.41x | 0.51x | 0.046x | 0.031x |
| [perceus/rbtree-ck-2000](src/core/Test/PerceusRBTreeCk2000/PerceusRBTreeCk2000.purs) | 117.79 μs | 402.81 μs | 15902.33 μs | 212.41 μs | 370.74 μs | 158.57 μs |
| ↳ /C | 1.56x | 5.34x | 211.00x | 2.82x | 4.92x | 2.10x |
| ↳ /JS | 0.13x | 0.46x | 18.13x | 0.24x | 0.42x | 0.18x |
| [perceus/deriv-6](src/core/Test/PerceusDeriv6/PerceusDeriv6.purs) | 101.45 μs | 323.53 μs | 4553.81 μs | 188.38 μs | 166.50 μs | 95.56 μs |
| ↳ /C | 1.61x | 5.15x | 72.44x | 3.00x | 2.65x | 1.52x |
| ↳ /JS | 0.20x | 0.65x | 9.09x | 0.38x | 0.33x | 0.19x |
| [perceus/cfold-12](src/core/Test/PerceusCFold12/PerceusCFold12.purs) | 243.22 μs | 555.06 μs | 5641.06 μs | 379.01 μs | 407.91 μs | 219.19 μs |
| ↳ /C | 1.44x | 3.28x | 33.34x | 2.24x | 2.41x | 1.30x |
| ↳ /JS | 0.46x | 1.06x | 10.73x | 0.72x | 0.78x | 0.42x |
| [perceus/nqueens-9](src/core/Test/PerceusNQueens9/PerceusNQueens9.purs) | 326.82 μs | 1496.36 μs | 166440.62 μs | 406.11 μs | 555.38 μs | 307.81 μs |
| ↳ /C | 0.99x | 4.52x | 502.94x | 1.23x | 1.68x | 0.93x |
| ↳ /JS | 0.15x | 0.68x | 75.45x | 0.18x | 0.25x | 0.14x |
| [perceus/quicksort-st-4000](src/core/Test/PerceusQuicksortST4000/PerceusQuicksortST4000.purs) | 89.44 μs | 87404.75 μs | 78337.46 μs | 110.64 μs | 177.28 μs | 78.75 μs |
| ↳ /C | 1.27x | 1238.55x | 1110.06x | 1.57x | 2.51x | 1.12x |
| ↳ /JS | 0.0097x | 9.50x | 8.51x | 0.012x | 0.019x | 0.0086x |
| [vm/stack-machine-5000](src/core/Test/VmStackMachine5000/VmStackMachine5000.purs) | 10.59 μs | 995.99 μs | 7736.92 μs | 5.72 μs | 12.59 μs | 5.79 μs |
| ↳ /C | 1.86x | 175.00x | 1359.40x | 1.00x | 2.21x | 1.02x |
| ↳ /JS | 0.011x | 1.04x | 8.11x | 0.0060x | 0.013x | 0.0061x |
| [vm/brainfuck-interp](src/core/Test/VmBrainfuckInterp/VmBrainfuckInterp.purs) | 36.95 μs | 2382.31 μs | 25251.50 μs | 27.62 μs | 78.83 μs | 23.38 μs |
| ↳ /C | 1.00x | 64.41x | 682.76x | 0.75x | 2.13x | 0.63x |
| ↳ /JS | 0.013x | 0.82x | 8.64x | 0.0095x | 0.027x | 0.0080x |
| [dsl/expr-eval-500](src/core/Test/DslExprEval500/DslExprEval500.purs) | 116.25 μs | 828.59 μs | 32601.83 μs | 1114.36 μs | 185.95 μs | 55.58 μs |
| ↳ /C | 2.42x | 17.28x | 679.87x | 23.24x | 3.88x | 1.16x |
| ↳ /JS | 0.078x | 0.56x | 21.96x | 0.75x | 0.13x | 0.037x |
| [dsl/regex-deriv-500](src/core/Test/DslRegexDeriv500/DslRegexDeriv500.purs) | 216.11 μs | 764.68 μs | 11683.67 μs | 248.27 μs | 420.31 μs | 210.63 μs |
| ↳ /C | 1.77x | 6.25x | 95.43x | 2.03x | 3.43x | 1.72x |
| ↳ /JS | 0.14x | 0.49x | 7.54x | 0.16x | 0.27x | 0.14x |
| [dsl/free-run-2000](src/core/Test/DslFreeRun2000/DslFreeRun2000.purs) | 11.68 μs | 172.16 μs | 2975.62 μs | 223.07 μs | 237.41 μs | 7.15 μs |
| ↳ /C | 2.16x | 31.87x | 550.90x | 41.30x | 43.95x | 1.32x |
| ↳ /JS | 0.058x | 0.85x | 14.74x | 1.10x | 1.18x | 0.035x |
| [dp/edit-distance-80](src/core/Test/DpEditDistance80/DpEditDistance80.purs) | 15.46 μs | 10982.29 μs | 31671.75 μs | 19.81 μs | 100.36 μs | 18.62 μs |
| ↳ /C | 1.38x | 979.95x | 2826.06x | 1.77x | 8.96x | 1.66x |
| ↳ /JS | 0.0043x | 3.08x | 8.90x | 0.0056x | 0.028x | 0.0052x |
| [dp/matrix-chain-40](src/core/Test/DpMatrixChain40/DpMatrixChain40.purs) | 9.26 μs | 9777.38 μs | 17624.17 μs | 11.70 μs | 18.54 μs | 7.41 μs |
| ↳ /C | 2.42x | 2558.99x | 4612.69x | 3.06x | 4.85x | 1.94x |
| ↳ /JS | 0.0054x | 5.70x | 10.28x | 0.0068x | 0.011x | 0.0043x |
| [dp/wildcard-match-100](src/core/Test/DpWildcardMatch100/DpWildcardMatch100.purs) | 62.34 μs | 31081.33 μs | 59217.00 μs | 77.12 μs | 404.34 μs | 66.33 μs |
| ↳ /C | 1.55x | 775.37x | 1477.25x | 1.92x | 10.09x | 1.65x |
| ↳ /JS | 0.012x | 6.17x | 11.75x | 0.015x | 0.080x | 0.013x |
| [sim/game-of-life-32](src/core/Test/SimGameOfLife32/SimGameOfLife32.purs) | 63.22 μs | 4898.88 μs | 97129.04 μs | 83.42 μs | 117.68 μs | 46.25 μs |
| ↳ /C | 2.39x | 185.33x | 3674.45x | 3.16x | 4.45x | 1.75x |
| ↳ /JS | 0.0059x | 0.46x | 9.04x | 0.0078x | 0.011x | 0.0043x |
| [game/sudoku-solver](src/core/Test/GameSudokuSolver/GameSudokuSolver.purs) | 74.43 μs | 1958.54 μs | 61580.33 μs | 63.61 μs | 220.39 μs | 44.63 μs |
| ↳ /C | 1.96x | 51.69x | 1625.38x | 1.68x | 5.82x | 1.18x |
| ↳ /JS | 0.014x | 0.38x | 11.95x | 0.012x | 0.043x | 0.0087x |
| [graph/grid-dijkstra-24](src/core/Test/GraphGridDijkstra24/GraphGridDijkstra24.purs) | 13.74 μs | 7047.50 μs | 10163.50 μs | 14.25 μs | 18.03 μs | 8.22 μs |
| ↳ /C | 2.39x | 1223.68x | 1764.72x | 2.47x | 3.13x | 1.43x |
| ↳ /JS | 0.012x | 6.38x | 9.20x | 0.013x | 0.016x | 0.0074x |
| [graph/kruskal-uf-1000](src/core/Test/GraphKruskalUf1000/GraphKruskalUf1000.purs) | 51.87 μs | 1109.38 μs | 11532.79 μs | 67.63 μs | 219.46 μs | 80.55 μs |
| ↳ /C | 0.96x | 20.60x | 214.13x | 1.26x | 4.07x | 1.50x |
| ↳ /JS | 0.041x | 0.87x | 9.08x | 0.053x | 0.17x | 0.063x |
| [graph/huffman-tree-1000](src/core/Test/GraphHuffmanTree1000/GraphHuffmanTree1000.purs) | 16.72 μs | 5550.88 μs | 5055.23 μs | 15.12 μs | 22.73 μs | 6.41 μs |
| ↳ /C | 3.97x | 1317.21x | 1199.60x | 3.59x | 5.39x | 1.52x |
| ↳ /JS | 0.043x | 14.36x | 13.08x | 0.039x | 0.059x | 0.017x |
| [graph/word-ladder-bfs](src/core/Test/GraphWordLadderBfs/GraphWordLadderBfs.purs) | 19.14 μs | 1112.45 μs | 5492.96 μs | 100.19 μs | 116.37 μs | 9.02 μs |
| ↳ /C | 5.13x | 298.15x | 1472.17x | 26.85x | 31.19x | 2.42x |
| ↳ /JS | 0.027x | 1.58x | 7.80x | 0.14x | 0.17x | 0.013x |
| [geom/rect-sweep-500](src/core/Test/GeomRectSweep500/GeomRectSweep500.purs) | 37.90 μs | 1443.51 μs | 37799.12 μs | 48.36 μs | 212.04 μs | 43.24 μs |
| ↳ /C | 1.87x | 71.38x | 1869.15x | 2.39x | 10.49x | 2.14x |
| ↳ /JS | 0.012x | 0.47x | 12.18x | 0.016x | 0.068x | 0.014x |
| [cache/lru-2000](src/core/Test/CacheLru2000/CacheLru2000.purs) | 11.35 μs | 601.60 μs | 10993.96 μs | 161.33 μs | 154.19 μs | 5.96 μs |
| ↳ /C | 2.85x | 151.01x | 2759.61x | 40.50x | 38.70x | 1.50x |
| ↳ /JS | 0.021x | 1.11x | 20.29x | 0.30x | 0.28x | 0.011x |
| [cache/lfu-2000](src/core/Test/CacheLfu2000/CacheLfu2000.purs) | 24.00 μs | 756.74 μs | 11708.29 μs | 170.08 μs | 158.91 μs | 16.47 μs |
| ↳ /C | 2.68x | 84.38x | 1305.53x | 18.96x | 17.72x | 1.84x |
| ↳ /JS | 0.040x | 1.26x | 19.49x | 0.28x | 0.26x | 0.027x |
| [trie/prefix-scores-1000](src/core/Test/TriePrefixScores1000/TriePrefixScores1000.purs) | 20.12 μs | 13632.75 μs | 15255.25 μs | 19.03 μs | 37.30 μs | 11.84 μs |
| ↳ /C | 2.86x | 1938.34x | 2169.03x | 2.71x | 5.30x | 1.68x |
| ↳ /JS | 0.012x | 8.40x | 9.40x | 0.012x | 0.023x | 0.0073x |
| [bits/bloom-filter-5000](src/core/Test/BitsBloomFilter5000/BitsBloomFilter5000.purs) | 11.70 μs | 1271.95 μs | 13143.54 μs | 11.66 μs | 18.99 μs | 14.11 μs |
| ↳ /C | 2.35x | 255.26x | 2637.72x | 2.34x | 3.81x | 2.83x |
| ↳ /JS | 0.0095x | 1.03x | 10.67x | 0.0095x | 0.015x | 0.011x |
| [algo/sliding-window-5000](src/core/Test/AlgoSlidingWindow5000/AlgoSlidingWindow5000.purs) | 34.73 μs | 843861.62 μs | 30186.08 μs | 29.17 μs | 48.00 μs | 21.56 μs |
| ↳ /C | 1.91x | 46328.24x | 1657.22x | 1.60x | 2.63x | 1.18x |
| ↳ /JS | 0.012x | 287.83x | 10.30x | 0.0099x | 0.016x | 0.0074x |
| [num/dot-product-5000](src/core/Test/NumDotProduct5000/NumDotProduct5000.purs) | 19.82 μs | 655300.08 μs | 9062.42 μs | 23.79 μs | 23.44 μs | 15.12 μs |
| ↳ /C | 1.92x | 63640.68x | 880.11x | 2.31x | 2.28x | 1.47x |
| ↳ /JS | 0.032x | 1073.74x | 14.85x | 0.039x | 0.038x | 0.025x |
| [num/n-body-50](src/core/Test/NumNBody50/NumNBody50.purs) | 26.00 μs | 2499.35 μs | 14099.50 μs | 67.49 μs | 136.81 μs | 23.22 μs |
| ↳ /C | 1.31x | 126.30x | 712.49x | 3.41x | 6.91x | 1.17x |
| ↳ /JS | 0.041x | 3.91x | 22.06x | 0.11x | 0.21x | 0.036x |
| [num/kmeans-200](src/core/Test/NumKMeans200/NumKMeans200.purs) | 21.17 μs | 1910.85 μs | 30441.17 μs | 32.83 μs | 60.48 μs | 21.31 μs |
| ↳ /C | 2.53x | 228.16x | 3634.77x | 3.92x | 7.22x | 2.54x |
| ↳ /JS | 0.0070x | 0.64x | 10.12x | 0.011x | 0.020x | 0.0071x |
| [num/image-blur-32](src/core/Test/NumImageBlur32/NumImageBlur32.purs) | 3.27 μs | 343.39 μs | 6762.17 μs | 6.85 μs | 7.49 μs | 4.53 μs |
| ↳ /C | 1.45x | 151.92x | 2991.77x | 3.03x | 3.31x | 2.00x |
| ↳ /JS | 0.0048x | 0.51x | 9.95x | 0.010x | 0.011x | 0.0067x |
| [num/matmul-24](src/core/Test/NumMatMul24/NumMatMul24.purs) | 4.18 μs | 38284.12 μs | 13070.67 μs | 13.29 μs | 20.34 μs | 4.78 μs |
| ↳ /C | 1.52x | 13994.80x | 4778.00x | 4.86x | 7.43x | 1.75x |
| ↳ /JS | 0.0035x | 31.83x | 10.87x | 0.011x | 0.017x | 0.0040x |
| [text/json-printer-500](src/core/Test/TextJsonPrinter500/TextJsonPrinter500.purs) | 33.94 μs | 158.16 μs | 34670.50 μs | 68.58 μs | 52.68 μs | 23.84 μs |
| ↳ /C | 1.33x | 6.17x | 1353.61x | 2.68x | 2.06x | 0.93x |
| ↳ /JS | 0.28x | 1.31x | 288.21x | 0.57x | 0.44x | 0.20x |
| [text/json-diff-200](src/core/Test/TextJsonDiff200/TextJsonDiff200.purs) | 39.10 μs | 181.57 μs | 2372.10 μs | 136.15 μs | 60.34 μs | 20.00 μs |
| ↳ /C | 2.76x | 12.81x | 167.32x | 9.60x | 4.26x | 1.41x |
| ↳ /JS | 0.18x | 0.84x | 10.92x | 0.63x | 0.28x | 0.092x |
| [text/csv-report-500](src/core/Test/TextCsvReport500/TextCsvReport500.purs) | 21.70 μs | 975.12 μs | 6631.69 μs | 261.96 μs | 86.92 μs | 9.20 μs |
| ↳ /C | 3.23x | 145.28x | 988.05x | 39.03x | 12.95x | 1.37x |
| ↳ /JS | 0.048x | 2.18x | 14.80x | 0.58x | 0.19x | 0.021x |
| [text/markdown-render-200](src/core/Test/TextMarkdownRender200/TextMarkdownRender200.purs) | 68.65 μs | 409.50 μs | 91093.96 μs | 135.34 μs | 76.12 μs | 39.85 μs |
| ↳ /C | 1.98x | 11.80x | 2625.54x | 3.90x | 2.19x | 1.15x |
| ↳ /JS | 0.27x | 1.63x | 363.34x | 0.54x | 0.30x | 0.16x |
| [text/lz77-rle-1000](src/core/Test/TextLz77Rle1000/TextLz77Rle1000.purs) | 18.65 μs | 106145.08 μs | 9380.69 μs | 17.35 μs | 13.11 μs | 11.35 μs |
| ↳ /C | 2.74x | 15606.66x | 1379.26x | 2.55x | 1.93x | 1.67x |
| ↳ /JS | 0.032x | 179.97x | 15.90x | 0.029x | 0.022x | 0.019x |
| [app/inventory-reducer-2000](src/core/Test/AppInventoryReducer2000/AppInventoryReducer2000.purs) | 11.03 μs | 831.21 μs | 8357.42 μs | 89.56 μs | 230.60 μs | 16.75 μs |
| ↳ /C | 0.93x | 70.45x | 708.33x | 7.59x | 19.54x | 1.42x |
| ↳ /JS | 0.021x | 1.55x | 15.57x | 0.17x | 0.43x | 0.031x |
| [app/order-book-1000](src/core/Test/AppOrderBook1000/AppOrderBook1000.purs) | 29.57 μs | 1062.30 μs | 4346.95 μs | 42.92 μs | 59.37 μs | 9.91 μs |
| ↳ /C | 3.23x | 116.11x | 475.13x | 4.69x | 6.49x | 1.08x |
| ↳ /JS | 0.11x | 3.80x | 15.56x | 0.15x | 0.21x | 0.035x |
| [app/bank-ledger-2000](src/core/Test/AppBankLedger2000/AppBankLedger2000.purs) | 35.59 μs | 1025.26 μs | 15358.54 μs | 57.52 μs | 271.43 μs | 22.78 μs |
| ↳ /C | 1.58x | 45.46x | 681.06x | 2.55x | 12.04x | 1.01x |
| ↳ /JS | 0.035x | 1.01x | 15.09x | 0.057x | 0.27x | 0.022x |
| [app/sales-join-1000](src/core/Test/AppSalesJoin1000/AppSalesJoin1000.purs) | 7.35 μs | 355.98 μs | 5427.75 μs | 24.94 μs | 58.87 μs | 5.21 μs |
| ↳ /C | 3.05x | 147.49x | 2248.84x | 10.33x | 24.39x | 2.16x |
| ↳ /JS | 0.022x | 1.07x | 16.32x | 0.075x | 0.18x | 0.016x |
| [app/spreadsheet-eval-200](src/core/Test/AppSpreadsheetEval200/AppSpreadsheetEval200.purs) | 3.47 μs | 47.92 μs | 781.56 μs | 3.01 μs | 4.09 μs | 2.00 μs |
| ↳ /C | 2.69x | 37.03x | 603.96x | 2.32x | 3.16x | 1.54x |
| ↳ /JS | 0.035x | 0.49x | 7.94x | 0.031x | 0.042x | 0.020x |
| [optics/profunctor-lens-2000](src/core/Test/OpticsProfunctor2000/OpticsProfunctor2000.purs) | 27.16 μs | 40726.71 μs | — | — | 359.06 μs | 35.60 μs |
| ↳ /C | 1.12x | 1685.71x | — | — | 14.86x | 1.47x |
| ↳ /JS | 0.0027x | 3.98x | — | — | 0.035x | 0.0035x |
| [mtl/tagless-appm-2000](src/core/Test/MtlTaglessAppM2000/MtlTaglessAppM2000.purs) | 11.16 μs | 6410.08 μs | — | — | 226.14 μs | 6.53 μs |
| ↳ /C | 1.28x | 735.10x | — | — | 25.93x | 0.75x |
| ↳ /JS | 0.013x | 7.74x | — | — | 0.27x | 0.0079x |
| [rowtolist/record-codec-2000](src/core/Test/RowToListCodec2000/RowToListCodec2000.purs) | 72.32 μs | 8467.02 μs | — | — | 61.80 μs | 50.82 μs |
| ↳ /C | 1.15x | 134.93x | — | — | 0.98x | 0.81x |
| ↳ /JS | 0.030x | 3.53x | — | — | 0.026x | 0.021x |
| [variant/open-dispatch-2000](src/core/Test/VariantDispatch2000/VariantDispatch2000.purs) | 29.31 μs | 8051.58 μs | — | — | 19.98 μs | 17.91 μs |
| ↳ /C | 0.89x | 245.03x | — | — | 0.61x | 0.54x |
| ↳ /JS | 0.015x | 4.18x | — | — | 0.010x | 0.0093x |
| [fold/existential-stream-2000](src/core/Test/FoldStream2000/FoldStream2000.purs) | 258.31 μs | 14341.08 μs | — | — | 573.33 μs | 211.38 μs |
| ↳ /C | 1.18x | 65.63x | — | — | 2.62x | 0.97x |
| ↳ /JS | 0.057x | 3.18x | — | — | 0.13x | 0.047x |
| **Total Stable** | <strong>23.24 ms</strong> | <strong>2662.82 ms</strong> | <strong>6084.57 ms</strong> (n=146/151) | <strong>37.97 ms</strong> (n=143/151) | <strong>211.55 ms</strong> | <strong>39.36 ms</strong> |
| ↳ /C | <strong>0.93x</strong> | <strong>106.37x</strong> | <strong>246.47x</strong> | <strong>5.11x</strong> | <strong>8.45x</strong> | <strong>1.57x</strong> |
| ↳ μ/C | <strong>1.46x</strong> | <strong>157803.47x</strong> | <strong>3644368.09x</strong> | <strong>80757.88x</strong> | <strong>369642.73x</strong> | <strong>14849.16x</strong> |
| ↳ Q₂/C | <strong>1.34x</strong> | <strong>34.71x</strong> | <strong>657.49x</strong> | <strong>3.88x</strong> | <strong>5.30x</strong> | <strong>1.66x</strong> |
| ↳ Q₄/C | <strong>5.13x</strong> | <strong>22755122.94x</strong> | <strong>447691294.08x</strong> | <strong>9208022.81x</strong> | <strong>42085431.07x</strong> | <strong>2203962.63x</strong> |
| ↳ G/C | <strong>1.17x</strong> | <strong>58.11x</strong> | <strong>808.01x</strong> | <strong>7.92x</strong> | <strong>12.94x</strong> | <strong>3.35x</strong> |
| ↳ /JS | <strong>0.068x</strong> | <strong>7.82x</strong> | <strong>18.97x</strong> | <strong>0.18x</strong> | <strong>0.62x</strong> | <strong>0.12x</strong> |
| ↳ μ/JS | <strong>0.081x</strong> | <strong>13.30x</strong> | <strong>23.87x</strong> | <strong>0.87x</strong> | <strong>2.82x</strong> | <strong>2.54x</strong> |
| ↳ Q₂/JS | <strong>0.026x</strong> | <strong>1.03x</strong> | <strong>10.86x</strong> | <strong>0.14x</strong> | <strong>0.22x</strong> | <strong>0.045x</strong> |
| ↳ Q₄/JS | <strong>0.86x</strong> | <strong>1073.74x</strong> | <strong>363.34x</strong> | <strong>83.78x</strong> | <strong>359.60x</strong> | <strong>364.22x</strong> |
| ↳ G/JS | <strong>0.016x</strong> | <strong>0.81x</strong> | <strong>11.30x</strong> | <strong>0.10x</strong> | <strong>0.18x</strong> | <strong>0.047x</strong> |
|  | <div align="center">**WIP**<br>↓</div> |  |  |  |  |  |
| [array/record-pipeline](src/core/Test/ArrayRecordPipeline/ArrayRecordPipeline.purs) | 124.29 μs | — | — | — | — | — |
| ↳ /C | 2.92x | — | — | — | — | — |
| ↳ /JS | 0.17x | — | — | — | — | — |
| [crypto/sha3-256](src/core/Test/CryptoSha3256/CryptoSha3256.purs) | 79.86 μs | — | — | — | — | — |
| ↳ /C | 2.95x | — | — | — | — | — |
| ↳ /JS | 0.60x | — | — | — | — | — |
| **Total WIP** | <strong>0.20 ms</strong> | — | — | — | — | — |
| ↳ /C | <strong>2.93x</strong> | — | — | — | — | — |
| ↳ μ/C | <strong>2.93x</strong> | — | — | — | — | — |
| ↳ Q₂/C | <strong>2.93x</strong> | — | — | — | — | — |
| ↳ Q₄/C | <strong>2.95x</strong> | — | — | — | — | — |
| ↳ G/C | <strong>2.93x</strong> | — | — | — | — | — |
| ↳ /JS | <strong>0.24x</strong> | — | — | — | — | — |
| ↳ μ/JS | <strong>0.38x</strong> | — | — | — | — | — |
| ↳ Q₂/JS | <strong>0.38x</strong> | — | — | — | — | — |
| ↳ Q₄/JS | <strong>0.60x</strong> | — | — | — | — | — |
| ↳ G/JS | <strong>0.32x</strong> | — | — | — | — | — |
| **Total** | <strong>23.44 ms</strong> | <strong>2662.82 ms</strong> (n=151/153) | <strong>6084.57 ms</strong> (n=146/153) | <strong>37.97 ms</strong> (n=143/153) | <strong>211.55 ms</strong> (n=151/153) | <strong>39.36 ms</strong> (n=151/153) |
| ↳ /C | <strong>0.93x</strong> | <strong>106.37x</strong> | <strong>246.47x</strong> | <strong>5.11x</strong> | <strong>8.45x</strong> | <strong>1.57x</strong> |
| ↳ μ/C | <strong>1.48x</strong> | <strong>157803.47x</strong> | <strong>3644368.09x</strong> | <strong>80757.88x</strong> | <strong>369642.73x</strong> | <strong>14849.16x</strong> |
| ↳ Q₂/C | <strong>1.36x</strong> | <strong>34.71x</strong> | <strong>657.49x</strong> | <strong>3.88x</strong> | <strong>5.30x</strong> | <strong>1.66x</strong> |
| ↳ Q₄/C | <strong>5.13x</strong> | <strong>22755122.94x</strong> | <strong>447691294.08x</strong> | <strong>9208022.81x</strong> | <strong>42085431.07x</strong> | <strong>2203962.63x</strong> |
| ↳ G/C | <strong>1.19x</strong> | <strong>58.11x</strong> | <strong>808.01x</strong> | <strong>7.92x</strong> | <strong>12.94x</strong> | <strong>3.35x</strong> |
| ↳ /JS | <strong>0.068x</strong> | <strong>7.82x</strong> | <strong>18.97x</strong> | <strong>0.18x</strong> | <strong>0.62x</strong> | <strong>0.12x</strong> |
| ↳ μ/JS | <strong>0.085x</strong> | <strong>13.30x</strong> | <strong>23.87x</strong> | <strong>0.87x</strong> | <strong>2.82x</strong> | <strong>2.54x</strong> |
| ↳ Q₂/JS | <strong>0.027x</strong> | <strong>1.03x</strong> | <strong>10.86x</strong> | <strong>0.14x</strong> | <strong>0.22x</strong> | <strong>0.045x</strong> |
| ↳ Q₄/JS | <strong>0.86x</strong> | <strong>1073.74x</strong> | <strong>363.34x</strong> | <strong>83.78x</strong> | <strong>359.60x</strong> | <strong>364.22x</strong> |
| ↳ G/JS | <strong>0.017x</strong> | <strong>0.81x</strong> | <strong>11.30x</strong> | <strong>0.10x</strong> | <strong>0.18x</strong> | <strong>0.047x</strong> |

</details>

#### Scheme

![Scheme core benchmarks total (lower is better)](docs/assets/charts/core-scheme.svg?v=9f49d4c5)

![Scheme core benchmarks ratio vs C (lower is better)](docs/assets/charts/core-scheme-ratio-c.svg?v=6e3defb6)

![Scheme core benchmarks ratio vs JS (lower is better)](docs/assets/charts/core-scheme-ratio-js.svg?v=08586ed5)

<details>
<summary>Detailed results</summary>

Scheme Benchmark        | Hand-written PureScript<br>↓<br>[pscm](https://github.com/purescm/purescm)<br>↓<br>Scheme<br>↓<br>Chez-O3 | Hand-written FP-style Scheme FFI<br>↓<br>[pscm](https://github.com/purescm/purescm)<br>↓<br>Scheme<br>↓<br>Chez-O3 | Hand-written Scheme FFI<br>↓<br>[pscm](https://github.com/purescm/purescm)<br>↓<br>Scheme<br>↓<br>Chez-O3 |
----------------------- | ----------------| -------------------------- | -------------------------------- |
| [AST Evaluation](src/core/Test/AstTree/AstTree.purs) | 0.074 μs | 0.076 μs | 0.069 μs |
| ↳ /C | 0.76x | 0.78x | 0.71x |
| ↳ /JS | 0.29x | 0.29x | 0.27x |
| [Fibonacci](src/core/Test/Fib/Fib.purs) | 0.15 μs | 0.15 μs | 0.14 μs |
| ↳ /C | 1.89x | 1.89x | 1.85x |
| ↳ /JS | 0.49x | 0.49x | 0.48x |
| [List Processing](src/core/Test/ListOps/ListOps.purs) | 6.35 μs | 3.76 μs | 2.84 μs |
| ↳ /C | 5448.91x | 3224.57x | 2432.51x |
| ↳ /JS | 0.74x | 0.44x | 0.33x |
| [Tail Call Optimization](src/core/Test/TCO/TCO.purs) | 277.12 μs | 322.34 μs | 329.88 μs |
| ↳ /C | 8.55x | 9.94x | 10.18x |
| ↳ /JS | 1.48x | 1.72x | 1.76x |
| [Deep Record Updates](src/core/Test/Records/Records.purs) | 228.44 μs | 48.07 μs | 43.57 μs |
| ↳ /C | 70.64x | 14.87x | 13.48x |
| ↳ /JS | 3.07x | 0.65x | 0.59x |
| [Ackermann](src/core/Test/Ackermann/Ackermann.purs) | 16.99 μs | 9.07 μs | 9.14 μs |
| ↳ /C | 1.04x | 0.56x | 0.56x |
| ↳ /JS | 0.25x | 0.14x | 0.14x |
| [Church Numerals](src/core/Test/Church/Church.purs) | 237.12 μs | 235.53 μs | 62.26 μs |
| ↳ /C | 209925.39x | 208514.45x | 55116.48x |
| ↳ /JS | 0.19x | 0.19x | 0.049x |
| [Prime Sieve](src/core/Test/Primes/Primes.purs) | 37.49 μs | 22.68 μs | 0.80 μs |
| ↳ /C | 507.85x | 307.19x | 10.82x |
| ↳ /JS | 0.65x | 0.39x | 0.014x |
| [Red-Black Tree](src/core/Test/RBTree/RBTree.purs) | 22551.00 μs | 15428.00 μs | 11970.00 μs |
| ↳ /C | 6.23x | 4.26x | 3.30x |
| ↳ /JS | 0.27x | 0.18x | 0.14x |
| [Polymorphism](src/core/Test/Polymorphism/Polymorphism.purs) | 17812.00 μs | 27373.00 μs | 6730.50 μs |
| ↳ /C | 15395971.74x | 23660113.09x | 5817571.74x |
| ↳ /JS | 1.50x | 2.31x | 0.57x |
| [State Monad](src/core/Test/StateMonad/StateMonad.purs) | 1.70 μs | 2.02 μs | 0.84 μs |
| ↳ /C | 1498.65x | 1783.70x | 740.40x |
| ↳ /JS | 0.036x | 0.043x | 0.018x |
| [Lazy Evaluation](src/core/Test/LazyEvaluation/LazyEvaluation.purs) | 2989.50 μs | 1964.00 μs | 0.61 μs |
| ↳ /C | 2633663.14x | 1730227.26x | 537.16x |
| ↳ /JS | 0.21x | 0.14x | 0.000043x |
| [Array Processing](src/core/Test/ArrayOps/ArrayOps.purs) | 7.29 μs | 5.04 μs | 2.79 μs |
| ↳ /C | 5267.45x | 3642.03x | 2017.84x |
| ↳ /JS | 1.03x | 0.71x | 0.39x |
| [RowToList](src/core/Test/RowToList/RowToList.purs) | 0.0010 μs | 0.015 μs | 0.0010 μs |
| ↳ /C | 0.86x | 12.60x | 0.86x |
| ↳ /JS | 0.028x | 0.41x | 0.028x |
| [array/map-10000](src/core/Test/ArrayMap10000/ArrayMap10000.purs) | — | — | — |
| [array/filter-10000](src/core/Test/ArrayFilter10000/ArrayFilter10000.purs) | — | — | — |
| [array/foldl-sum-10000](src/core/Test/ArrayFoldlSum10000/ArrayFoldlSum10000.purs) | — | — | — |
| [array/sort-descending-10000](src/core/Test/ArraySortDescending10000/ArraySortDescending10000.purs) | — | — | — |
| [array/eq-neq-last-10000](src/core/Test/ArrayEqNeqLast10000/ArrayEqNeqLast10000.purs) | — | — | — |
| [array/append-1000](src/core/Test/ArrayAppend1000/ArrayAppend1000.purs) | — | — | — |
| [foldable/traverse-maybe-1000](src/core/Test/TraverseMaybe1000/TraverseMaybe1000.purs) | — | — | — |
| [foldable/traverse-maybe-fail-first-1000](src/core/Test/TraverseMaybeFailFirst1000/TraverseMaybeFailFirst1000.purs) | — | — | — |
| [foldable/traverse-maybe-fail-last-1000](src/core/Test/TraverseMaybeFailLast1000/TraverseMaybeFailLast1000.purs) | — | — | — |
| [string/cu-length-unicode-1000](src/core/Test/StringCodeUnitsLengthUnicode1000/StringCodeUnitsLengthUnicode1000.purs) | — | — | — |
| [string/cp-length-unicode-1000](src/core/Test/StringCodePointsLengthUnicode1000/StringCodePointsLengthUnicode1000.purs) | — | — | — |
| [string/indexOf-hit-10000](src/core/Test/StringIndexOfHit10000/StringIndexOfHit10000.purs) | — | — | — |
| [string/indexOf-miss-10000](src/core/Test/StringIndexOfMiss10000/StringIndexOfMiss10000.purs) | — | — | — |
| [string/cp-take-unicode-1500](src/core/Test/StringTakeCodePointsUnicode1500/StringTakeCodePointsUnicode1500.purs) | — | — | — |
| [string/split-1000](src/core/Test/StringSplit1000/StringSplit1000.purs) | — | — | — |
| [string/concat-1000](src/core/Test/StringConcat1000/StringConcat1000.purs) | — | — | — |
| [record/set-small-1000](src/core/Test/RecordSetSmall1000/RecordSetSmall1000.purs) | — | — | — |
| [record/set-medium-1000](src/core/Test/RecordSetMedium1000/RecordSetMedium1000.purs) | — | — | — |
| [record/set-large-1000](src/core/Test/RecordSetLarge1000/RecordSetLarge1000.purs) | — | — | — |
| [st/ref-write-10000](src/core/Test/STRefWrite10000/STRefWrite10000.purs) | — | — | — |
| [st/ref-modify-10000](src/core/Test/STRefModify10000/STRefModify10000.purs) | — | — | — |
| [effect/ref-write-10000](src/core/Test/EffectRefWrite10000/EffectRefWrite10000.purs) | — | — | — |
| [effect/ref-modify-10000](src/core/Test/EffectRefModify10000/EffectRefModify10000.purs) | — | — | — |
| [Array Indexing](src/core/Test/ArrayIndexing/ArrayIndexing.purs) | — | — | — |
| [JSON to Typed AST](src/core/Test/JsonTypedAst/JsonTypedAst.purs) | — | — | — |
| [JSON Decoding](src/core/Test/JsonDecoding/JsonDecoding.purs) | — | — | — |
| [pure/pattern-match-10000](src/core/Test/PurePatternMatch10000/PurePatternMatch10000.purs) | — | — | — |
| [pure/mutual-rec-1000](src/core/Test/PureMutualRec1000/PureMutualRec1000.purs) | — | — | — |
| [pure/ackermann-cps-3-3](src/core/Test/PureAckermannCps33/PureAckermannCps33.purs) | — | — | — |
| [pure/list-cons-100000](src/core/Test/PureListCons100000/PureListCons100000.purs) | — | — | — |
| [array/mapMaybe-10000](src/core/Test/ArrayMapMaybe10000/ArrayMapMaybe10000.purs) | — | — | — |
| [array/concat-100x100](src/core/Test/ArrayConcat100x100/ArrayConcat100x100.purs) | — | — | — |
| [array/zip-unzip-10000](src/core/Test/ArrayZipUnzip10000/ArrayZipUnzip10000.purs) | — | — | — |
| [array/st-push-10000](src/core/Test/ArraySTPush10000/ArraySTPush10000.purs) | — | — | — |
| [st/array-peek-poke-10000](src/core/Test/STArrayPeekPoke10000/STArrayPeekPoke10000.purs) | — | — | — |
| [foreign-object/fromFoldable-1000](src/core/Test/ForeignObjectFromFoldable1000/ForeignObjectFromFoldable1000.purs) | — | — | — |
| [foreign-object/lookup-loop-1000](src/core/Test/ForeignObjectLookupLoop1000/ForeignObjectLookupLoop1000.purs) | — | — | — |
| [foreign-object/union-1000](src/core/Test/ForeignObjectUnion1000/ForeignObjectUnion1000.purs) | — | — | — |
| [foreign-object/map-filter-1000](src/core/Test/ForeignObjectMapFilter1000/ForeignObjectMapFilter1000.purs) | — | — | — |
| [string/uncons-countPrefix-1k](src/core/Test/StringUnconsCountPrefix1k/StringUnconsCountPrefix1k.purs) | — | — | — |
| [string/replace-all-1k](src/core/Test/StringReplaceAll1k/StringReplaceAll1k.purs) | — | — | — |
| [string/toLower-1k](src/core/Test/StringToLower1k/StringToLower1k.purs) | — | — | — |
| [string/show-escapes-1k](src/core/Test/StringShowEscapes1k/StringShowEscapes1k.purs) | — | — | — |
| [string/regex-tokenize-1k](src/core/Test/StringRegexTokenize1k/StringRegexTokenize1k.purs) | — | — | — |
| [foldable/traverse-effect-1000](src/core/Test/FoldableTraverseEffect1000/FoldableTraverseEffect1000.purs) | — | — | — |
| [foldable/foldMap-string-100](src/core/Test/FoldableFoldMapString100/FoldableFoldMapString100.purs) | — | — | — |
| [unfoldable/unfoldr-range-10000](src/core/Test/UnfoldableUnfoldrRange10000/UnfoldableUnfoldrRange10000.purs) | — | — | — |
| [exceptions/try-loop-100](src/core/Test/ExceptionsTryLoop100/ExceptionsTryLoop100.purs) | — | — | — |
| [exceptions/throw-catch-loop-100](src/core/Test/ExceptionsThrowCatchLoop100/ExceptionsThrowCatchLoop100.purs) | — | — | — |
| [int/fromString-loop-1000](src/core/Test/IntFromStringLoop1000/IntFromStringLoop1000.purs) | — | — | — |
| [number/math-chain-10000](src/core/Test/NumberMathChain10000/NumberMathChain10000.purs) | — | — | — |
| [record/merge-show-1000](src/core/Test/RecordMergeShow1000/RecordMergeShow1000.purs) | — | — | — |
| [map/ordered-ops-1000](src/core/Test/MapOrderedOps1000/MapOrderedOps1000.purs) | — | — | — |
| [ast/rewrite-10000](src/core/Test/AstRewrite10000/AstRewrite10000.purs) | — | — | — |
| [enum/enumFromTo-10000](src/core/Test/EnumFromTo10000/EnumFromTo10000.purs) | — | — | — |
| [functions/curried-5-loop-10000](src/core/Test/FunctionsCurried5Loop10000/FunctionsCurried5Loop10000.purs) | — | — | — |
| [functions/uncurried-fn5-loop-10000](src/core/Test/FunctionsUncurriedFn5Loop10000/FunctionsUncurriedFn5Loop10000.purs) | — | — | — |
| [number/fromString-loop-1000](src/core/Test/NumberFromStringLoop1000/NumberFromStringLoop1000.purs) | — | — | — |
| [number/show-loop-1000](src/core/Test/NumberShowLoop1000/NumberShowLoop1000.purs) | — | — | — |
| [foldable/find-last-10000](src/core/Test/FoldableFindLast10000/FoldableFindLast10000.purs) | — | — | — |
| [foldable/traverseWithIndex-10000](src/core/Test/FoldableTraverseWithIndex10000/FoldableTraverseWithIndex10000.purs) | — | — | — |
| [array/nub-1000](src/core/Test/ArrayNub1000/ArrayNub1000.purs) | — | — | — |
| [string/sort-100](src/core/Test/StringSort100/StringSort100.purs) | — | — | — |
| [string/fromCodePointArray-1k](src/core/Test/StringFromCodePointArray1k/StringFromCodePointArray1k.purs) | — | — | — |
| [lazy/chain-100](src/core/Test/LazyChain100/LazyChain100.purs) | — | — | — |
| [either/traverse-either-1000](src/core/Test/EitherTraverse1000/EitherTraverse1000.purs) | — | — | — |
| [tailrec/tailRecM-either-10000](src/core/Test/TailRecMEither10000/TailRecMEither10000.purs) | — | — | — |
| [tailrec/tailRecM-effect-10000](src/core/Test/TailRecMEffect10000/TailRecMEffect10000.purs) | — | — | — |
| [list/sort-groupby-2000](src/core/Test/ListSortGroupBy2000/ListSortGroupBy2000.purs) | — | — | — |
| [array/sortWith-records-2000](src/core/Test/ArraySortWithRecords2000/ArraySortWithRecords2000.purs) | — | — | — |
| [array/partition-span-5000](src/core/Test/ArrayPartitionSpan5000/ArrayPartitionSpan5000.purs) | — | — | — |
| [array/st-splice-sort-5000](src/core/Test/ArraySTSpliceSort5000/ArraySTSpliceSort5000.purs) | — | — | — |
| [typeclass/generic-eq-ord-show-2000](src/core/Test/TypeclassGeneric2000/TypeclassGeneric2000.purs) | — | — | — |
| [typeclass/polymorphic-dispatch-10000](src/core/Test/TypeclassPolyDispatch10000/TypeclassPolyDispatch10000.purs) | — | — | — |
| [record/builder-rowops-1000](src/core/Test/RecordBuilderRowOps1000/RecordBuilderRowOps1000.purs) | — | — | — |
| [int/bits-hash-10000](src/core/Test/IntBitsHash10000/IntBitsHash10000.purs) | — | — | — |
| [foldable/foldM-effect-5000](src/core/Test/FoldableFoldMEffect5000/FoldableFoldMEffect5000.purs) | — | — | — |
| [closures/compose-chain-5000](src/core/Test/ClosuresComposeChain5000/ClosuresComposeChain5000.purs) | — | — | — |
| [transformers/state-except-eval-1000](src/core/Test/TransformersStateExceptEval1000/TransformersStateExceptEval1000.purs) | — | — | — |
| [transformers/reader-state-effect-1000](src/core/Test/TransformersReaderStateEffect1000/TransformersReaderStateEffect1000.purs) | — | — | — |
| [transformers/writer-tell-1000](src/core/Test/TransformersWriterTell1000/TransformersWriterTell1000.purs) | — | — | — |
| [map/string-keys-1000](src/core/Test/MapStringKeys1000/MapStringKeys1000.purs) | — | — | — |
| [map/composite-key-1000](src/core/Test/MapCompositeKey1000/MapCompositeKey1000.purs) | — | — | — |
| [set/ops-1000](src/core/Test/SetOps1000/SetOps1000.purs) | — | — | — |
| [parser/combinator-expr-100](src/core/Test/ParserCombinatorExpr100/ParserCombinatorExpr100.purs) | — | — | — |
| [graph/bfs-topo-500](src/core/Test/GraphBfsTopo500/GraphBfsTopo500.purs) | — | — | — |
| [list/pipeline-10000](src/core/Test/ListPipeline10000/ListPipeline10000.purs) | — | — | — |
| [string/char-enum-fold-2000](src/core/Test/StringCharEnumFold2000/StringCharEnumFold2000.purs) | — | — | — |
| [string/regex-replace-fn-500](src/core/Test/StringRegexReplaceFn500/StringRegexReplaceFn500.purs) | — | — | — |
| [map/union-with-asymmetric-2000](src/core/Test/MapUnionWithAsymmetric2000/MapUnionWithAsymmetric2000.purs) | — | — | — |
| [ast/traverse-state-2000](src/core/Test/AstTraverseState2000/AstTraverseState2000.purs) | — | — | — |
| [list/sort-guard-struct-1000](src/core/Test/ListSortGuardStruct1000/ListSortGuardStruct1000.purs) | — | — | — |
| [perceus/rbtree-ck-2000](src/core/Test/PerceusRBTreeCk2000/PerceusRBTreeCk2000.purs) | — | — | — |
| [perceus/deriv-6](src/core/Test/PerceusDeriv6/PerceusDeriv6.purs) | — | — | — |
| [perceus/cfold-12](src/core/Test/PerceusCFold12/PerceusCFold12.purs) | — | — | — |
| [perceus/nqueens-9](src/core/Test/PerceusNQueens9/PerceusNQueens9.purs) | — | — | — |
| [perceus/quicksort-st-4000](src/core/Test/PerceusQuicksortST4000/PerceusQuicksortST4000.purs) | — | — | — |
| [vm/stack-machine-5000](src/core/Test/VmStackMachine5000/VmStackMachine5000.purs) | — | — | — |
| [vm/brainfuck-interp](src/core/Test/VmBrainfuckInterp/VmBrainfuckInterp.purs) | — | — | — |
| [dsl/expr-eval-500](src/core/Test/DslExprEval500/DslExprEval500.purs) | — | — | — |
| [dsl/regex-deriv-500](src/core/Test/DslRegexDeriv500/DslRegexDeriv500.purs) | — | — | — |
| [dsl/free-run-2000](src/core/Test/DslFreeRun2000/DslFreeRun2000.purs) | — | — | — |
| [dp/edit-distance-80](src/core/Test/DpEditDistance80/DpEditDistance80.purs) | — | — | — |
| [dp/matrix-chain-40](src/core/Test/DpMatrixChain40/DpMatrixChain40.purs) | — | — | — |
| [dp/wildcard-match-100](src/core/Test/DpWildcardMatch100/DpWildcardMatch100.purs) | — | — | — |
| [sim/game-of-life-32](src/core/Test/SimGameOfLife32/SimGameOfLife32.purs) | — | — | — |
| [game/sudoku-solver](src/core/Test/GameSudokuSolver/GameSudokuSolver.purs) | — | — | — |
| [graph/grid-dijkstra-24](src/core/Test/GraphGridDijkstra24/GraphGridDijkstra24.purs) | — | — | — |
| [graph/kruskal-uf-1000](src/core/Test/GraphKruskalUf1000/GraphKruskalUf1000.purs) | — | — | — |
| [graph/huffman-tree-1000](src/core/Test/GraphHuffmanTree1000/GraphHuffmanTree1000.purs) | — | — | — |
| [graph/word-ladder-bfs](src/core/Test/GraphWordLadderBfs/GraphWordLadderBfs.purs) | — | — | — |
| [geom/rect-sweep-500](src/core/Test/GeomRectSweep500/GeomRectSweep500.purs) | — | — | — |
| [cache/lru-2000](src/core/Test/CacheLru2000/CacheLru2000.purs) | — | — | — |
| [cache/lfu-2000](src/core/Test/CacheLfu2000/CacheLfu2000.purs) | — | — | — |
| [trie/prefix-scores-1000](src/core/Test/TriePrefixScores1000/TriePrefixScores1000.purs) | — | — | — |
| [bits/bloom-filter-5000](src/core/Test/BitsBloomFilter5000/BitsBloomFilter5000.purs) | — | — | — |
| [algo/sliding-window-5000](src/core/Test/AlgoSlidingWindow5000/AlgoSlidingWindow5000.purs) | — | — | — |
| [num/dot-product-5000](src/core/Test/NumDotProduct5000/NumDotProduct5000.purs) | — | — | — |
| [num/n-body-50](src/core/Test/NumNBody50/NumNBody50.purs) | — | — | — |
| [num/kmeans-200](src/core/Test/NumKMeans200/NumKMeans200.purs) | — | — | — |
| [num/image-blur-32](src/core/Test/NumImageBlur32/NumImageBlur32.purs) | — | — | — |
| [num/matmul-24](src/core/Test/NumMatMul24/NumMatMul24.purs) | — | — | — |
| [text/json-printer-500](src/core/Test/TextJsonPrinter500/TextJsonPrinter500.purs) | — | — | — |
| [text/json-diff-200](src/core/Test/TextJsonDiff200/TextJsonDiff200.purs) | — | — | — |
| [text/csv-report-500](src/core/Test/TextCsvReport500/TextCsvReport500.purs) | — | — | — |
| [text/markdown-render-200](src/core/Test/TextMarkdownRender200/TextMarkdownRender200.purs) | — | — | — |
| [text/lz77-rle-1000](src/core/Test/TextLz77Rle1000/TextLz77Rle1000.purs) | — | — | — |
| [app/inventory-reducer-2000](src/core/Test/AppInventoryReducer2000/AppInventoryReducer2000.purs) | — | — | — |
| [app/order-book-1000](src/core/Test/AppOrderBook1000/AppOrderBook1000.purs) | — | — | — |
| [app/bank-ledger-2000](src/core/Test/AppBankLedger2000/AppBankLedger2000.purs) | — | — | — |
| [app/sales-join-1000](src/core/Test/AppSalesJoin1000/AppSalesJoin1000.purs) | — | — | — |
| [app/spreadsheet-eval-200](src/core/Test/AppSpreadsheetEval200/AppSpreadsheetEval200.purs) | — | — | — |
| [optics/profunctor-lens-2000](src/core/Test/OpticsProfunctor2000/OpticsProfunctor2000.purs) | — | — | — |
| [mtl/tagless-appm-2000](src/core/Test/MtlTaglessAppM2000/MtlTaglessAppM2000.purs) | — | — | — |
| [rowtolist/record-codec-2000](src/core/Test/RowToListCodec2000/RowToListCodec2000.purs) | — | — | — |
| [variant/open-dispatch-2000](src/core/Test/VariantDispatch2000/VariantDispatch2000.purs) | — | — | — |
| [fold/existential-stream-2000](src/core/Test/FoldStream2000/FoldStream2000.purs) | — | — | — |
| [array/record-pipeline](src/core/Test/ArrayRecordPipeline/ArrayRecordPipeline.purs) | — | — | — |
| [crypto/sha3-256](src/core/Test/CryptoSha3256/CryptoSha3256.purs) | — | — | — |
| **Total** | <strong>44.17 ms</strong> (n=14/153) | <strong>45.41 ms</strong> (n=14/153) | <strong>19.15 ms</strong> (n=14/153) |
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

</details>

#### Erlang

![Erlang core benchmarks total (lower is better)](docs/assets/charts/core-erlang.svg?v=4c02cc85)

![Erlang core benchmarks ratio vs C (lower is better)](docs/assets/charts/core-erlang-ratio-c.svg?v=a6c02242)

![Erlang core benchmarks ratio vs JS (lower is better)](docs/assets/charts/core-erlang-ratio-js.svg?v=317ab571)

<details>
<summary>Detailed results</summary>

Erlang Benchmark        | Hand-written PureScript<br>↓<br>[purerl](https://github.com/purerl/purerl)<br>↓<br>Erlang<br>↓<br>BEAM JIT | Hand-written FP-style Erlang FFI<br>↓<br>[purerl](https://github.com/purerl/purerl)<br>↓<br>Erlang<br>↓<br>BEAM JIT | Hand-written imperative Erlang FFI<br>↓<br>[purerl](https://github.com/purerl/purerl)<br>↓<br>Erlang<br>↓<br>BEAM JIT |
----------------------- | ----------------| -------------------------- | -------------------------------- |
| [AST Evaluation](src/core/Test/AstTree/AstTree.purs) | 0.11 μs | 0.11 μs | 0.10 μs |
| ↳ /C | 1.15x | 1.19x | 1.04x |
| ↳ /JS | 0.43x | 0.44x | 0.39x |
| [Fibonacci](src/core/Test/Fib/Fib.purs) | 0.21 μs | 0.23 μs | 0.24 μs |
| ↳ /C | 2.67x | 2.96x | 3.10x |
| ↳ /JS | 0.69x | 0.76x | 0.80x |
| [List Processing](src/core/Test/ListOps/ListOps.purs) | 37.32 μs | 5.22 μs | 0.86 μs |
| ↳ /C | 32013.14x | 4479.43x | 736.80x |
| ↳ /JS | 4.32x | 0.60x | 0.099x |
| [Tail Call Optimization](src/core/Test/TCO/TCO.purs) | 1341.30 μs | 103.95 μs | 104.62 μs |
| ↳ /C | 41.38x | 3.21x | 3.23x |
| ↳ /JS | 7.17x | 0.56x | 0.56x |
| [Deep Record Updates](src/core/Test/Records/Records.purs) | 404.77 μs | 1276.40 μs | 15.46 μs |
| ↳ /C | 125.17x | 394.72x | 4.78x |
| ↳ /JS | 5.44x | 17.17x | 0.21x |
| [Ackermann](src/core/Test/Ackermann/Ackermann.purs) | 19.24 μs | 18.81 μs | 19.68 μs |
| ↳ /C | 1.18x | 1.15x | 1.21x |
| ↳ /JS | 0.29x | 0.28x | 0.29x |
| [Church Numerals](src/core/Test/Church/Church.purs) | 520.08 μs | 418.19 μs | 0.012 μs |
| ↳ /C | 460424.42x | 370222.43x | 10.54x |
| ↳ /JS | 0.41x | 0.33x | 0.0000094x |
| [Prime Sieve](src/core/Test/Primes/Primes.purs) | 148.04 μs | 30.95 μs | 36.68 μs |
| ↳ /C | 2005.09x | 419.25x | 496.87x |
| ↳ /JS | 2.55x | 0.53x | 0.63x |
| [Red-Black Tree](src/core/Test/RBTree/RBTree.purs) | 16911.71 μs | 14282.54 μs | 14426.50 μs |
| ↳ /C | 4.67x | 3.94x | 3.98x |
| ↳ /JS | 0.20x | 0.17x | 0.17x |
| [Polymorphism](src/core/Test/Polymorphism/Polymorphism.purs) | 66666.38 μs | 52475.29 μs | 0.0097 μs |
| ↳ /C | 57623715.78x | 45357517.25x | 8.41x |
| ↳ /JS | 5.63x | 4.43x | 0.00000082x |
| [State Monad](src/core/Test/StateMonad/StateMonad.purs) | 20.41 μs | 14.55 μs | 7.61 μs |
| ↳ /C | 17985.77x | 12819.06x | 6709.61x |
| ↳ /JS | 0.43x | 0.31x | 0.16x |
| [Lazy Evaluation](src/core/Test/LazyEvaluation/LazyEvaluation.purs) | 8739.06 μs | 6780.02 μs | 0.010 μs |
| ↳ /C | 7698861.61x | 5973002.64x | 8.84x |
| ↳ /JS | 0.62x | 0.48x | 0.00000071x |
| [Array Processing](src/core/Test/ArrayOps/ArrayOps.purs) | 27.82 μs | 16.21 μs | 1.04 μs |
| ↳ /C | 20100.87x | 11707.92x | 753.97x |
| ↳ /JS | 3.93x | 2.29x | 0.15x |
| [RowToList](src/core/Test/RowToList/RowToList.purs) | 0.040 μs | 0.044 μs | 0.0095 μs |
| ↳ /C | 34.41x | 38.09x | 8.23x |
| ↳ /JS | 1.12x | 1.24x | 0.27x |
| [array/map-10000](src/core/Test/ArrayMap10000/ArrayMap10000.purs) | — | — | — |
| [array/filter-10000](src/core/Test/ArrayFilter10000/ArrayFilter10000.purs) | — | — | — |
| [array/foldl-sum-10000](src/core/Test/ArrayFoldlSum10000/ArrayFoldlSum10000.purs) | — | — | — |
| [array/sort-descending-10000](src/core/Test/ArraySortDescending10000/ArraySortDescending10000.purs) | — | — | — |
| [array/eq-neq-last-10000](src/core/Test/ArrayEqNeqLast10000/ArrayEqNeqLast10000.purs) | — | — | — |
| [array/append-1000](src/core/Test/ArrayAppend1000/ArrayAppend1000.purs) | — | — | — |
| [foldable/traverse-maybe-1000](src/core/Test/TraverseMaybe1000/TraverseMaybe1000.purs) | — | — | — |
| [foldable/traverse-maybe-fail-first-1000](src/core/Test/TraverseMaybeFailFirst1000/TraverseMaybeFailFirst1000.purs) | — | — | — |
| [foldable/traverse-maybe-fail-last-1000](src/core/Test/TraverseMaybeFailLast1000/TraverseMaybeFailLast1000.purs) | — | — | — |
| [string/cu-length-unicode-1000](src/core/Test/StringCodeUnitsLengthUnicode1000/StringCodeUnitsLengthUnicode1000.purs) | — | — | — |
| [string/cp-length-unicode-1000](src/core/Test/StringCodePointsLengthUnicode1000/StringCodePointsLengthUnicode1000.purs) | — | — | — |
| [string/indexOf-hit-10000](src/core/Test/StringIndexOfHit10000/StringIndexOfHit10000.purs) | — | — | — |
| [string/indexOf-miss-10000](src/core/Test/StringIndexOfMiss10000/StringIndexOfMiss10000.purs) | — | — | — |
| [string/cp-take-unicode-1500](src/core/Test/StringTakeCodePointsUnicode1500/StringTakeCodePointsUnicode1500.purs) | — | — | — |
| [string/split-1000](src/core/Test/StringSplit1000/StringSplit1000.purs) | — | — | — |
| [string/concat-1000](src/core/Test/StringConcat1000/StringConcat1000.purs) | — | — | — |
| [record/set-small-1000](src/core/Test/RecordSetSmall1000/RecordSetSmall1000.purs) | — | — | — |
| [record/set-medium-1000](src/core/Test/RecordSetMedium1000/RecordSetMedium1000.purs) | — | — | — |
| [record/set-large-1000](src/core/Test/RecordSetLarge1000/RecordSetLarge1000.purs) | — | — | — |
| [st/ref-write-10000](src/core/Test/STRefWrite10000/STRefWrite10000.purs) | — | — | — |
| [st/ref-modify-10000](src/core/Test/STRefModify10000/STRefModify10000.purs) | — | — | — |
| [effect/ref-write-10000](src/core/Test/EffectRefWrite10000/EffectRefWrite10000.purs) | — | — | — |
| [effect/ref-modify-10000](src/core/Test/EffectRefModify10000/EffectRefModify10000.purs) | — | — | — |
| [Array Indexing](src/core/Test/ArrayIndexing/ArrayIndexing.purs) | — | — | — |
| [JSON to Typed AST](src/core/Test/JsonTypedAst/JsonTypedAst.purs) | — | — | — |
| [JSON Decoding](src/core/Test/JsonDecoding/JsonDecoding.purs) | — | — | — |
| [pure/pattern-match-10000](src/core/Test/PurePatternMatch10000/PurePatternMatch10000.purs) | — | — | — |
| [pure/mutual-rec-1000](src/core/Test/PureMutualRec1000/PureMutualRec1000.purs) | — | — | — |
| [pure/ackermann-cps-3-3](src/core/Test/PureAckermannCps33/PureAckermannCps33.purs) | — | — | — |
| [pure/list-cons-100000](src/core/Test/PureListCons100000/PureListCons100000.purs) | — | — | — |
| [array/mapMaybe-10000](src/core/Test/ArrayMapMaybe10000/ArrayMapMaybe10000.purs) | — | — | — |
| [array/concat-100x100](src/core/Test/ArrayConcat100x100/ArrayConcat100x100.purs) | — | — | — |
| [array/zip-unzip-10000](src/core/Test/ArrayZipUnzip10000/ArrayZipUnzip10000.purs) | — | — | — |
| [array/st-push-10000](src/core/Test/ArraySTPush10000/ArraySTPush10000.purs) | — | — | — |
| [st/array-peek-poke-10000](src/core/Test/STArrayPeekPoke10000/STArrayPeekPoke10000.purs) | — | — | — |
| [foreign-object/fromFoldable-1000](src/core/Test/ForeignObjectFromFoldable1000/ForeignObjectFromFoldable1000.purs) | — | — | — |
| [foreign-object/lookup-loop-1000](src/core/Test/ForeignObjectLookupLoop1000/ForeignObjectLookupLoop1000.purs) | — | — | — |
| [foreign-object/union-1000](src/core/Test/ForeignObjectUnion1000/ForeignObjectUnion1000.purs) | — | — | — |
| [foreign-object/map-filter-1000](src/core/Test/ForeignObjectMapFilter1000/ForeignObjectMapFilter1000.purs) | — | — | — |
| [string/uncons-countPrefix-1k](src/core/Test/StringUnconsCountPrefix1k/StringUnconsCountPrefix1k.purs) | — | — | — |
| [string/replace-all-1k](src/core/Test/StringReplaceAll1k/StringReplaceAll1k.purs) | — | — | — |
| [string/toLower-1k](src/core/Test/StringToLower1k/StringToLower1k.purs) | — | — | — |
| [string/show-escapes-1k](src/core/Test/StringShowEscapes1k/StringShowEscapes1k.purs) | — | — | — |
| [string/regex-tokenize-1k](src/core/Test/StringRegexTokenize1k/StringRegexTokenize1k.purs) | — | — | — |
| [foldable/traverse-effect-1000](src/core/Test/FoldableTraverseEffect1000/FoldableTraverseEffect1000.purs) | — | — | — |
| [foldable/foldMap-string-100](src/core/Test/FoldableFoldMapString100/FoldableFoldMapString100.purs) | — | — | — |
| [unfoldable/unfoldr-range-10000](src/core/Test/UnfoldableUnfoldrRange10000/UnfoldableUnfoldrRange10000.purs) | — | — | — |
| [exceptions/try-loop-100](src/core/Test/ExceptionsTryLoop100/ExceptionsTryLoop100.purs) | — | — | — |
| [exceptions/throw-catch-loop-100](src/core/Test/ExceptionsThrowCatchLoop100/ExceptionsThrowCatchLoop100.purs) | — | — | — |
| [int/fromString-loop-1000](src/core/Test/IntFromStringLoop1000/IntFromStringLoop1000.purs) | — | — | — |
| [number/math-chain-10000](src/core/Test/NumberMathChain10000/NumberMathChain10000.purs) | — | — | — |
| [record/merge-show-1000](src/core/Test/RecordMergeShow1000/RecordMergeShow1000.purs) | — | — | — |
| [map/ordered-ops-1000](src/core/Test/MapOrderedOps1000/MapOrderedOps1000.purs) | — | — | — |
| [ast/rewrite-10000](src/core/Test/AstRewrite10000/AstRewrite10000.purs) | — | — | — |
| [enum/enumFromTo-10000](src/core/Test/EnumFromTo10000/EnumFromTo10000.purs) | — | — | — |
| [functions/curried-5-loop-10000](src/core/Test/FunctionsCurried5Loop10000/FunctionsCurried5Loop10000.purs) | — | — | — |
| [functions/uncurried-fn5-loop-10000](src/core/Test/FunctionsUncurriedFn5Loop10000/FunctionsUncurriedFn5Loop10000.purs) | — | — | — |
| [number/fromString-loop-1000](src/core/Test/NumberFromStringLoop1000/NumberFromStringLoop1000.purs) | — | — | — |
| [number/show-loop-1000](src/core/Test/NumberShowLoop1000/NumberShowLoop1000.purs) | — | — | — |
| [foldable/find-last-10000](src/core/Test/FoldableFindLast10000/FoldableFindLast10000.purs) | — | — | — |
| [foldable/traverseWithIndex-10000](src/core/Test/FoldableTraverseWithIndex10000/FoldableTraverseWithIndex10000.purs) | — | — | — |
| [array/nub-1000](src/core/Test/ArrayNub1000/ArrayNub1000.purs) | — | — | — |
| [string/sort-100](src/core/Test/StringSort100/StringSort100.purs) | — | — | — |
| [string/fromCodePointArray-1k](src/core/Test/StringFromCodePointArray1k/StringFromCodePointArray1k.purs) | — | — | — |
| [lazy/chain-100](src/core/Test/LazyChain100/LazyChain100.purs) | — | — | — |
| [either/traverse-either-1000](src/core/Test/EitherTraverse1000/EitherTraverse1000.purs) | — | — | — |
| [tailrec/tailRecM-either-10000](src/core/Test/TailRecMEither10000/TailRecMEither10000.purs) | — | — | — |
| [tailrec/tailRecM-effect-10000](src/core/Test/TailRecMEffect10000/TailRecMEffect10000.purs) | — | — | — |
| [list/sort-groupby-2000](src/core/Test/ListSortGroupBy2000/ListSortGroupBy2000.purs) | — | — | — |
| [array/sortWith-records-2000](src/core/Test/ArraySortWithRecords2000/ArraySortWithRecords2000.purs) | — | — | — |
| [array/partition-span-5000](src/core/Test/ArrayPartitionSpan5000/ArrayPartitionSpan5000.purs) | — | — | — |
| [array/st-splice-sort-5000](src/core/Test/ArraySTSpliceSort5000/ArraySTSpliceSort5000.purs) | — | — | — |
| [typeclass/generic-eq-ord-show-2000](src/core/Test/TypeclassGeneric2000/TypeclassGeneric2000.purs) | — | — | — |
| [typeclass/polymorphic-dispatch-10000](src/core/Test/TypeclassPolyDispatch10000/TypeclassPolyDispatch10000.purs) | — | — | — |
| [record/builder-rowops-1000](src/core/Test/RecordBuilderRowOps1000/RecordBuilderRowOps1000.purs) | — | — | — |
| [int/bits-hash-10000](src/core/Test/IntBitsHash10000/IntBitsHash10000.purs) | — | — | — |
| [foldable/foldM-effect-5000](src/core/Test/FoldableFoldMEffect5000/FoldableFoldMEffect5000.purs) | — | — | — |
| [closures/compose-chain-5000](src/core/Test/ClosuresComposeChain5000/ClosuresComposeChain5000.purs) | — | — | — |
| [transformers/state-except-eval-1000](src/core/Test/TransformersStateExceptEval1000/TransformersStateExceptEval1000.purs) | — | — | — |
| [transformers/reader-state-effect-1000](src/core/Test/TransformersReaderStateEffect1000/TransformersReaderStateEffect1000.purs) | — | — | — |
| [transformers/writer-tell-1000](src/core/Test/TransformersWriterTell1000/TransformersWriterTell1000.purs) | — | — | — |
| [map/string-keys-1000](src/core/Test/MapStringKeys1000/MapStringKeys1000.purs) | — | — | — |
| [map/composite-key-1000](src/core/Test/MapCompositeKey1000/MapCompositeKey1000.purs) | — | — | — |
| [set/ops-1000](src/core/Test/SetOps1000/SetOps1000.purs) | — | — | — |
| [parser/combinator-expr-100](src/core/Test/ParserCombinatorExpr100/ParserCombinatorExpr100.purs) | — | — | — |
| [graph/bfs-topo-500](src/core/Test/GraphBfsTopo500/GraphBfsTopo500.purs) | — | — | — |
| [list/pipeline-10000](src/core/Test/ListPipeline10000/ListPipeline10000.purs) | — | — | — |
| [string/char-enum-fold-2000](src/core/Test/StringCharEnumFold2000/StringCharEnumFold2000.purs) | — | — | — |
| [string/regex-replace-fn-500](src/core/Test/StringRegexReplaceFn500/StringRegexReplaceFn500.purs) | — | — | — |
| [map/union-with-asymmetric-2000](src/core/Test/MapUnionWithAsymmetric2000/MapUnionWithAsymmetric2000.purs) | — | — | — |
| [ast/traverse-state-2000](src/core/Test/AstTraverseState2000/AstTraverseState2000.purs) | — | — | — |
| [list/sort-guard-struct-1000](src/core/Test/ListSortGuardStruct1000/ListSortGuardStruct1000.purs) | — | — | — |
| [perceus/rbtree-ck-2000](src/core/Test/PerceusRBTreeCk2000/PerceusRBTreeCk2000.purs) | — | — | — |
| [perceus/deriv-6](src/core/Test/PerceusDeriv6/PerceusDeriv6.purs) | — | — | — |
| [perceus/cfold-12](src/core/Test/PerceusCFold12/PerceusCFold12.purs) | — | — | — |
| [perceus/nqueens-9](src/core/Test/PerceusNQueens9/PerceusNQueens9.purs) | — | — | — |
| [perceus/quicksort-st-4000](src/core/Test/PerceusQuicksortST4000/PerceusQuicksortST4000.purs) | — | — | — |
| [vm/stack-machine-5000](src/core/Test/VmStackMachine5000/VmStackMachine5000.purs) | — | — | — |
| [vm/brainfuck-interp](src/core/Test/VmBrainfuckInterp/VmBrainfuckInterp.purs) | — | — | — |
| [dsl/expr-eval-500](src/core/Test/DslExprEval500/DslExprEval500.purs) | — | — | — |
| [dsl/regex-deriv-500](src/core/Test/DslRegexDeriv500/DslRegexDeriv500.purs) | — | — | — |
| [dsl/free-run-2000](src/core/Test/DslFreeRun2000/DslFreeRun2000.purs) | — | — | — |
| [dp/edit-distance-80](src/core/Test/DpEditDistance80/DpEditDistance80.purs) | — | — | — |
| [dp/matrix-chain-40](src/core/Test/DpMatrixChain40/DpMatrixChain40.purs) | — | — | — |
| [dp/wildcard-match-100](src/core/Test/DpWildcardMatch100/DpWildcardMatch100.purs) | — | — | — |
| [sim/game-of-life-32](src/core/Test/SimGameOfLife32/SimGameOfLife32.purs) | — | — | — |
| [game/sudoku-solver](src/core/Test/GameSudokuSolver/GameSudokuSolver.purs) | — | — | — |
| [graph/grid-dijkstra-24](src/core/Test/GraphGridDijkstra24/GraphGridDijkstra24.purs) | — | — | — |
| [graph/kruskal-uf-1000](src/core/Test/GraphKruskalUf1000/GraphKruskalUf1000.purs) | — | — | — |
| [graph/huffman-tree-1000](src/core/Test/GraphHuffmanTree1000/GraphHuffmanTree1000.purs) | — | — | — |
| [graph/word-ladder-bfs](src/core/Test/GraphWordLadderBfs/GraphWordLadderBfs.purs) | — | — | — |
| [geom/rect-sweep-500](src/core/Test/GeomRectSweep500/GeomRectSweep500.purs) | — | — | — |
| [cache/lru-2000](src/core/Test/CacheLru2000/CacheLru2000.purs) | — | — | — |
| [cache/lfu-2000](src/core/Test/CacheLfu2000/CacheLfu2000.purs) | — | — | — |
| [trie/prefix-scores-1000](src/core/Test/TriePrefixScores1000/TriePrefixScores1000.purs) | — | — | — |
| [bits/bloom-filter-5000](src/core/Test/BitsBloomFilter5000/BitsBloomFilter5000.purs) | — | — | — |
| [algo/sliding-window-5000](src/core/Test/AlgoSlidingWindow5000/AlgoSlidingWindow5000.purs) | — | — | — |
| [num/dot-product-5000](src/core/Test/NumDotProduct5000/NumDotProduct5000.purs) | — | — | — |
| [num/n-body-50](src/core/Test/NumNBody50/NumNBody50.purs) | — | — | — |
| [num/kmeans-200](src/core/Test/NumKMeans200/NumKMeans200.purs) | — | — | — |
| [num/image-blur-32](src/core/Test/NumImageBlur32/NumImageBlur32.purs) | — | — | — |
| [num/matmul-24](src/core/Test/NumMatMul24/NumMatMul24.purs) | — | — | — |
| [text/json-printer-500](src/core/Test/TextJsonPrinter500/TextJsonPrinter500.purs) | — | — | — |
| [text/json-diff-200](src/core/Test/TextJsonDiff200/TextJsonDiff200.purs) | — | — | — |
| [text/csv-report-500](src/core/Test/TextCsvReport500/TextCsvReport500.purs) | — | — | — |
| [text/markdown-render-200](src/core/Test/TextMarkdownRender200/TextMarkdownRender200.purs) | — | — | — |
| [text/lz77-rle-1000](src/core/Test/TextLz77Rle1000/TextLz77Rle1000.purs) | — | — | — |
| [app/inventory-reducer-2000](src/core/Test/AppInventoryReducer2000/AppInventoryReducer2000.purs) | — | — | — |
| [app/order-book-1000](src/core/Test/AppOrderBook1000/AppOrderBook1000.purs) | — | — | — |
| [app/bank-ledger-2000](src/core/Test/AppBankLedger2000/AppBankLedger2000.purs) | — | — | — |
| [app/sales-join-1000](src/core/Test/AppSalesJoin1000/AppSalesJoin1000.purs) | — | — | — |
| [app/spreadsheet-eval-200](src/core/Test/AppSpreadsheetEval200/AppSpreadsheetEval200.purs) | — | — | — |
| [optics/profunctor-lens-2000](src/core/Test/OpticsProfunctor2000/OpticsProfunctor2000.purs) | — | — | — |
| [mtl/tagless-appm-2000](src/core/Test/MtlTaglessAppM2000/MtlTaglessAppM2000.purs) | — | — | — |
| [rowtolist/record-codec-2000](src/core/Test/RowToListCodec2000/RowToListCodec2000.purs) | — | — | — |
| [variant/open-dispatch-2000](src/core/Test/VariantDispatch2000/VariantDispatch2000.purs) | — | — | — |
| [fold/existential-stream-2000](src/core/Test/FoldStream2000/FoldStream2000.purs) | — | — | — |
| [array/record-pipeline](src/core/Test/ArrayRecordPipeline/ArrayRecordPipeline.purs) | — | — | — |
| [crypto/sha3-256](src/core/Test/CryptoSha3256/CryptoSha3256.purs) | — | — | — |
| **Total** | <strong>94.84 ms</strong> (n=14/153) | <strong>75.42 ms</strong> (n=14/153) | <strong>14.61 ms</strong> (n=14/153) |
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

</details>

#### PHP

![PHP core benchmarks total (lower is better)](docs/assets/charts/core-php.svg?v=5296ab33)

![PHP core benchmarks ratio vs C (lower is better)](docs/assets/charts/core-php-ratio-c.svg?v=ebdbe52e)

![PHP core benchmarks ratio vs JS (lower is better)](docs/assets/charts/core-php-ratio-js.svg?v=bcf3cd79)

<details>
<summary>Detailed results</summary>

PHP Benchmark           | Hand-written PureScript<br>↓<br>[phpurs](https://github.com/0x000000000000000000001/phpurs)<br>↓<br>PHP<br>↓<br>Zend JIT | Hand-written FP-style PHP FFI<br>↓<br>[phpurs](https://github.com/0x000000000000000000001/phpurs)<br>↓<br>PHP<br>↓<br>Zend JIT | Hand-written imperative PHP FFI<br>↓<br>[phpurs](https://github.com/0x000000000000000000001/phpurs)<br>↓<br>PHP<br>↓<br>Zend JIT |
----------------------- | ------------------------- | ----------------------- | ----------------------------- |
|  | <div align="center">**Stable**<br>↓</div> |  |  |
| [AST Evaluation](src/core/Test/AstTree/AstTree.purs) | 2.22 μs | 3.16 μs | 2.20 μs |
| ↳ /C | 23.17x | 32.88x | 22.93x |
| ↳ /JS | 8.56x | 12.14x | 8.47x |
| [Fibonacci](src/core/Test/Fib/Fib.purs) | 1.20 μs | 2.36 μs | 1.11 μs |
| ↳ /C | 15.34x | 30.30x | 14.25x |
| ↳ /JS | 3.99x | 7.88x | 3.70x |
| [List Processing](src/core/Test/ListOps/ListOps.purs) | 0.14 μs | 178.81 μs | 0.81 μs |
| ↳ /C | 112.97x | 149004.45x | 678.09x |
| ↳ /JS | 0.016x | 20.70x | 0.094x |
| [Tail Call Optimization](src/core/Test/TCO/TCO.purs) | 50.66 μs | 49.67 μs | 50.72 μs |
| ↳ /C | 1.56x | 1.53x | 1.56x |
| ↳ /JS | 0.27x | 0.27x | 0.27x |
| [Deep Record Updates](src/core/Test/Records/Records.purs) | 19.24 μs | 1717.10 μs | 496.82 μs |
| ↳ /C | 5.96x | 531.61x | 153.82x |
| ↳ /JS | 0.26x | 23.10x | 6.68x |
| [Ackermann](src/core/Test/Ackermann/Ackermann.purs) | 31.34 μs | 95.06 μs | 52.35 μs |
| ↳ /C | 1.92x | 5.83x | 3.21x |
| ↳ /JS | 0.47x | 1.42x | 0.78x |
| [Church Numerals](src/core/Test/Church/Church.purs) | 0.16 μs | 6836.46 μs | 33.55 μs |
| ↳ /C | 142.52x | 6214962.27x | 30495.46x |
| ↳ /JS | 0.00012x | 5.38x | 0.026x |
| [Prime Sieve](src/core/Test/Primes/Primes.purs) | 2.27 μs | 980.98 μs | 1.96 μs |
| ↳ /C | 30.67x | 13256.44x | 26.45x |
| ↳ /JS | 0.039x | 16.91x | 0.034x |
| [Red-Black Tree](src/core/Test/RBTree/RBTree.purs) | 43662.67 μs | 521523.54 μs | 114528.33 μs |
| ↳ /C | 12.05x | 143.97x | 31.62x |
| ↳ /JS | 0.52x | 6.19x | 1.36x |
| [Polymorphism](src/core/Test/Polymorphism/Polymorphism.purs) | 0.10 μs | 425966.00 μs | 88516.25 μs |
| ↳ /C | 83.54x | 354971666.67x | 73763541.67x |
| ↳ /JS | 0.0000085x | 35.99x | 7.48x |
| [State Monad](src/core/Test/StateMonad/StateMonad.purs) | 0.12 μs | 562.02 μs | 0.54 μs |
| ↳ /C | 110.17x | 510923.30x | 491.86x |
| ↳ /JS | 0.0026x | 11.87x | 0.011x |
| [Lazy Evaluation](src/core/Test/LazyEvaluation/LazyEvaluation.purs) | 0.12 μs | 111619.58 μs | 334.01 μs |
| ↳ /C | 110.18x | 101472348.18x | 303644.66x |
| ↳ /JS | 0.0000086x | 7.94x | 0.024x |
| [Array Processing](src/core/Test/ArrayOps/ArrayOps.purs) | 0.14 μs | 27.94 μs | 0.79 μs |
| ↳ /C | 101.05x | 19960.53x | 564.96x |
| ↳ /JS | 0.020x | 3.95x | 0.11x |
| [RowToList](src/core/Test/RowToList/RowToList.purs) | 0.10 μs | 0.82 μs | 0.12 μs |
| ↳ /C | 86.55x | 684.23x | 98.59x |
| ↳ /JS | 2.97x | 23.46x | 3.38x |
| [array/map-10000](src/core/Test/ArrayMap10000/ArrayMap10000.purs) | 43.85 μs | 144.92 μs | 41.51 μs |
| ↳ /C | 97.45x | 322.04x | 92.24x |
| ↳ /JS | 0.36x | 1.19x | 0.34x |
| [array/filter-10000](src/core/Test/ArrayFilter10000/ArrayFilter10000.purs) | 27.72 μs | 187.44 μs | 26.83 μs |
| ↳ /C | 5.99x | 40.48x | 5.80x |
| ↳ /JS | 0.22x | 1.47x | 0.21x |
| [array/foldl-sum-10000](src/core/Test/ArrayFoldlSum10000/ArrayFoldlSum10000.purs) | 16.14 μs | 143.52 μs | 6.26 μs |
| ↳ /C | 55.66x | 494.90x | 21.57x |
| ↳ /JS | 0.23x | 2.04x | 0.089x |
| [array/sort-descending-10000](src/core/Test/ArraySortDescending10000/ArraySortDescending10000.purs) | 449.71 μs | 2680.23 μs | 781.28 μs |
| ↳ /C | 157.79x | 940.43x | 274.13x |
| ↳ /JS | 0.80x | 4.77x | 1.39x |
| [array/eq-neq-last-10000](src/core/Test/ArrayEqNeqLast10000/ArrayEqNeqLast10000.purs) | 33.98 μs | 66.69 μs | 10.24 μs |
| ↳ /C | 50.71x | 99.54x | 15.29x |
| ↳ /JS | 0.66x | 1.29x | 0.20x |
| [array/append-1000](src/core/Test/ArrayAppend1000/ArrayAppend1000.purs) | 4.14 μs | 4.70 μs | 3.63 μs |
| ↳ /C | 47.54x | 53.99x | 41.75x |
| ↳ /JS | 0.14x | 0.16x | 0.12x |
| [foldable/traverse-maybe-1000](src/core/Test/TraverseMaybe1000/TraverseMaybe1000.purs) | 4.21 μs | 286.67 μs | 4.30 μs |
| ↳ /C | 95.67x | 6515.28x | 97.75x |
| ↳ /JS | 0.052x | 3.56x | 0.053x |
| [foldable/traverse-maybe-fail-first-1000](src/core/Test/TraverseMaybeFailFirst1000/TraverseMaybeFailFirst1000.purs) | 0.16 μs | 277.86 μs | 3.25 μs |
| ↳ /C | 123.12x | 213735.48x | 2500.43x |
| ↳ /JS | 0.0023x | 4.07x | 0.048x |
| [foldable/traverse-maybe-fail-last-1000](src/core/Test/TraverseMaybeFailLast1000/TraverseMaybeFailLast1000.purs) | 3.35 μs | 272.29 μs | 3.25 μs |
| ↳ /C | 9.84x | 800.84x | 9.57x |
| ↳ /JS | 0.049x | 4.00x | 0.048x |
| [string/cu-length-unicode-1000](src/core/Test/StringCodeUnitsLengthUnicode1000/StringCodeUnitsLengthUnicode1000.purs) | 0.060 μs | 5.63 μs | 5.65 μs |
| ↳ /C | 54.17x | 5113.91x | 5136.24x |
| ↳ /JS | 5.96x | 562.53x | 564.99x |
| [string/cp-length-unicode-1000](src/core/Test/StringCodePointsLengthUnicode1000/StringCodePointsLengthUnicode1000.purs) | 0.46 μs | 81.29 μs | 3.70 μs |
| ↳ /C | 0.37x | 66.09x | 3.01x |
| ↳ /JS | 0.012x | 2.17x | 0.099x |
| [string/indexOf-hit-10000](src/core/Test/StringIndexOfHit10000/StringIndexOfHit10000.purs) | 0.37 μs | 0.28 μs | 0.24 μs |
| ↳ /C | 0.33x | 0.26x | 0.22x |
| ↳ /JS | 1.96x | 1.50x | 1.26x |
| [string/indexOf-miss-10000](src/core/Test/StringIndexOfMiss10000/StringIndexOfMiss10000.purs) | 61.60 μs | 61.12 μs | 61.55 μs |
| ↳ /C | 48.50x | 48.13x | 48.47x |
| ↳ /JS | 0.97x | 0.96x | 0.96x |
| [string/cp-take-unicode-1500](src/core/Test/StringTakeCodePointsUnicode1500/StringTakeCodePointsUnicode1500.purs) | 16.38 μs | 67.42 μs | 14.21 μs |
| ↳ /C | 24.45x | 100.63x | 21.21x |
| ↳ /JS | 0.36x | 1.49x | 0.31x |
| [string/split-1000](src/core/Test/StringSplit1000/StringSplit1000.purs) | 111.86 μs | 259.29 μs | 22.59 μs |
| ↳ /C | 47.00x | 108.95x | 9.49x |
| ↳ /JS | 0.77x | 1.78x | 0.16x |
| [string/concat-1000](src/core/Test/StringConcat1000/StringConcat1000.purs) | 45.23 μs | 116.92 μs | 16.53 μs |
| ↳ /C | 47.11x | 121.79x | 17.22x |
| ↳ /JS | 0.95x | 2.45x | 0.35x |
| [record/set-small-1000](src/core/Test/RecordSetSmall1000/RecordSetSmall1000.purs) | 0.21 μs | 34.95 μs | 4.54 μs |
| ↳ /C | 172.34x | 29121.77x | 3779.81x |
| ↳ /JS | 0.085x | 14.32x | 1.86x |
| [record/set-medium-1000](src/core/Test/RecordSetMedium1000/RecordSetMedium1000.purs) | 0.25 μs | 45.15 μs | 4.58 μs |
| ↳ /C | 207.18x | 37626.01x | 3818.29x |
| ↳ /JS | 0.055x | 9.92x | 1.01x |
| [record/set-large-1000](src/core/Test/RecordSetLarge1000/RecordSetLarge1000.purs) | 0.29 μs | 61.95 μs | 4.61 μs |
| ↳ /C | 205.70x | 44250.95x | 3296.20x |
| ↳ /JS | 0.041x | 8.81x | 0.66x |
| [st/ref-write-10000](src/core/Test/STRefWrite10000/STRefWrite10000.purs) | 0.093 μs | 99.73 μs | 61.55 μs |
| ↳ /C | 84.13x | 90661.40x | 55958.36x |
| ↳ /JS | 0.00020x | 0.21x | 0.13x |
| [st/ref-modify-10000](src/core/Test/STRefModify10000/STRefModify10000.purs) | 0.10 μs | 361.71 μs | 42.76 μs |
| ↳ /C | 91.01x | 328830.48x | 38871.78x |
| ↳ /JS | 0.00020x | 0.70x | 0.083x |
| [effect/ref-write-10000](src/core/Test/EffectRefWrite10000/EffectRefWrite10000.purs) | 0.093 μs | 98.55 μs | 61.28 μs |
| ↳ /C | 84.60x | 89592.51x | 55707.27x |
| ↳ /JS | 0.00060x | 0.63x | 0.39x |
| [effect/ref-modify-10000](src/core/Test/EffectRefModify10000/EffectRefModify10000.purs) | 0.10 μs | 361.35 μs | 42.68 μs |
| ↳ /C | 91.66x | 328500.26x | 38804.30x |
| ↳ /JS | 0.00048x | 1.71x | 0.20x |
| [pure/pattern-match-10000](src/core/Test/PurePatternMatch10000/PurePatternMatch10000.purs) | 235.11 μs | 576.71 μs | 136.94 μs |
| ↳ /C | 50.13x | 122.96x | 29.20x |
| ↳ /JS | 1.89x | 4.64x | 1.10x |
| [pure/mutual-rec-1000](src/core/Test/PureMutualRec1000/PureMutualRec1000.purs) | 57.61 μs | 134.87 μs | 31.33 μs |
| ↳ /C | 1.89x | 4.41x | 1.03x |
| ↳ /JS | 0.64x | 1.50x | 0.35x |
| [pure/ackermann-cps-3-3](src/core/Test/PureAckermannCps33/PureAckermannCps33.purs) | 107.45 μs | 117.47 μs | 5.13 μs |
| ↳ /C | 95.09x | 103.96x | 4.54x |
| ↳ /JS | 3.66x | 4.00x | 0.17x |
| [pure/list-cons-100000](src/core/Test/PureListCons100000/PureListCons100000.purs) | 2587.11 μs | 16291.38 μs | 2133.61 μs |
| ↳ /C | 32.73x | 206.12x | 26.99x |
| ↳ /JS | 3.40x | 21.38x | 2.80x |
| [array/mapMaybe-10000](src/core/Test/ArrayMapMaybe10000/ArrayMapMaybe10000.purs) | 32.84 μs | 323.14 μs | 32.79 μs |
| ↳ /C | 12.21x | 120.13x | 12.19x |
| ↳ /JS | 0.13x | 1.31x | 0.13x |
| [array/concat-100x100](src/core/Test/ArrayConcat100x100/ArrayConcat100x100.purs) | 22.07 μs | 25.56 μs | 28.53 μs |
| ↳ /C | 17.52x | 20.29x | 22.64x |
| ↳ /JS | 0.15x | 0.17x | 0.19x |
| [array/zip-unzip-10000](src/core/Test/ArrayZipUnzip10000/ArrayZipUnzip10000.purs) | 355.51 μs | 614.35 μs | 294.08 μs |
| ↳ /C | 68.63x | 118.60x | 56.77x |
| ↳ /JS | 0.34x | 0.59x | 0.28x |
| [array/st-push-10000](src/core/Test/ArraySTPush10000/ArraySTPush10000.purs) | 109.00 μs | 513.87 μs | 30.01 μs |
| ↳ /C | 24.38x | 114.96x | 6.71x |
| ↳ /JS | 0.15x | 0.73x | 0.043x |
| [st/array-peek-poke-10000](src/core/Test/STArrayPeekPoke10000/STArrayPeekPoke10000.purs) | 391.09 μs | 1100.31 μs | 31.65 μs |
| ↳ /C | 244.43x | 687.69x | 19.78x |
| ↳ /JS | 0.53x | 1.48x | 0.043x |
| [foreign-object/fromFoldable-1000](src/core/Test/ForeignObjectFromFoldable1000/ForeignObjectFromFoldable1000.purs) | 53.09 μs | 30.70 μs | 14.56 μs |
| ↳ /C | 12.58x | 7.27x | 3.45x |
| ↳ /JS | 0.41x | 0.24x | 0.11x |
| [foreign-object/lookup-loop-1000](src/core/Test/ForeignObjectLookupLoop1000/ForeignObjectLookupLoop1000.purs) | 66.85 μs | 29.44 μs | 6.51 μs |
| ↳ /C | 22.97x | 10.12x | 2.24x |
| ↳ /JS | 2.39x | 1.05x | 0.23x |
| [foreign-object/union-1000](src/core/Test/ForeignObjectUnion1000/ForeignObjectUnion1000.purs) | 369.56 μs | 33.84 μs | 11.41 μs |
| ↳ /C | 32.59x | 2.98x | 1.01x |
| ↳ /JS | 1.27x | 0.12x | 0.039x |
| [foreign-object/map-filter-1000](src/core/Test/ForeignObjectMapFilter1000/ForeignObjectMapFilter1000.purs) | 411.48 μs | 44.28 μs | 7.03 μs |
| ↳ /C | 100.85x | 10.85x | 1.72x |
| ↳ /JS | 2.18x | 0.23x | 0.037x |
| [string/uncons-countPrefix-1k](src/core/Test/StringUnconsCountPrefix1k/StringUnconsCountPrefix1k.purs) | 16.07 μs | 29.08 μs | 5.10 μs |
| ↳ /C | 32.14x | 58.16x | 10.20x |
| ↳ /JS | 1.71x | 3.09x | 0.54x |
| [string/replace-all-1k](src/core/Test/StringReplaceAll1k/StringReplaceAll1k.purs) | 10.87 μs | 30.71 μs | 6.72 μs |
| ↳ /C | 5.08x | 14.35x | 3.14x |
| ↳ /JS | 0.44x | 1.25x | 0.27x |
| [string/toLower-1k](src/core/Test/StringToLower1k/StringToLower1k.purs) | 9.68 μs | 22.73 μs | 4.04 μs |
| ↳ /C | 205.91x | 483.53x | 85.92x |
| ↳ /JS | 0.72x | 1.68x | 0.30x |
| [string/show-escapes-1k](src/core/Test/StringShowEscapes1k/StringShowEscapes1k.purs) | 9.07 μs | 27.73 μs | 5.49 μs |
| ↳ /C | 16.81x | 51.35x | 10.17x |
| ↳ /JS | 0.34x | 1.05x | 0.21x |
| [string/regex-tokenize-1k](src/core/Test/StringRegexTokenize1k/StringRegexTokenize1k.purs) | 25.34 μs | 38.65 μs | 26.69 μs |
| ↳ /C | 0.26x | 0.39x | 0.27x |
| ↳ /JS | 1.02x | 1.56x | 1.08x |
| [foldable/traverse-effect-1000](src/core/Test/FoldableTraverseEffect1000/FoldableTraverseEffect1000.purs) | 15.94 μs | 23.79 μs | 3.80 μs |
| ↳ /C | 54.98x | 82.03x | 13.11x |
| ↳ /JS | 0.092x | 0.14x | 0.022x |
| [foldable/foldMap-string-100](src/core/Test/FoldableFoldMapString100/FoldableFoldMapString100.purs) | 9.95 μs | 10.17 μs | 3.24 μs |
| ↳ /C | 3.59x | 3.67x | 1.17x |
| ↳ /JS | 1.42x | 1.46x | 0.46x |
| [unfoldable/unfoldr-range-10000](src/core/Test/UnfoldableUnfoldrRange10000/UnfoldableUnfoldrRange10000.purs) | 36.43 μs | 229.75 μs | 30.06 μs |
| ↳ /C | 30.87x | 194.71x | 25.48x |
| ↳ /JS | 0.12x | 0.79x | 0.10x |
| [exceptions/try-loop-100](src/core/Test/ExceptionsTryLoop100/ExceptionsTryLoop100.purs) | 13.21 μs | 8.14 μs | 0.087 μs |
| ↳ /C | 1.36x | 0.83x | 0.0089x |
| ↳ /JS | 2.07x | 1.28x | 0.014x |
| [exceptions/throw-catch-loop-100](src/core/Test/ExceptionsThrowCatchLoop100/ExceptionsThrowCatchLoop100.purs) | 72.55 μs | 44.44 μs | 30.85 μs |
| ↳ /C | 2.29x | 1.41x | 0.98x |
| ↳ /JS | 0.22x | 0.13x | 0.094x |
| [int/fromString-loop-1000](src/core/Test/IntFromStringLoop1000/IntFromStringLoop1000.purs) | 50.13 μs | 56.95 μs | 19.63 μs |
| ↳ /C | 6.58x | 7.47x | 2.58x |
| ↳ /JS | 1.70x | 1.93x | 0.66x |
| [number/math-chain-10000](src/core/Test/NumberMathChain10000/NumberMathChain10000.purs) | 225.54 μs | 296.92 μs | 232.64 μs |
| ↳ /C | 6.58x | 8.66x | 6.79x |
| ↳ /JS | 1.54x | 2.03x | 1.59x |
| [record/merge-show-1000](src/core/Test/RecordMergeShow1000/RecordMergeShow1000.purs) | 1106.53 μs | 238.73 μs | 113.13 μs |
| ↳ /C | 9.45x | 2.04x | 0.97x |
| ↳ /JS | 3.59x | 0.77x | 0.37x |
| [map/ordered-ops-1000](src/core/Test/MapOrderedOps1000/MapOrderedOps1000.purs) | 1199.37 μs | 2353.98 μs | 11.16 μs |
| ↳ /C | 35.52x | 69.71x | 0.33x |
| ↳ /JS | 3.31x | 6.49x | 0.031x |
| [ast/rewrite-10000](src/core/Test/AstRewrite10000/AstRewrite10000.purs) | 646.32 μs | 1015.57 μs | 734.07 μs |
| ↳ /C | 23.61x | 37.09x | 26.81x |
| ↳ /JS | 3.57x | 5.61x | 4.06x |
| [enum/enumFromTo-10000](src/core/Test/EnumFromTo10000/EnumFromTo10000.purs) | 17.54 μs | 38.80 μs | 30.54 μs |
| ↳ /C | 14.74x | 32.61x | 25.67x |
| ↳ /JS | 0.028x | 0.063x | 0.049x |
| [functions/curried-5-loop-10000](src/core/Test/FunctionsCurried5Loop10000/FunctionsCurried5Loop10000.purs) | 135.52 μs | 1705.45 μs | 82.53 μs |
| ↳ /C | 3.57x | 44.94x | 2.17x |
| ↳ /JS | 0.89x | 11.16x | 0.54x |
| [functions/uncurried-fn5-loop-10000](src/core/Test/FunctionsUncurriedFn5Loop10000/FunctionsUncurriedFn5Loop10000.purs) | 96.15 μs | 135.87 μs | 82.88 μs |
| ↳ /C | 2.53x | 3.57x | 2.18x |
| ↳ /JS | 1.19x | 1.68x | 1.02x |
| [number/fromString-loop-1000](src/core/Test/NumberFromStringLoop1000/NumberFromStringLoop1000.purs) | 80.65 μs | 38.67 μs | 17.95 μs |
| ↳ /C | 6.65x | 3.19x | 1.48x |
| ↳ /JS | 2.27x | 1.09x | 0.51x |
| [number/show-loop-1000](src/core/Test/NumberShowLoop1000/NumberShowLoop1000.purs) | 213.33 μs | 121.98 μs | 102.52 μs |
| ↳ /C | 2.64x | 1.51x | 1.27x |
| ↳ /JS | 3.15x | 1.80x | 1.51x |
| [foldable/find-last-10000](src/core/Test/FoldableFindLast10000/FoldableFindLast10000.purs) | 94.39 μs | 116.40 μs | 11.88 μs |
| ↳ /C | 21.07x | 25.98x | 2.65x |
| ↳ /JS | 0.42x | 0.51x | 0.052x |
| [foldable/traverseWithIndex-10000](src/core/Test/FoldableTraverseWithIndex10000/FoldableTraverseWithIndex10000.purs) | 810.50 μs | 95.69 μs | 42.02 μs |
| ↳ /C | 138.78x | 16.38x | 7.20x |
| ↳ /JS | 0.75x | 0.088x | 0.039x |
| [array/nub-1000](src/core/Test/ArrayNub1000/ArrayNub1000.purs) | 3.63 μs | 331.86 μs | 3.89 μs |
| ↳ /C | 8.43x | 771.77x | 9.04x |
| ↳ /JS | 0.014x | 1.28x | 0.015x |
| [string/sort-100](src/core/Test/StringSort100/StringSort100.purs) | 12.96 μs | 4.06 μs | 3.47 μs |
| ↳ /C | 6.89x | 2.16x | 1.85x |
| ↳ /JS | 0.86x | 0.27x | 0.23x |
| [string/fromCodePointArray-1k](src/core/Test/StringFromCodePointArray1k/StringFromCodePointArray1k.purs) | 32.52 μs | 50.42 μs | 12.41 μs |
| ↳ /C | 35.35x | 54.81x | 13.48x |
| ↳ /JS | 0.90x | 1.39x | 0.34x |
| [lazy/chain-100](src/core/Test/LazyChain100/LazyChain100.purs) | 89.49 μs | 1680.79 μs | 9.64 μs |
| ↳ /C | 9.55x | 179.38x | 1.03x |
| ↳ /JS | 0.79x | 14.90x | 0.085x |
| [transformers/state-except-eval-1000](src/core/Test/TransformersStateExceptEval1000/TransformersStateExceptEval1000.purs) | 104.10 μs | 75.87 μs | 3.47 μs |
| ↳ /C | 46.68x | 34.02x | 1.55x |
| ↳ /JS | 0.63x | 0.46x | 0.021x |
| [transformers/reader-state-effect-1000](src/core/Test/TransformersReaderStateEffect1000/TransformersReaderStateEffect1000.purs) | 14.52 μs | 15.33 μs | 1.58 μs |
| ↳ /C | 13.32x | 14.06x | 1.45x |
| ↳ /JS | 0.045x | 0.047x | 0.0048x |
| [transformers/writer-tell-1000](src/core/Test/TransformersWriterTell1000/TransformersWriterTell1000.purs) | 182.24 μs | 140.10 μs | 22.38 μs |
| ↳ /C | 44.89x | 34.51x | 5.51x |
| ↳ /JS | 2.99x | 2.30x | 0.37x |
| [either/traverse-either-1000](src/core/Test/EitherTraverse1000/EitherTraverse1000.purs) | 9.77 μs | 22.88 μs | 6.96 μs |
| ↳ /C | 3.10x | 7.26x | 2.21x |
| ↳ /JS | 0.062x | 0.15x | 0.044x |
| [tailrec/tailRecM-either-10000](src/core/Test/TailRecMEither10000/TailRecMEither10000.purs) | 52.58 μs | 548.18 μs | 43.81 μs |
| ↳ /C | 1.64x | 17.07x | 1.36x |
| ↳ /JS | 0.44x | 4.63x | 0.37x |
| [tailrec/tailRecM-effect-10000](src/core/Test/TailRecMEffect10000/TailRecMEffect10000.purs) | 51.96 μs | 465.49 μs | 41.88 μs |
| ↳ /C | 1.67x | 14.93x | 1.34x |
| ↳ /JS | 0.085x | 0.76x | 0.068x |
| [map/string-keys-1000](src/core/Test/MapStringKeys1000/MapStringKeys1000.purs) | 1481.43 μs | 76.77 μs | 29.12 μs |
| ↳ /C | 95.21x | 4.93x | 1.87x |
| ↳ /JS | 2.96x | 0.15x | 0.058x |
| [map/composite-key-1000](src/core/Test/MapCompositeKey1000/MapCompositeKey1000.purs) | 2683.89 μs | 169.44 μs | 37.59 μs |
| ↳ /C | 193.22x | 12.20x | 2.71x |
| ↳ /JS | 3.34x | 0.21x | 0.047x |
| [set/ops-1000](src/core/Test/SetOps1000/SetOps1000.purs) | 2758.29 μs | 49.00 μs | 15.05 μs |
| ↳ /C | 367.77x | 6.53x | 2.01x |
| ↳ /JS | 3.22x | 0.057x | 0.018x |
| [parser/combinator-expr-100](src/core/Test/ParserCombinatorExpr100/ParserCombinatorExpr100.purs) | 461.73 μs | 321.00 μs | 105.32 μs |
| ↳ /C | 187.69x | 130.49x | 42.81x |
| ↳ /JS | 0.76x | 0.53x | 0.17x |
| [graph/bfs-topo-500](src/core/Test/GraphBfsTopo500/GraphBfsTopo500.purs) | 866.72 μs | 69.45 μs | 8.15 μs |
| ↳ /C | 525.29x | 42.09x | 4.94x |
| ↳ /JS | 2.59x | 0.21x | 0.024x |
| [list/pipeline-10000](src/core/Test/ListPipeline10000/ListPipeline10000.purs) | 692.13 μs | 2622.24 μs | 27.75 μs |
| ↳ /C | 48.57x | 184.02x | 1.95x |
| ↳ /JS | 2.38x | 9.02x | 0.095x |
| [list/sort-groupby-2000](src/core/Test/ListSortGroupBy2000/ListSortGroupBy2000.purs) | 1471.24 μs | 442.07 μs | 158.45 μs |
| ↳ /C | 63.61x | 19.11x | 6.85x |
| ↳ /JS | 2.80x | 0.84x | 0.30x |
| [array/sortWith-records-2000](src/core/Test/ArraySortWithRecords2000/ArraySortWithRecords2000.purs) | 199.84 μs | 619.06 μs | 579.77 μs |
| ↳ /C | 4.53x | 14.05x | 13.16x |
| ↳ /JS | 0.40x | 1.23x | 1.15x |
| [array/partition-span-5000](src/core/Test/ArrayPartitionSpan5000/ArrayPartitionSpan5000.purs) | 54.52 μs | 81.07 μs | 12.96 μs |
| ↳ /C | 3.39x | 5.04x | 0.81x |
| ↳ /JS | 0.68x | 1.01x | 0.16x |
| [array/st-splice-sort-5000](src/core/Test/ArraySTSpliceSort5000/ArraySTSpliceSort5000.purs) | 1038.90 μs | 1840.83 μs | 1046.65 μs |
| ↳ /C | 8.29x | 14.69x | 8.35x |
| ↳ /JS | 1.92x | 3.41x | 1.94x |
| [typeclass/generic-eq-ord-show-2000](src/core/Test/TypeclassGeneric2000/TypeclassGeneric2000.purs) | 343.86 μs | 71.73 μs | 16.56 μs |
| ↳ /C | 17.73x | 3.70x | 0.85x |
| ↳ /JS | 1.08x | 0.23x | 0.052x |
| [typeclass/polymorphic-dispatch-10000](src/core/Test/TypeclassPolyDispatch10000/TypeclassPolyDispatch10000.purs) | 36.98 μs | 579.48 μs | 7.64 μs |
| ↳ /C | 5.39x | 84.47x | 1.11x |
| ↳ /JS | 0.11x | 1.71x | 0.023x |
| [record/builder-rowops-1000](src/core/Test/RecordBuilderRowOps1000/RecordBuilderRowOps1000.purs) | 154.81 μs | 149.57 μs | 111.05 μs |
| ↳ /C | 58.42x | 56.44x | 41.90x |
| ↳ /JS | 0.34x | 0.33x | 0.25x |
| [int/bits-hash-10000](src/core/Test/IntBitsHash10000/IntBitsHash10000.purs) | 121.85 μs | 433.58 μs | 165.20 μs |
| ↳ /C | 1.12x | 3.99x | 1.52x |
| ↳ /JS | 1.19x | 4.22x | 1.61x |
| [string/char-enum-fold-2000](src/core/Test/StringCharEnumFold2000/StringCharEnumFold2000.purs) | 142.21 μs | 158.93 μs | 18.49 μs |
| ↳ /C | 22.64x | 25.31x | 2.94x |
| ↳ /JS | 1.88x | 2.10x | 0.24x |
| [string/regex-replace-fn-500](src/core/Test/StringRegexReplaceFn500/StringRegexReplaceFn500.purs) | 513.90 μs | 179.13 μs | 70.52 μs |
| ↳ /C | 0.91x | 0.32x | 0.12x |
| ↳ /JS | 1.70x | 0.59x | 0.23x |
| [foldable/foldM-effect-5000](src/core/Test/FoldableFoldMEffect5000/FoldableFoldMEffect5000.purs) | 59.55 μs | 164.88 μs | 30.40 μs |
| ↳ /C | 2.15x | 5.95x | 1.10x |
| ↳ /JS | 0.12x | 0.33x | 0.061x |
| [closures/compose-chain-5000](src/core/Test/ClosuresComposeChain5000/ClosuresComposeChain5000.purs) | 270.74 μs | 347.34 μs | 8.31 μs |
| ↳ /C | 40.71x | 52.23x | 1.25x |
| ↳ /JS | 4.08x | 5.23x | 0.13x |
| [map/union-with-asymmetric-2000](src/core/Test/MapUnionWithAsymmetric2000/MapUnionWithAsymmetric2000.purs) | 7107.98 μs | 110.11 μs | 105.51 μs |
| ↳ /C | 428.97x | 6.64x | 6.37x |
| ↳ /JS | 4.28x | 0.066x | 0.063x |
| [ast/traverse-state-2000](src/core/Test/AstTraverseState2000/AstTraverseState2000.purs) | 897.83 μs | 419.17 μs | 329.09 μs |
| ↳ /C | 60.95x | 28.46x | 22.34x |
| ↳ /JS | 2.83x | 1.32x | 1.04x |
| [list/sort-guard-struct-1000](src/core/Test/ListSortGuardStruct1000/ListSortGuardStruct1000.purs) | 1772.18 μs | 114.45 μs | 83.91 μs |
| ↳ /C | 344.78x | 22.27x | 16.32x |
| ↳ /JS | 2.02x | 0.13x | 0.096x |
| [perceus/rbtree-ck-2000](src/core/Test/PerceusRBTreeCk2000/PerceusRBTreeCk2000.purs) | 2742.59 μs | 4565.54 μs | 1270.66 μs |
| ↳ /C | 36.39x | 60.58x | 16.86x |
| ↳ /JS | 3.13x | 5.21x | 1.45x |
| [perceus/deriv-6](src/core/Test/PerceusDeriv6/PerceusDeriv6.purs) | 1676.75 μs | 2427.87 μs | 1013.32 μs |
| ↳ /C | 26.67x | 38.62x | 16.12x |
| ↳ /JS | 3.35x | 4.84x | 2.02x |
| [perceus/cfold-12](src/core/Test/PerceusCFold12/PerceusCFold12.purs) | 2036.14 μs | 4137.44 μs | 1281.83 μs |
| ↳ /C | 12.03x | 24.45x | 7.57x |
| ↳ /JS | 3.87x | 7.87x | 2.44x |
| [perceus/nqueens-9](src/core/Test/PerceusNQueens9/PerceusNQueens9.purs) | 2437.01 μs | 7073.88 μs | 777.33 μs |
| ↳ /C | 7.36x | 21.38x | 2.35x |
| ↳ /JS | 1.10x | 3.21x | 0.35x |
| [perceus/quicksort-st-4000](src/core/Test/PerceusQuicksortST4000/PerceusQuicksortST4000.purs) | 1025.15 μs | 9450.94 μs | 268.26 μs |
| ↳ /C | 14.53x | 133.92x | 3.80x |
| ↳ /JS | 0.11x | 1.03x | 0.029x |
| [vm/stack-machine-5000](src/core/Test/VmStackMachine5000/VmStackMachine5000.purs) | 716.97 μs | 1484.83 μs | 145.83 μs |
| ↳ /C | 126.01x | 260.95x | 25.63x |
| ↳ /JS | 0.75x | 1.56x | 0.15x |
| [vm/brainfuck-interp](src/core/Test/VmBrainfuckInterp/VmBrainfuckInterp.purs) | 4947.38 μs | 5356.12 μs | 620.98 μs |
| ↳ /C | 133.79x | 144.84x | 16.79x |
| ↳ /JS | 1.69x | 1.83x | 0.21x |
| [dsl/expr-eval-500](src/core/Test/DslExprEval500/DslExprEval500.purs) | 3125.85 μs | 4637.49 μs | 1156.18 μs |
| ↳ /C | 65.19x | 96.72x | 24.11x |
| ↳ /JS | 2.11x | 3.12x | 0.78x |
| [dsl/regex-deriv-500](src/core/Test/DslRegexDeriv500/DslRegexDeriv500.purs) | 3759.05 μs | 7553.75 μs | 2080.05 μs |
| ↳ /C | 30.70x | 61.69x | 16.99x |
| ↳ /JS | 2.42x | 4.87x | 1.34x |
| [dsl/free-run-2000](src/core/Test/DslFreeRun2000/DslFreeRun2000.purs) | 1259.31 μs | 2563.75 μs | 8.68 μs |
| ↳ /C | 233.21x | 474.77x | 1.61x |
| ↳ /JS | 6.24x | 12.70x | 0.043x |
| [dp/edit-distance-80](src/core/Test/DpEditDistance80/DpEditDistance80.purs) | 247.63 μs | 2569.32 μs | 109.48 μs |
| ↳ /C | 22.09x | 229.20x | 9.77x |
| ↳ /JS | 0.070x | 0.72x | 0.031x |
| [dp/matrix-chain-40](src/core/Test/DpMatrixChain40/DpMatrixChain40.purs) | 956.11 μs | 4192.05 μs | 42.05 μs |
| ↳ /C | 250.29x | 1097.40x | 11.01x |
| ↳ /JS | 0.56x | 2.44x | 0.025x |
| [dp/wildcard-match-100](src/core/Test/DpWildcardMatch100/DpWildcardMatch100.purs) | 483.47 μs | 8360.10 μs | 283.92 μs |
| ↳ /C | 12.06x | 208.53x | 7.08x |
| ↳ /JS | 0.096x | 1.66x | 0.056x |
| [sim/game-of-life-32](src/core/Test/SimGameOfLife32/SimGameOfLife32.purs) | 2063.58 μs | 787.61 μs | 190.74 μs |
| ↳ /C | 78.08x | 29.80x | 7.22x |
| ↳ /JS | 0.19x | 0.073x | 0.018x |
| [game/sudoku-solver](src/core/Test/GameSudokuSolver/GameSudokuSolver.purs) | 2178.32 μs | 3749.43 μs | 373.38 μs |
| ↳ /C | 57.49x | 98.96x | 9.85x |
| ↳ /JS | 0.42x | 0.73x | 0.072x |
| [graph/grid-dijkstra-24](src/core/Test/GraphGridDijkstra24/GraphGridDijkstra24.purs) | 789.91 μs | 2346.80 μs | 28.73 μs |
| ↳ /C | 137.14x | 407.43x | 4.99x |
| ↳ /JS | 0.71x | 2.12x | 0.026x |
| [graph/kruskal-uf-1000](src/core/Test/GraphKruskalUf1000/GraphKruskalUf1000.purs) | 727.86 μs | 6272.58 μs | 297.68 μs |
| ↳ /C | 13.51x | 116.46x | 5.53x |
| ↳ /JS | 0.57x | 4.94x | 0.23x |
| [graph/huffman-tree-1000](src/core/Test/GraphHuffmanTree1000/GraphHuffmanTree1000.purs) | 317.11 μs | 2029.97 μs | 22.00 μs |
| ↳ /C | 75.32x | 482.18x | 5.23x |
| ↳ /JS | 0.82x | 5.25x | 0.057x |
| [graph/word-ladder-bfs](src/core/Test/GraphWordLadderBfs/GraphWordLadderBfs.purs) | 1004.85 μs | 1262.80 μs | 61.04 μs |
| ↳ /C | 269.40x | 338.55x | 16.36x |
| ↳ /JS | 1.43x | 1.79x | 0.087x |
| [geom/rect-sweep-500](src/core/Test/GeomRectSweep500/GeomRectSweep500.purs) | 342.18 μs | 2097.20 μs | 200.70 μs |
| ↳ /C | 16.92x | 103.72x | 9.93x |
| ↳ /JS | 0.11x | 0.68x | 0.065x |
| [cache/lru-2000](src/core/Test/CacheLru2000/CacheLru2000.purs) | 1517.61 μs | 2887.41 μs | 10.30 μs |
| ↳ /C | 381.31x | 725.48x | 2.59x |
| ↳ /JS | 2.80x | 5.33x | 0.019x |
| [cache/lfu-2000](src/core/Test/CacheLfu2000/CacheLfu2000.purs) | 2108.76 μs | 3211.70 μs | 19.78 μs |
| ↳ /C | 235.09x | 358.05x | 2.20x |
| ↳ /JS | 3.51x | 5.35x | 0.033x |
| [trie/prefix-scores-1000](src/core/Test/TriePrefixScores1000/TriePrefixScores1000.purs) | 239.46 μs | 844.06 μs | 73.37 μs |
| ↳ /C | 34.06x | 120.07x | 10.44x |
| ↳ /JS | 0.15x | 0.52x | 0.045x |
| [bits/bloom-filter-5000](src/core/Test/BitsBloomFilter5000/BitsBloomFilter5000.purs) | 111.48 μs | 1323.55 μs | 22.18 μs |
| ↳ /C | 22.39x | 265.77x | 4.45x |
| ↳ /JS | 0.090x | 1.07x | 0.018x |
| [algo/sliding-window-5000](src/core/Test/AlgoSlidingWindow5000/AlgoSlidingWindow5000.purs) | 936.43 μs | 2514.64 μs | 61.08 μs |
| ↳ /C | 51.42x | 138.09x | 3.35x |
| ↳ /JS | 0.32x | 0.86x | 0.021x |
| [num/dot-product-5000](src/core/Test/NumDotProduct5000/NumDotProduct5000.purs) | 56.87 μs | 700.09 μs | 24.93 μs |
| ↳ /C | 5.52x | 67.97x | 2.42x |
| ↳ /JS | 0.093x | 1.15x | 0.041x |
| [num/n-body-50](src/core/Test/NumNBody50/NumNBody50.purs) | 686.22 μs | 1519.77 μs | 81.95 μs |
| ↳ /C | 34.68x | 76.79x | 4.14x |
| ↳ /JS | 1.07x | 2.38x | 0.13x |
| [num/kmeans-200](src/core/Test/NumKMeans200/NumKMeans200.purs) | 617.51 μs | 1451.76 μs | 69.09 μs |
| ↳ /C | 73.69x | 173.24x | 8.24x |
| ↳ /JS | 0.21x | 0.48x | 0.023x |
| [num/image-blur-32](src/core/Test/NumImageBlur32/NumImageBlur32.purs) | 173.21 μs | 247.60 μs | 12.56 μs |
| ↳ /C | 76.64x | 109.56x | 5.56x |
| ↳ /JS | 0.25x | 0.36x | 0.018x |
| [num/matmul-24](src/core/Test/NumMatMul24/NumMatMul24.purs) | 99.20 μs | 706.84 μs | 20.46 μs |
| ↳ /C | 36.20x | 257.97x | 7.47x |
| ↳ /JS | 0.082x | 0.59x | 0.017x |
| [text/json-printer-500](src/core/Test/TextJsonPrinter500/TextJsonPrinter500.purs) | 203.85 μs | 133.65 μs | 41.51 μs |
| ↳ /C | 7.96x | 5.22x | 1.62x |
| ↳ /JS | 1.69x | 1.11x | 0.35x |
| [text/json-diff-200](src/core/Test/TextJsonDiff200/TextJsonDiff200.purs) | 616.05 μs | 472.24 μs | 125.46 μs |
| ↳ /C | 43.45x | 33.30x | 8.85x |
| ↳ /JS | 2.84x | 2.17x | 0.58x |
| [text/csv-report-500](src/core/Test/TextCsvReport500/TextCsvReport500.purs) | 632.44 μs | 535.21 μs | 44.00 μs |
| ↳ /C | 94.25x | 79.76x | 6.56x |
| ↳ /JS | 1.41x | 1.19x | 0.098x |
| [text/markdown-render-200](src/core/Test/TextMarkdownRender200/TextMarkdownRender200.purs) | 264.79 μs | 189.89 μs | 77.16 μs |
| ↳ /C | 7.63x | 5.47x | 2.22x |
| ↳ /JS | 1.06x | 0.76x | 0.31x |
| [text/lz77-rle-1000](src/core/Test/TextLz77Rle1000/TextLz77Rle1000.purs) | 142.06 μs | 74.72 μs | 20.07 μs |
| ↳ /C | 20.89x | 10.99x | 2.95x |
| ↳ /JS | 0.24x | 0.13x | 0.034x |
| [app/inventory-reducer-2000](src/core/Test/AppInventoryReducer2000/AppInventoryReducer2000.purs) | 1607.91 μs | 2591.96 μs | 21.27 μs |
| ↳ /C | 136.26x | 219.66x | 1.80x |
| ↳ /JS | 3.00x | 4.83x | 0.040x |
| [app/order-book-1000](src/core/Test/AppOrderBook1000/AppOrderBook1000.purs) | 843.36 μs | 1013.65 μs | 27.01 μs |
| ↳ /C | 92.17x | 110.78x | 2.95x |
| ↳ /JS | 3.02x | 3.63x | 0.097x |
| [app/bank-ledger-2000](src/core/Test/AppBankLedger2000/AppBankLedger2000.purs) | 2313.95 μs | 3890.41 μs | 44.21 μs |
| ↳ /C | 102.61x | 172.52x | 1.96x |
| ↳ /JS | 2.27x | 3.82x | 0.043x |
| [app/sales-join-1000](src/core/Test/AppSalesJoin1000/AppSalesJoin1000.purs) | 1035.24 μs | 1265.32 μs | 15.48 μs |
| ↳ /C | 429.56x | 525.03x | 6.43x |
| ↳ /JS | 3.11x | 3.81x | 0.047x |
| [app/spreadsheet-eval-200](src/core/Test/AppSpreadsheetEval200/AppSpreadsheetEval200.purs) | 152.50 μs | 451.90 μs | 10.10 μs |
| ↳ /C | 118.22x | 350.31x | 7.83x |
| ↳ /JS | 1.55x | 4.59x | 0.10x |
| [optics/profunctor-lens-2000](src/core/Test/OpticsProfunctor2000/OpticsProfunctor2000.purs) | 4224.55 μs | 6211.42 μs | 77.50 μs |
| ↳ /C | 174.86x | 257.10x | 3.21x |
| ↳ /JS | 0.41x | 0.61x | 0.0076x |
| [mtl/tagless-appm-2000](src/core/Test/MtlTaglessAppM2000/MtlTaglessAppM2000.purs) | 36.24 μs | 2509.62 μs | 9.14 μs |
| ↳ /C | 4.16x | 287.80x | 1.05x |
| ↳ /JS | 0.044x | 3.03x | 0.011x |
| [rowtolist/record-codec-2000](src/core/Test/RowToListCodec2000/RowToListCodec2000.purs) | 124.61 μs | 1319.96 μs | 46.07 μs |
| ↳ /C | 1.99x | 21.04x | 0.73x |
| ↳ /JS | 0.052x | 0.55x | 0.019x |
| [variant/open-dispatch-2000](src/core/Test/VariantDispatch2000/VariantDispatch2000.purs) | 809.43 μs | 1878.69 μs | 16.93 μs |
| ↳ /C | 24.63x | 57.17x | 0.52x |
| ↳ /JS | 0.42x | 0.97x | 0.0088x |
| [fold/existential-stream-2000](src/core/Test/FoldStream2000/FoldStream2000.purs) | 439.35 μs | 12751.12 μs | 239.56 μs |
| ↳ /C | 2.01x | 58.36x | 1.10x |
| ↳ /JS | 0.097x | 2.82x | 0.053x |
| [Array Indexing](src/core/Test/ArrayIndexing/ArrayIndexing.purs) | 6203.08 μs | 828237.04 μs | 6040.54 μs |
| ↳ /C | 0.94x | 125.70x | 0.92x |
| ↳ /JS | 0.25x | 32.73x | 0.24x |
| [JSON to Typed AST](src/core/Test/JsonTypedAst/JsonTypedAst.purs) | 85866.71 μs | 95367.58 μs | 95541.08 μs |
| ↳ /C | 8.13x | 9.03x | 9.05x |
| ↳ /JS | 1.06x | 1.18x | 1.18x |
| [JSON Decoding](src/core/Test/JsonDecoding/JsonDecoding.purs) | 11449.21 μs | 12634.46 μs | 4329.92 μs |
| ↳ /C | 17.41x | 19.21x | 6.58x |
| ↳ /JS | 1.23x | 1.36x | 0.47x |
| **Total Stable** | <strong>234.32 ms</strong> | <strong>2184.01 ms</strong> | <strong>330.08 ms</strong> |
| ↳ /C | <strong>9.36x</strong> | <strong>87.24x</strong> | <strong>13.19x</strong> |
| ↳ μ/C | <strong>69.47x</strong> | <strong>3076452.30x</strong> | <strong>492114.40x</strong> |
| ↳ Q₂/C | <strong>34.06x</strong> | <strong>69.71x</strong> | <strong>6.79x</strong> |
| ↳ Q₄/C | <strong>525.29x</strong> | <strong>354971666.67x</strong> | <strong>73763541.67x</strong> |
| ↳ G/C | <strong>26.45x</strong> | <strong>110.43x</strong> | <strong>11.38x</strong> |
| ↳ /JS | <strong>0.69x</strong> | <strong>6.41x</strong> | <strong>0.97x</strong> |
| ↳ μ/JS | <strong>1.25x</strong> | <strong>7.32x</strong> | <strong>4.30x</strong> |
| ↳ Q₂/JS | <strong>0.71x</strong> | <strong>1.50x</strong> | <strong>0.13x</strong> |
| ↳ Q₄/JS | <strong>8.56x</strong> | <strong>562.53x</strong> | <strong>564.99x</strong> |
| ↳ G/JS | <strong>0.37x</strong> | <strong>1.54x</strong> | <strong>0.16x</strong> |
|  | <div align="center">**WIP**<br>↓</div> |  |  |
| [array/record-pipeline](src/core/Test/ArrayRecordPipeline/ArrayRecordPipeline.purs) | — | — | — |
| [crypto/sha3-256](src/core/Test/CryptoSha3256/CryptoSha3256.purs) | — | — | — |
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
| **Total** | <strong>234.32 ms</strong> (n=151/153) | <strong>2184.01 ms</strong> (n=151/153) | <strong>330.08 ms</strong> (n=151/153) |
| ↳ /C | <strong>9.36x</strong> | <strong>87.24x</strong> | <strong>13.19x</strong> |
| ↳ μ/C | <strong>69.47x</strong> | <strong>3076452.30x</strong> | <strong>492114.40x</strong> |
| ↳ Q₂/C | <strong>34.06x</strong> | <strong>69.71x</strong> | <strong>6.79x</strong> |
| ↳ Q₄/C | <strong>525.29x</strong> | <strong>354971666.67x</strong> | <strong>73763541.67x</strong> |
| ↳ G/C | <strong>26.45x</strong> | <strong>110.43x</strong> | <strong>11.38x</strong> |
| ↳ /JS | <strong>0.69x</strong> | <strong>6.41x</strong> | <strong>0.97x</strong> |
| ↳ μ/JS | <strong>1.25x</strong> | <strong>7.32x</strong> | <strong>4.30x</strong> |
| ↳ Q₂/JS | <strong>0.71x</strong> | <strong>1.50x</strong> | <strong>0.13x</strong> |
| ↳ Q₄/JS | <strong>8.56x</strong> | <strong>562.53x</strong> | <strong>564.99x</strong> |
| ↳ G/JS | <strong>0.37x</strong> | <strong>1.54x</strong> | <strong>0.16x</strong> |

</details>

#### Python

![Python core benchmarks total (lower is better)](docs/assets/charts/core-python.svg?v=a2febd5b)

![Python core benchmarks ratio vs C (lower is better)](docs/assets/charts/core-python-ratio-c.svg?v=1be14a0f)

![Python core benchmarks ratio vs JS (lower is better)](docs/assets/charts/core-python-ratio-js.svg?v=64934d99)

<details>
<summary>Detailed results</summary>

Python Benchmark | Hand-written PureScript<br>↓<br>[pypurs](https://github.com/0x000000000000000000001/pypurs)<br>↓<br>Python 3.13<br>↓<br>CPython | Hand-written FP-style Python FFI<br>↓<br>[pypurs](https://github.com/0x000000000000000000001/pypurs)<br>↓<br>Python 3.13<br>↓<br>CPython | Hand-written imperative Python FFI<br>↓<br>[pypurs](https://github.com/0x000000000000000000001/pypurs)<br>↓<br>Python 3.13<br>↓<br>CPython |
--- | --- | --- | --- |
|  | <div align="center">**Stable**<br>↓</div> |  |  |
| [AST Evaluation](src/core/Test/AstTree/AstTree.purs) | 3.83 μs | 2.24 μs | 2.47 μs |
| ↳ /C | 39.90x | 23.32x | 25.71x |
| ↳ /JS | 14.73x | 8.61x | 9.49x |
| [Fibonacci](src/core/Test/Fib/Fib.purs) | 16.39 μs | 6.08 μs | 6.48 μs |
| ↳ /C | 210.15x | 77.97x | 83.09x |
| ↳ /JS | 54.64x | 20.27x | 21.60x |
| [List Processing](src/core/Test/ListOps/ListOps.purs) | 97.78 μs | 97.01 μs | 23.08 μs |
| ↳ /C | 81483.56x | 80839.30x | 19230.28x |
| ↳ /JS | 11.32x | 11.23x | 2.67x |
| [Tail Call Optimization](src/core/Test/TCO/TCO.purs) | 3041.00 μs | 3462.21 μs | 3065.49 μs |
| ↳ /C | 93.80x | 106.79x | 94.56x |
| ↳ /JS | 16.25x | 18.50x | 16.38x |
| [Deep Record Updates](src/core/Test/Records/Records.purs) | 2222.30 μs | 3984.20 μs | 773.64 μs |
| ↳ /C | 688.02x | 1233.50x | 239.52x |
| ↳ /JS | 29.89x | 53.59x | 10.41x |
| [Ackermann](src/core/Test/Ackermann/Ackermann.purs) | 762.53 μs | 294.96 μs | 241.84 μs |
| ↳ /C | 46.75x | 18.08x | 14.83x |
| ↳ /JS | 11.42x | 4.42x | 3.62x |
| [Church Numerals](src/core/Test/Church/Church.purs) | 0.19 μs | 10129.08 μs | 1649.73 μs |
| ↳ /C | 172.22x | 9208258.18x | 1499758.52x |
| ↳ /JS | 0.00015x | 7.98x | 1.30x |
| [Prime Sieve](src/core/Test/Primes/Primes.purs) | 1230.32 μs | 1506.62 μs | 17.40 μs |
| ↳ /C | 16625.99x | 20359.80x | 235.17x |
| ↳ /JS | 21.21x | 25.97x | 0.30x |
| [Red-Black Tree](src/core/Test/RBTree/RBTree.purs) | 271644.54 μs | 577993.21 μs | 213459.33 μs |
| ↳ /C | 74.99x | 159.56x | 58.93x |
| ↳ /JS | 3.22x | 6.86x | 2.53x |
| [Polymorphism](src/core/Test/Polymorphism/Polymorphism.purs) | 0.18 μs | 934559.29 μs | 504240.50 μs |
| ↳ /C | 149.71x | 778799410.00x | 420200416.67x |
| ↳ /JS | 0.000015x | 78.95x | 42.60x |
| [State Monad](src/core/Test/StateMonad/StateMonad.purs) | 2.08 μs | 870.24 μs | 15.83 μs |
| ↳ /C | 1888.92x | 791129.26x | 14390.72x |
| ↳ /JS | 0.044x | 18.38x | 0.33x |
| [Lazy Evaluation](src/core/Test/LazyEvaluation/LazyEvaluation.purs) | 0.23 μs | 135893.12 μs | 14397.25 μs |
| ↳ /C | 208.53x | 123539204.55x | 13088409.09x |
| ↳ /JS | 0.000016x | 9.67x | 1.02x |
| [Array Processing](src/core/Test/ArrayOps/ArrayOps.purs) | 87.45 μs | 39.59 μs | 19.15 μs |
| ↳ /C | 62461.86x | 28279.97x | 13680.10x |
| ↳ /JS | 12.37x | 5.60x | 2.71x |
| [RowToList](src/core/Test/RowToList/RowToList.purs) | 0.066 μs | 1.19 μs | 0.14 μs |
| ↳ /C | 55.37x | 995.36x | 118.86x |
| ↳ /JS | 1.90x | 34.13x | 4.08x |
| [array/map-10000](src/core/Test/ArrayMap10000/ArrayMap10000.purs) | 2149.00 μs | 820.43 μs | 536.08 μs |
| ↳ /C | 4775.56x | 1823.19x | 1191.29x |
| ↳ /JS | 17.62x | 6.73x | 4.40x |
| [array/filter-10000](src/core/Test/ArrayFilter10000/ArrayFilter10000.purs) | 1073.58 μs | 552.68 μs | 424.61 μs |
| ↳ /C | 231.87x | 119.37x | 91.71x |
| ↳ /JS | 8.41x | 4.33x | 3.33x |
| [array/foldl-sum-10000](src/core/Test/ArrayFoldlSum10000/ArrayFoldlSum10000.purs) | 1328.58 μs | 239.79 μs | 166.30 μs |
| ↳ /C | 4581.30x | 826.87x | 573.46x |
| ↳ /JS | 18.91x | 3.41x | 2.37x |
| [array/sort-descending-10000](src/core/Test/ArraySortDescending10000/ArraySortDescending10000.purs) | 3519.09 μs | 598.19 μs | 351.79 μs |
| ↳ /C | 1234.77x | 209.89x | 123.44x |
| ↳ /JS | 6.27x | 1.06x | 0.63x |
| [array/eq-neq-last-10000](src/core/Test/ArrayEqNeqLast10000/ArrayEqNeqLast10000.purs) | 837.43 μs | 187.24 μs | 170.51 μs |
| ↳ /C | 1249.90x | 279.47x | 254.50x |
| ↳ /JS | 16.22x | 3.63x | 3.30x |
| [array/append-1000](src/core/Test/ArrayAppend1000/ArrayAppend1000.purs) | 297.42 μs | 112.53 μs | 85.28 μs |
| ↳ /C | 3418.60x | 1293.47x | 980.20x |
| ↳ /JS | 9.85x | 3.73x | 2.82x |
| [foldable/traverse-maybe-1000](src/core/Test/TraverseMaybe1000/TraverseMaybe1000.purs) | 171.12 μs | 647.42 μs | 55.70 μs |
| ↳ /C | 3889.10x | 14714.02x | 1265.82x |
| ↳ /JS | 2.12x | 8.03x | 0.69x |
| [foldable/traverse-maybe-fail-first-1000](src/core/Test/TraverseMaybeFailFirst1000/TraverseMaybeFailFirst1000.purs) | 0.18 μs | 589.40 μs | 25.98 μs |
| ↳ /C | 138.29x | 453388.41x | 19984.98x |
| ↳ /JS | 0.0026x | 8.62x | 0.38x |
| [foldable/traverse-maybe-fail-last-1000](src/core/Test/TraverseMaybeFailLast1000/TraverseMaybeFailLast1000.purs) | 83.29 μs | 590.42 μs | 25.76 μs |
| ↳ /C | 244.97x | 1736.54x | 75.78x |
| ↳ /JS | 1.22x | 8.68x | 0.38x |
| [string/cu-length-unicode-1000](src/core/Test/StringCodeUnitsLengthUnicode1000/StringCodeUnitsLengthUnicode1000.purs) | 2.42 μs | 111.34 μs | 2.44 μs |
| ↳ /C | 2202.03x | 101221.00x | 2217.43x |
| ↳ /JS | 242.22x | 11134.31x | 243.92x |
| [string/cp-length-unicode-1000](src/core/Test/StringCodePointsLengthUnicode1000/StringCodePointsLengthUnicode1000.purs) | 39.13 μs | 67.72 μs | 0.11 μs |
| ↳ /C | 31.81x | 55.06x | 0.091x |
| ↳ /JS | 1.05x | 1.81x | 0.0030x |
| [string/indexOf-hit-10000](src/core/Test/StringIndexOfHit10000/StringIndexOfHit10000.purs) | 1.33 μs | 3.15 μs | 3.20 μs |
| ↳ /C | 1.20x | 2.84x | 2.88x |
| ↳ /JS | 7.00x | 16.57x | 16.85x |
| [string/indexOf-miss-10000](src/core/Test/StringIndexOfMiss10000/StringIndexOfMiss10000.purs) | 5.93 μs | 9.19 μs | 6.88 μs |
| ↳ /C | 4.67x | 7.24x | 5.41x |
| ↳ /JS | 0.093x | 0.14x | 0.11x |
| [string/cp-take-unicode-1500](src/core/Test/StringTakeCodePointsUnicode1500/StringTakeCodePointsUnicode1500.purs) | 54.30 μs | 68.37 μs | 31.42 μs |
| ↳ /C | 81.05x | 102.04x | 46.90x |
| ↳ /JS | 1.20x | 1.51x | 0.69x |
| [string/split-1000](src/core/Test/StringSplit1000/StringSplit1000.purs) | 198.97 μs | 196.99 μs | 72.59 μs |
| ↳ /C | 83.60x | 82.77x | 30.50x |
| ↳ /JS | 1.37x | 1.36x | 0.50x |
| [string/concat-1000](src/core/Test/StringConcat1000/StringConcat1000.purs) | 179.01 μs | 111.46 μs | 32.70 μs |
| ↳ /C | 186.47x | 116.10x | 34.06x |
| ↳ /JS | 3.75x | 2.34x | 0.69x |
| [record/set-small-1000](src/core/Test/RecordSetSmall1000/RecordSetSmall1000.purs) | 52.87 μs | 289.23 μs | 15.71 μs |
| ↳ /C | 44062.37x | 241024.30x | 13091.02x |
| ↳ /JS | 21.67x | 118.54x | 6.44x |
| [record/set-medium-1000](src/core/Test/RecordSetMedium1000/RecordSetMedium1000.purs) | 53.41 μs | 345.31 μs | 15.89 μs |
| ↳ /C | 44512.26x | 287759.35x | 13237.51x |
| ↳ /JS | 11.74x | 75.89x | 3.49x |
| [record/set-large-1000](src/core/Test/RecordSetLarge1000/RecordSetLarge1000.purs) | 53.67 μs | 472.04 μs | 16.16 μs |
| ↳ /C | 38337.87x | 337168.91x | 11543.52x |
| ↳ /JS | 7.63x | 67.15x | 2.30x |
| [st/ref-write-10000](src/core/Test/STRefWrite10000/STRefWrite10000.purs) | 253.68 μs | 200.98 μs | 90.13 μs |
| ↳ /C | 230613.76x | 182707.74x | 81932.71x |
| ↳ /JS | 0.55x | 0.43x | 0.19x |
| [st/ref-modify-10000](src/core/Test/STRefModify10000/STRefModify10000.purs) | 594.46 μs | 656.79 μs | 163.60 μs |
| ↳ /C | 540421.42x | 597080.97x | 148731.65x |
| ↳ /JS | 1.16x | 1.28x | 0.32x |
| [effect/ref-write-10000](src/core/Test/EffectRefWrite10000/EffectRefWrite10000.purs) | 242.74 μs | 199.88 μs | 85.43 μs |
| ↳ /C | 220675.31x | 181705.72x | 77663.35x |
| ↳ /JS | 1.56x | 1.28x | 0.55x |
| [effect/ref-modify-10000](src/core/Test/EffectRefModify10000/EffectRefModify10000.purs) | 355.99 μs | 672.23 μs | 185.43 μs |
| ↳ /C | 323628.10x | 611117.44x | 168573.03x |
| ↳ /JS | 1.68x | 3.17x | 0.88x |
| [pure/pattern-match-10000](src/core/Test/PurePatternMatch10000/PurePatternMatch10000.purs) | 1081.96 μs | 1655.07 μs | 581.08 μs |
| ↳ /C | 230.70x | 352.89x | 123.90x |
| ↳ /JS | 8.70x | 13.31x | 4.67x |
| [pure/mutual-rec-1000](src/core/Test/PureMutualRec1000/PureMutualRec1000.purs) | 1211.48 μs | 829.85 μs | 558.48 μs |
| ↳ /C | 39.64x | 27.15x | 18.27x |
| ↳ /JS | 13.47x | 9.22x | 6.21x |
| [pure/ackermann-cps-3-3](src/core/Test/PureAckermannCps33/PureAckermannCps33.purs) | 376.79 μs | 349.48 μs | 82.06 μs |
| ↳ /C | 333.44x | 309.27x | 72.62x |
| ↳ /JS | 12.82x | 11.89x | 2.79x |
| [pure/list-cons-100000](src/core/Test/PureListCons100000/PureListCons100000.purs) | 14790.29 μs | 35755.12 μs | 16657.00 μs |
| ↳ /C | 187.12x | 452.37x | 210.74x |
| ↳ /JS | 19.41x | 46.93x | 21.86x |
| [array/mapMaybe-10000](src/core/Test/ArrayMapMaybe10000/ArrayMapMaybe10000.purs) | 1973.14 μs | 814.36 μs | 723.34 μs |
| ↳ /C | 733.51x | 302.74x | 268.90x |
| ↳ /JS | 7.98x | 3.29x | 2.93x |
| [array/concat-100x100](src/core/Test/ArrayConcat100x100/ArrayConcat100x100.purs) | 1683.34 μs | 704.75 μs | 338.96 μs |
| ↳ /C | 1335.99x | 559.33x | 269.02x |
| ↳ /JS | 11.15x | 4.67x | 2.24x |
| [array/zip-unzip-10000](src/core/Test/ArrayZipUnzip10000/ArrayZipUnzip10000.purs) | 6239.77 μs | 1753.84 μs | 1010.04 μs |
| ↳ /C | 1204.59x | 338.58x | 194.99x |
| ↳ /JS | 6.01x | 1.69x | 0.97x |
| [array/st-push-10000](src/core/Test/ArraySTPush10000/ArraySTPush10000.purs) | 2029.64 μs | 1446.03 μs | 456.33 μs |
| ↳ /C | 454.06x | 323.50x | 102.09x |
| ↳ /JS | 2.88x | 2.05x | 0.65x |
| [st/array-peek-poke-10000](src/core/Test/STArrayPeekPoke10000/STArrayPeekPoke10000.purs) | 2821.28 μs | 3074.33 μs | 563.75 μs |
| ↳ /C | 1763.30x | 1921.46x | 352.34x |
| ↳ /JS | 3.81x | 4.15x | 0.76x |
| [foreign-object/fromFoldable-1000](src/core/Test/ForeignObjectFromFoldable1000/ForeignObjectFromFoldable1000.purs) | 635.24 μs | 49.10 μs | 52.08 μs |
| ↳ /C | 150.53x | 11.64x | 12.34x |
| ↳ /JS | 4.92x | 0.38x | 0.40x |
| [foreign-object/lookup-loop-1000](src/core/Test/ForeignObjectLookupLoop1000/ForeignObjectLookupLoop1000.purs) | 99.98 μs | 42.08 μs | 30.54 μs |
| ↳ /C | 34.36x | 14.46x | 10.50x |
| ↳ /JS | 3.57x | 1.50x | 1.09x |
| [foreign-object/union-1000](src/core/Test/ForeignObjectUnion1000/ForeignObjectUnion1000.purs) | 1405.55 μs | 56.30 μs | 79.41 μs |
| ↳ /C | 123.95x | 4.96x | 7.00x |
| ↳ /JS | 4.84x | 0.19x | 0.27x |
| [foreign-object/map-filter-1000](src/core/Test/ForeignObjectMapFilter1000/ForeignObjectMapFilter1000.purs) | 1120.85 μs | 89.88 μs | 57.15 μs |
| ↳ /C | 274.72x | 22.03x | 14.01x |
| ↳ /JS | 5.93x | 0.48x | 0.30x |
| [string/uncons-countPrefix-1k](src/core/Test/StringUnconsCountPrefix1k/StringUnconsCountPrefix1k.purs) | 2212.86 μs | 152.70 μs | 92.83 μs |
| ↳ /C | 4425.72x | 305.41x | 185.67x |
| ↳ /JS | 234.91x | 16.21x | 9.86x |
| [string/replace-all-1k](src/core/Test/StringReplaceAll1k/StringReplaceAll1k.purs) | 41.32 μs | 37.95 μs | 20.43 μs |
| ↳ /C | 19.31x | 17.73x | 9.55x |
| ↳ /JS | 1.68x | 1.54x | 0.83x |
| [string/toLower-1k](src/core/Test/StringToLower1k/StringToLower1k.purs) | 31.73 μs | 29.14 μs | 15.28 μs |
| ↳ /C | 675.14x | 619.91x | 325.01x |
| ↳ /JS | 2.35x | 2.16x | 1.13x |
| [string/show-escapes-1k](src/core/Test/StringShowEscapes1k/StringShowEscapes1k.purs) | 93.42 μs | 35.13 μs | 18.87 μs |
| ↳ /C | 173.00x | 65.06x | 34.94x |
| ↳ /JS | 3.54x | 1.33x | 0.72x |
| [string/regex-tokenize-1k](src/core/Test/StringRegexTokenize1k/StringRegexTokenize1k.purs) | 399.46 μs | 117.84 μs | 89.57 μs |
| ↳ /C | 4.07x | 1.20x | 0.91x |
| ↳ /JS | 16.13x | 4.76x | 3.62x |
| [foldable/traverse-effect-1000](src/core/Test/FoldableTraverseEffect1000/FoldableTraverseEffect1000.purs) | 2606.27 μs | 88.33 μs | 51.30 μs |
| ↳ /C | 8987.14x | 304.60x | 176.90x |
| ↳ /JS | 14.97x | 0.51x | 0.29x |
| [foldable/foldMap-string-100](src/core/Test/FoldableFoldMapString100/FoldableFoldMapString100.purs) | 15.50 μs | 16.59 μs | 9.61 μs |
| ↳ /C | 5.60x | 5.99x | 3.47x |
| ↳ /JS | 2.22x | 2.38x | 1.38x |
| [unfoldable/unfoldr-range-10000](src/core/Test/UnfoldableUnfoldrRange10000/UnfoldableUnfoldrRange10000.purs) | 3513.40 μs | 1077.86 μs | 499.69 μs |
| ↳ /C | 2977.45x | 913.44x | 423.47x |
| ↳ /JS | 12.03x | 3.69x | 1.71x |
| [exceptions/try-loop-100](src/core/Test/ExceptionsTryLoop100/ExceptionsTryLoop100.purs) | 36.76 μs | 11.81 μs | 1.12 μs |
| ↳ /C | 3.77x | 1.21x | 0.11x |
| ↳ /JS | 5.76x | 1.85x | 0.18x |
| [exceptions/throw-catch-loop-100](src/core/Test/ExceptionsThrowCatchLoop100/ExceptionsThrowCatchLoop100.purs) | 197.11 μs | 22.99 μs | 8.71 μs |
| ↳ /C | 6.23x | 0.73x | 0.28x |
| ↳ /JS | 0.60x | 0.070x | 0.026x |
| [int/fromString-loop-1000](src/core/Test/IntFromStringLoop1000/IntFromStringLoop1000.purs) | 238.89 μs | 154.87 μs | 304.04 μs |
| ↳ /C | 31.35x | 20.32x | 39.90x |
| ↳ /JS | 8.08x | 5.24x | 10.29x |
| [number/math-chain-10000](src/core/Test/NumberMathChain10000/NumberMathChain10000.purs) | 2463.81 μs | 909.33 μs | 759.93 μs |
| ↳ /C | 71.89x | 26.53x | 22.17x |
| ↳ /JS | 16.84x | 6.22x | 5.19x |
| [record/merge-show-1000](src/core/Test/RecordMergeShow1000/RecordMergeShow1000.purs) | 1676.17 μs | 906.15 μs | 299.62 μs |
| ↳ /C | 14.31x | 7.74x | 2.56x |
| ↳ /JS | 5.43x | 2.94x | 0.97x |
| [map/ordered-ops-1000](src/core/Test/MapOrderedOps1000/MapOrderedOps1000.purs) | 7339.71 μs | 2362.53 μs | 78.12 μs |
| ↳ /C | 217.34x | 69.96x | 2.31x |
| ↳ /JS | 20.23x | 6.51x | 0.22x |
| [ast/rewrite-10000](src/core/Test/AstRewrite10000/AstRewrite10000.purs) | 1445.72 μs | 1225.85 μs | 1711.13 μs |
| ↳ /C | 52.80x | 44.77x | 62.50x |
| ↳ /JS | 7.99x | 6.77x | 9.46x |
| [enum/enumFromTo-10000](src/core/Test/EnumFromTo10000/EnumFromTo10000.purs) | 4559.67 μs | 646.84 μs | 501.79 μs |
| ↳ /C | 3831.65x | 543.56x | 421.67x |
| ↳ /JS | 7.36x | 1.04x | 0.81x |
| [functions/curried-5-loop-10000](src/core/Test/FunctionsCurried5Loop10000/FunctionsCurried5Loop10000.purs) | 4103.42 μs | 3569.21 μs | 1097.95 μs |
| ↳ /C | 108.13x | 94.05x | 28.93x |
| ↳ /JS | 26.85x | 23.36x | 7.19x |
| [functions/uncurried-fn5-loop-10000](src/core/Test/FunctionsUncurriedFn5Loop10000/FunctionsUncurriedFn5Loop10000.purs) | 1474.54 μs | 1329.26 μs | 1078.49 μs |
| ↳ /C | 38.75x | 34.93x | 28.34x |
| ↳ /JS | 18.18x | 16.39x | 13.30x |
| [number/fromString-loop-1000](src/core/Test/NumberFromStringLoop1000/NumberFromStringLoop1000.purs) | 266.41 μs | 138.06 μs | 93.65 μs |
| ↳ /C | 21.96x | 11.38x | 7.72x |
| ↳ /JS | 7.50x | 3.89x | 2.64x |
| [number/show-loop-1000](src/core/Test/NumberShowLoop1000/NumberShowLoop1000.purs) | 317.39 μs | 140.36 μs | 118.80 μs |
| ↳ /C | 3.92x | 1.74x | 1.47x |
| ↳ /JS | 4.68x | 2.07x | 1.75x |
| [foldable/find-last-10000](src/core/Test/FoldableFindLast10000/FoldableFindLast10000.purs) | 505.37 μs | 109.61 μs | 260.88 μs |
| ↳ /C | 112.81x | 24.47x | 58.23x |
| ↳ /JS | 2.23x | 0.48x | 1.15x |
| [foldable/traverseWithIndex-10000](src/core/Test/FoldableTraverseWithIndex10000/FoldableTraverseWithIndex10000.purs) | 2868.54 μs | 1147.88 μs | 684.11 μs |
| ↳ /C | 491.19x | 196.55x | 117.14x |
| ↳ /JS | 2.64x | 1.06x | 0.63x |
| [array/nub-1000](src/core/Test/ArrayNub1000/ArrayNub1000.purs) | 2593.28 μs | 187.59 μs | 28.63 μs |
| ↳ /C | 6030.89x | 436.26x | 66.58x |
| ↳ /JS | 9.96x | 0.72x | 0.11x |
| [string/sort-100](src/core/Test/StringSort100/StringSort100.purs) | 112.76 μs | 10.78 μs | 8.35 μs |
| ↳ /C | 59.98x | 5.74x | 4.44x |
| ↳ /JS | 7.50x | 0.72x | 0.56x |
| [string/fromCodePointArray-1k](src/core/Test/StringFromCodePointArray1k/StringFromCodePointArray1k.purs) | 51.46 μs | 48.64 μs | 35.62 μs |
| ↳ /C | 55.93x | 52.87x | 38.71x |
| ↳ /JS | 1.42x | 1.34x | 0.98x |
| [lazy/chain-100](src/core/Test/LazyChain100/LazyChain100.purs) | 3052.44 μs | 2709.93 μs | 66.42 μs |
| ↳ /C | 325.77x | 289.21x | 7.09x |
| ↳ /JS | 27.06x | 24.02x | 0.59x |
| [transformers/state-except-eval-1000](src/core/Test/TransformersStateExceptEval1000/TransformersStateExceptEval1000.purs) | 371.99 μs | 560.65 μs | 94.36 μs |
| ↳ /C | 166.81x | 251.41x | 42.31x |
| ↳ /JS | 2.25x | 3.39x | 0.57x |
| [transformers/reader-state-effect-1000](src/core/Test/TransformersReaderStateEffect1000/TransformersReaderStateEffect1000.purs) | 218.50 μs | 123.22 μs | 75.24 μs |
| ↳ /C | 200.46x | 113.05x | 69.03x |
| ↳ /JS | 0.67x | 0.38x | 0.23x |
| [transformers/writer-tell-1000](src/core/Test/TransformersWriterTell1000/TransformersWriterTell1000.purs) | 465.59 μs | 281.24 μs | 67.95 μs |
| ↳ /C | 114.68x | 69.27x | 16.74x |
| ↳ /JS | 7.65x | 4.62x | 1.12x |
| [either/traverse-either-1000](src/core/Test/EitherTraverse1000/EitherTraverse1000.purs) | 1183.87 μs | 94.04 μs | 79.84 μs |
| ↳ /C | 375.83x | 29.85x | 25.35x |
| ↳ /JS | 7.51x | 0.60x | 0.51x |
| [tailrec/tailRecM-either-10000](src/core/Test/TailRecMEither10000/TailRecMEither10000.purs) | 4074.53 μs | 4525.61 μs | 743.47 μs |
| ↳ /C | 126.85x | 140.90x | 23.15x |
| ↳ /JS | 34.44x | 38.26x | 6.28x |
| [tailrec/tailRecM-effect-10000](src/core/Test/TailRecMEffect10000/TailRecMEffect10000.purs) | 886.77 μs | 1896.78 μs | 387.55 μs |
| ↳ /C | 28.45x | 60.85x | 12.43x |
| ↳ /JS | 1.44x | 3.09x | 0.63x |
| [map/string-keys-1000](src/core/Test/MapStringKeys1000/MapStringKeys1000.purs) | 6657.08 μs | 207.86 μs | 139.06 μs |
| ↳ /C | 427.83x | 13.36x | 8.94x |
| ↳ /JS | 13.32x | 0.42x | 0.28x |
| [map/composite-key-1000](src/core/Test/MapCompositeKey1000/MapCompositeKey1000.purs) | 7460.02 μs | 225.66 μs | 145.25 μs |
| ↳ /C | 537.08x | 16.25x | 10.46x |
| ↳ /JS | 9.28x | 0.28x | 0.18x |
| [set/ops-1000](src/core/Test/SetOps1000/SetOps1000.purs) | 13480.50 μs | 101.22 μs | 156.56 μs |
| ↳ /C | 1797.40x | 13.50x | 20.87x |
| ↳ /JS | 15.72x | 0.12x | 0.18x |
| [parser/combinator-expr-100](src/core/Test/ParserCombinatorExpr100/ParserCombinatorExpr100.purs) | 2468.90 μs | 1094.61 μs | 223.44 μs |
| ↳ /C | 1003.62x | 444.96x | 90.83x |
| ↳ /JS | 4.09x | 1.81x | 0.37x |
| [graph/bfs-topo-500](src/core/Test/GraphBfsTopo500/GraphBfsTopo500.purs) | 4263.38 μs | 94.27 μs | 108.57 μs |
| ↳ /C | 2583.86x | 57.14x | 65.80x |
| ↳ /JS | 12.72x | 0.28x | 0.32x |
| [list/pipeline-10000](src/core/Test/ListPipeline10000/ListPipeline10000.purs) | 5572.27 μs | 2165.17 μs | 562.13 μs |
| ↳ /C | 391.04x | 151.94x | 39.45x |
| ↳ /JS | 19.17x | 7.45x | 1.93x |
| [list/sort-groupby-2000](src/core/Test/ListSortGroupBy2000/ListSortGroupBy2000.purs) | 4550.18 μs | 87.06 μs | 126.03 μs |
| ↳ /C | 196.72x | 3.76x | 5.45x |
| ↳ /JS | 8.67x | 0.17x | 0.24x |
| [array/sortWith-records-2000](src/core/Test/ArraySortWithRecords2000/ArraySortWithRecords2000.purs) | 4398.22 μs | 319.47 μs | 212.42 μs |
| ↳ /C | 99.80x | 7.25x | 4.82x |
| ↳ /JS | 8.73x | 0.63x | 0.42x |
| [array/partition-span-5000](src/core/Test/ArrayPartitionSpan5000/ArrayPartitionSpan5000.purs) | 422.51 μs | 415.29 μs | 306.18 μs |
| ↳ /C | 26.24x | 25.79x | 19.02x |
| ↳ /JS | 5.28x | 5.19x | 3.83x |
| [array/st-splice-sort-5000](src/core/Test/ArraySTSpliceSort5000/ArraySTSpliceSort5000.purs) | 7980.38 μs | 390.62 μs | 304.70 μs |
| ↳ /C | 63.69x | 3.12x | 2.43x |
| ↳ /JS | 14.78x | 0.72x | 0.56x |
| [typeclass/generic-eq-ord-show-2000](src/core/Test/TypeclassGeneric2000/TypeclassGeneric2000.purs) | 1119.13 μs | 363.38 μs | 269.34 μs |
| ↳ /C | 57.72x | 18.74x | 13.89x |
| ↳ /JS | 3.52x | 1.14x | 0.85x |
| [typeclass/polymorphic-dispatch-10000](src/core/Test/TypeclassPolyDispatch10000/TypeclassPolyDispatch10000.purs) | 954.05 μs | 1401.01 μs | 190.00 μs |
| ↳ /C | 139.08x | 204.23x | 27.70x |
| ↳ /JS | 2.82x | 4.15x | 0.56x |
| [record/builder-rowops-1000](src/core/Test/RecordBuilderRowOps1000/RecordBuilderRowOps1000.purs) | 1311.10 μs | 854.91 μs | 321.97 μs |
| ↳ /C | 494.75x | 322.61x | 121.50x |
| ↳ /JS | 2.92x | 1.90x | 0.72x |
| [int/bits-hash-10000](src/core/Test/IntBitsHash10000/IntBitsHash10000.purs) | 4007.05 μs | 6041.75 μs | 4963.65 μs |
| ↳ /C | 36.90x | 55.64x | 45.71x |
| ↳ /JS | 39.04x | 58.86x | 48.36x |
| [string/char-enum-fold-2000](src/core/Test/StringCharEnumFold2000/StringCharEnumFold2000.purs) | 491.01 μs | 254.45 μs | 167.97 μs |
| ↳ /C | 78.19x | 40.52x | 26.75x |
| ↳ /JS | 6.49x | 3.36x | 2.22x |
| [string/regex-replace-fn-500](src/core/Test/StringRegexReplaceFn500/StringRegexReplaceFn500.purs) | 1231.69 μs | 432.49 μs | 381.53 μs |
| ↳ /C | 2.17x | 0.76x | 0.67x |
| ↳ /JS | 4.07x | 1.43x | 1.26x |
| [foldable/foldM-effect-5000](src/core/Test/FoldableFoldMEffect5000/FoldableFoldMEffect5000.purs) | 3261.36 μs | 337.35 μs | 348.17 μs |
| ↳ /C | 117.61x | 12.17x | 12.56x |
| ↳ /JS | 6.57x | 0.68x | 0.70x |
| [closures/compose-chain-5000](src/core/Test/ClosuresComposeChain5000/ClosuresComposeChain5000.purs) | 814.32 μs | 660.95 μs | 222.76 μs |
| ↳ /C | 122.45x | 99.39x | 33.50x |
| ↳ /JS | 12.26x | 9.95x | 3.35x |
| [map/union-with-asymmetric-2000](src/core/Test/MapUnionWithAsymmetric2000/MapUnionWithAsymmetric2000.purs) | 21211.21 μs | 229.19 μs | 202.89 μs |
| ↳ /C | 1280.10x | 13.83x | 12.24x |
| ↳ /JS | 12.76x | 0.14x | 0.12x |
| [ast/traverse-state-2000](src/core/Test/AstTraverseState2000/AstTraverseState2000.purs) | 4344.66 μs | 497.86 μs | 567.21 μs |
| ↳ /C | 294.95x | 33.80x | 38.51x |
| ↳ /JS | 13.69x | 1.57x | 1.79x |
| [list/sort-guard-struct-1000](src/core/Test/ListSortGuardStruct1000/ListSortGuardStruct1000.purs) | 11437.50 μs | 444.13 μs | 430.10 μs |
| ↳ /C | 2225.19x | 86.41x | 83.68x |
| ↳ /JS | 13.05x | 0.51x | 0.49x |
| [perceus/rbtree-ck-2000](src/core/Test/PerceusRBTreeCk2000/PerceusRBTreeCk2000.purs) | 8805.42 μs | 10365.79 μs | 7578.33 μs |
| ↳ /C | 116.83x | 137.53x | 100.55x |
| ↳ /JS | 10.04x | 11.82x | 8.64x |
| [perceus/deriv-6](src/core/Test/PerceusDeriv6/PerceusDeriv6.purs) | 4314.81 μs | 7447.04 μs | 5113.92 μs |
| ↳ /C | 68.63x | 118.45x | 81.34x |
| ↳ /JS | 8.61x | 14.86x | 10.20x |
| [perceus/cfold-12](src/core/Test/PerceusCFold12/PerceusCFold12.purs) | 4568.47 μs | 11933.04 μs | 9041.00 μs |
| ↳ /C | 27.00x | 70.52x | 53.43x |
| ↳ /JS | 8.69x | 22.70x | 17.20x |
| [perceus/nqueens-9](src/core/Test/PerceusNQueens9/PerceusNQueens9.purs) | 27013.83 μs | 19954.12 μs | 14993.92 μs |
| ↳ /C | 81.63x | 60.30x | 45.31x |
| ↳ /JS | 12.25x | 9.05x | 6.80x |
| [perceus/quicksort-st-4000](src/core/Test/PerceusQuicksortST4000/PerceusQuicksortST4000.purs) | 9668.62 μs | 30021.17 μs | 2345.11 μs |
| ↳ /C | 137.01x | 425.41x | 33.23x |
| ↳ /JS | 1.05x | 3.26x | 0.25x |
| [vm/stack-machine-5000](src/core/Test/VmStackMachine5000/VmStackMachine5000.purs) | 2338.30 μs | 4721.16 μs | 838.79 μs |
| ↳ /C | 410.95x | 829.73x | 147.41x |
| ↳ /JS | 2.45x | 4.95x | 0.88x |
| [vm/brainfuck-interp](src/core/Test/VmBrainfuckInterp/VmBrainfuckInterp.purs) | 9088.25 μs | 18032.83 μs | 1931.99 μs |
| ↳ /C | 245.76x | 487.64x | 52.24x |
| ↳ /JS | 3.11x | 6.17x | 0.66x |
| [dsl/expr-eval-500](src/core/Test/DslExprEval500/DslExprEval500.purs) | 11676.29 μs | 7923.60 μs | 4415.80 μs |
| ↳ /C | 243.51x | 165.25x | 92.09x |
| ↳ /JS | 7.86x | 5.34x | 2.97x |
| [dsl/regex-deriv-500](src/core/Test/DslRegexDeriv500/DslRegexDeriv500.purs) | 10153.38 μs | 12153.38 μs | 9290.83 μs |
| ↳ /C | 82.93x | 99.26x | 75.88x |
| ↳ /JS | 6.55x | 7.84x | 5.99x |
| [dsl/free-run-2000](src/core/Test/DslFreeRun2000/DslFreeRun2000.purs) | 2170.32 μs | 5183.73 μs | 130.98 μs |
| ↳ /C | 401.91x | 959.95x | 24.26x |
| ↳ /JS | 10.75x | 25.67x | 0.65x |
| [dp/edit-distance-80](src/core/Test/DpEditDistance80/DpEditDistance80.purs) | 5029.83 μs | 3190.20 μs | 1138.20 μs |
| ↳ /C | 448.69x | 284.58x | 101.53x |
| ↳ /JS | 1.41x | 0.90x | 0.32x |
| [dp/matrix-chain-40](src/core/Test/DpMatrixChain40/DpMatrixChain40.purs) | 4764.34 μs | 10955.79 μs | 960.42 μs |
| ↳ /C | 1247.21x | 2868.01x | 251.42x |
| ↳ /JS | 2.78x | 6.39x | 0.56x |
| [dp/wildcard-match-100](src/core/Test/DpWildcardMatch100/DpWildcardMatch100.purs) | 9165.08 μs | 9097.10 μs | 3800.85 μs |
| ↳ /C | 228.61x | 226.92x | 94.81x |
| ↳ /JS | 1.82x | 1.81x | 0.75x |
| [sim/game-of-life-32](src/core/Test/SimGameOfLife32/SimGameOfLife32.purs) | 17468.38 μs | 5650.17 μs | 4842.35 μs |
| ↳ /C | 660.93x | 213.78x | 183.21x |
| ↳ /JS | 1.63x | 0.53x | 0.45x |
| [game/sudoku-solver](src/core/Test/GameSudokuSolver/GameSudokuSolver.purs) | 8396.02 μs | 9463.29 μs | 3867.32 μs |
| ↳ /C | 221.59x | 249.76x | 102.07x |
| ↳ /JS | 1.63x | 1.84x | 0.75x |
| [graph/grid-dijkstra-24](src/core/Test/GraphGridDijkstra24/GraphGridDijkstra24.purs) | 3565.49 μs | 2596.91 μs | 204.57 μs |
| ↳ /C | 619.01x | 450.85x | 35.52x |
| ↳ /JS | 3.23x | 2.35x | 0.19x |
| [graph/kruskal-uf-1000](src/core/Test/GraphKruskalUf1000/GraphKruskalUf1000.purs) | 7200.85 μs | 9956.42 μs | 693.69 μs |
| ↳ /C | 133.70x | 184.86x | 12.88x |
| ↳ /JS | 5.67x | 7.84x | 0.55x |
| [graph/huffman-tree-1000](src/core/Test/GraphHuffmanTree1000/GraphHuffmanTree1000.purs) | 1525.22 μs | 1742.38 μs | 158.34 μs |
| ↳ /C | 362.28x | 413.87x | 37.61x |
| ↳ /JS | 3.95x | 4.51x | 0.41x |
| [graph/word-ladder-bfs](src/core/Test/GraphWordLadderBfs/GraphWordLadderBfs.purs) | 4136.83 μs | 1547.13 μs | 227.32 μs |
| ↳ /C | 1109.07x | 414.78x | 60.94x |
| ↳ /JS | 5.87x | 2.20x | 0.32x |
| [geom/rect-sweep-500](src/core/Test/GeomRectSweep500/GeomRectSweep500.purs) | 7170.06 μs | 3787.34 μs | 2040.30 μs |
| ↳ /C | 354.60x | 187.31x | 100.90x |
| ↳ /JS | 2.31x | 1.22x | 0.66x |
| [cache/lru-2000](src/core/Test/CacheLru2000/CacheLru2000.purs) | 7923.40 μs | 5666.73 μs | 131.61 μs |
| ↳ /C | 1990.80x | 1423.80x | 33.07x |
| ↳ /JS | 14.62x | 10.46x | 0.24x |
| [cache/lfu-2000](src/core/Test/CacheLfu2000/CacheLfu2000.purs) | 9764.96 μs | 6129.54 μs | 739.37 μs |
| ↳ /C | 1088.62x | 683.34x | 82.43x |
| ↳ /JS | 16.26x | 10.20x | 1.23x |
| [trie/prefix-scores-1000](src/core/Test/TriePrefixScores1000/TriePrefixScores1000.purs) | 2745.46 μs | 2484.08 μs | 835.64 μs |
| ↳ /C | 390.53x | 353.35x | 118.87x |
| ↳ /JS | 1.69x | 1.53x | 0.51x |
| [bits/bloom-filter-5000](src/core/Test/BitsBloomFilter5000/BitsBloomFilter5000.purs) | 4988.09 μs | 3332.60 μs | 2390.49 μs |
| ↳ /C | 1001.63x | 669.20x | 480.02x |
| ↳ /JS | 4.05x | 2.71x | 1.94x |
| [algo/sliding-window-5000](src/core/Test/AlgoSlidingWindow5000/AlgoSlidingWindow5000.purs) | 5480.31 μs | 2411.26 μs | 1342.27 μs |
| ↳ /C | 300.95x | 132.41x | 73.71x |
| ↳ /JS | 1.87x | 0.82x | 0.46x |
| [num/dot-product-5000](src/core/Test/NumDotProduct5000/NumDotProduct5000.purs) | 1346.47 μs | 1863.71 μs | 533.11 μs |
| ↳ /C | 130.73x | 180.94x | 51.76x |
| ↳ /JS | 2.21x | 3.05x | 0.87x |
| [num/n-body-50](src/core/Test/NumNBody50/NumNBody50.purs) | 4395.76 μs | 5326.71 μs | 1182.70 μs |
| ↳ /C | 222.12x | 269.16x | 59.76x |
| ↳ /JS | 6.88x | 8.33x | 1.85x |
| [num/kmeans-200](src/core/Test/NumKMeans200/NumKMeans200.purs) | 3665.16 μs | 4722.88 μs | 1218.15 μs |
| ↳ /C | 437.37x | 563.59x | 145.36x |
| ↳ /JS | 1.22x | 1.57x | 0.40x |
| [num/image-blur-32](src/core/Test/NumImageBlur32/NumImageBlur32.purs) | 1422.22 μs | 1254.65 μs | 616.88 μs |
| ↳ /C | 629.30x | 555.16x | 272.96x |
| ↳ /JS | 2.09x | 1.85x | 0.91x |
| [num/matmul-24](src/core/Test/NumMatMul24/NumMatMul24.purs) | 2331.91 μs | 2569.18 μs | 340.52 μs |
| ↳ /C | 851.06x | 937.66x | 124.28x |
| ↳ /JS | 1.94x | 2.14x | 0.28x |
| [text/json-printer-500](src/core/Test/TextJsonPrinter500/TextJsonPrinter500.purs) | 1442.07 μs | 556.83 μs | 274.49 μs |
| ↳ /C | 56.31x | 21.74x | 10.72x |
| ↳ /JS | 11.99x | 4.63x | 2.28x |
| [text/json-diff-200](src/core/Test/TextJsonDiff200/TextJsonDiff200.purs) | 2417.31 μs | 774.14 μs | 517.46 μs |
| ↳ /C | 170.47x | 54.59x | 36.49x |
| ↳ /JS | 11.12x | 3.56x | 2.38x |
| [text/csv-report-500](src/core/Test/TextCsvReport500/TextCsvReport500.purs) | 3359.21 μs | 1725.04 μs | 358.27 μs |
| ↳ /C | 500.63x | 257.09x | 53.39x |
| ↳ /JS | 7.50x | 3.85x | 0.80x |
| [text/markdown-render-200](src/core/Test/TextMarkdownRender200/TextMarkdownRender200.purs) | 2370.80 μs | 979.86 μs | 604.33 μs |
| ↳ /C | 68.32x | 28.24x | 17.42x |
| ↳ /JS | 9.46x | 3.91x | 2.41x |
| [text/lz77-rle-1000](src/core/Test/TextLz77Rle1000/TextLz77Rle1000.purs) | 2486.22 μs | 809.87 μs | 403.69 μs |
| ↳ /C | 365.62x | 119.10x | 59.37x |
| ↳ /JS | 4.22x | 1.37x | 0.68x |
| [app/inventory-reducer-2000](src/core/Test/AppInventoryReducer2000/AppInventoryReducer2000.purs) | 6440.25 μs | 5396.52 μs | 312.28 μs |
| ↳ /C | 545.78x | 457.33x | 26.46x |
| ↳ /JS | 12.00x | 10.05x | 0.58x |
| [app/order-book-1000](src/core/Test/AppOrderBook1000/AppOrderBook1000.purs) | 3283.11 μs | 1901.14 μs | 288.86 μs |
| ↳ /C | 358.81x | 207.77x | 31.57x |
| ↳ /JS | 11.75x | 6.81x | 1.03x |
| [app/bank-ledger-2000](src/core/Test/AppBankLedger2000/AppBankLedger2000.purs) | 12043.67 μs | 7227.10 μs | 302.53 μs |
| ↳ /C | 534.09x | 320.49x | 13.42x |
| ↳ /JS | 11.84x | 7.10x | 0.30x |
| [app/sales-join-1000](src/core/Test/AppSalesJoin1000/AppSalesJoin1000.purs) | 5179.27 μs | 2330.23 μs | 157.90 μs |
| ↳ /C | 2149.07x | 966.90x | 65.52x |
| ↳ /JS | 15.58x | 7.01x | 0.47x |
| [app/spreadsheet-eval-200](src/core/Test/AppSpreadsheetEval200/AppSpreadsheetEval200.purs) | 391.37 μs | 1013.59 μs | 70.80 μs |
| ↳ /C | 303.39x | 785.73x | 54.89x |
| ↳ /JS | 3.98x | 10.30x | 0.72x |
| [optics/profunctor-lens-2000](src/core/Test/OpticsProfunctor2000/OpticsProfunctor2000.purs) | 10166.46 μs | 15358.25 μs | 1734.46 μs |
| ↳ /C | 420.80x | 635.69x | 71.79x |
| ↳ /JS | 0.99x | 1.50x | 0.17x |
| [mtl/tagless-appm-2000](src/core/Test/MtlTaglessAppM2000/MtlTaglessAppM2000.purs) | 1939.08 μs | 4745.07 μs | 341.27 μs |
| ↳ /C | 222.37x | 544.16x | 39.14x |
| ↳ /JS | 2.34x | 5.73x | 0.41x |
| [rowtolist/record-codec-2000](src/core/Test/RowToListCodec2000/RowToListCodec2000.purs) | 4205.77 μs | 4798.71 μs | 2243.09 μs |
| ↳ /C | 67.02x | 76.47x | 35.75x |
| ↳ /JS | 1.75x | 2.00x | 0.94x |
| [variant/open-dispatch-2000](src/core/Test/VariantDispatch2000/VariantDispatch2000.purs) | 5364.46 μs | 3825.93 μs | 670.97 μs |
| ↳ /C | 163.25x | 116.43x | 20.42x |
| ↳ /JS | 2.78x | 1.98x | 0.35x |
| [fold/existential-stream-2000](src/core/Test/FoldStream2000/FoldStream2000.purs) | 20805.92 μs | 21462.58 μs | 12446.88 μs |
| ↳ /C | 95.22x | 98.23x | 56.97x |
| ↳ /JS | 4.61x | 4.75x | 2.76x |
| [Array Indexing](src/core/Test/ArrayIndexing/ArrayIndexing.purs) | 616972.96 μs | 2626122.21 μs | 338904.50 μs |
| ↳ /C | 93.64x | 398.56x | 51.43x |
| ↳ /JS | 24.38x | 103.79x | 13.39x |
| [JSON to Typed AST](src/core/Test/JsonTypedAst/JsonTypedAst.purs) | 94012.46 μs | 88515.25 μs | 87687.75 μs |
| ↳ /C | 8.90x | 8.38x | 8.30x |
| ↳ /JS | 1.17x | 1.10x | 1.09x |
| [JSON Decoding](src/core/Test/JsonDecoding/JsonDecoding.purs) | 26514.46 μs | 12611.42 μs | 7170.54 μs |
| ↳ /C | 40.31x | 19.18x | 10.90x |
| ↳ /JS | 2.86x | 1.36x | 0.77x |
| **Total Stable** | <strong>1504.66 ms</strong> | <strong>4786.13 ms</strong> | <strong>1318.83 ms</strong> |
| ↳ /C | <strong>60.10x</strong> | <strong>191.18x</strong> | <strong>52.68x</strong> |
| ↳ μ/C | <strong>11243.82x</strong> | <strong>6063015.88x</strong> | <strong>2883356.30x</strong> |
| ↳ Q₂/C | <strong>228.61x</strong> | <strong>184.86x</strong> | <strong>54.89x</strong> |
| ↳ Q₄/C | <strong>540421.42x</strong> | <strong>778799410.00x</strong> | <strong>420200416.67x</strong> |
| ↳ G/C | <strong>300.12x</strong> | <strong>255.92x</strong> | <strong>81.82x</strong> |
| ↳ /JS | <strong>4.42x</strong> | <strong>14.05x</strong> | <strong>3.87x</strong> |
| ↳ μ/JS | <strong>11.34x</strong> | <strong>82.99x</strong> | <strong>4.72x</strong> |
| ↳ Q₂/JS | <strong>6.49x</strong> | <strong>3.63x</strong> | <strong>0.85x</strong> |
| ↳ Q₄/JS | <strong>242.22x</strong> | <strong>11134.31x</strong> | <strong>243.92x</strong> |
| ↳ G/JS | <strong>4.19x</strong> | <strong>3.58x</strong> | <strong>1.14x</strong> |
|  | <div align="center">**WIP**<br>↓</div> |  |  |
| [array/record-pipeline](src/core/Test/ArrayRecordPipeline/ArrayRecordPipeline.purs) | 13076.92 μs | 9558.44 μs | 4706.46 μs |
| ↳ /C | 307.19x | 224.53x | 110.56x |
| ↳ /JS | - | - | - |
| [crypto/sha3-256](src/core/Test/CryptoSha3256/CryptoSha3256.purs) | 28446.42 μs | 13851.92 μs | 7149.31 μs |
| ↳ /C | 1049.30x | 510.95x | 263.71x |
| ↳ /JS | - | - | - |
| **Total WIP** | <strong>41.52 ms</strong> | <strong>23.41 ms</strong> | <strong>11.86 ms</strong> |
| ↳ /C | <strong>595.91x</strong> | <strong>335.97x</strong> | <strong>170.15x</strong> |
| ↳ μ/C | <strong>678.24x</strong> | <strong>367.74x</strong> | <strong>187.14x</strong> |
| ↳ Q₂/C | <strong>678.24x</strong> | <strong>367.74x</strong> | <strong>187.14x</strong> |
| ↳ Q₄/C | <strong>1049.30x</strong> | <strong>510.95x</strong> | <strong>263.71x</strong> |
| ↳ G/C | <strong>567.74x</strong> | <strong>338.71x</strong> | <strong>170.75x</strong> |
| ↳ /JS | - | - | - |
| ↳ μ/JS | - | - | - |
| ↳ Q₂/JS | - | - | - |
| ↳ Q₄/JS | - | - | - |
| ↳ G/JS | - | - | - |
| **Total** | <strong>1546.18 ms</strong> | <strong>4809.54 ms</strong> | <strong>1330.69 ms</strong> |
| ↳ /C | <strong>61.59x</strong> | <strong>191.59x</strong> | <strong>53.01x</strong> |
| ↳ μ/C | <strong>11105.71x</strong> | <strong>5983765.58x</strong> | <strong>2845667.81x</strong> |
| ↳ Q₂/C | <strong>230.70x</strong> | <strong>187.31x</strong> | <strong>56.97x</strong> |
| ↳ Q₄/C | <strong>540421.42x</strong> | <strong>778799410.00x</strong> | <strong>420200416.67x</strong> |
| ↳ G/C | <strong>302.63x</strong> | <strong>256.86x</strong> | <strong>82.61x</strong> |
| ↳ /JS | <strong>4.42x</strong> | <strong>14.05x</strong> | <strong>3.87x</strong> |
| ↳ μ/JS | <strong>11.34x</strong> | <strong>82.99x</strong> | <strong>4.72x</strong> |
| ↳ Q₂/JS | <strong>6.49x</strong> | <strong>3.63x</strong> | <strong>0.85x</strong> |
| ↳ Q₄/JS | <strong>242.22x</strong> | <strong>11134.31x</strong> | <strong>243.92x</strong> |
| ↳ G/JS | <strong>4.19x</strong> | <strong>3.58x</strong> | <strong>1.14x</strong> |

</details>

#### Rust

![Rust core benchmarks total (lower is better, log scale)](docs/assets/charts/core-rust.svg?v=e5f292d7)

![Rust core benchmarks ratio vs C (lower is better, log scale)](docs/assets/charts/core-rust-ratio-c.svg?v=045e9121)

![Rust core benchmarks ratio vs JS (lower is better, log scale)](docs/assets/charts/core-rust-ratio-js.svg?v=9ed85465)

<details>
<summary>Detailed results</summary>

Rust Benchmark          | Hand-written PureScript<br>↓<br>[purust](https://github.com/0x000000000000000000001/purust) (WIP)<br>↓<br>Rust<br>↓<br>rustc -O3<br>+ thin LTO | Hand-written PureScript<br>↓<br>[sharpurs](https://github.com/0x000000000000000000001/sharpurs) (WIP)<br>↓<br>F# (adapted)<br>↓<br>[Fable (patched)](https://github.com/fable-compiler/fable)<br>↓<br>Rust<br>↓<br>rustc -O3<br>+ thin LTO | Hand-written F#<br>↓<br>[Fable](https://github.com/fable-compiler/fable)<br>↓<br>Rust<br>↓<br>rustc -O3<br>+ thin LTO | Hand-written FP-style Rust FFI<br>↓<br>[purust](https://github.com/0x000000000000000000001/purust) (WIP)<br>↓<br>Rust<br>↓<br>rustc -O3<br>+ thin LTO | Hand-written imperative Rust FFI<br>↓<br>[purust](https://github.com/0x000000000000000000001/purust) (WIP)<br>↓<br>Rust<br>↓<br>rustc -O3<br>+ thin LTO |
----------------------- | ------------------------- | -------------------------- | ------------------------------ | ------------------------ | ------------------------------ |
|  | <div align="center">**Stable**<br>↓</div> |  |  |  |  |
| [AST Evaluation](src/core/Test/AstTree/AstTree.purs) | 0.010 μs | 3.10 μs | 0.23 μs | 0.21 μs | 0.25 μs |
| ↳ /C | 0.11x | 32.31x | 2.41x | 2.16x | 2.61x |
| ↳ /JS | 0.040x | 11.93x | 0.89x | 0.80x | 0.96x |
| [Fibonacci](src/core/Test/Fib/Fib.purs) | 0.11 μs | 0.11 μs | 0.10 μs | 0.083 μs | 0.082 μs |
| ↳ /C | 1.37x | 1.42x | 1.28x | 1.07x | 1.05x |
| ↳ /JS | 0.36x | 0.37x | 0.33x | 0.28x | 0.27x |
| [List Processing](src/core/Test/ListOps/ListOps.purs) | 0.0021 μs | 325.67 μs | 16.07 μs | 10.50 μs | 0.46 μs |
| ↳ /C | 1.76x | 271388.91x | 13392.98x | 8751.02x | 382.56x |
| ↳ /JS | 0.00024x | 37.69x | 1.86x | 1.22x | 0.053x |
| [Tail Call Optimization](src/core/Test/TCO/TCO.purs) | 14.94 μs | 14.94 μs | 10.27 μs | 33.49 μs | 33.43 μs |
| ↳ /C | 0.46x | 0.46x | 0.32x | 1.03x | 1.03x |
| ↳ /JS | 0.080x | 0.080x | 0.055x | 0.18x | 0.18x |
| [Deep Record Updates](src/core/Test/Records/Records.purs) | 1.63 μs | 7564.19 μs | 113.88 μs | 103.46 μs | 3.34 μs |
| ↳ /C | 0.51x | 2341.85x | 35.26x | 32.03x | 1.03x |
| ↳ /JS | 0.022x | 101.75x | 1.53x | 1.39x | 0.045x |
| [Ackermann](src/core/Test/Ackermann/Ackermann.purs) | 16.78 μs | 14.57 μs | 14.10 μs | 16.34 μs | 16.37 μs |
| ↳ /C | 1.03x | 0.89x | 0.86x | 1.00x | 1.00x |
| ↳ /JS | 0.25x | 0.22x | 0.21x | 0.24x | 0.25x |
| [Church Numerals](src/core/Test/Church/Church.purs) | 0.0019 μs | 9812.12 μs | 2129.27 μs | 1051.24 μs | 0.0017 μs |
| ↳ /C | 1.71x | 8920113.64x | 1935696.02x | 955672.39x | 1.57x |
| ↳ /JS | 0.0000015x | 7.73x | 1.68x | 0.83x | 0.0000014x |
| [Prime Sieve](src/core/Test/Primes/Primes.purs) | 0.055 μs | 1838.04 μs | 111.70 μs | 74.42 μs | 0.72 μs |
| ↳ /C | 0.74x | 24838.40x | 1509.52x | 1005.62x | 9.67x |
| ↳ /JS | 0.00094x | 31.68x | 1.93x | 1.28x | 0.012x |
| [Red-Black Tree](src/core/Test/RBTree/RBTree.purs) | 1428.98 μs | 97606.17 μs | 49866.04 μs | 28585.42 μs | 29678.21 μs |
| ↳ /C | 0.39x | 26.94x | 13.77x | 7.89x | 8.19x |
| ↳ /JS | 0.017x | 1.16x | 0.59x | 0.34x | 0.35x |
| [Polymorphism](src/core/Test/Polymorphism/Polymorphism.purs) | 0.0018 μs | 1245678.42 μs | 7210.02 μs | 0.0017 μs | 0.0017 μs |
| ↳ /C | 1.50x | 1038065347.50x | 6008350.83x | 1.44x | 1.44x |
| ↳ /JS | 0.00000015x | 105.24x | 0.61x | 0.00000015x | 0.00000015x |
| [State Monad](src/core/Test/StateMonad/StateMonad.purs) | 0.0022 μs | 695.96 μs | 82.00 μs | 27.54 μs | 0.0020 μs |
| ↳ /C | 2.01x | 632691.76x | 74548.71x | 25035.29x | 1.80x |
| ↳ /JS | 0.000047x | 14.70x | 1.73x | 0.58x | 0.000042x |
| [Lazy Evaluation](src/core/Test/LazyEvaluation/LazyEvaluation.purs) | 0.0020 μs | 17892.17 μs | 32814.08 μs | 23259.88 μs | 0.0017 μs |
| ↳ /C | 1.79x | 16265605.45x | 29830985.45x | 21145340.91x | 1.57x |
| ↳ /JS | 0.00000014x | 1.27x | 2.33x | 1.65x | 0.00000012x |
| [Array Processing](src/core/Test/ArrayOps/ArrayOps.purs) | 0.0022 μs | 238.60 μs | 3.21 μs | 0.54 μs | 0.22 μs |
| ↳ /C | 1.59x | 170431.08x | 2290.82x | 384.70x | 153.84x |
| ↳ /JS | 0.00031x | 33.75x | 0.45x | 0.076x | 0.030x |
| [RowToList](src/core/Test/RowToList/RowToList.purs) | 0.0017 μs | 0.82 μs | 0.10 μs | 0.0076 μs | 0.0017 μs |
| ↳ /C | 1.42x | 686.90x | 83.75x | 6.37x | 1.43x |
| ↳ /JS | 0.049x | 23.55x | 2.87x | 0.22x | 0.049x |
| [array/map-10000](src/core/Test/ArrayMap10000/ArrayMap10000.purs) | 0.78 μs | 4964.77 μs | 59.09 μs | 2.29 μs | 4.05 μs |
| ↳ /C | 1.73x | 11032.82x | 131.32x | 5.08x | 9.01x |
| ↳ /JS | 0.0064x | 40.71x | 0.48x | 0.019x | 0.033x |
| [array/filter-10000](src/core/Test/ArrayFilter10000/ArrayFilter10000.purs) | 2.54 μs | 4435.82 μs | 35.96 μs | 5.66 μs | 4.27 μs |
| ↳ /C | 0.55x | 958.06x | 7.77x | 1.22x | 0.92x |
| ↳ /JS | 0.020x | 34.77x | 0.28x | 0.044x | 0.033x |
| [array/foldl-sum-10000](src/core/Test/ArrayFoldlSum10000/ArrayFoldlSum10000.purs) | 0.28 μs | 754.35 μs | 9.90 μs | 0.60 μs | 0.59 μs |
| ↳ /C | 0.98x | 2601.20x | 34.15x | 2.06x | 2.05x |
| ↳ /JS | 0.0040x | 10.74x | 0.14x | 0.0085x | 0.0085x |
| [array/sort-descending-10000](src/core/Test/ArraySortDescending10000/ArraySortDescending10000.purs) | 3.08 μs | 5563.56 μs | 51.60 μs | 5.05 μs | 7.03 μs |
| ↳ /C | 1.08x | 1952.13x | 18.10x | 1.77x | 2.47x |
| ↳ /JS | 0.0055x | 9.91x | 0.092x | 0.0090x | 0.013x |
| [array/eq-neq-last-10000](src/core/Test/ArrayEqNeqLast10000/ArrayEqNeqLast10000.purs) | 0.68 μs | 562.62 μs | 4.93 μs | 2.53 μs | 4.59 μs |
| ↳ /C | 1.02x | 839.73x | 7.36x | 3.78x | 6.85x |
| ↳ /JS | 0.013x | 10.90x | 0.095x | 0.049x | 0.089x |
| [array/append-1000](src/core/Test/ArrayAppend1000/ArrayAppend1000.purs) | 0.17 μs | 911.22 μs | 10.58 μs | 0.33 μs | 0.32 μs |
| ↳ /C | 2.00x | 10473.78x | 121.59x | 3.84x | 3.73x |
| ↳ /JS | 0.0058x | 30.17x | 0.35x | 0.011x | 0.011x |
| [foldable/traverse-maybe-1000](src/core/Test/TraverseMaybe1000/TraverseMaybe1000.purs) | 0.084 μs | 818.49 μs | 36.23 μs | 7.02 μs | 0.44 μs |
| ↳ /C | 1.91x | 18602.15x | 823.38x | 159.57x | 9.98x |
| ↳ /JS | 0.0010x | 10.15x | 0.45x | 0.087x | 0.0054x |
| [foldable/traverse-maybe-fail-first-1000](src/core/Test/TraverseMaybeFailFirst1000/TraverseMaybeFailFirst1000.purs) | 0.0044 μs | 425.36 μs | 29.22 μs | 6.89 μs | 0.44 μs |
| ↳ /C | 3.41x | 327196.51x | 22473.77x | 5300.57x | 338.57x |
| ↳ /JS | 0.000065x | 6.22x | 0.43x | 0.10x | 0.0064x |
| [foldable/traverse-maybe-fail-last-1000](src/core/Test/TraverseMaybeFailLast1000/TraverseMaybeFailLast1000.purs) | 0.35 μs | 432.25 μs | 29.24 μs | 6.77 μs | 0.44 μs |
| ↳ /C | 1.03x | 1271.32x | 85.99x | 19.91x | 1.28x |
| ↳ /JS | 0.0052x | 6.36x | 0.43x | 0.10x | 0.0064x |
| [string/cu-length-unicode-1000](src/core/Test/StringCodeUnitsLengthUnicode1000/StringCodeUnitsLengthUnicode1000.purs) | 0.0029 μs | 3.43 μs | 1.92 μs | 1.55 μs | 1.62 μs |
| ↳ /C | 2.63x | 3114.09x | 1749.22x | 1407.14x | 1472.52x |
| ↳ /JS | 0.29x | 342.55x | 192.41x | 154.79x | 161.98x |
| [string/cp-length-unicode-1000](src/core/Test/StringCodePointsLengthUnicode1000/StringCodePointsLengthUnicode1000.purs) | 0.60 μs | 42.90 μs | 0.21 μs | 2.23 μs | 0.21 μs |
| ↳ /C | 0.49x | 34.88x | 0.17x | 1.81x | 0.17x |
| ↳ /JS | 0.016x | 1.15x | 0.0056x | 0.059x | 0.0056x |
| [string/indexOf-hit-10000](src/core/Test/StringIndexOfHit10000/StringIndexOfHit10000.purs) | 0.18 μs | 15.30 μs | 1.10 μs | 0.49 μs | 0.50 μs |
| ↳ /C | 0.16x | 13.78x | 0.99x | 0.44x | 0.45x |
| ↳ /JS | 0.93x | 80.53x | 5.80x | 2.57x | 2.64x |
| [string/indexOf-miss-10000](src/core/Test/StringIndexOfMiss10000/StringIndexOfMiss10000.purs) | 0.17 μs | 8.87 μs | 8.55 μs | 7.75 μs | 7.93 μs |
| ↳ /C | 0.13x | 6.98x | 6.73x | 6.11x | 6.24x |
| ↳ /JS | 0.0027x | 0.14x | 0.13x | 0.12x | 0.12x |
| [string/cp-take-unicode-1500](src/core/Test/StringTakeCodePointsUnicode1500/StringTakeCodePointsUnicode1500.purs) | 1.35 μs | 151.22 μs | 3.36 μs | 2.87 μs | 2.95 μs |
| ↳ /C | 2.01x | 225.70x | 5.01x | 4.28x | 4.40x |
| ↳ /JS | 0.030x | 3.34x | 0.074x | 0.063x | 0.065x |
| [string/split-1000](src/core/Test/StringSplit1000/StringSplit1000.purs) | 2.85 μs | 486.67 μs | 30.11 μs | 10.77 μs | 7.48 μs |
| ↳ /C | 1.20x | 204.48x | 12.65x | 4.53x | 3.14x |
| ↳ /JS | 0.020x | 3.35x | 0.21x | 0.074x | 0.051x |
| [string/concat-1000](src/core/Test/StringConcat1000/StringConcat1000.purs) | 0.93 μs | 1034.73 μs | 752.65 μs | 2.69 μs | 2.47 μs |
| ↳ /C | 0.97x | 1077.85x | 784.01x | 2.81x | 2.57x |
| ↳ /JS | 0.020x | 21.69x | 15.78x | 0.056x | 0.052x |
| [record/set-small-1000](src/core/Test/RecordSetSmall1000/RecordSetSmall1000.purs) | 0.0037 μs | 165.61 μs | 3.57 μs | 0.0036 μs | 0.0036 μs |
| ↳ /C | 3.06x | 138008.35x | 2977.96x | 3.03x | 3.01x |
| ↳ /JS | 0.0015x | 67.87x | 1.46x | 0.0015x | 0.0015x |
| [record/set-medium-1000](src/core/Test/RecordSetMedium1000/RecordSetMedium1000.purs) | 0.0043 μs | 194.17 μs | 5.52 μs | 0.0039 μs | 0.0039 μs |
| ↳ /C | 3.62x | 161812.07x | 4600.90x | 3.23x | 3.27x |
| ↳ /JS | 0.00096x | 42.68x | 1.21x | 0.00085x | 0.00086x |
| [record/set-large-1000](src/core/Test/RecordSetLarge1000/RecordSetLarge1000.purs) | 0.0044 μs | 220.09 μs | 6.63 μs | 0.0041 μs | 0.0042 μs |
| ↳ /C | 3.14x | 157204.70x | 4737.99x | 2.92x | 2.98x |
| ↳ /JS | 0.00063x | 31.31x | 0.94x | 0.00058x | 0.00059x |
| [st/ref-write-10000](src/core/Test/STRefWrite10000/STRefWrite10000.purs) | 0.0027 μs | 7399.08 μs | 0.57 μs | 4.45 μs | 4.45 μs |
| ↳ /C | 2.46x | 6726439.55x | 521.09x | 4043.95x | 4043.08x |
| ↳ /JS | 0.0000058x | 15.95x | 0.0012x | 0.0096x | 0.0096x |
| [st/ref-modify-10000](src/core/Test/STRefModify10000/STRefModify10000.purs) | 0.0026 μs | 11490.96 μs | 48.81 μs | 4.46 μs | 4.45 μs |
| ↳ /C | 2.36x | 10446325.45x | 44373.67x | 4052.93x | 4042.46x |
| ↳ /JS | 0.0000051x | 22.39x | 0.095x | 0.0087x | 0.0087x |
| [effect/ref-write-10000](src/core/Test/EffectRefWrite10000/EffectRefWrite10000.purs) | 0.0027 μs | 7589.12 μs | 0.57 μs | 4.49 μs | 4.45 μs |
| ↳ /C | 2.48x | 6899204.55x | 520.94x | 4080.96x | 4042.77x |
| ↳ /JS | 0.000018x | 48.75x | 0.0037x | 0.029x | 0.029x |
| [effect/ref-modify-10000](src/core/Test/EffectRefModify10000/EffectRefModify10000.purs) | 0.0026 μs | 11505.04 μs | 49.01 μs | 4.48 μs | 4.45 μs |
| ↳ /C | 2.36x | 10459129.09x | 44557.29x | 4075.88x | 4044.74x |
| ↳ /JS | 0.000012x | 54.31x | 0.23x | 0.021x | 0.021x |
| [pure/pattern-match-10000](src/core/Test/PurePatternMatch10000/PurePatternMatch10000.purs) | 7.73 μs | 1401.20 μs | 16.49 μs | 4.75 μs | 5.12 μs |
| ↳ /C | 1.65x | 298.76x | 3.52x | 1.01x | 1.09x |
| ↳ /JS | 0.062x | 11.27x | 0.13x | 0.038x | 0.041x |
| [pure/mutual-rec-1000](src/core/Test/PureMutualRec1000/PureMutualRec1000.purs) | 9.07 μs | 3043.15 μs | 25.73 μs | 28.15 μs | 25.03 μs |
| ↳ /C | 0.30x | 99.58x | 0.84x | 0.92x | 0.82x |
| ↳ /JS | 0.10x | 33.82x | 0.29x | 0.31x | 0.28x |
| [pure/ackermann-cps-3-3](src/core/Test/PureAckermannCps33/PureAckermannCps33.purs) | 1.34 μs | 202.86 μs | 22.38 μs | 8.45 μs | 2.19 μs |
| ↳ /C | 1.18x | 179.52x | 19.80x | 7.48x | 1.94x |
| ↳ /JS | 0.045x | 6.90x | 0.76x | 0.29x | 0.075x |
| [pure/list-cons-100000](src/core/Test/PureListCons100000/PureListCons100000.purs) | 59.93 μs | 59412.88 μs | 1458.74 μs | 558.05 μs | 148.24 μs |
| ↳ /C | 0.76x | 751.68x | 18.46x | 7.06x | 1.88x |
| ↳ /JS | 0.079x | 77.98x | 1.91x | 0.73x | 0.19x |
| [array/mapMaybe-10000](src/core/Test/ArrayMapMaybe10000/ArrayMapMaybe10000.purs) | 3.07 μs | 6976.21 μs | 42.19 μs | 6.39 μs | 5.66 μs |
| ↳ /C | 1.14x | 2593.39x | 15.68x | 2.38x | 2.10x |
| ↳ /JS | 0.012x | 28.21x | 0.17x | 0.026x | 0.023x |
| [array/concat-100x100](src/core/Test/ArrayConcat100x100/ArrayConcat100x100.purs) | 0.93 μs | 4597.70 μs | 57.64 μs | 2.23 μs | 2.20 μs |
| ↳ /C | 0.74x | 3648.97x | 45.75x | 1.77x | 1.75x |
| ↳ /JS | 0.0062x | 30.45x | 0.38x | 0.015x | 0.015x |
| [array/zip-unzip-10000](src/core/Test/ArrayZipUnzip10000/ArrayZipUnzip10000.purs) | 0.85 μs | 22363.08 μs | 193.44 μs | 24.85 μs | 25.62 μs |
| ↳ /C | 0.16x | 4317.20x | 37.34x | 4.80x | 4.95x |
| ↳ /JS | 0.00082x | 21.54x | 0.19x | 0.024x | 0.025x |
| [array/st-push-10000](src/core/Test/ArraySTPush10000/ArraySTPush10000.purs) | 3.19 μs | 12194.12 μs | 62.66 μs | 9.57 μs | 11.74 μs |
| ↳ /C | 0.71x | 2727.99x | 14.02x | 2.14x | 2.63x |
| ↳ /JS | 0.0045x | 17.30x | 0.089x | 0.014x | 0.017x |
| [st/array-peek-poke-10000](src/core/Test/STArrayPeekPoke10000/STArrayPeekPoke10000.purs) | 1.09 μs | 17468.17 μs | 98.61 μs | 3.04 μs | 2.96 μs |
| ↳ /C | 0.68x | 10917.60x | 61.63x | 1.90x | 1.85x |
| ↳ /JS | 0.0015x | 23.57x | 0.13x | 0.0041x | 0.0040x |
| [foreign-object/fromFoldable-1000](src/core/Test/ForeignObjectFromFoldable1000/ForeignObjectFromFoldable1000.purs) | 6.51 μs | 781.31 μs | 192.19 μs | 36.57 μs | 11.17 μs |
| ↳ /C | 1.54x | 185.15x | 45.54x | 8.67x | 2.65x |
| ↳ /JS | 0.050x | 6.05x | 1.49x | 0.28x | 0.087x |
| [foreign-object/lookup-loop-1000](src/core/Test/ForeignObjectLookupLoop1000/ForeignObjectLookupLoop1000.purs) | 3.93 μs | 319.97 μs | 74.06 μs | 6.67 μs | 6.41 μs |
| ↳ /C | 1.35x | 109.96x | 25.45x | 2.29x | 2.20x |
| ↳ /JS | 0.14x | 11.44x | 2.65x | 0.24x | 0.23x |
| [foreign-object/union-1000](src/core/Test/ForeignObjectUnion1000/ForeignObjectUnion1000.purs) | 8.22 μs | 1075.22 μs | 189.15 μs | 42.42 μs | 28.41 μs |
| ↳ /C | 0.72x | 94.82x | 16.68x | 3.74x | 2.51x |
| ↳ /JS | 0.028x | 3.70x | 0.65x | 0.15x | 0.098x |
| [foreign-object/map-filter-1000](src/core/Test/ForeignObjectMapFilter1000/ForeignObjectMapFilter1000.purs) | 2.01 μs | 967.69 μs | 95.17 μs | 38.71 μs | 6.27 μs |
| ↳ /C | 0.49x | 237.18x | 23.33x | 9.49x | 1.54x |
| ↳ /JS | 0.011x | 5.12x | 0.50x | 0.20x | 0.033x |
| [string/uncons-countPrefix-1k](src/core/Test/StringUnconsCountPrefix1k/StringUnconsCountPrefix1k.purs) | 0.77 μs | 3042.24 μs | 19.48 μs | 1.07 μs | 0.50 μs |
| ↳ /C | 1.55x | 6084.48x | 38.96x | 2.14x | 1.00x |
| ↳ /JS | 0.082x | 322.96x | 2.07x | 0.11x | 0.053x |
| [string/replace-all-1k](src/core/Test/StringReplaceAll1k/StringReplaceAll1k.purs) | 1.06 μs | 131.28 μs | 2.87 μs | 1.27 μs | 0.63 μs |
| ↳ /C | 0.49x | 61.35x | 1.34x | 0.60x | 0.29x |
| ↳ /JS | 0.043x | 5.32x | 0.12x | 0.052x | 0.025x |
| [string/toLower-1k](src/core/Test/StringToLower1k/StringToLower1k.purs) | 0.065 μs | 104.13 μs | 1.58 μs | 0.57 μs | 0.052 μs |
| ↳ /C | 1.38x | 2215.49x | 33.62x | 12.19x | 1.11x |
| ↳ /JS | 0.0048x | 7.71x | 0.12x | 0.042x | 0.0039x |
| [string/show-escapes-1k](src/core/Test/StringShowEscapes1k/StringShowEscapes1k.purs) | 0.52 μs | 139.87 μs | 17.91 μs | 1.77 μs | 0.85 μs |
| ↳ /C | 0.95x | 259.02x | 33.16x | 3.28x | 1.58x |
| ↳ /JS | 0.020x | 5.30x | 0.68x | 0.067x | 0.032x |
| [string/regex-tokenize-1k](src/core/Test/StringRegexTokenize1k/StringRegexTokenize1k.purs) | 9.48 μs | 1224.61 μs | 67.00 μs | 9.75 μs | 9.36 μs |
| ↳ /C | 0.097x | 12.49x | 0.68x | 0.099x | 0.095x |
| ↳ /JS | 0.38x | 49.46x | 2.71x | 0.39x | 0.38x |
| [foldable/traverse-effect-1000](src/core/Test/FoldableTraverseEffect1000/FoldableTraverseEffect1000.purs) | 0.29 μs | 1718.27 μs | 9.72 μs | 0.42 μs | 0.42 μs |
| ↳ /C | 1.00x | 5925.07x | 33.52x | 1.44x | 1.46x |
| ↳ /JS | 0.0017x | 9.87x | 0.056x | 0.0024x | 0.0024x |
| [foldable/foldMap-string-100](src/core/Test/FoldableFoldMapString100/FoldableFoldMapString100.purs) | 0.27 μs | 78.57 μs | 18.15 μs | 1.98 μs | 0.91 μs |
| ↳ /C | 0.097x | 28.37x | 6.55x | 0.72x | 0.33x |
| ↳ /JS | 0.038x | 11.26x | 2.60x | 0.28x | 0.13x |
| [unfoldable/unfoldr-range-10000](src/core/Test/UnfoldableUnfoldrRange10000/UnfoldableUnfoldrRange10000.purs) | 0.73 μs | 6145.54 μs | 99.62 μs | 10.44 μs | 2.44 μs |
| ↳ /C | 0.62x | 5208.09x | 84.42x | 8.85x | 2.07x |
| ↳ /JS | 0.0025x | 21.05x | 0.34x | 0.036x | 0.0084x |
| [exceptions/try-loop-100](src/core/Test/ExceptionsTryLoop100/ExceptionsTryLoop100.purs) | 0.040 μs | 160.49 μs | 1.21 μs | 0.045 μs | 0.044 μs |
| ↳ /C | 0.0041x | 16.46x | 0.12x | 0.0046x | 0.0045x |
| ↳ /JS | 0.0063x | 25.15x | 0.19x | 0.0070x | 0.0069x |
| [exceptions/throw-catch-loop-100](src/core/Test/ExceptionsThrowCatchLoop100/ExceptionsThrowCatchLoop100.purs) | 3.83 μs | 1544.35 μs | 770.30 μs | 524.07 μs | 534.66 μs |
| ↳ /C | 0.12x | 48.84x | 24.36x | 16.57x | 16.91x |
| ↳ /JS | 0.012x | 4.68x | 2.34x | 1.59x | 1.62x |
| [int/fromString-loop-1000](src/core/Test/IntFromStringLoop1000/IntFromStringLoop1000.purs) | 2.06 μs | 219.08 μs | 9.53 μs | 1.67 μs | 1.66 μs |
| ↳ /C | 0.27x | 28.75x | 1.25x | 0.22x | 0.22x |
| ↳ /JS | 0.070x | 7.41x | 0.32x | 0.057x | 0.056x |
| [number/math-chain-10000](src/core/Test/NumberMathChain10000/NumberMathChain10000.purs) | 35.92 μs | 9891.98 μs | 35.89 μs | 37.02 μs | 36.70 μs |
| ↳ /C | 1.05x | 288.65x | 1.05x | 1.08x | 1.07x |
| ↳ /JS | 0.25x | 67.62x | 0.25x | 0.25x | 0.25x |
| [record/merge-show-1000](src/core/Test/RecordMergeShow1000/RecordMergeShow1000.purs) | 33.44 μs | 8653.46 μs | 784.16 μs | 83.87 μs | 56.51 μs |
| ↳ /C | 0.29x | 73.88x | 6.69x | 0.72x | 0.48x |
| ↳ /JS | 0.11x | 28.05x | 2.54x | 0.27x | 0.18x |
| [map/ordered-ops-1000](src/core/Test/MapOrderedOps1000/MapOrderedOps1000.purs) | 60.54 μs | 8194.42 μs | 180.07 μs | 113.73 μs | 44.40 μs |
| ↳ /C | 1.79x | 242.65x | 5.33x | 3.37x | 1.31x |
| ↳ /JS | 0.17x | 22.59x | 0.50x | 0.31x | 0.12x |
| [ast/rewrite-10000](src/core/Test/AstRewrite10000/AstRewrite10000.purs) | 30.70 μs | 2111.79 μs | 96.76 μs | 50.06 μs | 27.77 μs |
| ↳ /C | 1.12x | 77.13x | 3.53x | 1.83x | 1.01x |
| ↳ /JS | 0.17x | 11.67x | 0.53x | 0.28x | 0.15x |
| [enum/enumFromTo-10000](src/core/Test/EnumFromTo10000/EnumFromTo10000.purs) | 0.75 μs | 11723.75 μs | 69.67 μs | 1.82 μs | 2.39 μs |
| ↳ /C | 0.63x | 9851.89x | 58.54x | 1.53x | 2.01x |
| ↳ /JS | 0.0012x | 18.93x | 0.11x | 0.0029x | 0.0039x |
| [functions/curried-5-loop-10000](src/core/Test/FunctionsCurried5Loop10000/FunctionsCurried5Loop10000.purs) | 29.89 μs | 12907.88 μs | 263.08 μs | 138.08 μs | 28.84 μs |
| ↳ /C | 0.79x | 340.13x | 6.93x | 3.64x | 0.76x |
| ↳ /JS | 0.20x | 84.48x | 1.72x | 0.90x | 0.19x |
| [functions/uncurried-fn5-loop-10000](src/core/Test/FunctionsUncurriedFn5Loop10000/FunctionsUncurriedFn5Loop10000.purs) | 30.10 μs | 12788.50 μs | 42.48 μs | 35.90 μs | 28.84 μs |
| ↳ /C | 0.79x | 336.10x | 1.12x | 0.94x | 0.76x |
| ↳ /JS | 0.37x | 157.67x | 0.52x | 0.44x | 0.36x |
| [number/fromString-loop-1000](src/core/Test/NumberFromStringLoop1000/NumberFromStringLoop1000.purs) | 4.60 μs | 524.25 μs | 12.63 μs | 5.67 μs | 5.68 μs |
| ↳ /C | 0.38x | 43.22x | 1.04x | 0.47x | 0.47x |
| ↳ /JS | 0.13x | 14.77x | 0.36x | 0.16x | 0.16x |
| [number/show-loop-1000](src/core/Test/NumberShowLoop1000/NumberShowLoop1000.purs) | 2.35 μs | 440.65 μs | 58.34 μs | 28.95 μs | 24.63 μs |
| ↳ /C | 0.029x | 5.45x | 0.72x | 0.36x | 0.30x |
| ↳ /JS | 0.035x | 6.50x | 0.86x | 0.43x | 0.36x |
| [foldable/find-last-10000](src/core/Test/FoldableFindLast10000/FoldableFindLast10000.purs) | 2.49 μs | 2594.30 μs | 79.37 μs | 2.34 μs | 2.35 μs |
| ↳ /C | 0.56x | 579.09x | 17.72x | 0.52x | 0.52x |
| ↳ /JS | 0.011x | 11.43x | 0.35x | 0.010x | 0.010x |
| [foldable/traverseWithIndex-10000](src/core/Test/FoldableTraverseWithIndex10000/FoldableTraverseWithIndex10000.purs) | 7.26 μs | 10143.75 μs | 23.53 μs | 8.77 μs | 6.52 μs |
| ↳ /C | 1.24x | 1736.94x | 4.03x | 1.50x | 1.12x |
| ↳ /JS | 0.0067x | 9.33x | 0.022x | 0.0081x | 0.0060x |
| [array/nub-1000](src/core/Test/ArrayNub1000/ArrayNub1000.purs) | 0.54 μs | 3493.64 μs | 17.07 μs | 9.45 μs | 5.07 μs |
| ↳ /C | 1.27x | 8124.73x | 39.70x | 21.97x | 11.80x |
| ↳ /JS | 0.0021x | 13.42x | 0.066x | 0.036x | 0.019x |
| [string/sort-100](src/core/Test/StringSort100/StringSort100.purs) | 1.30 μs | 155.45 μs | 3.56 μs | 1.91 μs | 1.26 μs |
| ↳ /C | 0.69x | 82.69x | 1.89x | 1.01x | 0.67x |
| ↳ /JS | 0.086x | 10.34x | 0.24x | 0.13x | 0.084x |
| [string/fromCodePointArray-1k](src/core/Test/StringFromCodePointArray1k/StringFromCodePointArray1k.purs) | 1.22 μs | 103.23 μs | 2.52 μs | 1.38 μs | 1.50 μs |
| ↳ /C | 1.32x | 112.20x | 2.73x | 1.50x | 1.63x |
| ↳ /JS | 0.034x | 2.85x | 0.069x | 0.038x | 0.041x |
| [lazy/chain-100](src/core/Test/LazyChain100/LazyChain100.purs) | 11.38 μs | 1746.09 μs | 333.03 μs | 125.04 μs | 7.22 μs |
| ↳ /C | 1.21x | 186.35x | 35.54x | 13.34x | 0.77x |
| ↳ /JS | 0.10x | 15.48x | 2.95x | 1.11x | 0.064x |
| [transformers/state-except-eval-1000](src/core/Test/TransformersStateExceptEval1000/TransformersStateExceptEval1000.purs) | 1.52 μs | 3198.28 μs | 114.01 μs | 2.19 μs | 2.16 μs |
| ↳ /C | 0.68x | 1434.21x | 51.13x | 0.98x | 0.97x |
| ↳ /JS | 0.0092x | 19.34x | 0.69x | 0.013x | 0.013x |
| [transformers/reader-state-effect-1000](src/core/Test/TransformersReaderStateEffect1000/TransformersReaderStateEffect1000.purs) | 1.69 μs | 4483.10 μs | 180.29 μs | 0.30 μs | 0.35 μs |
| ↳ /C | 1.55x | 4112.94x | 165.40x | 0.27x | 0.32x |
| ↳ /JS | 0.0052x | 13.76x | 0.55x | 0.00091x | 0.0011x |
| [transformers/writer-tell-1000](src/core/Test/TransformersWriterTell1000/TransformersWriterTell1000.purs) | 3.80 μs | 964.96 μs | 48.58 μs | 5.81 μs | 3.95 μs |
| ↳ /C | 0.94x | 237.68x | 11.96x | 1.43x | 0.97x |
| ↳ /JS | 0.063x | 15.86x | 0.80x | 0.095x | 0.065x |
| [either/traverse-either-1000](src/core/Test/EitherTraverse1000/EitherTraverse1000.purs) | 1.44 μs | 1141.07 μs | 7.52 μs | 3.22 μs | 3.17 μs |
| ↳ /C | 0.46x | 362.24x | 2.39x | 1.02x | 1.01x |
| ↳ /JS | 0.0091x | 7.24x | 0.048x | 0.020x | 0.020x |
| [tailrec/tailRecM-either-10000](src/core/Test/TailRecMEither10000/TailRecMEither10000.purs) | 16.46 μs | 10322.67 μs | 94.14 μs | 30.27 μs | 31.77 μs |
| ↳ /C | 0.51x | 321.38x | 2.93x | 0.94x | 0.99x |
| ↳ /JS | 0.14x | 87.26x | 0.80x | 0.26x | 0.27x |
| [tailrec/tailRecM-effect-10000](src/core/Test/TailRecMEffect10000/TailRecMEffect10000.purs) | 15.81 μs | 19956.46 μs | 57.67 μs | 29.19 μs | 29.02 μs |
| ↳ /C | 0.51x | 640.25x | 1.85x | 0.94x | 0.93x |
| ↳ /JS | 0.026x | 32.51x | 0.094x | 0.048x | 0.047x |
| [map/string-keys-1000](src/core/Test/MapStringKeys1000/MapStringKeys1000.purs) | 23.46 μs | 8122.50 μs | 526.95 μs | 176.98 μs | 31.97 μs |
| ↳ /C | 1.51x | 522.01x | 33.87x | 11.37x | 2.05x |
| ↳ /JS | 0.047x | 16.26x | 1.05x | 0.35x | 0.064x |
| [map/composite-key-1000](src/core/Test/MapCompositeKey1000/MapCompositeKey1000.purs) | 15.33 μs | 14139.79 μs | 261.65 μs | 79.00 μs | 30.20 μs |
| ↳ /C | 1.10x | 1017.98x | 18.84x | 5.69x | 2.17x |
| ↳ /JS | 0.019x | 17.58x | 0.33x | 0.098x | 0.038x |
| [set/ops-1000](src/core/Test/SetOps1000/SetOps1000.purs) | 3.50 μs | 16733.38 μs | 452.51 μs | 44.15 μs | 4.05 μs |
| ↳ /C | 0.47x | 2231.12x | 60.33x | 5.89x | 0.54x |
| ↳ /JS | 0.0041x | 19.51x | 0.53x | 0.051x | 0.0047x |
| [parser/combinator-expr-100](src/core/Test/ParserCombinatorExpr100/ParserCombinatorExpr100.purs) | 3.36 μs | 10116.12 μs | 804.67 μs | 11.15 μs | 2.45 μs |
| ↳ /C | 1.36x | 4112.25x | 327.10x | 4.53x | 0.99x |
| ↳ /JS | 0.0056x | 16.76x | 1.33x | 0.018x | 0.0041x |
| [graph/bfs-topo-500](src/core/Test/GraphBfsTopo500/GraphBfsTopo500.purs) | 2.41 μs | 4857.23 μs | 144.66 μs | 21.26 μs | 1.60 μs |
| ↳ /C | 1.46x | 2943.78x | 87.67x | 12.88x | 0.97x |
| ↳ /JS | 0.0072x | 14.49x | 0.43x | 0.063x | 0.0048x |
| [list/pipeline-10000](src/core/Test/ListPipeline10000/ListPipeline10000.purs) | 7.53 μs | 7098.27 μs | 431.05 μs | 149.21 μs | 14.33 μs |
| ↳ /C | 0.53x | 498.12x | 30.25x | 10.47x | 1.01x |
| ↳ /JS | 0.026x | 24.41x | 1.48x | 0.51x | 0.049x |
| [list/sort-groupby-2000](src/core/Test/ListSortGroupBy2000/ListSortGroupBy2000.purs) | 13.10 μs | 5441.19 μs | 104.32 μs | 227.14 μs | 9.93 μs |
| ↳ /C | 0.57x | 235.24x | 4.51x | 9.82x | 0.43x |
| ↳ /JS | 0.025x | 10.36x | 0.20x | 0.43x | 0.019x |
| [array/sortWith-records-2000](src/core/Test/ArraySortWithRecords2000/ArraySortWithRecords2000.purs) | 18.41 μs | 5130.12 μs | 102.96 μs | 24.45 μs | 24.30 μs |
| ↳ /C | 0.42x | 116.41x | 2.34x | 0.55x | 0.55x |
| ↳ /JS | 0.037x | 10.18x | 0.20x | 0.049x | 0.048x |
| [array/partition-span-5000](src/core/Test/ArrayPartitionSpan5000/ArrayPartitionSpan5000.purs) | 3.90 μs | 1863.96 μs | 24.29 μs | 7.25 μs | 14.80 μs |
| ↳ /C | 0.24x | 115.77x | 1.51x | 0.45x | 0.92x |
| ↳ /JS | 0.049x | 23.29x | 0.30x | 0.091x | 0.18x |
| [array/st-splice-sort-5000](src/core/Test/ArraySTSpliceSort5000/ArraySTSpliceSort5000.purs) | 42.16 μs | 9508.71 μs | 132.74 μs | 65.52 μs | 55.51 μs |
| ↳ /C | 0.34x | 75.88x | 1.06x | 0.52x | 0.44x |
| ↳ /JS | 0.078x | 17.61x | 0.25x | 0.12x | 0.10x |
| [typeclass/generic-eq-ord-show-2000](src/core/Test/TypeclassGeneric2000/TypeclassGeneric2000.purs) | 15.39 μs | 4608.54 μs | 51.45 μs | 10.99 μs | 5.61 μs |
| ↳ /C | 0.79x | 237.68x | 2.65x | 0.57x | 0.29x |
| ↳ /JS | 0.048x | 14.48x | 0.16x | 0.035x | 0.018x |
| [typeclass/polymorphic-dispatch-10000](src/core/Test/TypeclassPolyDispatch10000/TypeclassPolyDispatch10000.purs) | 6.47 μs | 5105.54 μs | 66.59 μs | 7.74 μs | 6.33 μs |
| ↳ /C | 0.94x | 744.25x | 9.71x | 1.13x | 0.92x |
| ↳ /JS | 0.019x | 15.11x | 0.20x | 0.023x | 0.019x |
| [record/builder-rowops-1000](src/core/Test/RecordBuilderRowOps1000/RecordBuilderRowOps1000.purs) | 1.16 μs | 6874.17 μs | 696.78 μs | 159.00 μs | 2.43 μs |
| ↳ /C | 0.44x | 2594.03x | 262.94x | 60.00x | 0.92x |
| ↳ /JS | 0.0026x | 15.30x | 1.55x | 0.35x | 0.0054x |
| [int/bits-hash-10000](src/core/Test/IntBitsHash10000/IntBitsHash10000.purs) | 56.40 μs | 8187.98 μs | 108.90 μs | 109.56 μs | 109.13 μs |
| ↳ /C | 0.52x | 75.40x | 1.00x | 1.01x | 1.00x |
| ↳ /JS | 0.55x | 79.77x | 1.06x | 1.07x | 1.06x |
| [string/char-enum-fold-2000](src/core/Test/StringCharEnumFold2000/StringCharEnumFold2000.purs) | 9.13 μs | 4203.40 μs | 14.50 μs | 9.90 μs | 6.26 μs |
| ↳ /C | 1.45x | 669.33x | 2.31x | 1.58x | 1.00x |
| ↳ /JS | 0.12x | 55.54x | 0.19x | 0.13x | 0.083x |
| [string/regex-replace-fn-500](src/core/Test/StringRegexReplaceFn500/StringRegexReplaceFn500.purs) | 116.08 μs | 2850.72 μs | 480.19 μs | 190.41 μs | 138.24 μs |
| ↳ /C | 0.20x | 5.03x | 0.85x | 0.34x | 0.24x |
| ↳ /JS | 0.38x | 9.42x | 1.59x | 0.63x | 0.46x |
| [foldable/foldM-effect-5000](src/core/Test/FoldableFoldMEffect5000/FoldableFoldMEffect5000.purs) | 9.69 μs | 8193.54 μs | 35.35 μs | 25.19 μs | 25.08 μs |
| ↳ /C | 0.35x | 295.48x | 1.27x | 0.91x | 0.90x |
| ↳ /JS | 0.020x | 16.51x | 0.071x | 0.051x | 0.051x |
| [closures/compose-chain-5000](src/core/Test/ClosuresComposeChain5000/ClosuresComposeChain5000.purs) | 8.22 μs | 1950.12 μs | 96.24 μs | 28.76 μs | 6.66 μs |
| ↳ /C | 1.24x | 293.25x | 14.47x | 4.33x | 1.00x |
| ↳ /JS | 0.12x | 29.37x | 1.45x | 0.43x | 0.10x |
| [map/union-with-asymmetric-2000](src/core/Test/MapUnionWithAsymmetric2000/MapUnionWithAsymmetric2000.purs) | 17.65 μs | 37668.38 μs | 927.70 μs | 185.54 μs | 45.07 μs |
| ↳ /C | 1.07x | 2273.29x | 55.99x | 11.20x | 2.72x |
| ↳ /JS | 0.011x | 22.66x | 0.56x | 0.11x | 0.027x |
| [ast/traverse-state-2000](src/core/Test/AstTraverseState2000/AstTraverseState2000.purs) | 17.35 μs | 6188.21 μs | 329.34 μs | 24.83 μs | 23.65 μs |
| ↳ /C | 1.18x | 420.11x | 22.36x | 1.69x | 1.61x |
| ↳ /JS | 0.055x | 19.50x | 1.04x | 0.078x | 0.075x |
| [list/sort-guard-struct-1000](src/core/Test/ListSortGuardStruct1000/ListSortGuardStruct1000.purs) | 16.60 μs | 12499.38 μs | 460.47 μs | 9.82 μs | 5.46 μs |
| ↳ /C | 3.23x | 2431.79x | 89.59x | 1.91x | 1.06x |
| ↳ /JS | 0.019x | 14.26x | 0.53x | 0.011x | 0.0062x |
| [perceus/rbtree-ck-2000](src/core/Test/PerceusRBTreeCk2000/PerceusRBTreeCk2000.purs) | 105.01 μs | 76203.21 μs | 636.82 μs | 335.56 μs | 116.10 μs |
| ↳ /C | 1.39x | 1011.05x | 8.45x | 4.45x | 1.54x |
| ↳ /JS | 0.12x | 86.88x | 0.73x | 0.38x | 0.13x |
| [perceus/deriv-6](src/core/Test/PerceusDeriv6/PerceusDeriv6.purs) | 70.06 μs | 2296.96 μs | 204.52 μs | 166.32 μs | 73.54 μs |
| ↳ /C | 1.11x | 36.54x | 3.25x | 2.65x | 1.17x |
| ↳ /JS | 0.14x | 4.58x | 0.41x | 0.33x | 0.15x |
| [perceus/cfold-12](src/core/Test/PerceusCFold12/PerceusCFold12.purs) | 232.70 μs | 5213.23 μs | 488.66 μs | 469.92 μs | 188.64 μs |
| ↳ /C | 1.38x | 30.81x | 2.89x | 2.78x | 1.11x |
| ↳ /JS | 0.44x | 9.92x | 0.93x | 0.89x | 0.36x |
| [perceus/nqueens-9](src/core/Test/PerceusNQueens9/PerceusNQueens9.purs) | 310.80 μs | 497547.92 μs | 923.82 μs | 409.53 μs | 303.27 μs |
| ↳ /C | 0.94x | 1503.44x | 2.79x | 1.24x | 0.92x |
| ↳ /JS | 0.14x | 225.56x | 0.42x | 0.19x | 0.14x |
| [perceus/quicksort-st-4000](src/core/Test/PerceusQuicksortST4000/PerceusQuicksortST4000.purs) | 72.41 μs | 168967.04 μs | 123.08 μs | 227.64 μs | 52.59 μs |
| ↳ /C | 1.03x | 2394.32x | 1.74x | 3.23x | 0.75x |
| ↳ /JS | 0.0079x | 18.36x | 0.013x | 0.025x | 0.0057x |
| [vm/stack-machine-5000](src/core/Test/VmStackMachine5000/VmStackMachine5000.purs) | 7.94 μs | 13748.46 μs | 8.65 μs | 45.43 μs | 6.07 μs |
| ↳ /C | 1.40x | 2416.25x | 1.52x | 7.98x | 1.07x |
| ↳ /JS | 0.0083x | 14.41x | 0.0091x | 0.048x | 0.0064x |
| [vm/brainfuck-interp](src/core/Test/VmBrainfuckInterp/VmBrainfuckInterp.purs) | 25.20 μs | 50044.58 μs | 38.94 μs | 91.41 μs | 21.30 μs |
| ↳ /C | 0.68x | 1353.29x | 1.05x | 2.47x | 0.58x |
| ↳ /JS | 0.0086x | 17.13x | 0.013x | 0.031x | 0.0073x |
| [dsl/expr-eval-500](src/core/Test/DslExprEval500/DslExprEval500.purs) | 84.99 μs | 37710.50 μs | 1758.07 μs | 164.75 μs | 49.52 μs |
| ↳ /C | 1.77x | 786.45x | 36.66x | 3.44x | 1.03x |
| ↳ /JS | 0.057x | 25.40x | 1.18x | 0.11x | 0.033x |
| [dsl/regex-deriv-500](src/core/Test/DslRegexDeriv500/DslRegexDeriv500.purs) | 151.36 μs | 13518.04 μs | 459.80 μs | 342.98 μs | 196.45 μs |
| ↳ /C | 1.24x | 110.41x | 3.76x | 2.80x | 1.60x |
| ↳ /JS | 0.098x | 8.72x | 0.30x | 0.22x | 0.13x |
| [dsl/free-run-2000](src/core/Test/DslFreeRun2000/DslFreeRun2000.purs) | 4.75 μs | 2676.73 μs | 214.28 μs | 76.23 μs | 4.96 μs |
| ↳ /C | 0.88x | 495.69x | 39.68x | 14.12x | 0.92x |
| ↳ /JS | 0.024x | 13.26x | 1.06x | 0.38x | 0.025x |
| [dp/edit-distance-80](src/core/Test/DpEditDistance80/DpEditDistance80.purs) | 12.36 μs | 60235.42 μs | 21.49 μs | 24.90 μs | 14.45 μs |
| ↳ /C | 1.10x | 5373.36x | 1.92x | 2.22x | 1.29x |
| ↳ /JS | 0.0035x | 16.92x | 0.0060x | 0.0070x | 0.0041x |
| [dp/matrix-chain-40](src/core/Test/DpMatrixChain40/DpMatrixChain40.purs) | 5.28 μs | 32172.21 μs | 7.25 μs | 458.34 μs | 7.37 μs |
| ↳ /C | 1.38x | 8422.04x | 1.90x | 119.98x | 1.93x |
| ↳ /JS | 0.0031x | 18.76x | 0.0042x | 0.27x | 0.0043x |
| [dp/wildcard-match-100](src/core/Test/DpWildcardMatch100/DpWildcardMatch100.purs) | 38.42 μs | 116542.67 μs | 72.42 μs | 76.30 μs | 65.40 μs |
| ↳ /C | 0.96x | 2907.03x | 1.81x | 1.90x | 1.63x |
| ↳ /JS | 0.0076x | 23.13x | 0.014x | 0.015x | 0.013x |
| [sim/game-of-life-32](src/core/Test/SimGameOfLife32/SimGameOfLife32.purs) | 28.19 μs | 184705.38 μs | 52.06 μs | 57.37 μs | 41.90 μs |
| ↳ /C | 1.07x | 6988.47x | 1.97x | 2.17x | 1.59x |
| ↳ /JS | 0.0026x | 17.19x | 0.0048x | 0.0053x | 0.0039x |
| [game/sudoku-solver](src/core/Test/GameSudokuSolver/GameSudokuSolver.purs) | 52.90 μs | 135251.29 μs | 130.55 μs | 175.79 μs | 50.03 μs |
| ↳ /C | 1.40x | 3569.58x | 3.45x | 4.64x | 1.32x |
| ↳ /JS | 0.010x | 26.24x | 0.025x | 0.034x | 0.0097x |
| [graph/grid-dijkstra-24](src/core/Test/GraphGridDijkstra24/GraphGridDijkstra24.purs) | 8.87 μs | 19888.54 μs | 18.26 μs | 128.61 μs | 6.42 μs |
| ↳ /C | 1.54x | 3452.87x | 3.17x | 22.33x | 1.11x |
| ↳ /JS | 0.0080x | 17.99x | 0.017x | 0.12x | 0.0058x |
| [graph/kruskal-uf-1000](src/core/Test/GraphKruskalUf1000/GraphKruskalUf1000.purs) | 23.50 μs | 20908.71 μs | 130.88 μs | 452.89 μs | 37.25 μs |
| ↳ /C | 0.44x | 388.20x | 2.43x | 8.41x | 0.69x |
| ↳ /JS | 0.019x | 16.46x | 0.10x | 0.36x | 0.029x |
| [graph/huffman-tree-1000](src/core/Test/GraphHuffmanTree1000/GraphHuffmanTree1000.purs) | 8.54 μs | 8916.69 μs | 22.46 μs | 120.38 μs | 5.26 μs |
| ↳ /C | 2.03x | 2117.98x | 5.33x | 28.59x | 1.25x |
| ↳ /JS | 0.022x | 23.07x | 0.058x | 0.31x | 0.014x |
| [graph/word-ladder-bfs](src/core/Test/GraphWordLadderBfs/GraphWordLadderBfs.purs) | 9.54 μs | 6696.79 μs | 507.42 μs | 171.04 μs | 4.29 μs |
| ↳ /C | 2.56x | 1795.39x | 136.04x | 45.85x | 1.15x |
| ↳ /JS | 0.014x | 9.51x | 0.72x | 0.24x | 0.0061x |
| [geom/rect-sweep-500](src/core/Test/GeomRectSweep500/GeomRectSweep500.purs) | 13.06 μs | 87548.50 μs | 57.58 μs | 4213.29 μs | 23.72 μs |
| ↳ /C | 0.65x | 4329.80x | 2.85x | 208.37x | 1.17x |
| ↳ /JS | 0.0042x | 28.21x | 0.019x | 1.36x | 0.0076x |
| [cache/lru-2000](src/core/Test/CacheLru2000/CacheLru2000.purs) | 10.02 μs | 8807.35 μs | 207.53 μs | 107.23 μs | 4.12 μs |
| ↳ /C | 2.52x | 2212.90x | 52.14x | 26.94x | 1.04x |
| ↳ /JS | 0.018x | 16.25x | 0.38x | 0.20x | 0.0076x |
| [cache/lfu-2000](src/core/Test/CacheLfu2000/CacheLfu2000.purs) | 19.76 μs | 9824.92 μs | 238.14 μs | 113.71 μs | 10.84 μs |
| ↳ /C | 2.20x | 1095.31x | 26.55x | 12.68x | 1.21x |
| ↳ /JS | 0.033x | 16.36x | 0.40x | 0.19x | 0.018x |
| [trie/prefix-scores-1000](src/core/Test/TriePrefixScores1000/TriePrefixScores1000.purs) | 13.46 μs | 29687.96 μs | 387.35 μs | 123.22 μs | 7.93 μs |
| ↳ /C | 1.91x | 4223.04x | 55.10x | 17.53x | 1.13x |
| ↳ /JS | 0.0083x | 18.29x | 0.24x | 0.076x | 0.0049x |
| [bits/bloom-filter-5000](src/core/Test/BitsBloomFilter5000/BitsBloomFilter5000.purs) | 8.15 μs | 39333.42 μs | 24.34 μs | 262.05 μs | 8.01 μs |
| ↳ /C | 1.64x | 7898.28x | 4.89x | 52.62x | 1.61x |
| ↳ /JS | 0.0066x | 31.93x | 0.020x | 0.21x | 0.0065x |
| [algo/sliding-window-5000](src/core/Test/AlgoSlidingWindow5000/AlgoSlidingWindow5000.purs) | 30.01 μs | 60545.42 μs | 48.06 μs | 104.05 μs | 20.67 μs |
| ↳ /C | 1.65x | 3324.84x | 2.64x | 5.71x | 1.13x |
| ↳ /JS | 0.010x | 20.65x | 0.016x | 0.035x | 0.0070x |
| [num/dot-product-5000](src/core/Test/NumDotProduct5000/NumDotProduct5000.purs) | 17.37 μs | 20935.17 μs | 15.29 μs | 15.29 μs | 10.26 μs |
| ↳ /C | 1.69x | 2032.54x | 1.48x | 1.48x | 1.00x |
| ↳ /JS | 0.028x | 34.30x | 0.025x | 0.025x | 0.017x |
| [num/n-body-50](src/core/Test/NumNBody50/NumNBody50.purs) | 35.30 μs | 39728.12 μs | 38.87 μs | 17.94 μs | 14.85 μs |
| ↳ /C | 1.78x | 2007.48x | 1.96x | 0.91x | 0.75x |
| ↳ /JS | 0.055x | 62.16x | 0.061x | 0.028x | 0.023x |
| [num/kmeans-200](src/core/Test/NumKMeans200/NumKMeans200.purs) | 14.29 μs | 69253.88 μs | 16.10 μs | 10.34 μs | 9.40 μs |
| ↳ /C | 1.70x | 8264.19x | 1.92x | 1.23x | 1.12x |
| ↳ /JS | 0.0047x | 23.02x | 0.0054x | 0.0034x | 0.0031x |
| [num/image-blur-32](src/core/Test/NumImageBlur32/NumImageBlur32.purs) | 2.08 μs | 12643.00 μs | 5.36 μs | 5.14 μs | 3.22 μs |
| ↳ /C | 0.92x | 5594.25x | 2.37x | 2.27x | 1.43x |
| ↳ /JS | 0.0031x | 18.60x | 0.0079x | 0.0076x | 0.0047x |
| [num/matmul-24](src/core/Test/NumMatMul24/NumMatMul24.purs) | 2.71 μs | 27072.21 μs | 8.18 μs | 5.89 μs | 3.37 μs |
| ↳ /C | 0.99x | 9880.37x | 2.99x | 2.15x | 1.23x |
| ↳ /JS | 0.0023x | 22.51x | 0.0068x | 0.0049x | 0.0028x |
| [text/json-printer-500](src/core/Test/TextJsonPrinter500/TextJsonPrinter500.purs) | 28.06 μs | 7886.69 μs | 180.13 μs | 70.68 μs | 17.73 μs |
| ↳ /C | 1.10x | 307.95x | 7.03x | 2.76x | 0.69x |
| ↳ /JS | 0.23x | 65.56x | 1.50x | 0.59x | 0.15x |
| [text/json-diff-200](src/core/Test/TextJsonDiff200/TextJsonDiff200.purs) | 26.03 μs | 2173.38 μs | 91.18 μs | 27.12 μs | 18.65 μs |
| ↳ /C | 1.84x | 153.27x | 6.43x | 1.91x | 1.31x |
| ↳ /JS | 0.12x | 10.00x | 0.42x | 0.12x | 0.086x |
| [text/csv-report-500](src/core/Test/TextCsvReport500/TextCsvReport500.purs) | 16.58 μs | 12480.12 μs | 559.00 μs | 81.26 μs | 5.43 μs |
| ↳ /C | 2.47x | 1859.93x | 83.31x | 12.11x | 0.81x |
| ↳ /JS | 0.037x | 27.85x | 1.25x | 0.18x | 0.012x |
| [text/markdown-render-200](src/core/Test/TextMarkdownRender200/TextMarkdownRender200.purs) | 60.96 μs | 15586.54 μs | 309.79 μs | 72.65 μs | 32.51 μs |
| ↳ /C | 1.76x | 449.18x | 8.93x | 2.09x | 0.94x |
| ↳ /JS | 0.24x | 62.17x | 1.24x | 0.29x | 0.13x |
| [text/lz77-rle-1000](src/core/Test/TextLz77Rle1000/TextLz77Rle1000.purs) | 12.39 μs | 14792.79 μs | 20.23 μs | 50.16 μs | 7.57 μs |
| ↳ /C | 1.82x | 2175.41x | 2.98x | 7.38x | 1.11x |
| ↳ /JS | 0.021x | 25.08x | 0.034x | 0.085x | 0.013x |
| [app/inventory-reducer-2000](src/core/Test/AppInventoryReducer2000/AppInventoryReducer2000.purs) | 22.18 μs | 6716.88 μs | 217.17 μs | 178.77 μs | 9.68 μs |
| ↳ /C | 1.88x | 569.23x | 18.40x | 15.15x | 0.82x |
| ↳ /JS | 0.041x | 12.51x | 0.40x | 0.33x | 0.018x |
| [app/order-book-1000](src/core/Test/AppOrderBook1000/AppOrderBook1000.purs) | 19.16 μs | 5564.42 μs | 159.88 μs | 71.91 μs | 6.57 μs |
| ↳ /C | 2.09x | 608.13x | 17.47x | 7.86x | 0.72x |
| ↳ /JS | 0.069x | 19.92x | 0.57x | 0.26x | 0.024x |
| [app/bank-ledger-2000](src/core/Test/AppBankLedger2000/AppBankLedger2000.purs) | 16.89 μs | 12979.67 μs | 412.40 μs | 358.06 μs | 20.51 μs |
| ↳ /C | 0.75x | 575.59x | 18.29x | 15.88x | 0.91x |
| ↳ /JS | 0.017x | 12.76x | 0.41x | 0.35x | 0.020x |
| [app/sales-join-1000](src/core/Test/AppSalesJoin1000/AppSalesJoin1000.purs) | 3.51 μs | 5027.27 μs | 124.50 μs | 48.04 μs | 2.72 μs |
| ↳ /C | 1.46x | 2086.00x | 51.66x | 19.93x | 1.13x |
| ↳ /JS | 0.011x | 15.12x | 0.37x | 0.14x | 0.0082x |
| [app/spreadsheet-eval-200](src/core/Test/AppSpreadsheetEval200/AppSpreadsheetEval200.purs) | 1.64 μs | 1579.92 μs | 49.01 μs | 19.33 μs | 1.38 μs |
| ↳ /C | 1.27x | 1224.74x | 37.99x | 14.99x | 1.07x |
| ↳ /JS | 0.017x | 16.05x | 0.50x | 0.20x | 0.014x |
| [optics/profunctor-lens-2000](src/core/Test/OpticsProfunctor2000/OpticsProfunctor2000.purs) | 84.31 μs | 162765.38 μs | 1697.03 μs | 68.63 μs | 17.78 μs |
| ↳ /C | 3.49x | 6736.98x | 70.24x | 2.84x | 0.74x |
| ↳ /JS | 0.0082x | 15.89x | 0.17x | 0.0067x | 0.0017x |
| [mtl/tagless-appm-2000](src/core/Test/MtlTaglessAppM2000/MtlTaglessAppM2000.purs) | 6.96 μs | 16953.58 μs | 365.40 μs | 8.86 μs | 8.56 μs |
| ↳ /C | 0.80x | 1944.22x | 41.90x | 1.02x | 0.98x |
| ↳ /JS | 0.0084x | 20.47x | 0.44x | 0.011x | 0.010x |
| [rowtolist/record-codec-2000](src/core/Test/RowToListCodec2000/RowToListCodec2000.purs) | 45.25 μs | 58488.58 μs | 253.78 μs | 53.49 μs | 52.70 μs |
| ↳ /C | 0.72x | 932.09x | 4.04x | 0.85x | 0.84x |
| ↳ /JS | 0.019x | 24.39x | 0.11x | 0.022x | 0.022x |
| [variant/open-dispatch-2000](src/core/Test/VariantDispatch2000/VariantDispatch2000.purs) | 32.33 μs | 40016.25 μs | 204.54 μs | 15.00 μs | 14.87 μs |
| ↳ /C | 0.98x | 1217.78x | 6.22x | 0.46x | 0.45x |
| ↳ /JS | 0.017x | 20.76x | 0.11x | 0.0078x | 0.0077x |
| [fold/existential-stream-2000](src/core/Test/FoldStream2000/FoldStream2000.purs) | 208.19 μs | 172826.42 μs | 3822.28 μs | 176.45 μs | 234.09 μs |
| ↳ /C | 0.95x | 790.97x | 17.49x | 0.81x | 1.07x |
| ↳ /JS | 0.046x | 38.29x | 0.85x | 0.039x | 0.052x |
| [Array Indexing](src/core/Test/ArrayIndexing/ArrayIndexing.purs) | 2242.42 μs | 3964542.88 μs | 9283.25 μs | 6294.38 μs | 5781.75 μs |
| ↳ /C | 0.34x | 601.69x | 1.41x | 0.96x | 0.88x |
| ↳ /JS | 0.089x | 156.68x | 0.37x | 0.25x | 0.23x |
| [JSON to Typed AST](src/core/Test/JsonTypedAst/JsonTypedAst.purs) | 8046.58 μs | 772619.12 μs | 47434.04 μs | 27117.33 μs | 11570.62 μs |
| ↳ /C | 0.76x | 73.16x | 4.49x | 2.57x | 1.10x |
| ↳ /JS | 0.10x | 9.58x | 0.59x | 0.34x | 0.14x |
| [JSON Decoding](src/core/Test/JsonDecoding/JsonDecoding.purs) | 756.21 μs | 64617.92 μs | 3987.75 μs | 2410.92 μs | 909.71 μs |
| ↳ /C | 1.15x | 98.25x | 6.06x | 3.67x | 1.38x |
| ↳ /JS | 0.081x | 6.96x | 0.43x | 0.26x | 0.098x |
| **Total Stable** | <strong>15.35 ms</strong> | <strong>9089.30 ms</strong> | <strong>181.89 ms</strong> | <strong>102.95 ms</strong> | <strong>51.62 ms</strong> |
| ↳ /C | <strong>0.61x</strong> | <strong>363.08x</strong> | <strong>7.27x</strong> | <strong>4.11x</strong> | <strong>2.06x</strong> |
| ↳ μ/C | <strong>1.19x</strong> | <strong>7284349.71x</strong> | <strong>251644.52x</strong> | <strong>146758.03x</strong> | <strong>124.32x</strong> |
| ↳ Q₂/C | <strong>1.08x</strong> | <strong>1011.05x</strong> | <strong>12.65x</strong> | <strong>2.84x</strong> | <strong>1.11x</strong> |
| ↳ Q₄/C | <strong>3.62x</strong> | <strong>1038065347.50x</strong> | <strong>29830985.45x</strong> | <strong>21145340.91x</strong> | <strong>4044.74x</strong> |
| ↳ G/C | <strong>0.91x</strong> | <strong>1183.20x</strong> | <strong>19.86x</strong> | <strong>5.68x</strong> | <strong>1.70x</strong> |
| ↳ /JS | <strong>0.045x</strong> | <strong>26.68x</strong> | <strong>0.53x</strong> | <strong>0.30x</strong> | <strong>0.15x</strong> |
| ↳ μ/JS | <strong>0.062x</strong> | <strong>30.29x</strong> | <strong>2.02x</strong> | <strong>1.27x</strong> | <strong>1.18x</strong> |
| ↳ Q₂/JS | <strong>0.019x</strong> | <strong>17.30x</strong> | <strong>0.38x</strong> | <strong>0.10x</strong> | <strong>0.025x</strong> |
| ↳ Q₄/JS | <strong>0.93x</strong> | <strong>342.55x</strong> | <strong>192.41x</strong> | <strong>154.79x</strong> | <strong>161.98x</strong> |
| ↳ G/JS | <strong>0.013x</strong> | <strong>16.54x</strong> | <strong>0.28x</strong> | <strong>0.079x</strong> | <strong>0.024x</strong> |
|  | <div align="center">**WIP**<br>↓</div> |  |  |  |  |
| [array/record-pipeline](src/core/Test/ArrayRecordPipeline/ArrayRecordPipeline.purs) | 344.43 μs | — | — | — | — |
| ↳ /C | 8.09x | — | — | — | — |
| ↳ /JS | 0.48x | — | — | — | — |
| [crypto/sha3-256](src/core/Test/CryptoSha3256/CryptoSha3256.purs) | 45.89 μs | — | — | — | — |
| ↳ /C | 1.69x | — | — | — | — |
| ↳ /JS | 0.34x | — | — | — | — |
| **Total WIP** | <strong>0.39 ms</strong> | — | — | — | — |
| ↳ /C | <strong>5.60x</strong> | — | — | — | — |
| ↳ μ/C | <strong>4.89x</strong> | — | — | — | — |
| ↳ Q₂/C | <strong>4.89x</strong> | — | — | — | — |
| ↳ Q₄/C | <strong>8.09x</strong> | — | — | — | — |
| ↳ G/C | <strong>3.70x</strong> | — | — | — | — |
| ↳ /JS | <strong>0.46x</strong> | — | — | — | — |
| ↳ μ/JS | <strong>0.41x</strong> | — | — | — | — |
| ↳ Q₂/JS | <strong>0.41x</strong> | — | — | — | — |
| ↳ Q₄/JS | <strong>0.48x</strong> | — | — | — | — |
| ↳ G/JS | <strong>0.41x</strong> | — | — | — | — |
| **Total** | <strong>15.74 ms</strong> | <strong>9089.30 ms</strong> (n=151/153) | <strong>181.89 ms</strong> (n=151/153) | <strong>102.95 ms</strong> (n=151/153) | <strong>51.62 ms</strong> (n=151/153) |
| ↳ /C | <strong>0.63x</strong> | <strong>363.08x</strong> | <strong>7.27x</strong> | <strong>4.11x</strong> | <strong>2.06x</strong> |
| ↳ μ/C | <strong>1.24x</strong> | <strong>7284349.71x</strong> | <strong>251644.52x</strong> | <strong>146758.03x</strong> | <strong>124.32x</strong> |
| ↳ Q₂/C | <strong>1.10x</strong> | <strong>1011.05x</strong> | <strong>12.65x</strong> | <strong>2.84x</strong> | <strong>1.11x</strong> |
| ↳ Q₄/C | <strong>8.09x</strong> | <strong>1038065347.50x</strong> | <strong>29830985.45x</strong> | <strong>21145340.91x</strong> | <strong>4044.74x</strong> |
| ↳ G/C | <strong>0.92x</strong> | <strong>1183.20x</strong> | <strong>19.86x</strong> | <strong>5.68x</strong> | <strong>1.70x</strong> |
| ↳ /JS | <strong>0.046x</strong> | <strong>26.68x</strong> | <strong>0.53x</strong> | <strong>0.30x</strong> | <strong>0.15x</strong> |
| ↳ μ/JS | <strong>0.067x</strong> | <strong>30.29x</strong> | <strong>2.02x</strong> | <strong>1.27x</strong> | <strong>1.18x</strong> |
| ↳ Q₂/JS | <strong>0.019x</strong> | <strong>17.30x</strong> | <strong>0.38x</strong> | <strong>0.10x</strong> | <strong>0.025x</strong> |
| ↳ Q₄/JS | <strong>0.95x</strong> | <strong>342.55x</strong> | <strong>192.41x</strong> | <strong>154.79x</strong> | <strong>161.98x</strong> |
| ↳ G/JS | <strong>0.013x</strong> | <strong>16.54x</strong> | <strong>0.28x</strong> | <strong>0.079x</strong> | <strong>0.024x</strong> |

</details>

#### F#/C#

![F#/C# core benchmarks total (lower is better)](docs/assets/charts/core-fsharp.svg?v=a768463e)

![F#/C# core benchmarks ratio vs C (lower is better)](docs/assets/charts/core-fsharp-ratio-c.svg?v=9d6d4dca)

![F#/C# core benchmarks ratio vs JS (lower is better)](docs/assets/charts/core-fsharp-ratio-js.svg?v=9107934d)

<details>
<summary>Detailed results</summary>

F#/C# Benchmark         | Hand-written PureScript<br>↓<br>[sharpurs](https://github.com/0x000000000000000000001/sharpurs) (WIP)<br>↓<br>F#/C#<br>↓<br>dotnet -Release | Hand-written FP-style F#/C# FFI<br>↓<br>[sharpurs](https://github.com/0x000000000000000000001/sharpurs) (WIP)<br>↓<br>F#/C#<br>↓<br>dotnet -Release | Hand-written F#/C# FFI<br>↓<br>[sharpurs](https://github.com/0x000000000000000000001/sharpurs) (WIP)<br>↓<br>F#/C#<br>↓<br>dotnet -Release |
----------------------- | ------------------------- | ------------------------- | ------------------------------- |
|  | <div align="center">**Stable**<br>↓<br>Coming soon...</div> |  |  |
|  | <div align="center">**WIP**<br>↓</div> |  |  |
| [AST Evaluation](src/core/Test/AstTree/AstTree.purs) | 1.10 μs | 0.48 μs | 0.49 μs |
| ↳ /C | 11.46x | 5.05x | 5.06x |
| ↳ /JS | 4.23x | 1.86x | 1.87x |
| [Fibonacci](src/core/Test/Fib/Fib.purs) | 0.35 μs | 0.11 μs | 0.11 μs |
| ↳ /C | 4.52x | 1.43x | 1.39x |
| ↳ /JS | 1.18x | 0.37x | 0.36x |
| [List Processing](src/core/Test/ListOps/ListOps.purs) | 71.55 μs | 16.13 μs | 3.09 μs |
| ↳ /C | 59623.48x | 13442.96x | 2578.48x |
| ↳ /JS | 8.28x | 1.87x | 0.36x |
| [Tail Call Optimization](src/core/Test/TCO/TCO.purs) | 49.92 μs | 39.25 μs | 44.42 μs |
| ↳ /C | 1.54x | 1.21x | 1.37x |
| ↳ /JS | 0.27x | 0.21x | 0.24x |
| [Deep Record Updates](src/core/Test/Records/Records.purs) | 2452.75 μs | 90.14 μs | 7.46 μs |
| ↳ /C | 759.37x | 27.91x | 2.31x |
| ↳ /JS | 32.99x | 1.21x | 0.10x |
| [Ackermann](src/core/Test/Ackermann/Ackermann.purs) | 41.17 μs | 39.43 μs | 39.86 μs |
| ↳ /C | 2.52x | 2.42x | 2.44x |
| ↳ /JS | 0.62x | 0.59x | 0.60x |
| [Church Numerals](src/core/Test/Church/Church.purs) | 2343.81 μs | 310.37 μs | 26.37 μs |
| ↳ /C | 2130738.64x | 282156.73x | 23973.94x |
| ↳ /JS | 1.85x | 0.24x | 0.021x |
| [Prime Sieve](src/core/Test/Primes/Primes.purs) | 497.19 μs | 147.50 μs | 3.01 μs |
| ↳ /C | 6718.80x | 1993.30x | 40.71x |
| ↳ /JS | 8.57x | 2.54x | 0.052x |
| [Red-Black Tree](src/core/Test/RBTree/RBTree.purs) | 18896.75 μs | 38022.79 μs | 10650.21 μs |
| ↳ /C | 5.22x | 10.50x | 2.94x |
| ↳ /JS | 0.22x | 0.45x | 0.13x |
| [Polymorphism](src/core/Test/Polymorphism/Polymorphism.purs) | 2600.31 μs | 23705.29 μs | 2374.76 μs |
| ↳ /C | 2166927.08x | 19754410.00x | 1978966.88x |
| ↳ /JS | 0.22x | 2.00x | 0.20x |
| [State Monad](src/core/Test/StateMonad/StateMonad.purs) | 176.40 μs | 82.10 μs | 3.31 μs |
| ↳ /C | 160361.63x | 74639.26x | 3012.30x |
| ↳ /JS | 3.73x | 1.73x | 0.070x |
| [Lazy Evaluation](src/core/Test/LazyEvaluation/LazyEvaluation.purs) | 6704.17 μs | 10552.21 μs | 236.96 μs |
| ↳ /C | 6094697.27x | 9592917.27x | 215414.90x |
| ↳ /JS | 0.48x | 0.75x | 0.017x |
| [Array Processing](src/core/Test/ArrayOps/ArrayOps.purs) | 63.68 μs | 31.74 μs | 15.86 μs |
| ↳ /C | 45483.28x | 22673.98x | 11326.96x |
| ↳ /JS | 9.01x | 4.49x | 2.24x |
| [RowToList](src/core/Test/RowToList/RowToList.purs) | 0.25 μs | 0.055 μs | 0.019 μs |
| ↳ /C | 206.17x | 45.72x | 15.53x |
| ↳ /JS | 7.07x | 1.57x | 0.53x |
| [array/map-10000](src/core/Test/ArrayMap10000/ArrayMap10000.purs) | 1148.79 μs | — | — |
| ↳ /C | 2552.87x | — | — |
| ↳ /JS | 9.42x | — | — |
| [array/filter-10000](src/core/Test/ArrayFilter10000/ArrayFilter10000.purs) | 1056.47 μs | — | — |
| ↳ /C | 228.18x | — | — |
| ↳ /JS | 8.28x | — | — |
| [array/foldl-sum-10000](src/core/Test/ArrayFoldlSum10000/ArrayFoldlSum10000.purs) | 101.04 μs | — | — |
| ↳ /C | 348.41x | — | — |
| ↳ /JS | 1.44x | — | — |
| [array/sort-descending-10000](src/core/Test/ArraySortDescending10000/ArraySortDescending10000.purs) | 4352.52 μs | — | — |
| ↳ /C | 1527.20x | — | — |
| ↳ /JS | 7.75x | — | — |
| [array/eq-neq-last-10000](src/core/Test/ArrayEqNeqLast10000/ArrayEqNeqLast10000.purs) | 94.19 μs | — | — |
| ↳ /C | 140.59x | — | — |
| ↳ /JS | 1.82x | — | — |
| [array/append-1000](src/core/Test/ArrayAppend1000/ArrayAppend1000.purs) | 173.09 μs | — | — |
| ↳ /C | 1989.53x | — | — |
| ↳ /JS | 5.73x | — | — |
| [foldable/traverse-maybe-1000](src/core/Test/TraverseMaybe1000/TraverseMaybe1000.purs) | 163.87 μs | — | — |
| ↳ /C | 3724.25x | — | — |
| ↳ /JS | 2.03x | — | — |
| [foldable/traverse-maybe-fail-first-1000](src/core/Test/TraverseMaybeFailFirst1000/TraverseMaybeFailFirst1000.purs) | 93.50 μs | — | — |
| ↳ /C | 71924.58x | — | — |
| ↳ /JS | 1.37x | — | — |
| [foldable/traverse-maybe-fail-last-1000](src/core/Test/TraverseMaybeFailLast1000/TraverseMaybeFailLast1000.purs) | 94.26 μs | — | — |
| ↳ /C | 277.22x | — | — |
| ↳ /JS | 1.39x | — | — |
| [string/cu-length-unicode-1000](src/core/Test/StringCodeUnitsLengthUnicode1000/StringCodeUnitsLengthUnicode1000.purs) | 0.028 μs | — | — |
| ↳ /C | 25.36x | — | — |
| ↳ /JS | 2.79x | — | — |
| [string/cp-length-unicode-1000](src/core/Test/StringCodePointsLengthUnicode1000/StringCodePointsLengthUnicode1000.purs) | 21.03 μs | — | — |
| ↳ /C | 17.10x | — | — |
| ↳ /JS | 0.56x | — | — |
| [string/indexOf-hit-10000](src/core/Test/StringIndexOfHit10000/StringIndexOfHit10000.purs) | 0.91 μs | — | — |
| ↳ /C | 0.82x | — | — |
| ↳ /JS | 4.77x | — | — |
| [string/indexOf-miss-10000](src/core/Test/StringIndexOfMiss10000/StringIndexOfMiss10000.purs) | 0.91 μs | — | — |
| ↳ /C | 0.71x | — | — |
| ↳ /JS | 0.014x | — | — |
| [string/cp-take-unicode-1500](src/core/Test/StringTakeCodePointsUnicode1500/StringTakeCodePointsUnicode1500.purs) | 43.80 μs | — | — |
| ↳ /C | 65.37x | — | — |
| ↳ /JS | 0.97x | — | — |
| [string/split-1000](src/core/Test/StringSplit1000/StringSplit1000.purs) | 128.80 μs | — | — |
| ↳ /C | 54.12x | — | — |
| ↳ /JS | 0.89x | — | — |
| [string/concat-1000](src/core/Test/StringConcat1000/StringConcat1000.purs) | 150.24 μs | — | — |
| ↳ /C | 156.50x | — | — |
| ↳ /JS | 3.15x | — | — |
| [record/set-small-1000](src/core/Test/RecordSetSmall1000/RecordSetSmall1000.purs) | 37.14 μs | — | — |
| ↳ /C | 30951.06x | — | — |
| ↳ /JS | 15.22x | — | — |
| [record/set-medium-1000](src/core/Test/RecordSetMedium1000/RecordSetMedium1000.purs) | 53.54 μs | — | — |
| ↳ /C | 44617.65x | — | — |
| ↳ /JS | 11.77x | — | — |
| [record/set-large-1000](src/core/Test/RecordSetLarge1000/RecordSetLarge1000.purs) | 69.04 μs | — | — |
| ↳ /C | 49312.46x | — | — |
| ↳ /JS | 9.82x | — | — |
| [st/ref-write-10000](src/core/Test/STRefWrite10000/STRefWrite10000.purs) | 9432.17 μs | — | — |
| ↳ /C | 8574696.82x | — | — |
| ↳ /JS | 20.33x | — | — |
| [st/ref-modify-10000](src/core/Test/STRefModify10000/STRefModify10000.purs) | 10433.04 μs | — | — |
| ↳ /C | 9484583.64x | — | — |
| ↳ /JS | 20.33x | — | — |
| [effect/ref-write-10000](src/core/Test/EffectRefWrite10000/EffectRefWrite10000.purs) | 1872.47 μs | — | — |
| ↳ /C | 1702244.32x | — | — |
| ↳ /JS | 12.03x | — | — |
| [effect/ref-modify-10000](src/core/Test/EffectRefModify10000/EffectRefModify10000.purs) | 2715.29 μs | — | — |
| ↳ /C | 2468447.05x | — | — |
| ↳ /JS | 12.82x | — | — |
| [pure/pattern-match-10000](src/core/Test/PurePatternMatch10000/PurePatternMatch10000.purs) | 283.04 μs | — | — |
| ↳ /C | 60.35x | — | — |
| ↳ /JS | 2.28x | — | — |
| [pure/mutual-rec-1000](src/core/Test/PureMutualRec1000/PureMutualRec1000.purs) | 423.78 μs | — | — |
| ↳ /C | 13.87x | — | — |
| ↳ /JS | 4.71x | — | — |
| [pure/ackermann-cps-3-3](src/core/Test/PureAckermannCps33/PureAckermannCps33.purs) | 40.57 μs | — | — |
| ↳ /C | 35.90x | — | — |
| ↳ /JS | 1.38x | — | — |
| [pure/list-cons-100000](src/core/Test/PureListCons100000/PureListCons100000.purs) | 14269.29 μs | — | — |
| ↳ /C | 180.53x | — | — |
| ↳ /JS | 18.73x | — | — |
| [array/mapMaybe-10000](src/core/Test/ArrayMapMaybe10000/ArrayMapMaybe10000.purs) | 1626.48 μs | — | — |
| ↳ /C | 604.64x | — | — |
| ↳ /JS | 6.58x | — | — |
| [array/concat-100x100](src/core/Test/ArrayConcat100x100/ArrayConcat100x100.purs) | 1067.60 μs | — | — |
| ↳ /C | 847.30x | — | — |
| ↳ /JS | 7.07x | — | — |
| [array/zip-unzip-10000](src/core/Test/ArrayZipUnzip10000/ArrayZipUnzip10000.purs) | 18475.75 μs | — | — |
| ↳ /C | 3566.75x | — | — |
| ↳ /JS | 17.79x | — | — |
| [array/st-push-10000](src/core/Test/ArraySTPush10000/ArraySTPush10000.purs) | 11356.92 μs | — | — |
| ↳ /C | 2540.70x | — | — |
| ↳ /JS | 16.11x | — | — |
| [st/array-peek-poke-10000](src/core/Test/STArrayPeekPoke10000/STArrayPeekPoke10000.purs) | 16935.46 μs | — | — |
| ↳ /C | 10584.66x | — | — |
| ↳ /JS | 22.85x | — | — |
| [foreign-object/fromFoldable-1000](src/core/Test/ForeignObjectFromFoldable1000/ForeignObjectFromFoldable1000.purs) | 886.62 μs | — | — |
| ↳ /C | 210.10x | — | — |
| ↳ /JS | 6.87x | — | — |
| [foreign-object/lookup-loop-1000](src/core/Test/ForeignObjectLookupLoop1000/ForeignObjectLookupLoop1000.purs) | 240.36 μs | — | — |
| ↳ /C | 82.60x | — | — |
| ↳ /JS | 8.59x | — | — |
| [foreign-object/union-1000](src/core/Test/ForeignObjectUnion1000/ForeignObjectUnion1000.purs) | 1199.11 μs | — | — |
| ↳ /C | 105.74x | — | — |
| ↳ /JS | 4.13x | — | — |
| [foreign-object/map-filter-1000](src/core/Test/ForeignObjectMapFilter1000/ForeignObjectMapFilter1000.purs) | 927.06 μs | — | — |
| ↳ /C | 227.22x | — | — |
| ↳ /JS | 4.90x | — | — |
| [string/uncons-countPrefix-1k](src/core/Test/StringUnconsCountPrefix1k/StringUnconsCountPrefix1k.purs) | 790.02 μs | — | — |
| ↳ /C | 1580.04x | — | — |
| ↳ /JS | 83.87x | — | — |
| [string/replace-all-1k](src/core/Test/StringReplaceAll1k/StringReplaceAll1k.purs) | 35.56 μs | — | — |
| ↳ /C | 16.62x | — | — |
| ↳ /JS | 1.44x | — | — |
| [string/toLower-1k](src/core/Test/StringToLower1k/StringToLower1k.purs) | 27.61 μs | — | — |
| ↳ /C | 587.48x | — | — |
| ↳ /JS | 2.04x | — | — |
| [string/show-escapes-1k](src/core/Test/StringShowEscapes1k/StringShowEscapes1k.purs) | 33.47 μs | — | — |
| ↳ /C | 61.98x | — | — |
| ↳ /JS | 1.27x | — | — |
| [string/regex-tokenize-1k](src/core/Test/StringRegexTokenize1k/StringRegexTokenize1k.purs) | 1709.27 μs | — | — |
| ↳ /C | 17.43x | — | — |
| ↳ /JS | 69.03x | — | — |
| [foldable/traverse-effect-1000](src/core/Test/FoldableTraverseEffect1000/FoldableTraverseEffect1000.purs) | 441.28 μs | — | — |
| ↳ /C | 1521.65x | — | — |
| ↳ /JS | 2.53x | — | — |
| [foldable/foldMap-string-100](src/core/Test/FoldableFoldMapString100/FoldableFoldMapString100.purs) | 16.37 μs | — | — |
| ↳ /C | 5.91x | — | — |
| ↳ /JS | 2.35x | — | — |
| [unfoldable/unfoldr-range-10000](src/core/Test/UnfoldableUnfoldrRange10000/UnfoldableUnfoldrRange10000.purs) | 2257.05 μs | — | — |
| ↳ /C | 1912.76x | — | — |
| ↳ /JS | 7.73x | — | — |
| [exceptions/try-loop-100](src/core/Test/ExceptionsTryLoop100/ExceptionsTryLoop100.purs) | 72.31 μs | — | — |
| ↳ /C | 7.42x | — | — |
| ↳ /JS | 11.33x | — | — |
| [exceptions/throw-catch-loop-100](src/core/Test/ExceptionsThrowCatchLoop100/ExceptionsThrowCatchLoop100.purs) | 1198.65 μs | — | — |
| ↳ /C | 37.91x | — | — |
| ↳ /JS | 3.64x | — | — |
| [int/fromString-loop-1000](src/core/Test/IntFromStringLoop1000/IntFromStringLoop1000.purs) | 2920.41 μs | — | — |
| ↳ /C | 383.26x | — | — |
| ↳ /JS | 98.83x | — | — |
| [number/math-chain-10000](src/core/Test/NumberMathChain10000/NumberMathChain10000.purs) | 1694.62 μs | — | — |
| ↳ /C | 49.45x | — | — |
| ↳ /JS | 11.58x | — | — |
| [record/merge-show-1000](src/core/Test/RecordMergeShow1000/RecordMergeShow1000.purs) | 1660.27 μs | — | — |
| ↳ /C | 14.17x | — | — |
| ↳ /JS | 5.38x | — | — |
| [map/ordered-ops-1000](src/core/Test/MapOrderedOps1000/MapOrderedOps1000.purs) | 1705.64 μs | — | — |
| ↳ /C | 50.51x | — | — |
| ↳ /JS | 4.70x | — | — |
| [ast/rewrite-10000](src/core/Test/AstRewrite10000/AstRewrite10000.purs) | 464.38 μs | — | — |
| ↳ /C | 16.96x | — | — |
| ↳ /JS | 2.57x | — | — |
| [enum/enumFromTo-10000](src/core/Test/EnumFromTo10000/EnumFromTo10000.purs) | 3738.30 μs | — | — |
| ↳ /C | 3141.43x | — | — |
| ↳ /JS | 6.04x | — | — |
| [functions/curried-5-loop-10000](src/core/Test/FunctionsCurried5Loop10000/FunctionsCurried5Loop10000.purs) | 2074.90 μs | — | — |
| ↳ /C | 54.67x | — | — |
| ↳ /JS | 13.58x | — | — |
| [functions/uncurried-fn5-loop-10000](src/core/Test/FunctionsUncurriedFn5Loop10000/FunctionsUncurriedFn5Loop10000.purs) | 2067.22 μs | — | — |
| ↳ /C | 54.33x | — | — |
| ↳ /JS | 25.49x | — | — |
| [number/fromString-loop-1000](src/core/Test/NumberFromStringLoop1000/NumberFromStringLoop1000.purs) | 571.48 μs | — | — |
| ↳ /C | 47.11x | — | — |
| ↳ /JS | 16.10x | — | — |
| [number/show-loop-1000](src/core/Test/NumberShowLoop1000/NumberShowLoop1000.purs) | 163.44 μs | — | — |
| ↳ /C | 2.02x | — | — |
| ↳ /JS | 2.41x | — | — |
| [foldable/find-last-10000](src/core/Test/FoldableFindLast10000/FoldableFindLast10000.purs) | 575.31 μs | — | — |
| ↳ /C | 128.42x | — | — |
| ↳ /JS | 2.53x | — | — |
| [foldable/traverseWithIndex-10000](src/core/Test/FoldableTraverseWithIndex10000/FoldableTraverseWithIndex10000.purs) | 2765.21 μs | — | — |
| ↳ /C | 473.49x | — | — |
| ↳ /JS | 2.54x | — | — |
| [array/nub-1000](src/core/Test/ArrayNub1000/ArrayNub1000.purs) | 1745.28 μs | — | — |
| ↳ /C | 4058.79x | — | — |
| ↳ /JS | 6.71x | — | — |
| [string/sort-100](src/core/Test/StringSort100/StringSort100.purs) | 50.93 μs | — | — |
| ↳ /C | 27.09x | — | — |
| ↳ /JS | 3.39x | — | — |
| [string/fromCodePointArray-1k](src/core/Test/StringFromCodePointArray1k/StringFromCodePointArray1k.purs) | 29.31 μs | — | — |
| ↳ /C | 31.86x | — | — |
| ↳ /JS | 0.81x | — | — |
| [lazy/chain-100](src/core/Test/LazyChain100/LazyChain100.purs) | 536.07 μs | — | — |
| ↳ /C | 57.21x | — | — |
| ↳ /JS | 4.75x | — | — |
| [transformers/state-except-eval-1000](src/core/Test/TransformersStateExceptEval1000/TransformersStateExceptEval1000.purs) | 1175.33 μs | — | — |
| ↳ /C | 527.05x | — | — |
| ↳ /JS | 7.11x | — | — |
| [transformers/reader-state-effect-1000](src/core/Test/TransformersReaderStateEffect1000/TransformersReaderStateEffect1000.purs) | 1275.53 μs | — | — |
| ↳ /C | 1170.21x | — | — |
| ↳ /JS | 3.92x | — | — |
| [transformers/writer-tell-1000](src/core/Test/TransformersWriterTell1000/TransformersWriterTell1000.purs) | 245.52 μs | — | — |
| ↳ /C | 60.47x | — | — |
| ↳ /JS | 4.03x | — | — |
| [either/traverse-either-1000](src/core/Test/EitherTraverse1000/EitherTraverse1000.purs) | 219.57 μs | — | — |
| ↳ /C | 69.71x | — | — |
| ↳ /JS | 1.39x | — | — |
| [tailrec/tailRecM-either-10000](src/core/Test/TailRecMEither10000/TailRecMEither10000.purs) | 2318.78 μs | — | — |
| ↳ /C | 72.19x | — | — |
| ↳ /JS | 19.60x | — | — |
| [tailrec/tailRecM-effect-10000](src/core/Test/TailRecMEffect10000/TailRecMEffect10000.purs) | 4708.92 μs | — | — |
| ↳ /C | 151.07x | — | — |
| ↳ /JS | 7.67x | — | — |
| [map/string-keys-1000](src/core/Test/MapStringKeys1000/MapStringKeys1000.purs) | 1972.71 μs | — | — |
| ↳ /C | 126.78x | — | — |
| ↳ /JS | 3.95x | — | — |
| [map/composite-key-1000](src/core/Test/MapCompositeKey1000/MapCompositeKey1000.purs) | 3463.71 μs | — | — |
| ↳ /C | 249.37x | — | — |
| ↳ /JS | 4.31x | — | — |
| [set/ops-1000](src/core/Test/SetOps1000/SetOps1000.purs) | 3901.32 μs | — | — |
| ↳ /C | 520.18x | — | — |
| ↳ /JS | 4.55x | — | — |
| [parser/combinator-expr-100](src/core/Test/ParserCombinatorExpr100/ParserCombinatorExpr100.purs) | 3364.10 μs | — | — |
| ↳ /C | 1367.52x | — | — |
| ↳ /JS | 5.57x | — | — |
| [graph/bfs-topo-500](src/core/Test/GraphBfsTopo500/GraphBfsTopo500.purs) | 1414.45 μs | — | — |
| ↳ /C | 857.24x | — | — |
| ↳ /JS | 4.22x | — | — |
| [list/pipeline-10000](src/core/Test/ListPipeline10000/ListPipeline10000.purs) | 1944.57 μs | — | — |
| ↳ /C | 136.46x | — | — |
| ↳ /JS | 6.69x | — | — |
| [list/sort-groupby-2000](src/core/Test/ListSortGroupBy2000/ListSortGroupBy2000.purs) | 1252.75 μs | — | — |
| ↳ /C | 54.16x | — | — |
| ↳ /JS | 2.39x | — | — |
| [array/sortWith-records-2000](src/core/Test/ArraySortWithRecords2000/ArraySortWithRecords2000.purs) | 1479.10 μs | — | — |
| ↳ /C | 33.56x | — | — |
| ↳ /JS | 2.94x | — | — |
| [array/partition-span-5000](src/core/Test/ArrayPartitionSpan5000/ArrayPartitionSpan5000.purs) | 407.57 μs | — | — |
| ↳ /C | 25.31x | — | — |
| ↳ /JS | 5.09x | — | — |
| [array/st-splice-sort-5000](src/core/Test/ArraySTSpliceSort5000/ArraySTSpliceSort5000.purs) | 2476.42 μs | — | — |
| ↳ /C | 19.76x | — | — |
| ↳ /JS | 4.59x | — | — |
| [typeclass/generic-eq-ord-show-2000](src/core/Test/TypeclassGeneric2000/TypeclassGeneric2000.purs) | 1610.90 μs | — | — |
| ↳ /C | 83.08x | — | — |
| ↳ /JS | 5.06x | — | — |
| [typeclass/polymorphic-dispatch-10000](src/core/Test/TypeclassPolyDispatch10000/TypeclassPolyDispatch10000.purs) | 1237.05 μs | — | — |
| ↳ /C | 180.33x | — | — |
| ↳ /JS | 3.66x | — | — |
| [record/builder-rowops-1000](src/core/Test/RecordBuilderRowOps1000/RecordBuilderRowOps1000.purs) | 3217.60 μs | — | — |
| ↳ /C | 1214.19x | — | — |
| ↳ /JS | 7.16x | — | — |
| [int/bits-hash-10000](src/core/Test/IntBitsHash10000/IntBitsHash10000.purs) | 10156.17 μs | — | — |
| ↳ /C | 93.53x | — | — |
| ↳ /JS | 98.95x | — | — |
| [string/char-enum-fold-2000](src/core/Test/StringCharEnumFold2000/StringCharEnumFold2000.purs) | 946.81 μs | — | — |
| ↳ /C | 150.77x | — | — |
| ↳ /JS | 12.51x | — | — |
| [string/regex-replace-fn-500](src/core/Test/StringRegexReplaceFn500/StringRegexReplaceFn500.purs) | 2668.47 μs | — | — |
| ↳ /C | 4.71x | — | — |
| ↳ /JS | 8.81x | — | — |
| [foldable/foldM-effect-5000](src/core/Test/FoldableFoldMEffect5000/FoldableFoldMEffect5000.purs) | 2065.92 μs | — | — |
| ↳ /C | 74.50x | — | — |
| ↳ /JS | 4.16x | — | — |
| [closures/compose-chain-5000](src/core/Test/ClosuresComposeChain5000/ClosuresComposeChain5000.purs) | 2095.01 μs | — | — |
| ↳ /C | 315.04x | — | — |
| ↳ /JS | 31.55x | — | — |
| [map/union-with-asymmetric-2000](src/core/Test/MapUnionWithAsymmetric2000/MapUnionWithAsymmetric2000.purs) | 9261.92 μs | — | — |
| ↳ /C | 558.96x | — | — |
| ↳ /JS | 5.57x | — | — |
| [ast/traverse-state-2000](src/core/Test/AstTraverseState2000/AstTraverseState2000.purs) | 2904.62 μs | — | — |
| ↳ /C | 197.19x | — | — |
| ↳ /JS | 9.15x | — | — |
| [list/sort-guard-struct-1000](src/core/Test/ListSortGuardStruct1000/ListSortGuardStruct1000.purs) | 3910.17 μs | — | — |
| ↳ /C | 760.73x | — | — |
| ↳ /JS | 4.46x | — | — |
| [Array Indexing](src/core/Test/ArrayIndexing/ArrayIndexing.purs) | — | — | — |
| [JSON to Typed AST](src/core/Test/JsonTypedAst/JsonTypedAst.purs) | — | — | — |
| [JSON Decoding](src/core/Test/JsonDecoding/JsonDecoding.purs) | — | — | — |
| [perceus/rbtree-ck-2000](src/core/Test/PerceusRBTreeCk2000/PerceusRBTreeCk2000.purs) | — | — | — |
| [perceus/deriv-6](src/core/Test/PerceusDeriv6/PerceusDeriv6.purs) | — | — | — |
| [perceus/cfold-12](src/core/Test/PerceusCFold12/PerceusCFold12.purs) | — | — | — |
| [perceus/nqueens-9](src/core/Test/PerceusNQueens9/PerceusNQueens9.purs) | — | — | — |
| [perceus/quicksort-st-4000](src/core/Test/PerceusQuicksortST4000/PerceusQuicksortST4000.purs) | — | — | — |
| [vm/stack-machine-5000](src/core/Test/VmStackMachine5000/VmStackMachine5000.purs) | — | — | — |
| [vm/brainfuck-interp](src/core/Test/VmBrainfuckInterp/VmBrainfuckInterp.purs) | — | — | — |
| [dsl/expr-eval-500](src/core/Test/DslExprEval500/DslExprEval500.purs) | — | — | — |
| [dsl/regex-deriv-500](src/core/Test/DslRegexDeriv500/DslRegexDeriv500.purs) | — | — | — |
| [dsl/free-run-2000](src/core/Test/DslFreeRun2000/DslFreeRun2000.purs) | — | — | — |
| [dp/edit-distance-80](src/core/Test/DpEditDistance80/DpEditDistance80.purs) | — | — | — |
| [dp/matrix-chain-40](src/core/Test/DpMatrixChain40/DpMatrixChain40.purs) | — | — | — |
| [dp/wildcard-match-100](src/core/Test/DpWildcardMatch100/DpWildcardMatch100.purs) | — | — | — |
| [sim/game-of-life-32](src/core/Test/SimGameOfLife32/SimGameOfLife32.purs) | — | — | — |
| [game/sudoku-solver](src/core/Test/GameSudokuSolver/GameSudokuSolver.purs) | — | — | — |
| [graph/grid-dijkstra-24](src/core/Test/GraphGridDijkstra24/GraphGridDijkstra24.purs) | — | — | — |
| [graph/kruskal-uf-1000](src/core/Test/GraphKruskalUf1000/GraphKruskalUf1000.purs) | — | — | — |
| [graph/huffman-tree-1000](src/core/Test/GraphHuffmanTree1000/GraphHuffmanTree1000.purs) | — | — | — |
| [graph/word-ladder-bfs](src/core/Test/GraphWordLadderBfs/GraphWordLadderBfs.purs) | — | — | — |
| [geom/rect-sweep-500](src/core/Test/GeomRectSweep500/GeomRectSweep500.purs) | — | — | — |
| [cache/lru-2000](src/core/Test/CacheLru2000/CacheLru2000.purs) | — | — | — |
| [cache/lfu-2000](src/core/Test/CacheLfu2000/CacheLfu2000.purs) | — | — | — |
| [trie/prefix-scores-1000](src/core/Test/TriePrefixScores1000/TriePrefixScores1000.purs) | — | — | — |
| [bits/bloom-filter-5000](src/core/Test/BitsBloomFilter5000/BitsBloomFilter5000.purs) | — | — | — |
| [algo/sliding-window-5000](src/core/Test/AlgoSlidingWindow5000/AlgoSlidingWindow5000.purs) | — | — | — |
| [num/dot-product-5000](src/core/Test/NumDotProduct5000/NumDotProduct5000.purs) | — | — | — |
| [num/n-body-50](src/core/Test/NumNBody50/NumNBody50.purs) | — | — | — |
| [num/kmeans-200](src/core/Test/NumKMeans200/NumKMeans200.purs) | — | — | — |
| [num/image-blur-32](src/core/Test/NumImageBlur32/NumImageBlur32.purs) | — | — | — |
| [num/matmul-24](src/core/Test/NumMatMul24/NumMatMul24.purs) | — | — | — |
| [text/json-printer-500](src/core/Test/TextJsonPrinter500/TextJsonPrinter500.purs) | — | — | — |
| [text/json-diff-200](src/core/Test/TextJsonDiff200/TextJsonDiff200.purs) | — | — | — |
| [text/csv-report-500](src/core/Test/TextCsvReport500/TextCsvReport500.purs) | — | — | — |
| [text/markdown-render-200](src/core/Test/TextMarkdownRender200/TextMarkdownRender200.purs) | — | — | — |
| [text/lz77-rle-1000](src/core/Test/TextLz77Rle1000/TextLz77Rle1000.purs) | — | — | — |
| [app/inventory-reducer-2000](src/core/Test/AppInventoryReducer2000/AppInventoryReducer2000.purs) | — | — | — |
| [app/order-book-1000](src/core/Test/AppOrderBook1000/AppOrderBook1000.purs) | — | — | — |
| [app/bank-ledger-2000](src/core/Test/AppBankLedger2000/AppBankLedger2000.purs) | — | — | — |
| [app/sales-join-1000](src/core/Test/AppSalesJoin1000/AppSalesJoin1000.purs) | — | — | — |
| [app/spreadsheet-eval-200](src/core/Test/AppSpreadsheetEval200/AppSpreadsheetEval200.purs) | — | — | — |
| [optics/profunctor-lens-2000](src/core/Test/OpticsProfunctor2000/OpticsProfunctor2000.purs) | — | — | — |
| [mtl/tagless-appm-2000](src/core/Test/MtlTaglessAppM2000/MtlTaglessAppM2000.purs) | — | — | — |
| [rowtolist/record-codec-2000](src/core/Test/RowToListCodec2000/RowToListCodec2000.purs) | — | — | — |
| [variant/open-dispatch-2000](src/core/Test/VariantDispatch2000/VariantDispatch2000.purs) | — | — | — |
| [fold/existential-stream-2000](src/core/Test/FoldStream2000/FoldStream2000.purs) | — | — | — |
| [array/record-pipeline](src/core/Test/ArrayRecordPipeline/ArrayRecordPipeline.purs) | — | — | — |
| [crypto/sha3-256](src/core/Test/CryptoSha3256/CryptoSha3256.purs) | — | — | — |
| **Total** | <strong>234.91 ms</strong> (n=103/153) | <strong>73.04 ms</strong> (n=14/153) | <strong>13.41 ms</strong> (n=14/153) |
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

</details>

#### Java

![Java core benchmarks total (lower is better)](docs/assets/charts/core-java.svg?v=0dedf792)

![Java core benchmarks ratio vs C (lower is better)](docs/assets/charts/core-java-ratio-c.svg?v=5821ae1d)

![Java core benchmarks ratio vs JS (lower is better)](docs/assets/charts/core-java-ratio-js.svg?v=9a28e00d)

<details>
<summary>Detailed results</summary>

Java Benchmark          | Hand-written PureScript<br>↓<br>[javapurs](https://github.com/0x000000000000000000001/javapurs) (WIP)<br>↓<br>Java<br>↓<br>HotSpot JIT | Hand-written FP-style Java FFI<br>↓<br>[javapurs](https://github.com/0x000000000000000000001/javapurs) (WIP)<br>↓<br>Java<br>↓<br>HotSpot JIT | Hand-written imperative Java FFI<br>↓<br>[javapurs](https://github.com/0x000000000000000000001/javapurs) (WIP)<br>↓<br>Java<br>↓<br>HotSpot JIT |
----------------------- | ------------------------- | ------------------------ | ------------------------------ |
|  | <div align="center">**Stable**<br>↓<br>Coming soon...</div> |  |  |
|  | <div align="center">**WIP**<br>↓</div> |  |  |
| [AST Evaluation](src/core/Test/AstTree/AstTree.purs) | 0.14 μs | 0.11 μs | 0.10 μs |
| ↳ /C | 1.49x | 1.10x | 1.05x |
| ↳ /JS | 0.56x | 0.41x | 0.39x |
| [Fibonacci](src/core/Test/Fib/Fib.purs) | 0.26 μs | 0.099 μs | 0.077 μs |
| ↳ /C | 3.31x | 1.26x | 0.98x |
| ↳ /JS | 0.85x | 0.33x | 0.25x |
| [List Processing](src/core/Test/ListOps/ListOps.purs) | 5.03 μs | 4.18 μs | 0.57 μs |
| ↳ /C | 4314.99x | 3588.36x | 486.48x |
| ↳ /JS | 0.58x | 0.48x | 0.066x |
| [Tail Call Optimization](src/core/Test/TCO/TCO.purs) | 45.64 μs | 38.54 μs | 39.83 μs |
| ↳ /C | 1.41x | 1.19x | 1.23x |
| ↳ /JS | 0.24x | 0.21x | 0.21x |
| [Deep Record Updates](src/core/Test/Records/Records.purs) | 73.28 μs | 38.80 μs | 4.18 μs |
| ↳ /C | 22.66x | 12.00x | 1.29x |
| ↳ /JS | 0.99x | 0.52x | 0.056x |
| [Ackermann](src/core/Test/Ackermann/Ackermann.purs) | 18.18 μs | 7.60 μs | 5.80 μs |
| ↳ /C | 1.11x | 0.47x | 0.36x |
| ↳ /JS | 0.27x | 0.11x | 0.087x |
| [Church Numerals](src/core/Test/Church/Church.purs) | 310.51 μs | 375.72 μs | 0.0031 μs |
| ↳ /C | 274891.93x | 332619.33x | 2.76x |
| ↳ /JS | 0.24x | 0.30x | 0.0000025x |
| [Prime Sieve](src/core/Test/Primes/Primes.purs) | 21.29 μs | 18.40 μs | 0.54 μs |
| ↳ /C | 288.35x | 249.22x | 7.34x |
| ↳ /JS | 0.37x | 0.32x | 0.0093x |
| [Red-Black Tree](src/core/Test/RBTree/RBTree.purs) | 16788.38 μs | 12065.75 μs | 11828.17 μs |
| ↳ /C | 4.63x | 3.33x | 3.27x |
| ↳ /JS | 0.20x | 0.14x | 0.14x |
| [Polymorphism](src/core/Test/Polymorphism/Polymorphism.purs) | 0.0054 μs | 14583.08 μs | 0.0034 μs |
| ↳ /C | 4.68x | 12605026.60x | 2.91x |
| ↳ /JS | 0.00000046x | 1.23x | 0.00000028x |
| [State Monad](src/core/Test/StateMonad/StateMonad.purs) | 6.26 μs | 17.25 μs | 0.0033 μs |
| ↳ /C | 5513.40x | 15199.88x | 2.87x |
| ↳ /JS | 0.13x | 0.36x | 0.000069x |
| [Lazy Evaluation](src/core/Test/LazyEvaluation/LazyEvaluation.purs) | 5.24 μs | 8062.00 μs | 0.037 μs |
| ↳ /C | 4618.45x | 7102389.11x | 32.51x |
| ↳ /JS | 0.00037x | 0.57x | 0.0000026x |
| [Array Processing](src/core/Test/ArrayOps/ArrayOps.purs) | 2.96 μs | 3.06 μs | 0.50 μs |
| ↳ /C | 2136.70x | 2212.91x | 359.36x |
| ↳ /JS | 0.42x | 0.43x | 0.070x |
| [RowToList](src/core/Test/RowToList/RowToList.purs) | 0.013 μs | 0.0062 μs | 0.0023 μs |
| ↳ /C | 11.00x | 5.33x | 2.01x |
| ↳ /JS | 0.36x | 0.17x | 0.066x |
| [array/map-10000](src/core/Test/ArrayMap10000/ArrayMap10000.purs) | — | — | — |
| [array/filter-10000](src/core/Test/ArrayFilter10000/ArrayFilter10000.purs) | — | — | — |
| [array/foldl-sum-10000](src/core/Test/ArrayFoldlSum10000/ArrayFoldlSum10000.purs) | — | — | — |
| [array/sort-descending-10000](src/core/Test/ArraySortDescending10000/ArraySortDescending10000.purs) | — | — | — |
| [array/eq-neq-last-10000](src/core/Test/ArrayEqNeqLast10000/ArrayEqNeqLast10000.purs) | — | — | — |
| [array/append-1000](src/core/Test/ArrayAppend1000/ArrayAppend1000.purs) | — | — | — |
| [foldable/traverse-maybe-1000](src/core/Test/TraverseMaybe1000/TraverseMaybe1000.purs) | — | — | — |
| [foldable/traverse-maybe-fail-first-1000](src/core/Test/TraverseMaybeFailFirst1000/TraverseMaybeFailFirst1000.purs) | — | — | — |
| [foldable/traverse-maybe-fail-last-1000](src/core/Test/TraverseMaybeFailLast1000/TraverseMaybeFailLast1000.purs) | — | — | — |
| [string/cu-length-unicode-1000](src/core/Test/StringCodeUnitsLengthUnicode1000/StringCodeUnitsLengthUnicode1000.purs) | — | — | — |
| [string/cp-length-unicode-1000](src/core/Test/StringCodePointsLengthUnicode1000/StringCodePointsLengthUnicode1000.purs) | — | — | — |
| [string/indexOf-hit-10000](src/core/Test/StringIndexOfHit10000/StringIndexOfHit10000.purs) | — | — | — |
| [string/indexOf-miss-10000](src/core/Test/StringIndexOfMiss10000/StringIndexOfMiss10000.purs) | — | — | — |
| [string/cp-take-unicode-1500](src/core/Test/StringTakeCodePointsUnicode1500/StringTakeCodePointsUnicode1500.purs) | — | — | — |
| [string/split-1000](src/core/Test/StringSplit1000/StringSplit1000.purs) | — | — | — |
| [string/concat-1000](src/core/Test/StringConcat1000/StringConcat1000.purs) | — | — | — |
| [record/set-small-1000](src/core/Test/RecordSetSmall1000/RecordSetSmall1000.purs) | — | — | — |
| [record/set-medium-1000](src/core/Test/RecordSetMedium1000/RecordSetMedium1000.purs) | — | — | — |
| [record/set-large-1000](src/core/Test/RecordSetLarge1000/RecordSetLarge1000.purs) | — | — | — |
| [st/ref-write-10000](src/core/Test/STRefWrite10000/STRefWrite10000.purs) | — | — | — |
| [st/ref-modify-10000](src/core/Test/STRefModify10000/STRefModify10000.purs) | — | — | — |
| [effect/ref-write-10000](src/core/Test/EffectRefWrite10000/EffectRefWrite10000.purs) | — | — | — |
| [effect/ref-modify-10000](src/core/Test/EffectRefModify10000/EffectRefModify10000.purs) | — | — | — |
| [Array Indexing](src/core/Test/ArrayIndexing/ArrayIndexing.purs) | — | — | — |
| [JSON to Typed AST](src/core/Test/JsonTypedAst/JsonTypedAst.purs) | — | — | — |
| [JSON Decoding](src/core/Test/JsonDecoding/JsonDecoding.purs) | — | — | — |
| [pure/pattern-match-10000](src/core/Test/PurePatternMatch10000/PurePatternMatch10000.purs) | — | — | — |
| [pure/mutual-rec-1000](src/core/Test/PureMutualRec1000/PureMutualRec1000.purs) | — | — | — |
| [pure/ackermann-cps-3-3](src/core/Test/PureAckermannCps33/PureAckermannCps33.purs) | — | — | — |
| [pure/list-cons-100000](src/core/Test/PureListCons100000/PureListCons100000.purs) | — | — | — |
| [array/mapMaybe-10000](src/core/Test/ArrayMapMaybe10000/ArrayMapMaybe10000.purs) | — | — | — |
| [array/concat-100x100](src/core/Test/ArrayConcat100x100/ArrayConcat100x100.purs) | — | — | — |
| [array/zip-unzip-10000](src/core/Test/ArrayZipUnzip10000/ArrayZipUnzip10000.purs) | — | — | — |
| [array/st-push-10000](src/core/Test/ArraySTPush10000/ArraySTPush10000.purs) | — | — | — |
| [st/array-peek-poke-10000](src/core/Test/STArrayPeekPoke10000/STArrayPeekPoke10000.purs) | — | — | — |
| [foreign-object/fromFoldable-1000](src/core/Test/ForeignObjectFromFoldable1000/ForeignObjectFromFoldable1000.purs) | — | — | — |
| [foreign-object/lookup-loop-1000](src/core/Test/ForeignObjectLookupLoop1000/ForeignObjectLookupLoop1000.purs) | — | — | — |
| [foreign-object/union-1000](src/core/Test/ForeignObjectUnion1000/ForeignObjectUnion1000.purs) | — | — | — |
| [foreign-object/map-filter-1000](src/core/Test/ForeignObjectMapFilter1000/ForeignObjectMapFilter1000.purs) | — | — | — |
| [string/uncons-countPrefix-1k](src/core/Test/StringUnconsCountPrefix1k/StringUnconsCountPrefix1k.purs) | — | — | — |
| [string/replace-all-1k](src/core/Test/StringReplaceAll1k/StringReplaceAll1k.purs) | — | — | — |
| [string/toLower-1k](src/core/Test/StringToLower1k/StringToLower1k.purs) | — | — | — |
| [string/show-escapes-1k](src/core/Test/StringShowEscapes1k/StringShowEscapes1k.purs) | — | — | — |
| [string/regex-tokenize-1k](src/core/Test/StringRegexTokenize1k/StringRegexTokenize1k.purs) | — | — | — |
| [foldable/traverse-effect-1000](src/core/Test/FoldableTraverseEffect1000/FoldableTraverseEffect1000.purs) | — | — | — |
| [foldable/foldMap-string-100](src/core/Test/FoldableFoldMapString100/FoldableFoldMapString100.purs) | — | — | — |
| [unfoldable/unfoldr-range-10000](src/core/Test/UnfoldableUnfoldrRange10000/UnfoldableUnfoldrRange10000.purs) | — | — | — |
| [exceptions/try-loop-100](src/core/Test/ExceptionsTryLoop100/ExceptionsTryLoop100.purs) | — | — | — |
| [exceptions/throw-catch-loop-100](src/core/Test/ExceptionsThrowCatchLoop100/ExceptionsThrowCatchLoop100.purs) | — | — | — |
| [int/fromString-loop-1000](src/core/Test/IntFromStringLoop1000/IntFromStringLoop1000.purs) | — | — | — |
| [number/math-chain-10000](src/core/Test/NumberMathChain10000/NumberMathChain10000.purs) | — | — | — |
| [record/merge-show-1000](src/core/Test/RecordMergeShow1000/RecordMergeShow1000.purs) | — | — | — |
| [map/ordered-ops-1000](src/core/Test/MapOrderedOps1000/MapOrderedOps1000.purs) | — | — | — |
| [ast/rewrite-10000](src/core/Test/AstRewrite10000/AstRewrite10000.purs) | — | — | — |
| [enum/enumFromTo-10000](src/core/Test/EnumFromTo10000/EnumFromTo10000.purs) | — | — | — |
| [functions/curried-5-loop-10000](src/core/Test/FunctionsCurried5Loop10000/FunctionsCurried5Loop10000.purs) | — | — | — |
| [functions/uncurried-fn5-loop-10000](src/core/Test/FunctionsUncurriedFn5Loop10000/FunctionsUncurriedFn5Loop10000.purs) | — | — | — |
| [number/fromString-loop-1000](src/core/Test/NumberFromStringLoop1000/NumberFromStringLoop1000.purs) | — | — | — |
| [number/show-loop-1000](src/core/Test/NumberShowLoop1000/NumberShowLoop1000.purs) | — | — | — |
| [foldable/find-last-10000](src/core/Test/FoldableFindLast10000/FoldableFindLast10000.purs) | — | — | — |
| [foldable/traverseWithIndex-10000](src/core/Test/FoldableTraverseWithIndex10000/FoldableTraverseWithIndex10000.purs) | — | — | — |
| [array/nub-1000](src/core/Test/ArrayNub1000/ArrayNub1000.purs) | — | — | — |
| [string/sort-100](src/core/Test/StringSort100/StringSort100.purs) | — | — | — |
| [string/fromCodePointArray-1k](src/core/Test/StringFromCodePointArray1k/StringFromCodePointArray1k.purs) | — | — | — |
| [lazy/chain-100](src/core/Test/LazyChain100/LazyChain100.purs) | — | — | — |
| [either/traverse-either-1000](src/core/Test/EitherTraverse1000/EitherTraverse1000.purs) | — | — | — |
| [tailrec/tailRecM-either-10000](src/core/Test/TailRecMEither10000/TailRecMEither10000.purs) | — | — | — |
| [tailrec/tailRecM-effect-10000](src/core/Test/TailRecMEffect10000/TailRecMEffect10000.purs) | — | — | — |
| [list/sort-groupby-2000](src/core/Test/ListSortGroupBy2000/ListSortGroupBy2000.purs) | — | — | — |
| [array/sortWith-records-2000](src/core/Test/ArraySortWithRecords2000/ArraySortWithRecords2000.purs) | — | — | — |
| [array/partition-span-5000](src/core/Test/ArrayPartitionSpan5000/ArrayPartitionSpan5000.purs) | — | — | — |
| [array/st-splice-sort-5000](src/core/Test/ArraySTSpliceSort5000/ArraySTSpliceSort5000.purs) | — | — | — |
| [typeclass/generic-eq-ord-show-2000](src/core/Test/TypeclassGeneric2000/TypeclassGeneric2000.purs) | — | — | — |
| [typeclass/polymorphic-dispatch-10000](src/core/Test/TypeclassPolyDispatch10000/TypeclassPolyDispatch10000.purs) | — | — | — |
| [record/builder-rowops-1000](src/core/Test/RecordBuilderRowOps1000/RecordBuilderRowOps1000.purs) | — | — | — |
| [int/bits-hash-10000](src/core/Test/IntBitsHash10000/IntBitsHash10000.purs) | — | — | — |
| [foldable/foldM-effect-5000](src/core/Test/FoldableFoldMEffect5000/FoldableFoldMEffect5000.purs) | — | — | — |
| [closures/compose-chain-5000](src/core/Test/ClosuresComposeChain5000/ClosuresComposeChain5000.purs) | — | — | — |
| [transformers/state-except-eval-1000](src/core/Test/TransformersStateExceptEval1000/TransformersStateExceptEval1000.purs) | — | — | — |
| [transformers/reader-state-effect-1000](src/core/Test/TransformersReaderStateEffect1000/TransformersReaderStateEffect1000.purs) | — | — | — |
| [transformers/writer-tell-1000](src/core/Test/TransformersWriterTell1000/TransformersWriterTell1000.purs) | — | — | — |
| [map/string-keys-1000](src/core/Test/MapStringKeys1000/MapStringKeys1000.purs) | — | — | — |
| [map/composite-key-1000](src/core/Test/MapCompositeKey1000/MapCompositeKey1000.purs) | — | — | — |
| [set/ops-1000](src/core/Test/SetOps1000/SetOps1000.purs) | — | — | — |
| [parser/combinator-expr-100](src/core/Test/ParserCombinatorExpr100/ParserCombinatorExpr100.purs) | — | — | — |
| [graph/bfs-topo-500](src/core/Test/GraphBfsTopo500/GraphBfsTopo500.purs) | — | — | — |
| [list/pipeline-10000](src/core/Test/ListPipeline10000/ListPipeline10000.purs) | — | — | — |
| [string/char-enum-fold-2000](src/core/Test/StringCharEnumFold2000/StringCharEnumFold2000.purs) | — | — | — |
| [string/regex-replace-fn-500](src/core/Test/StringRegexReplaceFn500/StringRegexReplaceFn500.purs) | — | — | — |
| [map/union-with-asymmetric-2000](src/core/Test/MapUnionWithAsymmetric2000/MapUnionWithAsymmetric2000.purs) | — | — | — |
| [ast/traverse-state-2000](src/core/Test/AstTraverseState2000/AstTraverseState2000.purs) | — | — | — |
| [list/sort-guard-struct-1000](src/core/Test/ListSortGuardStruct1000/ListSortGuardStruct1000.purs) | — | — | — |
| [perceus/rbtree-ck-2000](src/core/Test/PerceusRBTreeCk2000/PerceusRBTreeCk2000.purs) | — | — | — |
| [perceus/deriv-6](src/core/Test/PerceusDeriv6/PerceusDeriv6.purs) | — | — | — |
| [perceus/cfold-12](src/core/Test/PerceusCFold12/PerceusCFold12.purs) | — | — | — |
| [perceus/nqueens-9](src/core/Test/PerceusNQueens9/PerceusNQueens9.purs) | — | — | — |
| [perceus/quicksort-st-4000](src/core/Test/PerceusQuicksortST4000/PerceusQuicksortST4000.purs) | — | — | — |
| [vm/stack-machine-5000](src/core/Test/VmStackMachine5000/VmStackMachine5000.purs) | — | — | — |
| [vm/brainfuck-interp](src/core/Test/VmBrainfuckInterp/VmBrainfuckInterp.purs) | — | — | — |
| [dsl/expr-eval-500](src/core/Test/DslExprEval500/DslExprEval500.purs) | — | — | — |
| [dsl/regex-deriv-500](src/core/Test/DslRegexDeriv500/DslRegexDeriv500.purs) | — | — | — |
| [dsl/free-run-2000](src/core/Test/DslFreeRun2000/DslFreeRun2000.purs) | — | — | — |
| [dp/edit-distance-80](src/core/Test/DpEditDistance80/DpEditDistance80.purs) | — | — | — |
| [dp/matrix-chain-40](src/core/Test/DpMatrixChain40/DpMatrixChain40.purs) | — | — | — |
| [dp/wildcard-match-100](src/core/Test/DpWildcardMatch100/DpWildcardMatch100.purs) | — | — | — |
| [sim/game-of-life-32](src/core/Test/SimGameOfLife32/SimGameOfLife32.purs) | — | — | — |
| [game/sudoku-solver](src/core/Test/GameSudokuSolver/GameSudokuSolver.purs) | — | — | — |
| [graph/grid-dijkstra-24](src/core/Test/GraphGridDijkstra24/GraphGridDijkstra24.purs) | — | — | — |
| [graph/kruskal-uf-1000](src/core/Test/GraphKruskalUf1000/GraphKruskalUf1000.purs) | — | — | — |
| [graph/huffman-tree-1000](src/core/Test/GraphHuffmanTree1000/GraphHuffmanTree1000.purs) | — | — | — |
| [graph/word-ladder-bfs](src/core/Test/GraphWordLadderBfs/GraphWordLadderBfs.purs) | — | — | — |
| [geom/rect-sweep-500](src/core/Test/GeomRectSweep500/GeomRectSweep500.purs) | — | — | — |
| [cache/lru-2000](src/core/Test/CacheLru2000/CacheLru2000.purs) | — | — | — |
| [cache/lfu-2000](src/core/Test/CacheLfu2000/CacheLfu2000.purs) | — | — | — |
| [trie/prefix-scores-1000](src/core/Test/TriePrefixScores1000/TriePrefixScores1000.purs) | — | — | — |
| [bits/bloom-filter-5000](src/core/Test/BitsBloomFilter5000/BitsBloomFilter5000.purs) | — | — | — |
| [algo/sliding-window-5000](src/core/Test/AlgoSlidingWindow5000/AlgoSlidingWindow5000.purs) | — | — | — |
| [num/dot-product-5000](src/core/Test/NumDotProduct5000/NumDotProduct5000.purs) | — | — | — |
| [num/n-body-50](src/core/Test/NumNBody50/NumNBody50.purs) | — | — | — |
| [num/kmeans-200](src/core/Test/NumKMeans200/NumKMeans200.purs) | — | — | — |
| [num/image-blur-32](src/core/Test/NumImageBlur32/NumImageBlur32.purs) | — | — | — |
| [num/matmul-24](src/core/Test/NumMatMul24/NumMatMul24.purs) | — | — | — |
| [text/json-printer-500](src/core/Test/TextJsonPrinter500/TextJsonPrinter500.purs) | — | — | — |
| [text/json-diff-200](src/core/Test/TextJsonDiff200/TextJsonDiff200.purs) | — | — | — |
| [text/csv-report-500](src/core/Test/TextCsvReport500/TextCsvReport500.purs) | — | — | — |
| [text/markdown-render-200](src/core/Test/TextMarkdownRender200/TextMarkdownRender200.purs) | — | — | — |
| [text/lz77-rle-1000](src/core/Test/TextLz77Rle1000/TextLz77Rle1000.purs) | — | — | — |
| [app/inventory-reducer-2000](src/core/Test/AppInventoryReducer2000/AppInventoryReducer2000.purs) | — | — | — |
| [app/order-book-1000](src/core/Test/AppOrderBook1000/AppOrderBook1000.purs) | — | — | — |
| [app/bank-ledger-2000](src/core/Test/AppBankLedger2000/AppBankLedger2000.purs) | — | — | — |
| [app/sales-join-1000](src/core/Test/AppSalesJoin1000/AppSalesJoin1000.purs) | — | — | — |
| [app/spreadsheet-eval-200](src/core/Test/AppSpreadsheetEval200/AppSpreadsheetEval200.purs) | — | — | — |
| [optics/profunctor-lens-2000](src/core/Test/OpticsProfunctor2000/OpticsProfunctor2000.purs) | — | — | — |
| [mtl/tagless-appm-2000](src/core/Test/MtlTaglessAppM2000/MtlTaglessAppM2000.purs) | — | — | — |
| [rowtolist/record-codec-2000](src/core/Test/RowToListCodec2000/RowToListCodec2000.purs) | — | — | — |
| [variant/open-dispatch-2000](src/core/Test/VariantDispatch2000/VariantDispatch2000.purs) | — | — | — |
| [fold/existential-stream-2000](src/core/Test/FoldStream2000/FoldStream2000.purs) | — | — | — |
| [array/record-pipeline](src/core/Test/ArrayRecordPipeline/ArrayRecordPipeline.purs) | — | — | — |
| [crypto/sha3-256](src/core/Test/CryptoSha3256/CryptoSha3256.purs) | — | — | — |
| **Total** | <strong>17.28 ms</strong> (n=14/153) | <strong>35.21 ms</strong> (n=14/153) | <strong>11.88 ms</strong> (n=14/153) |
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

</details>

#### Koka

![Koka vs C and purs JS across 14 tests (lower is better)](docs/assets/charts/core-koka.svg?v=1eba13a6)

![Koka vs C and purs JS across 14 tests — ratio vs C (lower is better)](docs/assets/charts/core-koka-ratio-c.svg?v=12b15aee)

![Koka vs C and purs JS across 14 tests — ratio vs JS (lower is better)](docs/assets/charts/core-koka-ratio-js.svg?v=30d2bb58)

<details>
<summary>Detailed results</summary>

Koka Benchmark          | Hand-written Koka<br>↓<br>koka -O3 |
----------------------- | ----- |
| [AST Evaluation](src/core/Test/AstTree/AstTree.purs) | 0.22 μs |
| ↳ /C | 2.27x |
| ↳ /JS | 0.85x |
| [Fibonacci](src/core/Test/Fib/Fib.purs) | 0.12 μs |
| ↳ /C | 1.58x |
| ↳ /JS | 0.41x |
| [List Processing](src/core/Test/ListOps/ListOps.purs) | 4.28 μs |
| ↳ /C | 3667.51x |
| ↳ /JS | 0.50x |
| [Tail Call Optimization](src/core/Test/TCO/TCO.purs) | 80.51 μs |
| ↳ /C | 2.48x |
| ↳ /JS | 0.43x |
| [Deep Record Updates](src/core/Test/Records/Records.purs) | 158.94 μs |
| ↳ /C | 49.15x |
| ↳ /JS | 2.14x |
| [Ackermann](src/core/Test/Ackermann/Ackermann.purs) | 19.38 μs |
| ↳ /C | 1.19x |
| ↳ /JS | 0.29x |
| [Church Numerals](src/core/Test/Church/Church.purs) | 758.69 μs |
| ↳ /C | 671661.64x |
| ↳ /JS | 0.60x |
| [Prime Sieve](src/core/Test/Primes/Primes.purs) | 12.17 μs |
| ↳ /C | 164.81x |
| ↳ /JS | 0.21x |
| [Red-Black Tree](src/core/Test/RBTree/RBTree.purs) | 8746.50 μs |
| ↳ /C | 2.41x |
| ↳ /JS | 0.10x |
| [Polymorphism](src/core/Test/Polymorphism/Polymorphism.purs) | 35687.00 μs |
| ↳ /C | 30846398.13x |
| ↳ /JS | 3.01x |
| [State Monad](src/core/Test/StateMonad/StateMonad.purs) | 5.21 μs |
| ↳ /C | 4587.59x |
| ↳ /JS | 0.11x |
| [Lazy Evaluation](src/core/Test/LazyEvaluation/LazyEvaluation.purs) | 8982.00 μs |
| ↳ /C | 7912882.53x |
| ↳ /JS | 0.64x |
| [Array Processing](src/core/Test/ArrayOps/ArrayOps.purs) | 6.58 μs |
| ↳ /C | 4752.45x |
| ↳ /JS | 0.93x |
| [RowToList](src/core/Test/RowToList/RowToList.purs) | 0.0010 μs |
| ↳ /C | 0.89x |
| ↳ /JS | 0.029x |
| [array/map-10000](src/core/Test/ArrayMap10000/ArrayMap10000.purs) | — |
| [array/filter-10000](src/core/Test/ArrayFilter10000/ArrayFilter10000.purs) | — |
| [array/foldl-sum-10000](src/core/Test/ArrayFoldlSum10000/ArrayFoldlSum10000.purs) | — |
| [array/sort-descending-10000](src/core/Test/ArraySortDescending10000/ArraySortDescending10000.purs) | — |
| [array/eq-neq-last-10000](src/core/Test/ArrayEqNeqLast10000/ArrayEqNeqLast10000.purs) | — |
| [array/append-1000](src/core/Test/ArrayAppend1000/ArrayAppend1000.purs) | — |
| [foldable/traverse-maybe-1000](src/core/Test/TraverseMaybe1000/TraverseMaybe1000.purs) | — |
| [foldable/traverse-maybe-fail-first-1000](src/core/Test/TraverseMaybeFailFirst1000/TraverseMaybeFailFirst1000.purs) | — |
| [foldable/traverse-maybe-fail-last-1000](src/core/Test/TraverseMaybeFailLast1000/TraverseMaybeFailLast1000.purs) | — |
| [string/cu-length-unicode-1000](src/core/Test/StringCodeUnitsLengthUnicode1000/StringCodeUnitsLengthUnicode1000.purs) | — |
| [string/cp-length-unicode-1000](src/core/Test/StringCodePointsLengthUnicode1000/StringCodePointsLengthUnicode1000.purs) | — |
| [string/indexOf-hit-10000](src/core/Test/StringIndexOfHit10000/StringIndexOfHit10000.purs) | — |
| [string/indexOf-miss-10000](src/core/Test/StringIndexOfMiss10000/StringIndexOfMiss10000.purs) | — |
| [string/cp-take-unicode-1500](src/core/Test/StringTakeCodePointsUnicode1500/StringTakeCodePointsUnicode1500.purs) | — |
| [string/split-1000](src/core/Test/StringSplit1000/StringSplit1000.purs) | — |
| [string/concat-1000](src/core/Test/StringConcat1000/StringConcat1000.purs) | — |
| [record/set-small-1000](src/core/Test/RecordSetSmall1000/RecordSetSmall1000.purs) | — |
| [record/set-medium-1000](src/core/Test/RecordSetMedium1000/RecordSetMedium1000.purs) | — |
| [record/set-large-1000](src/core/Test/RecordSetLarge1000/RecordSetLarge1000.purs) | — |
| [st/ref-write-10000](src/core/Test/STRefWrite10000/STRefWrite10000.purs) | — |
| [st/ref-modify-10000](src/core/Test/STRefModify10000/STRefModify10000.purs) | — |
| [effect/ref-write-10000](src/core/Test/EffectRefWrite10000/EffectRefWrite10000.purs) | — |
| [effect/ref-modify-10000](src/core/Test/EffectRefModify10000/EffectRefModify10000.purs) | — |
| [Array Indexing](src/core/Test/ArrayIndexing/ArrayIndexing.purs) | — |
| [JSON to Typed AST](src/core/Test/JsonTypedAst/JsonTypedAst.purs) | — |
| [JSON Decoding](src/core/Test/JsonDecoding/JsonDecoding.purs) | — |
| [pure/pattern-match-10000](src/core/Test/PurePatternMatch10000/PurePatternMatch10000.purs) | — |
| [pure/mutual-rec-1000](src/core/Test/PureMutualRec1000/PureMutualRec1000.purs) | — |
| [pure/ackermann-cps-3-3](src/core/Test/PureAckermannCps33/PureAckermannCps33.purs) | — |
| [pure/list-cons-100000](src/core/Test/PureListCons100000/PureListCons100000.purs) | — |
| [array/mapMaybe-10000](src/core/Test/ArrayMapMaybe10000/ArrayMapMaybe10000.purs) | — |
| [array/concat-100x100](src/core/Test/ArrayConcat100x100/ArrayConcat100x100.purs) | — |
| [array/zip-unzip-10000](src/core/Test/ArrayZipUnzip10000/ArrayZipUnzip10000.purs) | — |
| [array/st-push-10000](src/core/Test/ArraySTPush10000/ArraySTPush10000.purs) | — |
| [st/array-peek-poke-10000](src/core/Test/STArrayPeekPoke10000/STArrayPeekPoke10000.purs) | — |
| [foreign-object/fromFoldable-1000](src/core/Test/ForeignObjectFromFoldable1000/ForeignObjectFromFoldable1000.purs) | — |
| [foreign-object/lookup-loop-1000](src/core/Test/ForeignObjectLookupLoop1000/ForeignObjectLookupLoop1000.purs) | — |
| [foreign-object/union-1000](src/core/Test/ForeignObjectUnion1000/ForeignObjectUnion1000.purs) | — |
| [foreign-object/map-filter-1000](src/core/Test/ForeignObjectMapFilter1000/ForeignObjectMapFilter1000.purs) | — |
| [string/uncons-countPrefix-1k](src/core/Test/StringUnconsCountPrefix1k/StringUnconsCountPrefix1k.purs) | — |
| [string/replace-all-1k](src/core/Test/StringReplaceAll1k/StringReplaceAll1k.purs) | — |
| [string/toLower-1k](src/core/Test/StringToLower1k/StringToLower1k.purs) | — |
| [string/show-escapes-1k](src/core/Test/StringShowEscapes1k/StringShowEscapes1k.purs) | — |
| [string/regex-tokenize-1k](src/core/Test/StringRegexTokenize1k/StringRegexTokenize1k.purs) | — |
| [foldable/traverse-effect-1000](src/core/Test/FoldableTraverseEffect1000/FoldableTraverseEffect1000.purs) | — |
| [foldable/foldMap-string-100](src/core/Test/FoldableFoldMapString100/FoldableFoldMapString100.purs) | — |
| [unfoldable/unfoldr-range-10000](src/core/Test/UnfoldableUnfoldrRange10000/UnfoldableUnfoldrRange10000.purs) | — |
| [exceptions/try-loop-100](src/core/Test/ExceptionsTryLoop100/ExceptionsTryLoop100.purs) | — |
| [exceptions/throw-catch-loop-100](src/core/Test/ExceptionsThrowCatchLoop100/ExceptionsThrowCatchLoop100.purs) | — |
| [int/fromString-loop-1000](src/core/Test/IntFromStringLoop1000/IntFromStringLoop1000.purs) | — |
| [number/math-chain-10000](src/core/Test/NumberMathChain10000/NumberMathChain10000.purs) | — |
| [record/merge-show-1000](src/core/Test/RecordMergeShow1000/RecordMergeShow1000.purs) | — |
| [map/ordered-ops-1000](src/core/Test/MapOrderedOps1000/MapOrderedOps1000.purs) | — |
| [ast/rewrite-10000](src/core/Test/AstRewrite10000/AstRewrite10000.purs) | — |
| [enum/enumFromTo-10000](src/core/Test/EnumFromTo10000/EnumFromTo10000.purs) | — |
| [functions/curried-5-loop-10000](src/core/Test/FunctionsCurried5Loop10000/FunctionsCurried5Loop10000.purs) | — |
| [functions/uncurried-fn5-loop-10000](src/core/Test/FunctionsUncurriedFn5Loop10000/FunctionsUncurriedFn5Loop10000.purs) | — |
| [number/fromString-loop-1000](src/core/Test/NumberFromStringLoop1000/NumberFromStringLoop1000.purs) | — |
| [number/show-loop-1000](src/core/Test/NumberShowLoop1000/NumberShowLoop1000.purs) | — |
| [foldable/find-last-10000](src/core/Test/FoldableFindLast10000/FoldableFindLast10000.purs) | — |
| [foldable/traverseWithIndex-10000](src/core/Test/FoldableTraverseWithIndex10000/FoldableTraverseWithIndex10000.purs) | — |
| [array/nub-1000](src/core/Test/ArrayNub1000/ArrayNub1000.purs) | — |
| [string/sort-100](src/core/Test/StringSort100/StringSort100.purs) | — |
| [string/fromCodePointArray-1k](src/core/Test/StringFromCodePointArray1k/StringFromCodePointArray1k.purs) | — |
| [lazy/chain-100](src/core/Test/LazyChain100/LazyChain100.purs) | — |
| [either/traverse-either-1000](src/core/Test/EitherTraverse1000/EitherTraverse1000.purs) | — |
| [tailrec/tailRecM-either-10000](src/core/Test/TailRecMEither10000/TailRecMEither10000.purs) | — |
| [tailrec/tailRecM-effect-10000](src/core/Test/TailRecMEffect10000/TailRecMEffect10000.purs) | — |
| [list/sort-groupby-2000](src/core/Test/ListSortGroupBy2000/ListSortGroupBy2000.purs) | — |
| [array/sortWith-records-2000](src/core/Test/ArraySortWithRecords2000/ArraySortWithRecords2000.purs) | — |
| [array/partition-span-5000](src/core/Test/ArrayPartitionSpan5000/ArrayPartitionSpan5000.purs) | — |
| [array/st-splice-sort-5000](src/core/Test/ArraySTSpliceSort5000/ArraySTSpliceSort5000.purs) | — |
| [typeclass/generic-eq-ord-show-2000](src/core/Test/TypeclassGeneric2000/TypeclassGeneric2000.purs) | — |
| [typeclass/polymorphic-dispatch-10000](src/core/Test/TypeclassPolyDispatch10000/TypeclassPolyDispatch10000.purs) | — |
| [record/builder-rowops-1000](src/core/Test/RecordBuilderRowOps1000/RecordBuilderRowOps1000.purs) | — |
| [int/bits-hash-10000](src/core/Test/IntBitsHash10000/IntBitsHash10000.purs) | — |
| [foldable/foldM-effect-5000](src/core/Test/FoldableFoldMEffect5000/FoldableFoldMEffect5000.purs) | — |
| [closures/compose-chain-5000](src/core/Test/ClosuresComposeChain5000/ClosuresComposeChain5000.purs) | — |
| [transformers/state-except-eval-1000](src/core/Test/TransformersStateExceptEval1000/TransformersStateExceptEval1000.purs) | — |
| [transformers/reader-state-effect-1000](src/core/Test/TransformersReaderStateEffect1000/TransformersReaderStateEffect1000.purs) | — |
| [transformers/writer-tell-1000](src/core/Test/TransformersWriterTell1000/TransformersWriterTell1000.purs) | — |
| [map/string-keys-1000](src/core/Test/MapStringKeys1000/MapStringKeys1000.purs) | — |
| [map/composite-key-1000](src/core/Test/MapCompositeKey1000/MapCompositeKey1000.purs) | — |
| [set/ops-1000](src/core/Test/SetOps1000/SetOps1000.purs) | — |
| [parser/combinator-expr-100](src/core/Test/ParserCombinatorExpr100/ParserCombinatorExpr100.purs) | — |
| [graph/bfs-topo-500](src/core/Test/GraphBfsTopo500/GraphBfsTopo500.purs) | — |
| [list/pipeline-10000](src/core/Test/ListPipeline10000/ListPipeline10000.purs) | — |
| [string/char-enum-fold-2000](src/core/Test/StringCharEnumFold2000/StringCharEnumFold2000.purs) | — |
| [string/regex-replace-fn-500](src/core/Test/StringRegexReplaceFn500/StringRegexReplaceFn500.purs) | — |
| [map/union-with-asymmetric-2000](src/core/Test/MapUnionWithAsymmetric2000/MapUnionWithAsymmetric2000.purs) | — |
| [ast/traverse-state-2000](src/core/Test/AstTraverseState2000/AstTraverseState2000.purs) | — |
| [list/sort-guard-struct-1000](src/core/Test/ListSortGuardStruct1000/ListSortGuardStruct1000.purs) | — |
| [perceus/rbtree-ck-2000](src/core/Test/PerceusRBTreeCk2000/PerceusRBTreeCk2000.purs) | — |
| [perceus/deriv-6](src/core/Test/PerceusDeriv6/PerceusDeriv6.purs) | — |
| [perceus/cfold-12](src/core/Test/PerceusCFold12/PerceusCFold12.purs) | — |
| [perceus/nqueens-9](src/core/Test/PerceusNQueens9/PerceusNQueens9.purs) | — |
| [perceus/quicksort-st-4000](src/core/Test/PerceusQuicksortST4000/PerceusQuicksortST4000.purs) | — |
| [vm/stack-machine-5000](src/core/Test/VmStackMachine5000/VmStackMachine5000.purs) | — |
| [vm/brainfuck-interp](src/core/Test/VmBrainfuckInterp/VmBrainfuckInterp.purs) | — |
| [dsl/expr-eval-500](src/core/Test/DslExprEval500/DslExprEval500.purs) | — |
| [dsl/regex-deriv-500](src/core/Test/DslRegexDeriv500/DslRegexDeriv500.purs) | — |
| [dsl/free-run-2000](src/core/Test/DslFreeRun2000/DslFreeRun2000.purs) | — |
| [dp/edit-distance-80](src/core/Test/DpEditDistance80/DpEditDistance80.purs) | — |
| [dp/matrix-chain-40](src/core/Test/DpMatrixChain40/DpMatrixChain40.purs) | — |
| [dp/wildcard-match-100](src/core/Test/DpWildcardMatch100/DpWildcardMatch100.purs) | — |
| [sim/game-of-life-32](src/core/Test/SimGameOfLife32/SimGameOfLife32.purs) | — |
| [game/sudoku-solver](src/core/Test/GameSudokuSolver/GameSudokuSolver.purs) | — |
| [graph/grid-dijkstra-24](src/core/Test/GraphGridDijkstra24/GraphGridDijkstra24.purs) | — |
| [graph/kruskal-uf-1000](src/core/Test/GraphKruskalUf1000/GraphKruskalUf1000.purs) | — |
| [graph/huffman-tree-1000](src/core/Test/GraphHuffmanTree1000/GraphHuffmanTree1000.purs) | — |
| [graph/word-ladder-bfs](src/core/Test/GraphWordLadderBfs/GraphWordLadderBfs.purs) | — |
| [geom/rect-sweep-500](src/core/Test/GeomRectSweep500/GeomRectSweep500.purs) | — |
| [cache/lru-2000](src/core/Test/CacheLru2000/CacheLru2000.purs) | — |
| [cache/lfu-2000](src/core/Test/CacheLfu2000/CacheLfu2000.purs) | — |
| [trie/prefix-scores-1000](src/core/Test/TriePrefixScores1000/TriePrefixScores1000.purs) | — |
| [bits/bloom-filter-5000](src/core/Test/BitsBloomFilter5000/BitsBloomFilter5000.purs) | — |
| [algo/sliding-window-5000](src/core/Test/AlgoSlidingWindow5000/AlgoSlidingWindow5000.purs) | — |
| [num/dot-product-5000](src/core/Test/NumDotProduct5000/NumDotProduct5000.purs) | — |
| [num/n-body-50](src/core/Test/NumNBody50/NumNBody50.purs) | — |
| [num/kmeans-200](src/core/Test/NumKMeans200/NumKMeans200.purs) | — |
| [num/image-blur-32](src/core/Test/NumImageBlur32/NumImageBlur32.purs) | — |
| [num/matmul-24](src/core/Test/NumMatMul24/NumMatMul24.purs) | — |
| [text/json-printer-500](src/core/Test/TextJsonPrinter500/TextJsonPrinter500.purs) | — |
| [text/json-diff-200](src/core/Test/TextJsonDiff200/TextJsonDiff200.purs) | — |
| [text/csv-report-500](src/core/Test/TextCsvReport500/TextCsvReport500.purs) | — |
| [text/markdown-render-200](src/core/Test/TextMarkdownRender200/TextMarkdownRender200.purs) | — |
| [text/lz77-rle-1000](src/core/Test/TextLz77Rle1000/TextLz77Rle1000.purs) | — |
| [app/inventory-reducer-2000](src/core/Test/AppInventoryReducer2000/AppInventoryReducer2000.purs) | — |
| [app/order-book-1000](src/core/Test/AppOrderBook1000/AppOrderBook1000.purs) | — |
| [app/bank-ledger-2000](src/core/Test/AppBankLedger2000/AppBankLedger2000.purs) | — |
| [app/sales-join-1000](src/core/Test/AppSalesJoin1000/AppSalesJoin1000.purs) | — |
| [app/spreadsheet-eval-200](src/core/Test/AppSpreadsheetEval200/AppSpreadsheetEval200.purs) | — |
| [optics/profunctor-lens-2000](src/core/Test/OpticsProfunctor2000/OpticsProfunctor2000.purs) | — |
| [mtl/tagless-appm-2000](src/core/Test/MtlTaglessAppM2000/MtlTaglessAppM2000.purs) | — |
| [rowtolist/record-codec-2000](src/core/Test/RowToListCodec2000/RowToListCodec2000.purs) | — |
| [variant/open-dispatch-2000](src/core/Test/VariantDispatch2000/VariantDispatch2000.purs) | — |
| [fold/existential-stream-2000](src/core/Test/FoldStream2000/FoldStream2000.purs) | — |
| [array/record-pipeline](src/core/Test/ArrayRecordPipeline/ArrayRecordPipeline.purs) | — |
| [crypto/sha3-256](src/core/Test/CryptoSha3256/CryptoSha3256.purs) | — |
| **Total** | <strong>54.46 ms</strong> (n=14/153) |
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

</details>

#### Haskell

![Haskell vs C and purs JS across 14 tests (lower is better)](docs/assets/charts/core-haskell.svg?v=a1f8a8a6)

![Haskell vs C and purs JS across 14 tests — ratio vs C (lower is better)](docs/assets/charts/core-haskell-ratio-c.svg?v=d65a1d9f)

![Haskell vs C and purs JS across 14 tests — ratio vs JS (lower is better)](docs/assets/charts/core-haskell-ratio-js.svg?v=0c2ec81e)

<details>
<summary>Detailed results</summary>

Haskell Benchmark       | Hand-written Haskell<br>↓<br>GHC -O2 |
----------------------- | ------------------------ |
| [AST Evaluation](src/core/Test/AstTree/AstTree.purs) | 0.056 μs |
| ↳ /C | 0.58x |
| ↳ /JS | 0.22x |
| [Fibonacci](src/core/Test/Fib/Fib.purs) | 0.19 μs |
| ↳ /C | 2.49x |
| ↳ /JS | 0.64x |
| [List Processing](src/core/Test/ListOps/ListOps.purs) | 3.58 μs |
| ↳ /C | 3070.22x |
| ↳ /JS | 0.41x |
| [Tail Call Optimization](src/core/Test/TCO/TCO.purs) | 62.84 μs |
| ↳ /C | 1.94x |
| ↳ /JS | 0.34x |
| [Deep Record Updates](src/core/Test/Records/Records.purs) | 7.68 μs |
| ↳ /C | 2.37x |
| ↳ /JS | 0.10x |
| [Ackermann](src/core/Test/Ackermann/Ackermann.purs) | 6.75 μs |
| ↳ /C | 0.41x |
| ↳ /JS | 0.10x |
| [Church Numerals](src/core/Test/Church/Church.purs) | 143.90 μs |
| ↳ /C | 127392.45x |
| ↳ /JS | 0.11x |
| [Prime Sieve](src/core/Test/Primes/Primes.purs) | 21.58 μs |
| ↳ /C | 292.32x |
| ↳ /JS | 0.37x |
| [Red-Black Tree](src/core/Test/RBTree/RBTree.purs) | 11559.00 μs |
| ↳ /C | 3.19x |
| ↳ /JS | 0.14x |
| [Polymorphism](src/core/Test/Polymorphism/Polymorphism.purs) | 4883.00 μs |
| ↳ /C | 4220667.53x |
| ↳ /JS | 0.41x |
| [State Monad](src/core/Test/StateMonad/StateMonad.purs) | 0.016 μs |
| ↳ /C | 13.77x |
| ↳ /JS | 0.00033x |
| [Lazy Evaluation](src/core/Test/LazyEvaluation/LazyEvaluation.purs) | 0.46 μs |
| ↳ /C | 401.80x |
| ↳ /JS | 0.000032x |
| [Array Processing](src/core/Test/ArrayOps/ArrayOps.purs) | 4.33 μs |
| ↳ /C | 3125.62x |
| ↳ /JS | 0.61x |
| [RowToList](src/core/Test/RowToList/RowToList.purs) | 0.0041 μs |
| ↳ /C | 3.52x |
| ↳ /JS | 0.11x |
| [array/map-10000](src/core/Test/ArrayMap10000/ArrayMap10000.purs) | — |
| [array/filter-10000](src/core/Test/ArrayFilter10000/ArrayFilter10000.purs) | — |
| [array/foldl-sum-10000](src/core/Test/ArrayFoldlSum10000/ArrayFoldlSum10000.purs) | — |
| [array/sort-descending-10000](src/core/Test/ArraySortDescending10000/ArraySortDescending10000.purs) | — |
| [array/eq-neq-last-10000](src/core/Test/ArrayEqNeqLast10000/ArrayEqNeqLast10000.purs) | — |
| [array/append-1000](src/core/Test/ArrayAppend1000/ArrayAppend1000.purs) | — |
| [foldable/traverse-maybe-1000](src/core/Test/TraverseMaybe1000/TraverseMaybe1000.purs) | — |
| [foldable/traverse-maybe-fail-first-1000](src/core/Test/TraverseMaybeFailFirst1000/TraverseMaybeFailFirst1000.purs) | — |
| [foldable/traverse-maybe-fail-last-1000](src/core/Test/TraverseMaybeFailLast1000/TraverseMaybeFailLast1000.purs) | — |
| [string/cu-length-unicode-1000](src/core/Test/StringCodeUnitsLengthUnicode1000/StringCodeUnitsLengthUnicode1000.purs) | — |
| [string/cp-length-unicode-1000](src/core/Test/StringCodePointsLengthUnicode1000/StringCodePointsLengthUnicode1000.purs) | — |
| [string/indexOf-hit-10000](src/core/Test/StringIndexOfHit10000/StringIndexOfHit10000.purs) | — |
| [string/indexOf-miss-10000](src/core/Test/StringIndexOfMiss10000/StringIndexOfMiss10000.purs) | — |
| [string/cp-take-unicode-1500](src/core/Test/StringTakeCodePointsUnicode1500/StringTakeCodePointsUnicode1500.purs) | — |
| [string/split-1000](src/core/Test/StringSplit1000/StringSplit1000.purs) | — |
| [string/concat-1000](src/core/Test/StringConcat1000/StringConcat1000.purs) | — |
| [record/set-small-1000](src/core/Test/RecordSetSmall1000/RecordSetSmall1000.purs) | — |
| [record/set-medium-1000](src/core/Test/RecordSetMedium1000/RecordSetMedium1000.purs) | — |
| [record/set-large-1000](src/core/Test/RecordSetLarge1000/RecordSetLarge1000.purs) | — |
| [st/ref-write-10000](src/core/Test/STRefWrite10000/STRefWrite10000.purs) | — |
| [st/ref-modify-10000](src/core/Test/STRefModify10000/STRefModify10000.purs) | — |
| [effect/ref-write-10000](src/core/Test/EffectRefWrite10000/EffectRefWrite10000.purs) | — |
| [effect/ref-modify-10000](src/core/Test/EffectRefModify10000/EffectRefModify10000.purs) | — |
| [Array Indexing](src/core/Test/ArrayIndexing/ArrayIndexing.purs) | — |
| [JSON to Typed AST](src/core/Test/JsonTypedAst/JsonTypedAst.purs) | — |
| [JSON Decoding](src/core/Test/JsonDecoding/JsonDecoding.purs) | — |
| [pure/pattern-match-10000](src/core/Test/PurePatternMatch10000/PurePatternMatch10000.purs) | — |
| [pure/mutual-rec-1000](src/core/Test/PureMutualRec1000/PureMutualRec1000.purs) | — |
| [pure/ackermann-cps-3-3](src/core/Test/PureAckermannCps33/PureAckermannCps33.purs) | — |
| [pure/list-cons-100000](src/core/Test/PureListCons100000/PureListCons100000.purs) | — |
| [array/mapMaybe-10000](src/core/Test/ArrayMapMaybe10000/ArrayMapMaybe10000.purs) | — |
| [array/concat-100x100](src/core/Test/ArrayConcat100x100/ArrayConcat100x100.purs) | — |
| [array/zip-unzip-10000](src/core/Test/ArrayZipUnzip10000/ArrayZipUnzip10000.purs) | — |
| [array/st-push-10000](src/core/Test/ArraySTPush10000/ArraySTPush10000.purs) | — |
| [st/array-peek-poke-10000](src/core/Test/STArrayPeekPoke10000/STArrayPeekPoke10000.purs) | — |
| [foreign-object/fromFoldable-1000](src/core/Test/ForeignObjectFromFoldable1000/ForeignObjectFromFoldable1000.purs) | — |
| [foreign-object/lookup-loop-1000](src/core/Test/ForeignObjectLookupLoop1000/ForeignObjectLookupLoop1000.purs) | — |
| [foreign-object/union-1000](src/core/Test/ForeignObjectUnion1000/ForeignObjectUnion1000.purs) | — |
| [foreign-object/map-filter-1000](src/core/Test/ForeignObjectMapFilter1000/ForeignObjectMapFilter1000.purs) | — |
| [string/uncons-countPrefix-1k](src/core/Test/StringUnconsCountPrefix1k/StringUnconsCountPrefix1k.purs) | — |
| [string/replace-all-1k](src/core/Test/StringReplaceAll1k/StringReplaceAll1k.purs) | — |
| [string/toLower-1k](src/core/Test/StringToLower1k/StringToLower1k.purs) | — |
| [string/show-escapes-1k](src/core/Test/StringShowEscapes1k/StringShowEscapes1k.purs) | — |
| [string/regex-tokenize-1k](src/core/Test/StringRegexTokenize1k/StringRegexTokenize1k.purs) | — |
| [foldable/traverse-effect-1000](src/core/Test/FoldableTraverseEffect1000/FoldableTraverseEffect1000.purs) | — |
| [foldable/foldMap-string-100](src/core/Test/FoldableFoldMapString100/FoldableFoldMapString100.purs) | — |
| [unfoldable/unfoldr-range-10000](src/core/Test/UnfoldableUnfoldrRange10000/UnfoldableUnfoldrRange10000.purs) | — |
| [exceptions/try-loop-100](src/core/Test/ExceptionsTryLoop100/ExceptionsTryLoop100.purs) | — |
| [exceptions/throw-catch-loop-100](src/core/Test/ExceptionsThrowCatchLoop100/ExceptionsThrowCatchLoop100.purs) | — |
| [int/fromString-loop-1000](src/core/Test/IntFromStringLoop1000/IntFromStringLoop1000.purs) | — |
| [number/math-chain-10000](src/core/Test/NumberMathChain10000/NumberMathChain10000.purs) | — |
| [record/merge-show-1000](src/core/Test/RecordMergeShow1000/RecordMergeShow1000.purs) | — |
| [map/ordered-ops-1000](src/core/Test/MapOrderedOps1000/MapOrderedOps1000.purs) | — |
| [ast/rewrite-10000](src/core/Test/AstRewrite10000/AstRewrite10000.purs) | — |
| [enum/enumFromTo-10000](src/core/Test/EnumFromTo10000/EnumFromTo10000.purs) | — |
| [functions/curried-5-loop-10000](src/core/Test/FunctionsCurried5Loop10000/FunctionsCurried5Loop10000.purs) | — |
| [functions/uncurried-fn5-loop-10000](src/core/Test/FunctionsUncurriedFn5Loop10000/FunctionsUncurriedFn5Loop10000.purs) | — |
| [number/fromString-loop-1000](src/core/Test/NumberFromStringLoop1000/NumberFromStringLoop1000.purs) | — |
| [number/show-loop-1000](src/core/Test/NumberShowLoop1000/NumberShowLoop1000.purs) | — |
| [foldable/find-last-10000](src/core/Test/FoldableFindLast10000/FoldableFindLast10000.purs) | — |
| [foldable/traverseWithIndex-10000](src/core/Test/FoldableTraverseWithIndex10000/FoldableTraverseWithIndex10000.purs) | — |
| [array/nub-1000](src/core/Test/ArrayNub1000/ArrayNub1000.purs) | — |
| [string/sort-100](src/core/Test/StringSort100/StringSort100.purs) | — |
| [string/fromCodePointArray-1k](src/core/Test/StringFromCodePointArray1k/StringFromCodePointArray1k.purs) | — |
| [lazy/chain-100](src/core/Test/LazyChain100/LazyChain100.purs) | — |
| [either/traverse-either-1000](src/core/Test/EitherTraverse1000/EitherTraverse1000.purs) | — |
| [tailrec/tailRecM-either-10000](src/core/Test/TailRecMEither10000/TailRecMEither10000.purs) | — |
| [tailrec/tailRecM-effect-10000](src/core/Test/TailRecMEffect10000/TailRecMEffect10000.purs) | — |
| [list/sort-groupby-2000](src/core/Test/ListSortGroupBy2000/ListSortGroupBy2000.purs) | — |
| [array/sortWith-records-2000](src/core/Test/ArraySortWithRecords2000/ArraySortWithRecords2000.purs) | — |
| [array/partition-span-5000](src/core/Test/ArrayPartitionSpan5000/ArrayPartitionSpan5000.purs) | — |
| [array/st-splice-sort-5000](src/core/Test/ArraySTSpliceSort5000/ArraySTSpliceSort5000.purs) | — |
| [typeclass/generic-eq-ord-show-2000](src/core/Test/TypeclassGeneric2000/TypeclassGeneric2000.purs) | — |
| [typeclass/polymorphic-dispatch-10000](src/core/Test/TypeclassPolyDispatch10000/TypeclassPolyDispatch10000.purs) | — |
| [record/builder-rowops-1000](src/core/Test/RecordBuilderRowOps1000/RecordBuilderRowOps1000.purs) | — |
| [int/bits-hash-10000](src/core/Test/IntBitsHash10000/IntBitsHash10000.purs) | — |
| [foldable/foldM-effect-5000](src/core/Test/FoldableFoldMEffect5000/FoldableFoldMEffect5000.purs) | — |
| [closures/compose-chain-5000](src/core/Test/ClosuresComposeChain5000/ClosuresComposeChain5000.purs) | — |
| [transformers/state-except-eval-1000](src/core/Test/TransformersStateExceptEval1000/TransformersStateExceptEval1000.purs) | — |
| [transformers/reader-state-effect-1000](src/core/Test/TransformersReaderStateEffect1000/TransformersReaderStateEffect1000.purs) | — |
| [transformers/writer-tell-1000](src/core/Test/TransformersWriterTell1000/TransformersWriterTell1000.purs) | — |
| [map/string-keys-1000](src/core/Test/MapStringKeys1000/MapStringKeys1000.purs) | — |
| [map/composite-key-1000](src/core/Test/MapCompositeKey1000/MapCompositeKey1000.purs) | — |
| [set/ops-1000](src/core/Test/SetOps1000/SetOps1000.purs) | — |
| [parser/combinator-expr-100](src/core/Test/ParserCombinatorExpr100/ParserCombinatorExpr100.purs) | — |
| [graph/bfs-topo-500](src/core/Test/GraphBfsTopo500/GraphBfsTopo500.purs) | — |
| [list/pipeline-10000](src/core/Test/ListPipeline10000/ListPipeline10000.purs) | — |
| [string/char-enum-fold-2000](src/core/Test/StringCharEnumFold2000/StringCharEnumFold2000.purs) | — |
| [string/regex-replace-fn-500](src/core/Test/StringRegexReplaceFn500/StringRegexReplaceFn500.purs) | — |
| [map/union-with-asymmetric-2000](src/core/Test/MapUnionWithAsymmetric2000/MapUnionWithAsymmetric2000.purs) | — |
| [ast/traverse-state-2000](src/core/Test/AstTraverseState2000/AstTraverseState2000.purs) | — |
| [list/sort-guard-struct-1000](src/core/Test/ListSortGuardStruct1000/ListSortGuardStruct1000.purs) | — |
| [perceus/rbtree-ck-2000](src/core/Test/PerceusRBTreeCk2000/PerceusRBTreeCk2000.purs) | — |
| [perceus/deriv-6](src/core/Test/PerceusDeriv6/PerceusDeriv6.purs) | — |
| [perceus/cfold-12](src/core/Test/PerceusCFold12/PerceusCFold12.purs) | — |
| [perceus/nqueens-9](src/core/Test/PerceusNQueens9/PerceusNQueens9.purs) | — |
| [perceus/quicksort-st-4000](src/core/Test/PerceusQuicksortST4000/PerceusQuicksortST4000.purs) | — |
| [vm/stack-machine-5000](src/core/Test/VmStackMachine5000/VmStackMachine5000.purs) | — |
| [vm/brainfuck-interp](src/core/Test/VmBrainfuckInterp/VmBrainfuckInterp.purs) | — |
| [dsl/expr-eval-500](src/core/Test/DslExprEval500/DslExprEval500.purs) | — |
| [dsl/regex-deriv-500](src/core/Test/DslRegexDeriv500/DslRegexDeriv500.purs) | — |
| [dsl/free-run-2000](src/core/Test/DslFreeRun2000/DslFreeRun2000.purs) | — |
| [dp/edit-distance-80](src/core/Test/DpEditDistance80/DpEditDistance80.purs) | — |
| [dp/matrix-chain-40](src/core/Test/DpMatrixChain40/DpMatrixChain40.purs) | — |
| [dp/wildcard-match-100](src/core/Test/DpWildcardMatch100/DpWildcardMatch100.purs) | — |
| [sim/game-of-life-32](src/core/Test/SimGameOfLife32/SimGameOfLife32.purs) | — |
| [game/sudoku-solver](src/core/Test/GameSudokuSolver/GameSudokuSolver.purs) | — |
| [graph/grid-dijkstra-24](src/core/Test/GraphGridDijkstra24/GraphGridDijkstra24.purs) | — |
| [graph/kruskal-uf-1000](src/core/Test/GraphKruskalUf1000/GraphKruskalUf1000.purs) | — |
| [graph/huffman-tree-1000](src/core/Test/GraphHuffmanTree1000/GraphHuffmanTree1000.purs) | — |
| [graph/word-ladder-bfs](src/core/Test/GraphWordLadderBfs/GraphWordLadderBfs.purs) | — |
| [geom/rect-sweep-500](src/core/Test/GeomRectSweep500/GeomRectSweep500.purs) | — |
| [cache/lru-2000](src/core/Test/CacheLru2000/CacheLru2000.purs) | — |
| [cache/lfu-2000](src/core/Test/CacheLfu2000/CacheLfu2000.purs) | — |
| [trie/prefix-scores-1000](src/core/Test/TriePrefixScores1000/TriePrefixScores1000.purs) | — |
| [bits/bloom-filter-5000](src/core/Test/BitsBloomFilter5000/BitsBloomFilter5000.purs) | — |
| [algo/sliding-window-5000](src/core/Test/AlgoSlidingWindow5000/AlgoSlidingWindow5000.purs) | — |
| [num/dot-product-5000](src/core/Test/NumDotProduct5000/NumDotProduct5000.purs) | — |
| [num/n-body-50](src/core/Test/NumNBody50/NumNBody50.purs) | — |
| [num/kmeans-200](src/core/Test/NumKMeans200/NumKMeans200.purs) | — |
| [num/image-blur-32](src/core/Test/NumImageBlur32/NumImageBlur32.purs) | — |
| [num/matmul-24](src/core/Test/NumMatMul24/NumMatMul24.purs) | — |
| [text/json-printer-500](src/core/Test/TextJsonPrinter500/TextJsonPrinter500.purs) | — |
| [text/json-diff-200](src/core/Test/TextJsonDiff200/TextJsonDiff200.purs) | — |
| [text/csv-report-500](src/core/Test/TextCsvReport500/TextCsvReport500.purs) | — |
| [text/markdown-render-200](src/core/Test/TextMarkdownRender200/TextMarkdownRender200.purs) | — |
| [text/lz77-rle-1000](src/core/Test/TextLz77Rle1000/TextLz77Rle1000.purs) | — |
| [app/inventory-reducer-2000](src/core/Test/AppInventoryReducer2000/AppInventoryReducer2000.purs) | — |
| [app/order-book-1000](src/core/Test/AppOrderBook1000/AppOrderBook1000.purs) | — |
| [app/bank-ledger-2000](src/core/Test/AppBankLedger2000/AppBankLedger2000.purs) | — |
| [app/sales-join-1000](src/core/Test/AppSalesJoin1000/AppSalesJoin1000.purs) | — |
| [app/spreadsheet-eval-200](src/core/Test/AppSpreadsheetEval200/AppSpreadsheetEval200.purs) | — |
| [optics/profunctor-lens-2000](src/core/Test/OpticsProfunctor2000/OpticsProfunctor2000.purs) | — |
| [mtl/tagless-appm-2000](src/core/Test/MtlTaglessAppM2000/MtlTaglessAppM2000.purs) | — |
| [rowtolist/record-codec-2000](src/core/Test/RowToListCodec2000/RowToListCodec2000.purs) | — |
| [variant/open-dispatch-2000](src/core/Test/VariantDispatch2000/VariantDispatch2000.purs) | — |
| [fold/existential-stream-2000](src/core/Test/FoldStream2000/FoldStream2000.purs) | — |
| [array/record-pipeline](src/core/Test/ArrayRecordPipeline/ArrayRecordPipeline.purs) | — |
| [crypto/sha3-256](src/core/Test/CryptoSha3256/CryptoSha3256.purs) | — |
| **Total** | <strong>16.69 ms</strong> (n=14/153) |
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

</details>

#### OCaml

![OCaml vs C and purs JS across 14 tests (lower is better)](docs/assets/charts/core-ocaml.svg?v=6fdb211e)

![OCaml vs C and purs JS across 14 tests — ratio vs C (lower is better)](docs/assets/charts/core-ocaml-ratio-c.svg?v=5870553a)

![OCaml vs C and purs JS across 14 tests — ratio vs JS (lower is better)](docs/assets/charts/core-ocaml-ratio-js.svg?v=98ba0e65)

<details>
<summary>Detailed results</summary>

OCaml Benchmark         | Hand-written OCaml<br>↓<br>ocamlopt -O3 |
----------------------- | --------------------------- |
| [AST Evaluation](src/core/Test/AstTree/AstTree.purs) | 0.049 μs |
| ↳ /C | 0.51x |
| ↳ /JS | 0.19x |
| [Fibonacci](src/core/Test/Fib/Fib.purs) | 0.12 μs |
| ↳ /C | 1.59x |
| ↳ /JS | 0.41x |
| [List Processing](src/core/Test/ListOps/ListOps.purs) | 1.98 μs |
| ↳ /C | 1695.53x |
| ↳ /JS | 0.23x |
| [Tail Call Optimization](src/core/Test/TCO/TCO.purs) | 49.82 μs |
| ↳ /C | 1.54x |
| ↳ /JS | 0.27x |
| [Deep Record Updates](src/core/Test/Records/Records.purs) | 15.85 μs |
| ↳ /C | 4.90x |
| ↳ /JS | 0.21x |
| [Ackermann](src/core/Test/Ackermann/Ackermann.purs) | 16.05 μs |
| ↳ /C | 0.98x |
| ↳ /JS | 0.24x |
| [Church Numerals](src/core/Test/Church/Church.purs) | 140.38 μs |
| ↳ /C | 124273.17x |
| ↳ /JS | 0.11x |
| [Prime Sieve](src/core/Test/Primes/Primes.purs) | 17.94 μs |
| ↳ /C | 242.96x |
| ↳ /JS | 0.31x |
| [Red-Black Tree](src/core/Test/RBTree/RBTree.purs) | 10787.00 μs |
| ↳ /C | 2.98x |
| ↳ /JS | 0.13x |
| [Polymorphism](src/core/Test/Polymorphism/Polymorphism.purs) | 12448.00 μs |
| ↳ /C | 10759547.28x |
| ↳ /JS | 1.05x |
| [State Monad](src/core/Test/StateMonad/StateMonad.purs) | 10.03 μs |
| ↳ /C | 8835.26x |
| ↳ /JS | 0.21x |
| [Lazy Evaluation](src/core/Test/LazyEvaluation/LazyEvaluation.purs) | 5690.00 μs |
| ↳ /C | 5012725.63x |
| ↳ /JS | 0.40x |
| [Array Processing](src/core/Test/ArrayOps/ArrayOps.purs) | 5.89 μs |
| ↳ /C | 4257.20x |
| ↳ /JS | 0.83x |
| [RowToList](src/core/Test/RowToList/RowToList.purs) | 0.0047 μs |
| ↳ /C | 4.05x |
| ↳ /JS | 0.13x |
| [array/map-10000](src/core/Test/ArrayMap10000/ArrayMap10000.purs) | — |
| [array/filter-10000](src/core/Test/ArrayFilter10000/ArrayFilter10000.purs) | — |
| [array/foldl-sum-10000](src/core/Test/ArrayFoldlSum10000/ArrayFoldlSum10000.purs) | — |
| [array/sort-descending-10000](src/core/Test/ArraySortDescending10000/ArraySortDescending10000.purs) | — |
| [array/eq-neq-last-10000](src/core/Test/ArrayEqNeqLast10000/ArrayEqNeqLast10000.purs) | — |
| [array/append-1000](src/core/Test/ArrayAppend1000/ArrayAppend1000.purs) | — |
| [foldable/traverse-maybe-1000](src/core/Test/TraverseMaybe1000/TraverseMaybe1000.purs) | — |
| [foldable/traverse-maybe-fail-first-1000](src/core/Test/TraverseMaybeFailFirst1000/TraverseMaybeFailFirst1000.purs) | — |
| [foldable/traverse-maybe-fail-last-1000](src/core/Test/TraverseMaybeFailLast1000/TraverseMaybeFailLast1000.purs) | — |
| [string/cu-length-unicode-1000](src/core/Test/StringCodeUnitsLengthUnicode1000/StringCodeUnitsLengthUnicode1000.purs) | — |
| [string/cp-length-unicode-1000](src/core/Test/StringCodePointsLengthUnicode1000/StringCodePointsLengthUnicode1000.purs) | — |
| [string/indexOf-hit-10000](src/core/Test/StringIndexOfHit10000/StringIndexOfHit10000.purs) | — |
| [string/indexOf-miss-10000](src/core/Test/StringIndexOfMiss10000/StringIndexOfMiss10000.purs) | — |
| [string/cp-take-unicode-1500](src/core/Test/StringTakeCodePointsUnicode1500/StringTakeCodePointsUnicode1500.purs) | — |
| [string/split-1000](src/core/Test/StringSplit1000/StringSplit1000.purs) | — |
| [string/concat-1000](src/core/Test/StringConcat1000/StringConcat1000.purs) | — |
| [record/set-small-1000](src/core/Test/RecordSetSmall1000/RecordSetSmall1000.purs) | — |
| [record/set-medium-1000](src/core/Test/RecordSetMedium1000/RecordSetMedium1000.purs) | — |
| [record/set-large-1000](src/core/Test/RecordSetLarge1000/RecordSetLarge1000.purs) | — |
| [st/ref-write-10000](src/core/Test/STRefWrite10000/STRefWrite10000.purs) | — |
| [st/ref-modify-10000](src/core/Test/STRefModify10000/STRefModify10000.purs) | — |
| [effect/ref-write-10000](src/core/Test/EffectRefWrite10000/EffectRefWrite10000.purs) | — |
| [effect/ref-modify-10000](src/core/Test/EffectRefModify10000/EffectRefModify10000.purs) | — |
| [Array Indexing](src/core/Test/ArrayIndexing/ArrayIndexing.purs) | — |
| [JSON to Typed AST](src/core/Test/JsonTypedAst/JsonTypedAst.purs) | — |
| [JSON Decoding](src/core/Test/JsonDecoding/JsonDecoding.purs) | — |
| [pure/pattern-match-10000](src/core/Test/PurePatternMatch10000/PurePatternMatch10000.purs) | — |
| [pure/mutual-rec-1000](src/core/Test/PureMutualRec1000/PureMutualRec1000.purs) | — |
| [pure/ackermann-cps-3-3](src/core/Test/PureAckermannCps33/PureAckermannCps33.purs) | — |
| [pure/list-cons-100000](src/core/Test/PureListCons100000/PureListCons100000.purs) | — |
| [array/mapMaybe-10000](src/core/Test/ArrayMapMaybe10000/ArrayMapMaybe10000.purs) | — |
| [array/concat-100x100](src/core/Test/ArrayConcat100x100/ArrayConcat100x100.purs) | — |
| [array/zip-unzip-10000](src/core/Test/ArrayZipUnzip10000/ArrayZipUnzip10000.purs) | — |
| [array/st-push-10000](src/core/Test/ArraySTPush10000/ArraySTPush10000.purs) | — |
| [st/array-peek-poke-10000](src/core/Test/STArrayPeekPoke10000/STArrayPeekPoke10000.purs) | — |
| [foreign-object/fromFoldable-1000](src/core/Test/ForeignObjectFromFoldable1000/ForeignObjectFromFoldable1000.purs) | — |
| [foreign-object/lookup-loop-1000](src/core/Test/ForeignObjectLookupLoop1000/ForeignObjectLookupLoop1000.purs) | — |
| [foreign-object/union-1000](src/core/Test/ForeignObjectUnion1000/ForeignObjectUnion1000.purs) | — |
| [foreign-object/map-filter-1000](src/core/Test/ForeignObjectMapFilter1000/ForeignObjectMapFilter1000.purs) | — |
| [string/uncons-countPrefix-1k](src/core/Test/StringUnconsCountPrefix1k/StringUnconsCountPrefix1k.purs) | — |
| [string/replace-all-1k](src/core/Test/StringReplaceAll1k/StringReplaceAll1k.purs) | — |
| [string/toLower-1k](src/core/Test/StringToLower1k/StringToLower1k.purs) | — |
| [string/show-escapes-1k](src/core/Test/StringShowEscapes1k/StringShowEscapes1k.purs) | — |
| [string/regex-tokenize-1k](src/core/Test/StringRegexTokenize1k/StringRegexTokenize1k.purs) | — |
| [foldable/traverse-effect-1000](src/core/Test/FoldableTraverseEffect1000/FoldableTraverseEffect1000.purs) | — |
| [foldable/foldMap-string-100](src/core/Test/FoldableFoldMapString100/FoldableFoldMapString100.purs) | — |
| [unfoldable/unfoldr-range-10000](src/core/Test/UnfoldableUnfoldrRange10000/UnfoldableUnfoldrRange10000.purs) | — |
| [exceptions/try-loop-100](src/core/Test/ExceptionsTryLoop100/ExceptionsTryLoop100.purs) | — |
| [exceptions/throw-catch-loop-100](src/core/Test/ExceptionsThrowCatchLoop100/ExceptionsThrowCatchLoop100.purs) | — |
| [int/fromString-loop-1000](src/core/Test/IntFromStringLoop1000/IntFromStringLoop1000.purs) | — |
| [number/math-chain-10000](src/core/Test/NumberMathChain10000/NumberMathChain10000.purs) | — |
| [record/merge-show-1000](src/core/Test/RecordMergeShow1000/RecordMergeShow1000.purs) | — |
| [map/ordered-ops-1000](src/core/Test/MapOrderedOps1000/MapOrderedOps1000.purs) | — |
| [ast/rewrite-10000](src/core/Test/AstRewrite10000/AstRewrite10000.purs) | — |
| [enum/enumFromTo-10000](src/core/Test/EnumFromTo10000/EnumFromTo10000.purs) | — |
| [functions/curried-5-loop-10000](src/core/Test/FunctionsCurried5Loop10000/FunctionsCurried5Loop10000.purs) | — |
| [functions/uncurried-fn5-loop-10000](src/core/Test/FunctionsUncurriedFn5Loop10000/FunctionsUncurriedFn5Loop10000.purs) | — |
| [number/fromString-loop-1000](src/core/Test/NumberFromStringLoop1000/NumberFromStringLoop1000.purs) | — |
| [number/show-loop-1000](src/core/Test/NumberShowLoop1000/NumberShowLoop1000.purs) | — |
| [foldable/find-last-10000](src/core/Test/FoldableFindLast10000/FoldableFindLast10000.purs) | — |
| [foldable/traverseWithIndex-10000](src/core/Test/FoldableTraverseWithIndex10000/FoldableTraverseWithIndex10000.purs) | — |
| [array/nub-1000](src/core/Test/ArrayNub1000/ArrayNub1000.purs) | — |
| [string/sort-100](src/core/Test/StringSort100/StringSort100.purs) | — |
| [string/fromCodePointArray-1k](src/core/Test/StringFromCodePointArray1k/StringFromCodePointArray1k.purs) | — |
| [lazy/chain-100](src/core/Test/LazyChain100/LazyChain100.purs) | — |
| [either/traverse-either-1000](src/core/Test/EitherTraverse1000/EitherTraverse1000.purs) | — |
| [tailrec/tailRecM-either-10000](src/core/Test/TailRecMEither10000/TailRecMEither10000.purs) | — |
| [tailrec/tailRecM-effect-10000](src/core/Test/TailRecMEffect10000/TailRecMEffect10000.purs) | — |
| [list/sort-groupby-2000](src/core/Test/ListSortGroupBy2000/ListSortGroupBy2000.purs) | — |
| [array/sortWith-records-2000](src/core/Test/ArraySortWithRecords2000/ArraySortWithRecords2000.purs) | — |
| [array/partition-span-5000](src/core/Test/ArrayPartitionSpan5000/ArrayPartitionSpan5000.purs) | — |
| [array/st-splice-sort-5000](src/core/Test/ArraySTSpliceSort5000/ArraySTSpliceSort5000.purs) | — |
| [typeclass/generic-eq-ord-show-2000](src/core/Test/TypeclassGeneric2000/TypeclassGeneric2000.purs) | — |
| [typeclass/polymorphic-dispatch-10000](src/core/Test/TypeclassPolyDispatch10000/TypeclassPolyDispatch10000.purs) | — |
| [record/builder-rowops-1000](src/core/Test/RecordBuilderRowOps1000/RecordBuilderRowOps1000.purs) | — |
| [int/bits-hash-10000](src/core/Test/IntBitsHash10000/IntBitsHash10000.purs) | — |
| [foldable/foldM-effect-5000](src/core/Test/FoldableFoldMEffect5000/FoldableFoldMEffect5000.purs) | — |
| [closures/compose-chain-5000](src/core/Test/ClosuresComposeChain5000/ClosuresComposeChain5000.purs) | — |
| [transformers/state-except-eval-1000](src/core/Test/TransformersStateExceptEval1000/TransformersStateExceptEval1000.purs) | — |
| [transformers/reader-state-effect-1000](src/core/Test/TransformersReaderStateEffect1000/TransformersReaderStateEffect1000.purs) | — |
| [transformers/writer-tell-1000](src/core/Test/TransformersWriterTell1000/TransformersWriterTell1000.purs) | — |
| [map/string-keys-1000](src/core/Test/MapStringKeys1000/MapStringKeys1000.purs) | — |
| [map/composite-key-1000](src/core/Test/MapCompositeKey1000/MapCompositeKey1000.purs) | — |
| [set/ops-1000](src/core/Test/SetOps1000/SetOps1000.purs) | — |
| [parser/combinator-expr-100](src/core/Test/ParserCombinatorExpr100/ParserCombinatorExpr100.purs) | — |
| [graph/bfs-topo-500](src/core/Test/GraphBfsTopo500/GraphBfsTopo500.purs) | — |
| [list/pipeline-10000](src/core/Test/ListPipeline10000/ListPipeline10000.purs) | — |
| [string/char-enum-fold-2000](src/core/Test/StringCharEnumFold2000/StringCharEnumFold2000.purs) | — |
| [string/regex-replace-fn-500](src/core/Test/StringRegexReplaceFn500/StringRegexReplaceFn500.purs) | — |
| [map/union-with-asymmetric-2000](src/core/Test/MapUnionWithAsymmetric2000/MapUnionWithAsymmetric2000.purs) | — |
| [ast/traverse-state-2000](src/core/Test/AstTraverseState2000/AstTraverseState2000.purs) | — |
| [list/sort-guard-struct-1000](src/core/Test/ListSortGuardStruct1000/ListSortGuardStruct1000.purs) | — |
| [perceus/rbtree-ck-2000](src/core/Test/PerceusRBTreeCk2000/PerceusRBTreeCk2000.purs) | — |
| [perceus/deriv-6](src/core/Test/PerceusDeriv6/PerceusDeriv6.purs) | — |
| [perceus/cfold-12](src/core/Test/PerceusCFold12/PerceusCFold12.purs) | — |
| [perceus/nqueens-9](src/core/Test/PerceusNQueens9/PerceusNQueens9.purs) | — |
| [perceus/quicksort-st-4000](src/core/Test/PerceusQuicksortST4000/PerceusQuicksortST4000.purs) | — |
| [vm/stack-machine-5000](src/core/Test/VmStackMachine5000/VmStackMachine5000.purs) | — |
| [vm/brainfuck-interp](src/core/Test/VmBrainfuckInterp/VmBrainfuckInterp.purs) | — |
| [dsl/expr-eval-500](src/core/Test/DslExprEval500/DslExprEval500.purs) | — |
| [dsl/regex-deriv-500](src/core/Test/DslRegexDeriv500/DslRegexDeriv500.purs) | — |
| [dsl/free-run-2000](src/core/Test/DslFreeRun2000/DslFreeRun2000.purs) | — |
| [dp/edit-distance-80](src/core/Test/DpEditDistance80/DpEditDistance80.purs) | — |
| [dp/matrix-chain-40](src/core/Test/DpMatrixChain40/DpMatrixChain40.purs) | — |
| [dp/wildcard-match-100](src/core/Test/DpWildcardMatch100/DpWildcardMatch100.purs) | — |
| [sim/game-of-life-32](src/core/Test/SimGameOfLife32/SimGameOfLife32.purs) | — |
| [game/sudoku-solver](src/core/Test/GameSudokuSolver/GameSudokuSolver.purs) | — |
| [graph/grid-dijkstra-24](src/core/Test/GraphGridDijkstra24/GraphGridDijkstra24.purs) | — |
| [graph/kruskal-uf-1000](src/core/Test/GraphKruskalUf1000/GraphKruskalUf1000.purs) | — |
| [graph/huffman-tree-1000](src/core/Test/GraphHuffmanTree1000/GraphHuffmanTree1000.purs) | — |
| [graph/word-ladder-bfs](src/core/Test/GraphWordLadderBfs/GraphWordLadderBfs.purs) | — |
| [geom/rect-sweep-500](src/core/Test/GeomRectSweep500/GeomRectSweep500.purs) | — |
| [cache/lru-2000](src/core/Test/CacheLru2000/CacheLru2000.purs) | — |
| [cache/lfu-2000](src/core/Test/CacheLfu2000/CacheLfu2000.purs) | — |
| [trie/prefix-scores-1000](src/core/Test/TriePrefixScores1000/TriePrefixScores1000.purs) | — |
| [bits/bloom-filter-5000](src/core/Test/BitsBloomFilter5000/BitsBloomFilter5000.purs) | — |
| [algo/sliding-window-5000](src/core/Test/AlgoSlidingWindow5000/AlgoSlidingWindow5000.purs) | — |
| [num/dot-product-5000](src/core/Test/NumDotProduct5000/NumDotProduct5000.purs) | — |
| [num/n-body-50](src/core/Test/NumNBody50/NumNBody50.purs) | — |
| [num/kmeans-200](src/core/Test/NumKMeans200/NumKMeans200.purs) | — |
| [num/image-blur-32](src/core/Test/NumImageBlur32/NumImageBlur32.purs) | — |
| [num/matmul-24](src/core/Test/NumMatMul24/NumMatMul24.purs) | — |
| [text/json-printer-500](src/core/Test/TextJsonPrinter500/TextJsonPrinter500.purs) | — |
| [text/json-diff-200](src/core/Test/TextJsonDiff200/TextJsonDiff200.purs) | — |
| [text/csv-report-500](src/core/Test/TextCsvReport500/TextCsvReport500.purs) | — |
| [text/markdown-render-200](src/core/Test/TextMarkdownRender200/TextMarkdownRender200.purs) | — |
| [text/lz77-rle-1000](src/core/Test/TextLz77Rle1000/TextLz77Rle1000.purs) | — |
| [app/inventory-reducer-2000](src/core/Test/AppInventoryReducer2000/AppInventoryReducer2000.purs) | — |
| [app/order-book-1000](src/core/Test/AppOrderBook1000/AppOrderBook1000.purs) | — |
| [app/bank-ledger-2000](src/core/Test/AppBankLedger2000/AppBankLedger2000.purs) | — |
| [app/sales-join-1000](src/core/Test/AppSalesJoin1000/AppSalesJoin1000.purs) | — |
| [app/spreadsheet-eval-200](src/core/Test/AppSpreadsheetEval200/AppSpreadsheetEval200.purs) | — |
| [optics/profunctor-lens-2000](src/core/Test/OpticsProfunctor2000/OpticsProfunctor2000.purs) | — |
| [mtl/tagless-appm-2000](src/core/Test/MtlTaglessAppM2000/MtlTaglessAppM2000.purs) | — |
| [rowtolist/record-codec-2000](src/core/Test/RowToListCodec2000/RowToListCodec2000.purs) | — |
| [variant/open-dispatch-2000](src/core/Test/VariantDispatch2000/VariantDispatch2000.purs) | — |
| [fold/existential-stream-2000](src/core/Test/FoldStream2000/FoldStream2000.purs) | — |
| [array/record-pipeline](src/core/Test/ArrayRecordPipeline/ArrayRecordPipeline.purs) | — |
| [crypto/sha3-256](src/core/Test/CryptoSha3256/CryptoSha3256.purs) | — |
| **Total** | <strong>29.18 ms</strong> (n=14/153) |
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

</details>

#### C++

![C++ pscpp vs C and purs JS across 14 tests (lower is better, log scale)](docs/assets/charts/core-cpp.svg?v=ae039dcc)

![C++ pscpp vs C and purs JS across 14 tests — ratio vs C (lower is better, log scale)](docs/assets/charts/core-cpp-ratio-c.svg?v=b63f4a81)

![C++ pscpp vs C and purs JS across 14 tests — ratio vs JS (lower is better, log scale)](docs/assets/charts/core-cpp-ratio-js.svg?v=695ad160)

<details>
<summary>Detailed results</summary>

C++ Benchmark           | Hand-written PureScript<br>↓<br>[pscpp](https://github.com/purescript-native/purescript)<br>↓<br>C++<br>↓<br>clang++ -O3 |
----------------------- | ------------------------- |
| [AST Evaluation](src/core/Test/AstTree/AstTree.purs) | 2.71 μs |
| ↳ /C | 28.15x |
| ↳ /JS | 10.53x |
| [Fibonacci](src/core/Test/Fib/Fib.purs) | 0.31 μs |
| ↳ /C | 4.03x |
| ↳ /JS | 1.04x |
| [List Processing](src/core/Test/ListOps/ListOps.purs) | 154.89 μs |
| ↳ /C | 132868.02x |
| ↳ /JS | 17.94x |
| [Tail Call Optimization](src/core/Test/TCO/TCO.purs) | 2844.59 μs |
| ↳ /C | 87.75x |
| ↳ /JS | 15.20x |
| [Deep Record Updates](src/core/Test/Records/Records.purs) | 1453.15 μs |
| ↳ /C | 449.38x |
| ↳ /JS | 19.55x |
| [Ackermann](src/core/Test/Ackermann/Ackermann.purs) | 221.50 μs |
| ↳ /C | 13.58x |
| ↳ /JS | 3.32x |
| [Church Numerals](src/core/Test/Church/Church.purs) | 2630.26 μs |
| ↳ /C | 2328554.15x |
| ↳ /JS | 2.07x |
| [Prime Sieve](src/core/Test/Primes/Primes.purs) | 974.45 μs |
| ↳ /C | 13198.67x |
| ↳ /JS | 16.80x |
| [Red-Black Tree](src/core/Test/RBTree/RBTree.purs) | 613388.67 μs |
| ↳ /C | 169.33x |
| ↳ /JS | 7.28x |
| [Polymorphism](src/core/Test/Polymorphism/Polymorphism.purs) | 265261.00 μs |
| ↳ /C | 229280870.17x |
| ↳ /JS | 22.41x |
| [State Monad](src/core/Test/StateMonad/StateMonad.purs) | 293.30 μs |
| ↳ /C | 258453.93x |
| ↳ /JS | 6.20x |
| [Lazy Evaluation](src/core/Test/LazyEvaluation/LazyEvaluation.purs) | 36615.58 μs |
| ↳ /C | 32257271.76x |
| ↳ /JS | 2.60x |
| [Array Processing](src/core/Test/ArrayOps/ArrayOps.purs) | 36.57 μs |
| ↳ /C | 26420.94x |
| ↳ /JS | 5.17x |
| [RowToList](src/core/Test/RowToList/RowToList.purs) | 0.48 μs |
| ↳ /C | 417.08x |
| ↳ /JS | 13.61x |
| [array/map-10000](src/core/Test/ArrayMap10000/ArrayMap10000.purs) | — |
| [array/filter-10000](src/core/Test/ArrayFilter10000/ArrayFilter10000.purs) | — |
| [array/foldl-sum-10000](src/core/Test/ArrayFoldlSum10000/ArrayFoldlSum10000.purs) | — |
| [array/sort-descending-10000](src/core/Test/ArraySortDescending10000/ArraySortDescending10000.purs) | — |
| [array/eq-neq-last-10000](src/core/Test/ArrayEqNeqLast10000/ArrayEqNeqLast10000.purs) | — |
| [array/append-1000](src/core/Test/ArrayAppend1000/ArrayAppend1000.purs) | — |
| [foldable/traverse-maybe-1000](src/core/Test/TraverseMaybe1000/TraverseMaybe1000.purs) | — |
| [foldable/traverse-maybe-fail-first-1000](src/core/Test/TraverseMaybeFailFirst1000/TraverseMaybeFailFirst1000.purs) | — |
| [foldable/traverse-maybe-fail-last-1000](src/core/Test/TraverseMaybeFailLast1000/TraverseMaybeFailLast1000.purs) | — |
| [string/cu-length-unicode-1000](src/core/Test/StringCodeUnitsLengthUnicode1000/StringCodeUnitsLengthUnicode1000.purs) | — |
| [string/cp-length-unicode-1000](src/core/Test/StringCodePointsLengthUnicode1000/StringCodePointsLengthUnicode1000.purs) | — |
| [string/indexOf-hit-10000](src/core/Test/StringIndexOfHit10000/StringIndexOfHit10000.purs) | — |
| [string/indexOf-miss-10000](src/core/Test/StringIndexOfMiss10000/StringIndexOfMiss10000.purs) | — |
| [string/cp-take-unicode-1500](src/core/Test/StringTakeCodePointsUnicode1500/StringTakeCodePointsUnicode1500.purs) | — |
| [string/split-1000](src/core/Test/StringSplit1000/StringSplit1000.purs) | — |
| [string/concat-1000](src/core/Test/StringConcat1000/StringConcat1000.purs) | — |
| [record/set-small-1000](src/core/Test/RecordSetSmall1000/RecordSetSmall1000.purs) | — |
| [record/set-medium-1000](src/core/Test/RecordSetMedium1000/RecordSetMedium1000.purs) | — |
| [record/set-large-1000](src/core/Test/RecordSetLarge1000/RecordSetLarge1000.purs) | — |
| [st/ref-write-10000](src/core/Test/STRefWrite10000/STRefWrite10000.purs) | — |
| [st/ref-modify-10000](src/core/Test/STRefModify10000/STRefModify10000.purs) | — |
| [effect/ref-write-10000](src/core/Test/EffectRefWrite10000/EffectRefWrite10000.purs) | — |
| [effect/ref-modify-10000](src/core/Test/EffectRefModify10000/EffectRefModify10000.purs) | — |
| [Array Indexing](src/core/Test/ArrayIndexing/ArrayIndexing.purs) | — |
| [JSON to Typed AST](src/core/Test/JsonTypedAst/JsonTypedAst.purs) | — |
| [JSON Decoding](src/core/Test/JsonDecoding/JsonDecoding.purs) | — |
| [pure/pattern-match-10000](src/core/Test/PurePatternMatch10000/PurePatternMatch10000.purs) | — |
| [pure/mutual-rec-1000](src/core/Test/PureMutualRec1000/PureMutualRec1000.purs) | — |
| [pure/ackermann-cps-3-3](src/core/Test/PureAckermannCps33/PureAckermannCps33.purs) | — |
| [pure/list-cons-100000](src/core/Test/PureListCons100000/PureListCons100000.purs) | — |
| [array/mapMaybe-10000](src/core/Test/ArrayMapMaybe10000/ArrayMapMaybe10000.purs) | — |
| [array/concat-100x100](src/core/Test/ArrayConcat100x100/ArrayConcat100x100.purs) | — |
| [array/zip-unzip-10000](src/core/Test/ArrayZipUnzip10000/ArrayZipUnzip10000.purs) | — |
| [array/st-push-10000](src/core/Test/ArraySTPush10000/ArraySTPush10000.purs) | — |
| [st/array-peek-poke-10000](src/core/Test/STArrayPeekPoke10000/STArrayPeekPoke10000.purs) | — |
| [foreign-object/fromFoldable-1000](src/core/Test/ForeignObjectFromFoldable1000/ForeignObjectFromFoldable1000.purs) | — |
| [foreign-object/lookup-loop-1000](src/core/Test/ForeignObjectLookupLoop1000/ForeignObjectLookupLoop1000.purs) | — |
| [foreign-object/union-1000](src/core/Test/ForeignObjectUnion1000/ForeignObjectUnion1000.purs) | — |
| [foreign-object/map-filter-1000](src/core/Test/ForeignObjectMapFilter1000/ForeignObjectMapFilter1000.purs) | — |
| [string/uncons-countPrefix-1k](src/core/Test/StringUnconsCountPrefix1k/StringUnconsCountPrefix1k.purs) | — |
| [string/replace-all-1k](src/core/Test/StringReplaceAll1k/StringReplaceAll1k.purs) | — |
| [string/toLower-1k](src/core/Test/StringToLower1k/StringToLower1k.purs) | — |
| [string/show-escapes-1k](src/core/Test/StringShowEscapes1k/StringShowEscapes1k.purs) | — |
| [string/regex-tokenize-1k](src/core/Test/StringRegexTokenize1k/StringRegexTokenize1k.purs) | — |
| [foldable/traverse-effect-1000](src/core/Test/FoldableTraverseEffect1000/FoldableTraverseEffect1000.purs) | — |
| [foldable/foldMap-string-100](src/core/Test/FoldableFoldMapString100/FoldableFoldMapString100.purs) | — |
| [unfoldable/unfoldr-range-10000](src/core/Test/UnfoldableUnfoldrRange10000/UnfoldableUnfoldrRange10000.purs) | — |
| [exceptions/try-loop-100](src/core/Test/ExceptionsTryLoop100/ExceptionsTryLoop100.purs) | — |
| [exceptions/throw-catch-loop-100](src/core/Test/ExceptionsThrowCatchLoop100/ExceptionsThrowCatchLoop100.purs) | — |
| [int/fromString-loop-1000](src/core/Test/IntFromStringLoop1000/IntFromStringLoop1000.purs) | — |
| [number/math-chain-10000](src/core/Test/NumberMathChain10000/NumberMathChain10000.purs) | — |
| [record/merge-show-1000](src/core/Test/RecordMergeShow1000/RecordMergeShow1000.purs) | — |
| [map/ordered-ops-1000](src/core/Test/MapOrderedOps1000/MapOrderedOps1000.purs) | — |
| [ast/rewrite-10000](src/core/Test/AstRewrite10000/AstRewrite10000.purs) | — |
| [enum/enumFromTo-10000](src/core/Test/EnumFromTo10000/EnumFromTo10000.purs) | — |
| [functions/curried-5-loop-10000](src/core/Test/FunctionsCurried5Loop10000/FunctionsCurried5Loop10000.purs) | — |
| [functions/uncurried-fn5-loop-10000](src/core/Test/FunctionsUncurriedFn5Loop10000/FunctionsUncurriedFn5Loop10000.purs) | — |
| [number/fromString-loop-1000](src/core/Test/NumberFromStringLoop1000/NumberFromStringLoop1000.purs) | — |
| [number/show-loop-1000](src/core/Test/NumberShowLoop1000/NumberShowLoop1000.purs) | — |
| [foldable/find-last-10000](src/core/Test/FoldableFindLast10000/FoldableFindLast10000.purs) | — |
| [foldable/traverseWithIndex-10000](src/core/Test/FoldableTraverseWithIndex10000/FoldableTraverseWithIndex10000.purs) | — |
| [array/nub-1000](src/core/Test/ArrayNub1000/ArrayNub1000.purs) | — |
| [string/sort-100](src/core/Test/StringSort100/StringSort100.purs) | — |
| [string/fromCodePointArray-1k](src/core/Test/StringFromCodePointArray1k/StringFromCodePointArray1k.purs) | — |
| [lazy/chain-100](src/core/Test/LazyChain100/LazyChain100.purs) | — |
| [either/traverse-either-1000](src/core/Test/EitherTraverse1000/EitherTraverse1000.purs) | — |
| [tailrec/tailRecM-either-10000](src/core/Test/TailRecMEither10000/TailRecMEither10000.purs) | — |
| [tailrec/tailRecM-effect-10000](src/core/Test/TailRecMEffect10000/TailRecMEffect10000.purs) | — |
| [list/sort-groupby-2000](src/core/Test/ListSortGroupBy2000/ListSortGroupBy2000.purs) | — |
| [array/sortWith-records-2000](src/core/Test/ArraySortWithRecords2000/ArraySortWithRecords2000.purs) | — |
| [array/partition-span-5000](src/core/Test/ArrayPartitionSpan5000/ArrayPartitionSpan5000.purs) | — |
| [array/st-splice-sort-5000](src/core/Test/ArraySTSpliceSort5000/ArraySTSpliceSort5000.purs) | — |
| [typeclass/generic-eq-ord-show-2000](src/core/Test/TypeclassGeneric2000/TypeclassGeneric2000.purs) | — |
| [typeclass/polymorphic-dispatch-10000](src/core/Test/TypeclassPolyDispatch10000/TypeclassPolyDispatch10000.purs) | — |
| [record/builder-rowops-1000](src/core/Test/RecordBuilderRowOps1000/RecordBuilderRowOps1000.purs) | — |
| [int/bits-hash-10000](src/core/Test/IntBitsHash10000/IntBitsHash10000.purs) | — |
| [foldable/foldM-effect-5000](src/core/Test/FoldableFoldMEffect5000/FoldableFoldMEffect5000.purs) | — |
| [closures/compose-chain-5000](src/core/Test/ClosuresComposeChain5000/ClosuresComposeChain5000.purs) | — |
| [transformers/state-except-eval-1000](src/core/Test/TransformersStateExceptEval1000/TransformersStateExceptEval1000.purs) | — |
| [transformers/reader-state-effect-1000](src/core/Test/TransformersReaderStateEffect1000/TransformersReaderStateEffect1000.purs) | — |
| [transformers/writer-tell-1000](src/core/Test/TransformersWriterTell1000/TransformersWriterTell1000.purs) | — |
| [map/string-keys-1000](src/core/Test/MapStringKeys1000/MapStringKeys1000.purs) | — |
| [map/composite-key-1000](src/core/Test/MapCompositeKey1000/MapCompositeKey1000.purs) | — |
| [set/ops-1000](src/core/Test/SetOps1000/SetOps1000.purs) | — |
| [parser/combinator-expr-100](src/core/Test/ParserCombinatorExpr100/ParserCombinatorExpr100.purs) | — |
| [graph/bfs-topo-500](src/core/Test/GraphBfsTopo500/GraphBfsTopo500.purs) | — |
| [list/pipeline-10000](src/core/Test/ListPipeline10000/ListPipeline10000.purs) | — |
| [string/char-enum-fold-2000](src/core/Test/StringCharEnumFold2000/StringCharEnumFold2000.purs) | — |
| [string/regex-replace-fn-500](src/core/Test/StringRegexReplaceFn500/StringRegexReplaceFn500.purs) | — |
| [map/union-with-asymmetric-2000](src/core/Test/MapUnionWithAsymmetric2000/MapUnionWithAsymmetric2000.purs) | — | — | — |
| [ast/traverse-state-2000](src/core/Test/AstTraverseState2000/AstTraverseState2000.purs) | — | — | — |
| [list/sort-guard-struct-1000](src/core/Test/ListSortGuardStruct1000/ListSortGuardStruct1000.purs) | — | — | — |
| [perceus/rbtree-ck-2000](src/core/Test/PerceusRBTreeCk2000/PerceusRBTreeCk2000.purs) | — |
| [perceus/deriv-6](src/core/Test/PerceusDeriv6/PerceusDeriv6.purs) | — |
| [perceus/cfold-12](src/core/Test/PerceusCFold12/PerceusCFold12.purs) | — |
| [perceus/nqueens-9](src/core/Test/PerceusNQueens9/PerceusNQueens9.purs) | — |
| [perceus/quicksort-st-4000](src/core/Test/PerceusQuicksortST4000/PerceusQuicksortST4000.purs) | — |
| [vm/stack-machine-5000](src/core/Test/VmStackMachine5000/VmStackMachine5000.purs) | — |
| [vm/brainfuck-interp](src/core/Test/VmBrainfuckInterp/VmBrainfuckInterp.purs) | — |
| [dsl/expr-eval-500](src/core/Test/DslExprEval500/DslExprEval500.purs) | — |
| [dsl/regex-deriv-500](src/core/Test/DslRegexDeriv500/DslRegexDeriv500.purs) | — |
| [dsl/free-run-2000](src/core/Test/DslFreeRun2000/DslFreeRun2000.purs) | — |
| [dp/edit-distance-80](src/core/Test/DpEditDistance80/DpEditDistance80.purs) | — |
| [dp/matrix-chain-40](src/core/Test/DpMatrixChain40/DpMatrixChain40.purs) | — |
| [dp/wildcard-match-100](src/core/Test/DpWildcardMatch100/DpWildcardMatch100.purs) | — |
| [sim/game-of-life-32](src/core/Test/SimGameOfLife32/SimGameOfLife32.purs) | — |
| [game/sudoku-solver](src/core/Test/GameSudokuSolver/GameSudokuSolver.purs) | — |
| [graph/grid-dijkstra-24](src/core/Test/GraphGridDijkstra24/GraphGridDijkstra24.purs) | — |
| [graph/kruskal-uf-1000](src/core/Test/GraphKruskalUf1000/GraphKruskalUf1000.purs) | — |
| [graph/huffman-tree-1000](src/core/Test/GraphHuffmanTree1000/GraphHuffmanTree1000.purs) | — |
| [graph/word-ladder-bfs](src/core/Test/GraphWordLadderBfs/GraphWordLadderBfs.purs) | — |
| [geom/rect-sweep-500](src/core/Test/GeomRectSweep500/GeomRectSweep500.purs) | — |
| [cache/lru-2000](src/core/Test/CacheLru2000/CacheLru2000.purs) | — |
| [cache/lfu-2000](src/core/Test/CacheLfu2000/CacheLfu2000.purs) | — |
| [trie/prefix-scores-1000](src/core/Test/TriePrefixScores1000/TriePrefixScores1000.purs) | — |
| [bits/bloom-filter-5000](src/core/Test/BitsBloomFilter5000/BitsBloomFilter5000.purs) | — |
| [algo/sliding-window-5000](src/core/Test/AlgoSlidingWindow5000/AlgoSlidingWindow5000.purs) | — |
| [num/dot-product-5000](src/core/Test/NumDotProduct5000/NumDotProduct5000.purs) | — |
| [num/n-body-50](src/core/Test/NumNBody50/NumNBody50.purs) | — |
| [num/kmeans-200](src/core/Test/NumKMeans200/NumKMeans200.purs) | — |
| [num/image-blur-32](src/core/Test/NumImageBlur32/NumImageBlur32.purs) | — |
| [num/matmul-24](src/core/Test/NumMatMul24/NumMatMul24.purs) | — |
| [text/json-printer-500](src/core/Test/TextJsonPrinter500/TextJsonPrinter500.purs) | — |
| [text/json-diff-200](src/core/Test/TextJsonDiff200/TextJsonDiff200.purs) | — |
| [text/csv-report-500](src/core/Test/TextCsvReport500/TextCsvReport500.purs) | — |
| [text/markdown-render-200](src/core/Test/TextMarkdownRender200/TextMarkdownRender200.purs) | — |
| [text/lz77-rle-1000](src/core/Test/TextLz77Rle1000/TextLz77Rle1000.purs) | — |
| [app/inventory-reducer-2000](src/core/Test/AppInventoryReducer2000/AppInventoryReducer2000.purs) | — |
| [app/order-book-1000](src/core/Test/AppOrderBook1000/AppOrderBook1000.purs) | — |
| [app/bank-ledger-2000](src/core/Test/AppBankLedger2000/AppBankLedger2000.purs) | — |
| [app/sales-join-1000](src/core/Test/AppSalesJoin1000/AppSalesJoin1000.purs) | — |
| [app/spreadsheet-eval-200](src/core/Test/AppSpreadsheetEval200/AppSpreadsheetEval200.purs) | — |
| [optics/profunctor-lens-2000](src/core/Test/OpticsProfunctor2000/OpticsProfunctor2000.purs) | — |
| [mtl/tagless-appm-2000](src/core/Test/MtlTaglessAppM2000/MtlTaglessAppM2000.purs) | — |
| [rowtolist/record-codec-2000](src/core/Test/RowToListCodec2000/RowToListCodec2000.purs) | — |
| [variant/open-dispatch-2000](src/core/Test/VariantDispatch2000/VariantDispatch2000.purs) | — |
| [fold/existential-stream-2000](src/core/Test/FoldStream2000/FoldStream2000.purs) | — |
| [array/record-pipeline](src/core/Test/ArrayRecordPipeline/ArrayRecordPipeline.purs) | — |
| [crypto/sha3-256](src/core/Test/CryptoSha3256/CryptoSha3256.purs) | — |
| **Total** | <strong>923.88 ms</strong> (n=14/153) |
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

</details>

#### C (reference)

![C reference vs full-suite 146-test targets (lower is better)](docs/assets/charts/core-c-ref.svg?v=e1009813)

![C reference vs full-suite 146-test targets — ratio vs C (lower is better)](docs/assets/charts/core-c-ref-ratio-c.svg?v=df9d0338)

![C reference vs full-suite 146-test targets — ratio vs JS (lower is better)](docs/assets/charts/core-c-ref-ratio-js.svg?v=18912bab)

<details>
<summary>Detailed results</summary>

C Benchmark             | [Hand-written imperative C](tmp/bench_native.c)<br>↓<br>clang -O3 |
----------------------- | -------------------- |
| [AST Evaluation](src/core/Test/AstTree/AstTree.purs) | 0.096 μs |
| ↳ /C | — |
| ↳ /JS | 0.37x |
| [Fibonacci](src/core/Test/Fib/Fib.purs) | 0.078 μs |
| ↳ /C | — |
| ↳ /JS | 0.26x |
| [List Processing](src/core/Test/ListOps/ListOps.purs) | 0.0012 μs |
| ↳ /C | — |
| ↳ /JS | 0.00013x |
| [Tail Call Optimization](src/core/Test/TCO/TCO.purs) | 32.42 μs |
| ↳ /C | — |
| ↳ /JS | 0.17x |
| [Deep Record Updates](src/core/Test/Records/Records.purs) | 3.23 μs |
| ↳ /C | — |
| ↳ /JS | 0.043x |
| [Ackermann](src/core/Test/Ackermann/Ackermann.purs) | 16.31 μs |
| ↳ /C | — |
| ↳ /JS | 0.24x |
| [Church Numerals](src/core/Test/Church/Church.purs) | 0.0011 μs |
| ↳ /C | — |
| ↳ /JS | 0.00000089x |
| [Prime Sieve](src/core/Test/Primes/Primes.purs) | 0.074 μs |
| ↳ /C | — |
| ↳ /JS | 0.0013x |
| [Red-Black Tree](src/core/Test/RBTree/RBTree.purs) | 3622.50 μs |
| ↳ /C | — |
| ↳ /JS | 0.043x |
| [Polymorphism](src/core/Test/Polymorphism/Polymorphism.purs) | 0.0012 μs |
| ↳ /C | — |
| ↳ /JS | 0.000000098x |
| [State Monad](src/core/Test/StateMonad/StateMonad.purs) | 0.0011 μs |
| ↳ /C | — |
| ↳ /JS | 0.000024x |
| [Lazy Evaluation](src/core/Test/LazyEvaluation/LazyEvaluation.purs) | 0.0011 μs |
| ↳ /C | — |
| ↳ /JS | 0.000000081x |
| [Array Processing](src/core/Test/ArrayOps/ArrayOps.purs) | 0.0014 μs |
| ↳ /C | — |
| ↳ /JS | 0.00020x |
| [RowToList](src/core/Test/RowToList/RowToList.purs) | 0.0012 μs |
| ↳ /C | — |
| ↳ /JS | 0.033x |
| [array/map-10000](src/core/Test/ArrayMap10000/ArrayMap10000.purs) | 0.45 μs |
| ↳ /C | — |
| ↳ /JS | 0.0037x |
| [array/filter-10000](src/core/Test/ArrayFilter10000/ArrayFilter10000.purs) | 4.63 μs |
| ↳ /C | — |
| ↳ /JS | 0.036x |
| [array/foldl-sum-10000](src/core/Test/ArrayFoldlSum10000/ArrayFoldlSum10000.purs) | 0.29 μs |
| ↳ /C | — |
| ↳ /JS | 0.0041x |
| [array/sort-descending-10000](src/core/Test/ArraySortDescending10000/ArraySortDescending10000.purs) | 2.85 μs |
| ↳ /C | — |
| ↳ /JS | 0.0051x |
| [array/eq-neq-last-10000](src/core/Test/ArrayEqNeqLast10000/ArrayEqNeqLast10000.purs) | 0.67 μs |
| ↳ /C | — |
| ↳ /JS | 0.013x |
| [array/append-1000](src/core/Test/ArrayAppend1000/ArrayAppend1000.purs) | 0.087 μs |
| ↳ /C | — |
| ↳ /JS | 0.0029x |
| [foldable/traverse-maybe-1000](src/core/Test/TraverseMaybe1000/TraverseMaybe1000.purs) | 0.044 μs |
| ↳ /C | — |
| ↳ /JS | 0.00055x |
| [foldable/traverse-maybe-fail-first-1000](src/core/Test/TraverseMaybeFailFirst1000/TraverseMaybeFailFirst1000.purs) | 0.0013 μs |
| ↳ /C | — |
| ↳ /JS | 0.000020x |
| [foldable/traverse-maybe-fail-last-1000](src/core/Test/TraverseMaybeFailLast1000/TraverseMaybeFailLast1000.purs) | 0.34 μs |
| ↳ /C | — |
| ↳ /JS | 0.0050x |
| [string/cu-length-unicode-1000](src/core/Test/StringCodeUnitsLengthUnicode1000/StringCodeUnitsLengthUnicode1000.purs) | 0.0011 μs |
| ↳ /C | — |
| ↳ /JS | 0.11x |
| [string/cp-length-unicode-1000](src/core/Test/StringCodePointsLengthUnicode1000/StringCodePointsLengthUnicode1000.purs) | 1.23 μs |
| ↳ /C | — |
| ↳ /JS | 0.033x |
| [string/indexOf-hit-10000](src/core/Test/StringIndexOfHit10000/StringIndexOfHit10000.purs) | 1.11 μs |
| ↳ /C | — |
| ↳ /JS | 5.79x |
| [string/indexOf-miss-10000](src/core/Test/StringIndexOfMiss10000/StringIndexOfMiss10000.purs) | 1.27 μs |
| ↳ /C | — |
| ↳ /JS | 0.020x |
| [string/cp-take-unicode-1500](src/core/Test/StringTakeCodePointsUnicode1500/StringTakeCodePointsUnicode1500.purs) | 0.67 μs |
| ↳ /C | — |
| ↳ /JS | 0.015x |
| [string/split-1000](src/core/Test/StringSplit1000/StringSplit1000.purs) | 2.38 μs |
| ↳ /C | — |
| ↳ /JS | 0.016x |
| [string/concat-1000](src/core/Test/StringConcat1000/StringConcat1000.purs) | 0.96 μs |
| ↳ /C | — |
| ↳ /JS | 0.020x |
| [record/set-small-1000](src/core/Test/RecordSetSmall1000/RecordSetSmall1000.purs) | 0.0012 μs |
| ↳ /C | — |
| ↳ /JS | 0.00047x |
| [record/set-medium-1000](src/core/Test/RecordSetMedium1000/RecordSetMedium1000.purs) | 0.0012 μs |
| ↳ /C | — |
| ↳ /JS | 0.00025x |
| [record/set-large-1000](src/core/Test/RecordSetLarge1000/RecordSetLarge1000.purs) | 0.0014 μs |
| ↳ /C | — |
| ↳ /JS | 0.00020x |
| [st/ref-write-10000](src/core/Test/STRefWrite10000/STRefWrite10000.purs) | 0.0011 μs |
| ↳ /C | — |
| ↳ /JS | 0.0000024x |
| [st/ref-modify-10000](src/core/Test/STRefModify10000/STRefModify10000.purs) | 0.0011 μs |
| ↳ /C | — |
| ↳ /JS | 0.0000022x |
| [effect/ref-write-10000](src/core/Test/EffectRefWrite10000/EffectRefWrite10000.purs) | 0.0011 μs |
| ↳ /C | — |
| ↳ /JS | 0.0000072x |
| [effect/ref-modify-10000](src/core/Test/EffectRefModify10000/EffectRefModify10000.purs) | 0.0011 μs |
| ↳ /C | — |
| ↳ /JS | 0.0000053x |
| [Array Indexing](src/core/Test/ArrayIndexing/ArrayIndexing.purs) | 6589.00 μs |
| ↳ /C | — |
| ↳ /JS | 0.26x |
| [JSON to Typed AST](src/core/Test/JsonTypedAst/JsonTypedAst.purs) | 10560.13 μs |
| ↳ /C | — |
| ↳ /JS | 0.13x |
| [JSON Decoding](src/core/Test/JsonDecoding/JsonDecoding.purs) | 657.69 μs |
| ↳ /C | — |
| ↳ /JS | 0.071x |
| [pure/pattern-match-10000](src/core/Test/PurePatternMatch10000/PurePatternMatch10000.purs) | 4.69 μs |
| ↳ /C | — |
| ↳ /JS | 0.038x |
| [pure/mutual-rec-1000](src/core/Test/PureMutualRec1000/PureMutualRec1000.purs) | 30.56 μs |
| ↳ /C | — |
| ↳ /JS | 0.34x |
| [pure/ackermann-cps-3-3](src/core/Test/PureAckermannCps33/PureAckermannCps33.purs) | 1.13 μs |
| ↳ /C | — |
| ↳ /JS | 0.038x |
| [pure/list-cons-100000](src/core/Test/PureListCons100000/PureListCons100000.purs) | 79.04 μs |
| ↳ /C | — |
| ↳ /JS | 0.10x |
| [array/mapMaybe-10000](src/core/Test/ArrayMapMaybe10000/ArrayMapMaybe10000.purs) | 2.69 μs |
| ↳ /C | — |
| ↳ /JS | 0.011x |
| [array/concat-100x100](src/core/Test/ArrayConcat100x100/ArrayConcat100x100.purs) | 1.26 μs |
| ↳ /C | — |
| ↳ /JS | 0.0083x |
| [array/zip-unzip-10000](src/core/Test/ArrayZipUnzip10000/ArrayZipUnzip10000.purs) | 5.18 μs |
| ↳ /C | — |
| ↳ /JS | 0.0050x |
| [array/st-push-10000](src/core/Test/ArraySTPush10000/ArraySTPush10000.purs) | 4.47 μs |
| ↳ /C | — |
| ↳ /JS | 0.0063x |
| [st/array-peek-poke-10000](src/core/Test/STArrayPeekPoke10000/STArrayPeekPoke10000.purs) | 1.60 μs |
| ↳ /C | — |
| ↳ /JS | 0.0022x |
| [foreign-object/fromFoldable-1000](src/core/Test/ForeignObjectFromFoldable1000/ForeignObjectFromFoldable1000.purs) | 4.22 μs |
| ↳ /C | — |
| ↳ /JS | 0.033x |
| [foreign-object/lookup-loop-1000](src/core/Test/ForeignObjectLookupLoop1000/ForeignObjectLookupLoop1000.purs) | 2.91 μs |
| ↳ /C | — |
| ↳ /JS | 0.10x |
| [foreign-object/union-1000](src/core/Test/ForeignObjectUnion1000/ForeignObjectUnion1000.purs) | 11.34 μs |
| ↳ /C | — |
| ↳ /JS | 0.039x |
| [foreign-object/map-filter-1000](src/core/Test/ForeignObjectMapFilter1000/ForeignObjectMapFilter1000.purs) | 4.08 μs |
| ↳ /C | — |
| ↳ /JS | 0.022x |
| [string/uncons-countPrefix-1k](src/core/Test/StringUnconsCountPrefix1k/StringUnconsCountPrefix1k.purs) | 0.50 μs |
| ↳ /C | — |
| ↳ /JS | 0.053x |
| [string/replace-all-1k](src/core/Test/StringReplaceAll1k/StringReplaceAll1k.purs) | 2.14 μs |
| ↳ /C | — |
| ↳ /JS | 0.087x |
| [string/toLower-1k](src/core/Test/StringToLower1k/StringToLower1k.purs) | 0.047 μs |
| ↳ /C | — |
| ↳ /JS | 0.0035x |
| [string/show-escapes-1k](src/core/Test/StringShowEscapes1k/StringShowEscapes1k.purs) | 0.54 μs |
| ↳ /C | — |
| ↳ /JS | 0.021x |
| [string/regex-tokenize-1k](src/core/Test/StringRegexTokenize1k/StringRegexTokenize1k.purs) | 98.04 μs |
| ↳ /C | — |
| ↳ /JS | 3.96x |
| [foldable/traverse-effect-1000](src/core/Test/FoldableTraverseEffect1000/FoldableTraverseEffect1000.purs) | 0.29 μs |
| ↳ /C | — |
| ↳ /JS | 0.0017x |
| [foldable/foldMap-string-100](src/core/Test/FoldableFoldMapString100/FoldableFoldMapString100.purs) | 2.77 μs |
| ↳ /C | — |
| ↳ /JS | 0.40x |
| [unfoldable/unfoldr-range-10000](src/core/Test/UnfoldableUnfoldrRange10000/UnfoldableUnfoldrRange10000.purs) | 1.18 μs |
| ↳ /C | — |
| ↳ /JS | 0.0041x |
| [exceptions/try-loop-100](src/core/Test/ExceptionsTryLoop100/ExceptionsTryLoop100.purs) | 9.75 μs |
| ↳ /C | — |
| ↳ /JS | 1.53x |
| [exceptions/throw-catch-loop-100](src/core/Test/ExceptionsThrowCatchLoop100/ExceptionsThrowCatchLoop100.purs) | 31.62 μs |
| ↳ /C | — |
| ↳ /JS | 0.096x |
| [int/fromString-loop-1000](src/core/Test/IntFromStringLoop1000/IntFromStringLoop1000.purs) | 7.62 μs |
| ↳ /C | — |
| ↳ /JS | 0.26x |
| [number/math-chain-10000](src/core/Test/NumberMathChain10000/NumberMathChain10000.purs) | 34.27 μs |
| ↳ /C | — |
| ↳ /JS | 0.23x |
| [record/merge-show-1000](src/core/Test/RecordMergeShow1000/RecordMergeShow1000.purs) | 117.13 μs |
| ↳ /C | — |
| ↳ /JS | 0.38x |
| [map/ordered-ops-1000](src/core/Test/MapOrderedOps1000/MapOrderedOps1000.purs) | 33.77 μs |
| ↳ /C | — |
| ↳ /JS | 0.093x |
| [ast/rewrite-10000](src/core/Test/AstRewrite10000/AstRewrite10000.purs) | 27.38 μs |
| ↳ /C | — |
| ↳ /JS | 0.15x |
| [enum/enumFromTo-10000](src/core/Test/EnumFromTo10000/EnumFromTo10000.purs) | 1.19 μs |
| ↳ /C | — |
| ↳ /JS | 0.0019x |
| [functions/curried-5-loop-10000](src/core/Test/FunctionsCurried5Loop10000/FunctionsCurried5Loop10000.purs) | 37.95 μs |
| ↳ /C | — |
| ↳ /JS | 0.25x |
| [functions/uncurried-fn5-loop-10000](src/core/Test/FunctionsUncurriedFn5Loop10000/FunctionsUncurriedFn5Loop10000.purs) | 38.05 μs |
| ↳ /C | — |
| ↳ /JS | 0.47x |
| [number/fromString-loop-1000](src/core/Test/NumberFromStringLoop1000/NumberFromStringLoop1000.purs) | 12.13 μs |
| ↳ /C | — |
| ↳ /JS | 0.34x |
| [number/show-loop-1000](src/core/Test/NumberShowLoop1000/NumberShowLoop1000.purs) | 80.88 μs |
| ↳ /C | — |
| ↳ /JS | 1.19x |
| [foldable/find-last-10000](src/core/Test/FoldableFindLast10000/FoldableFindLast10000.purs) | 4.48 μs |
| ↳ /C | — |
| ↳ /JS | 0.020x |
| [foldable/traverseWithIndex-10000](src/core/Test/FoldableTraverseWithIndex10000/FoldableTraverseWithIndex10000.purs) | 5.84 μs |
| ↳ /C | — |
| ↳ /JS | 0.0054x |
| [array/nub-1000](src/core/Test/ArrayNub1000/ArrayNub1000.purs) | 0.43 μs |
| ↳ /C | — |
| ↳ /JS | 0.0016x |
| [string/sort-100](src/core/Test/StringSort100/StringSort100.purs) | 1.88 μs |
| ↳ /C | — |
| ↳ /JS | 0.13x |
| [string/fromCodePointArray-1k](src/core/Test/StringFromCodePointArray1k/StringFromCodePointArray1k.purs) | 0.92 μs |
| ↳ /C | — |
| ↳ /JS | 0.026x |
| [lazy/chain-100](src/core/Test/LazyChain100/LazyChain100.purs) | 9.37 μs |
| ↳ /C | — |
| ↳ /JS | 0.083x |
| [either/traverse-either-1000](src/core/Test/EitherTraverse1000/EitherTraverse1000.purs) | 3.15 μs |
| ↳ /C | — |
| ↳ /JS | 0.020x |
| [tailrec/tailRecM-either-10000](src/core/Test/TailRecMEither10000/TailRecMEither10000.purs) | 32.12 μs |
| ↳ /C | — |
| ↳ /JS | 0.27x |
| [tailrec/tailRecM-effect-10000](src/core/Test/TailRecMEffect10000/TailRecMEffect10000.purs) | 31.17 μs |
| ↳ /C | — |
| ↳ /JS | 0.051x |
| [list/sort-groupby-2000](src/core/Test/ListSortGroupBy2000/ListSortGroupBy2000.purs) | 23.13 μs |
| ↳ /C | — |
| ↳ /JS | 0.044x |
| [array/sortWith-records-2000](src/core/Test/ArraySortWithRecords2000/ArraySortWithRecords2000.purs) | 44.07 μs |
| ↳ /C | — |
| ↳ /JS | 0.087x |
| [array/partition-span-5000](src/core/Test/ArrayPartitionSpan5000/ArrayPartitionSpan5000.purs) | 16.10 μs |
| ↳ /C | — |
| ↳ /JS | 0.20x |
| [array/st-splice-sort-5000](src/core/Test/ArraySTSpliceSort5000/ArraySTSpliceSort5000.purs) | 125.31 μs |
| ↳ /C | — |
| ↳ /JS | 0.23x |
| [typeclass/generic-eq-ord-show-2000](src/core/Test/TypeclassGeneric2000/TypeclassGeneric2000.purs) | 19.39 μs |
| ↳ /C | — |
| ↳ /JS | 0.061x |
| [typeclass/polymorphic-dispatch-10000](src/core/Test/TypeclassPolyDispatch10000/TypeclassPolyDispatch10000.purs) | 6.86 μs |
| ↳ /C | — |
| ↳ /JS | 0.020x |
| [record/builder-rowops-1000](src/core/Test/RecordBuilderRowOps1000/RecordBuilderRowOps1000.purs) | 2.65 μs |
| ↳ /C | — |
| ↳ /JS | 0.0059x |
| [int/bits-hash-10000](src/core/Test/IntBitsHash10000/IntBitsHash10000.purs) | 108.59 μs |
| ↳ /C | — |
| ↳ /JS | 1.06x |
| [foldable/foldM-effect-5000](src/core/Test/FoldableFoldMEffect5000/FoldableFoldMEffect5000.purs) | 27.73 μs |
| ↳ /C | — |
| ↳ /JS | 0.056x |
| [closures/compose-chain-5000](src/core/Test/ClosuresComposeChain5000/ClosuresComposeChain5000.purs) | 6.65 μs |
| ↳ /C | — |
| ↳ /JS | 0.10x |
| [transformers/state-except-eval-1000](src/core/Test/TransformersStateExceptEval1000/TransformersStateExceptEval1000.purs) | 2.23 μs |
| ↳ /C | — |
| ↳ /JS | 0.013x |
| [transformers/reader-state-effect-1000](src/core/Test/TransformersReaderStateEffect1000/TransformersReaderStateEffect1000.purs) | 1.09 μs |
| ↳ /C | — |
| ↳ /JS | 0.0033x |
| [transformers/writer-tell-1000](src/core/Test/TransformersWriterTell1000/TransformersWriterTell1000.purs) | 4.06 μs |
| ↳ /C | — |
| ↳ /JS | 0.067x |
| [map/string-keys-1000](src/core/Test/MapStringKeys1000/MapStringKeys1000.purs) | 15.56 μs |
| ↳ /C | — |
| ↳ /JS | 0.031x |
| [map/composite-key-1000](src/core/Test/MapCompositeKey1000/MapCompositeKey1000.purs) | 13.89 μs |
| ↳ /C | — |
| ↳ /JS | 0.017x |
| [set/ops-1000](src/core/Test/SetOps1000/SetOps1000.purs) | 7.50 μs |
| ↳ /C | — |
| ↳ /JS | 0.0087x |
| [parser/combinator-expr-100](src/core/Test/ParserCombinatorExpr100/ParserCombinatorExpr100.purs) | 2.46 μs |
| ↳ /C | — |
| ↳ /JS | 0.0041x |
| [graph/bfs-topo-500](src/core/Test/GraphBfsTopo500/GraphBfsTopo500.purs) | 1.65 μs |
| ↳ /C | — |
| ↳ /JS | 0.0049x |
| [list/pipeline-10000](src/core/Test/ListPipeline10000/ListPipeline10000.purs) | 14.25 μs |
| ↳ /C | — |
| ↳ /JS | 0.049x |
| [string/char-enum-fold-2000](src/core/Test/StringCharEnumFold2000/StringCharEnumFold2000.purs) | 6.28 μs |
| ↳ /C | — |
| ↳ /JS | 0.083x |
| [string/regex-replace-fn-500](src/core/Test/StringRegexReplaceFn500/StringRegexReplaceFn500.purs) | 566.41 μs |
| ↳ /C | — |
| ↳ /JS | 1.87x |
| [map/union-with-asymmetric-2000](src/core/Test/MapUnionWithAsymmetric2000/MapUnionWithAsymmetric2000.purs) | 16.57 μs |
| ↳ /C | — |
| ↳ /JS | 0.010x |
| [ast/traverse-state-2000](src/core/Test/AstTraverseState2000/AstTraverseState2000.purs) | 14.73 μs |
| ↳ /C | — |
| ↳ /JS | 0.046x |
| [list/sort-guard-struct-1000](src/core/Test/ListSortGuardStruct1000/ListSortGuardStruct1000.purs) | 5.14 μs |
| ↳ /C | — |
| ↳ /JS | 0.0059x |
| [perceus/rbtree-ck-2000](src/core/Test/PerceusRBTreeCk2000/PerceusRBTreeCk2000.purs) | 75.37 μs |
| ↳ /C | — |
| ↳ /JS | 0.086x |
| [perceus/deriv-6](src/core/Test/PerceusDeriv6/PerceusDeriv6.purs) | 62.87 μs |
| ↳ /C | — |
| ↳ /JS | 0.13x |
| [perceus/cfold-12](src/core/Test/PerceusCFold12/PerceusCFold12.purs) | 169.22 μs |
| ↳ /C | — |
| ↳ /JS | 0.32x |
| [perceus/nqueens-9](src/core/Test/PerceusNQueens9/PerceusNQueens9.purs) | 330.94 μs |
| ↳ /C | — |
| ↳ /JS | 0.15x |
| [perceus/quicksort-st-4000](src/core/Test/PerceusQuicksortST4000/PerceusQuicksortST4000.purs) | 70.57 μs |
| ↳ /C | — |
| ↳ /JS | 0.0077x |
| [vm/stack-machine-5000](src/core/Test/VmStackMachine5000/VmStackMachine5000.purs) | 5.69 μs |
| ↳ /C | — |
| ↳ /JS | 0.0060x |
| [vm/brainfuck-interp](src/core/Test/VmBrainfuckInterp/VmBrainfuckInterp.purs) | 36.98 μs |
| ↳ /C | — |
| ↳ /JS | 0.013x |
| [dsl/expr-eval-500](src/core/Test/DslExprEval500/DslExprEval500.purs) | 47.95 μs |
| ↳ /C | — |
| ↳ /JS | 0.032x |
| [dsl/regex-deriv-500](src/core/Test/DslRegexDeriv500/DslRegexDeriv500.purs) | 122.44 μs |
| ↳ /C | — |
| ↳ /JS | 0.079x |
| [dsl/free-run-2000](src/core/Test/DslFreeRun2000/DslFreeRun2000.purs) | 5.40 μs |
| ↳ /C | — |
| ↳ /JS | 0.027x |
| [dp/edit-distance-80](src/core/Test/DpEditDistance80/DpEditDistance80.purs) | 11.21 μs |
| ↳ /C | — |
| ↳ /JS | 0.0031x |
| [dp/matrix-chain-40](src/core/Test/DpMatrixChain40/DpMatrixChain40.purs) | 3.82 μs |
| ↳ /C | — |
| ↳ /JS | 0.0022x |
| [dp/wildcard-match-100](src/core/Test/DpWildcardMatch100/DpWildcardMatch100.purs) | 40.09 μs |
| ↳ /C | — |
| ↳ /JS | 0.0080x |
| [sim/game-of-life-32](src/core/Test/SimGameOfLife32/SimGameOfLife32.purs) | 26.43 μs |
| ↳ /C | — |
| ↳ /JS | 0.0025x |
| [game/sudoku-solver](src/core/Test/GameSudokuSolver/GameSudokuSolver.purs) | 37.89 μs |
| ↳ /C | — |
| ↳ /JS | 0.0074x |
| [graph/grid-dijkstra-24](src/core/Test/GraphGridDijkstra24/GraphGridDijkstra24.purs) | 5.76 μs |
| ↳ /C | — |
| ↳ /JS | 0.0052x |
| [graph/kruskal-uf-1000](src/core/Test/GraphKruskalUf1000/GraphKruskalUf1000.purs) | 53.86 μs |
| ↳ /C | — |
| ↳ /JS | 0.042x |
| [graph/huffman-tree-1000](src/core/Test/GraphHuffmanTree1000/GraphHuffmanTree1000.purs) | 4.21 μs |
| ↳ /C | — |
| ↳ /JS | 0.011x |
| [graph/word-ladder-bfs](src/core/Test/GraphWordLadderBfs/GraphWordLadderBfs.purs) | 3.73 μs |
| ↳ /C | — |
| ↳ /JS | 0.0053x |
| [geom/rect-sweep-500](src/core/Test/GeomRectSweep500/GeomRectSweep500.purs) | 20.22 μs |
| ↳ /C | — |
| ↳ /JS | 0.0065x |
| [cache/lru-2000](src/core/Test/CacheLru2000/CacheLru2000.purs) | 3.98 μs |
| ↳ /C | — |
| ↳ /JS | 0.0074x |
| [cache/lfu-2000](src/core/Test/CacheLfu2000/CacheLfu2000.purs) | 8.97 μs |
| ↳ /C | — |
| ↳ /JS | 0.015x |
| [trie/prefix-scores-1000](src/core/Test/TriePrefixScores1000/TriePrefixScores1000.purs) | 7.03 μs |
| ↳ /C | — |
| ↳ /JS | 0.0043x |
| [bits/bloom-filter-5000](src/core/Test/BitsBloomFilter5000/BitsBloomFilter5000.purs) | 4.98 μs |
| ↳ /C | — |
| ↳ /JS | 0.0040x |
| [algo/sliding-window-5000](src/core/Test/AlgoSlidingWindow5000/AlgoSlidingWindow5000.purs) | 18.21 μs |
| ↳ /C | — |
| ↳ /JS | 0.0062x |
| [num/dot-product-5000](src/core/Test/NumDotProduct5000/NumDotProduct5000.purs) | 10.30 μs |
| ↳ /C | — |
| ↳ /JS | 0.017x |
| [num/n-body-50](src/core/Test/NumNBody50/NumNBody50.purs) | 19.79 μs |
| ↳ /C | — |
| ↳ /JS | 0.031x |
| [num/kmeans-200](src/core/Test/NumKMeans200/NumKMeans200.purs) | 8.38 μs |
| ↳ /C | — |
| ↳ /JS | 0.0028x |
| [num/image-blur-32](src/core/Test/NumImageBlur32/NumImageBlur32.purs) | 2.26 μs |
| ↳ /C | — |
| ↳ /JS | 0.0033x |
| [num/matmul-24](src/core/Test/NumMatMul24/NumMatMul24.purs) | 2.74 μs |
| ↳ /C | — |
| ↳ /JS | 0.0023x |
| [text/json-printer-500](src/core/Test/TextJsonPrinter500/TextJsonPrinter500.purs) | 25.61 μs |
| ↳ /C | — |
| ↳ /JS | 0.21x |
| [text/json-diff-200](src/core/Test/TextJsonDiff200/TextJsonDiff200.purs) | 14.18 μs |
| ↳ /C | — |
| ↳ /JS | 0.065x |
| [text/csv-report-500](src/core/Test/TextCsvReport500/TextCsvReport500.purs) | 6.71 μs |
| ↳ /C | — |
| ↳ /JS | 0.015x |
| [text/markdown-render-200](src/core/Test/TextMarkdownRender200/TextMarkdownRender200.purs) | 34.70 μs |
| ↳ /C | — |
| ↳ /JS | 0.14x |
| [text/lz77-rle-1000](src/core/Test/TextLz77Rle1000/TextLz77Rle1000.purs) | 6.80 μs |
| ↳ /C | — |
| ↳ /JS | 0.012x |
| [app/inventory-reducer-2000](src/core/Test/AppInventoryReducer2000/AppInventoryReducer2000.purs) | 11.80 μs |
| ↳ /C | — |
| ↳ /JS | 0.022x |
| [app/order-book-1000](src/core/Test/AppOrderBook1000/AppOrderBook1000.purs) | 9.15 μs |
| ↳ /C | — |
| ↳ /JS | 0.033x |
| [app/bank-ledger-2000](src/core/Test/AppBankLedger2000/AppBankLedger2000.purs) | 22.55 μs |
| ↳ /C | — |
| ↳ /JS | 0.022x |
| [app/sales-join-1000](src/core/Test/AppSalesJoin1000/AppSalesJoin1000.purs) | 2.41 μs |
| ↳ /C | — |
| ↳ /JS | 0.0073x |
| [app/spreadsheet-eval-200](src/core/Test/AppSpreadsheetEval200/AppSpreadsheetEval200.purs) | 1.29 μs |
| ↳ /C | — |
| ↳ /JS | 0.013x |
| [optics/profunctor-lens-2000](src/core/Test/OpticsProfunctor2000/OpticsProfunctor2000.purs) | 24.16 μs |
| ↳ /C | — |
| ↳ /JS | 0.0024x |
| [mtl/tagless-appm-2000](src/core/Test/MtlTaglessAppM2000/MtlTaglessAppM2000.purs) | 8.72 μs |
| ↳ /C | — |
| ↳ /JS | 0.011x |
| [rowtolist/record-codec-2000](src/core/Test/RowToListCodec2000/RowToListCodec2000.purs) | 62.75 μs |
| ↳ /C | — |
| ↳ /JS | 0.026x |
| [variant/open-dispatch-2000](src/core/Test/VariantDispatch2000/VariantDispatch2000.purs) | 32.86 μs |
| ↳ /C | — |
| ↳ /JS | 0.017x |
| [fold/existential-stream-2000](src/core/Test/FoldStream2000/FoldStream2000.purs) | 218.50 μs |
| ↳ /C | — |
| ↳ /JS | 0.048x |
| [array/record-pipeline](src/core/Test/ArrayRecordPipeline/ArrayRecordPipeline.purs) | 42.57 μs |
| ↳ /C | — |
| ↳ /JS | 0.059x |
| [crypto/sha3-256](src/core/Test/CryptoSha3256/CryptoSha3256.purs) | 27.11 μs |
| ↳ /C | — |
| ↳ /JS | 0.20x |
| **Total** | <strong>25.10 ms</strong> |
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

</details>

### Adaptive Multi-Core & GPU Scaling

**Adaptive scaling tests (`src/scaling/`)** measure how **100% standard, pure PureScript** (zero FFI, zero thread or GPU annotations) automatically scales from 1 CPU core (small inputs) to multi-core CPU (medium inputs) and Metal GPU via embedded WGSL ([purwgsl](https://github.com/0x000000000000000000001/purwgsl)) on large dense workloads. See [docs/scaling-guide.md](docs/scaling-guide.md) for tier architecture, extended backend notes, and guardrails.

#### Scaling Results

![Adaptive scaling benchmarks total execution time (lower is better, log scale)](docs/assets/charts/scaling.svg?v=a98f1e6c)

![Adaptive scaling benchmarks ratio vs C (lower is better, log scale)](docs/assets/charts/scaling-ratio-c.svg?v=95c4b69f)

![Adaptive scaling benchmarks ratio vs JS (lower is better, log scale)](docs/assets/charts/scaling-ratio-js.svg?v=22e17812)

<details>
<summary>Detailed results</summary>

Benchmark | Tier (`purust`) | Hand-written PureScript<br>↓<br>[Arista](https://github.com/aristanetworks/purescript-backend-optimizer)<br>↓<br>JS (V8 1c) | Hand-written C<br>↓<br>clang -O3 (1c) | Hand-written PureScript<br>↓<br>[gopurs](https://github.com/0x000000000000000000001/gopurs)<br>↓<br>Go (1c) | Hand-written PureScript<br>↓<br>[gopurs](https://github.com/0x000000000000000000001/gopurs)<br>↓<br>Go (auto) | Hand-written PureScript<br>↓<br>[purust](https://github.com/0x000000000000000000001/purust)<br>↓<br>Rust (1c) | Hand-written PureScript<br>↓<br>[purust](https://github.com/0x000000000000000000001/purust)<br>↓<br>Rust (auto, no GPU) | Hand-written PureScript<br>↓<br>[purust](https://github.com/0x000000000000000000001/purust) + [purwgsl](https://github.com/0x000000000000000000001/purwgsl)<br>↓<br>Rust + WGSL (auto)
--- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---:
| `gameoflife/small` | 1c | 115.47 μs | 6.00 μs | 23.82 μs | 23.67 μs (1c) | 5.77 μs | 5.90 μs | **5.86 μs** |
| ↳ /C | - | 19.25x | - | 3.97x | 3.95x | 0.96x | 0.98x | 0.98x |
| ↳ /JS | - | - | 0.052x | 0.21x | 0.21x | 0.050x | 0.051x | 0.051x |
| `gameoflife/mid` | 14c CPU | 976.32 ms | 52.34 ms | 204.50 ms | **1.54 ms** (Metal GPU) | 54.98 ms | 6.02 ms | **5.71 ms** |
| ↳ /C | - | 18.65x | - | 3.91x | 0.029x | 1.05x | 0.12x | 0.11x |
| ↳ /JS | - | - | 0.054x | 0.21x | 0.0016x | 0.056x | 0.0062x | 0.0059x |
| `gameoflife/big` | Metal GPU | 119.13 s | 6.65 s | 26.32 s | **27.42 ms** (Metal GPU + CPU-par) | 7.01 s | 712.39 ms | **28.73 ms** |
| ↳ /C | - | 17.92x | - | 3.96x | 0.0041x | 1.05x | 0.11x | 0.0043x |
| ↳ /JS | - | - | 0.056x | 0.22x | 0.00023x | 0.059x | 0.0060x | 0.00024x |
| `mandelbrot/small` | 1c | 21.57 μs | 5.51 μs | 9.64 μs | 9.73 μs (1c) | 6.88 μs | 7.07 μs | **7.74 μs** |
| ↳ /C | - | 3.91x | - | 1.75x | 1.76x | 1.25x | 1.28x | 1.40x |
| ↳ /JS | - | - | 0.26x | 0.45x | 0.45x | 0.32x | 0.33x | 0.36x |
| `mandelbrot/mid` | 14c CPU | 27.16 ms | 29.71 ms | 37.60 ms | **2.62 ms** (Metal GPU) | 29.80 ms | 3.25 ms | **3.37 ms** |
| ↳ /C | - | 0.91x | - | 1.27x | 0.088x | 1.00x | 0.11x | 0.11x |
| ↳ /JS | - | - | 1.09x | 1.38x | 0.096x | 1.10x | 0.12x | 0.12x |
| `mandelbrot/big` | Metal GPU | 3.51 s | 3.92 s | 4.78 s | 15.47 ms (Metal GPU) | 3.80 s | 413.69 ms | **15.43 ms** |
| ↳ /C | - | 0.90x | - | 1.22x | 0.0039x | 0.97x | 0.11x | 0.0039x |
| ↳ /JS | - | - | 1.12x | 1.36x | 0.0044x | 1.08x | 0.12x | 0.0044x |
| `merkle/small` | 1c | 43.72 μs | 14.05 μs | 56.39 μs | 58.47 μs (1c) | 20.18 μs | 21.06 μs | **20.72 μs** |
| ↳ /C | - | 3.11x | - | 4.01x | 4.16x | 1.44x | 1.50x | 1.48x |
| ↳ /JS | - | - | 0.32x | 1.29x | 1.34x | 0.46x | 0.48x | 0.47x |
| `merkle/mid` | 14c CPU | 9.03 ms | 3.59 ms | 14.39 ms | 3.52 ms (Metal GPU + CPU-par) | 5.23 ms | 991.02 μs | **932.96 μs** |
| ↳ /C | - | 2.51x | - | 4.00x | 0.98x | 1.45x | 0.28x | 0.26x |
| ↳ /JS | - | - | 0.40x | 1.59x | 0.39x | 0.58x | 0.11x | 0.10x |
| `merkle/big` | Metal GPU + CPU-par | 8.94 s | 3.64 s | 14.79 s | 78.03 ms (Metal GPU + CPU-par) | 5.41 s | 579.76 ms | **32.00 ms** |
| ↳ /C | - | 2.45x | - | 4.06x | 0.021x | 1.48x | 0.16x | 0.0088x |
| ↳ /JS | - | - | 0.41x | 1.66x | 0.0087x | 0.61x | 0.065x | 0.0036x |
| `f64-wave/small` | 1c | 10.59 μs | 1.30 μs | 4.04 μs | **4.07 μs** (1c) | 4.55 μs | 4.93 μs | **4.62 μs** |
| ↳ /C | - | 8.16x | - | 3.11x | 3.14x | 3.51x | 3.80x | 3.56x |
| ↳ /JS | - | - | 0.12x | 0.38x | 0.38x | 0.43x | 0.47x | 0.44x |
| `f64-wave/mid` | 14c CPU | 769.74 μs | 112.67 μs | 368.57 μs | 100.52 μs (14c CPU) | 470.94 μs | 103.06 μs | **95.63 μs** |
| ↳ /C | - | 6.83x | - | 3.27x | 0.89x | 4.18x | 0.91x | 0.85x |
| ↳ /JS | - | - | 0.15x | 0.48x | 0.13x | 0.61x | 0.13x | 0.12x |
| `f64-wave/big` | 14c CPU | 45.01 ms | 5.88 ms | 18.56 ms | **2.55 ms** (14c CPU) | 23.55 ms | 2.87 ms | **3.00 ms** |
| ↳ /C | - | 7.66x | - | 3.16x | 0.43x | 4.01x | 0.49x | 0.51x |
| ↳ /JS | - | - | 0.13x | 0.41x | 0.057x | 0.52x | 0.064x | 0.067x |
| **Total** | - | <strong>132.64 s</strong> | <strong>14.30 s</strong> | <strong>46.17 s</strong> | <strong>131.35 ms</strong> | <strong>16.33 s</strong> | <strong>1.72 s</strong> | <strong>89.31 ms</strong> |
| ↳ /C | - | <strong>9.27x</strong> | - | <strong>3.23x</strong> | <strong>0.0092x</strong> | <strong>1.14x</strong> | <strong>0.12x</strong> | <strong>0.0062x</strong> |
| ↳ μ/C | - | <strong>7.69x</strong> | - | <strong>3.14x</strong> | <strong>1.29x</strong> | <strong>1.86x</strong> | <strong>0.82x</strong> | <strong>0.77x</strong> |
| ↳ Q₂/C | - | <strong>5.37x</strong> | - | <strong>3.59x</strong> | <strong>0.66x</strong> | <strong>1.34x</strong> | <strong>0.38x</strong> | <strong>0.38x</strong> |
| ↳ Q₄/C | - | <strong>19.25x</strong> | - | <strong>4.06x</strong> | <strong>4.16x</strong> | <strong>4.18x</strong> | <strong>3.80x</strong> | <strong>3.56x</strong> |
| ↳ G/C | - | <strong>4.85x</strong> | - | <strong>2.90x</strong> | <strong>0.24x</strong> | <strong>1.58x</strong> | <strong>0.41x</strong> | <strong>0.18x</strong> |
| ↳ /JS | - | - | <strong>0.11x</strong> | <strong>0.35x</strong> | <strong>0.00099x</strong> | <strong>0.12x</strong> | <strong>0.013x</strong> | <strong>0.00067x</strong> |
| ↳ μ/JS | - | - | <strong>0.35x</strong> | <strong>0.80x</strong> | <strong>0.26x</strong> | <strong>0.49x</strong> | <strong>0.16x</strong> | <strong>0.15x</strong> |
| ↳ Q₂/JS | - | - | <strong>0.20x</strong> | <strong>0.46x</strong> | <strong>0.11x</strong> | <strong>0.49x</strong> | <strong>0.11x</strong> | <strong>0.085x</strong> |
| ↳ Q₄/JS | - | - | <strong>1.12x</strong> | <strong>1.66x</strong> | <strong>1.34x</strong> | <strong>1.10x</strong> | <strong>0.48x</strong> | <strong>0.47x</strong> |
| ↳ G/JS | - | - | <strong>0.21x</strong> | <strong>0.60x</strong> | <strong>0.049x</strong> | <strong>0.33x</strong> | <strong>0.084x</strong> | <strong>0.038x</strong> |

</details>

#### Bend 2 GPU Comparison

![Adaptive scaling vs Bend 2 on official big sizes total execution time (lower is better, log scale)](docs/assets/charts/scaling-bend2.svg?v=25ce1c39)

![Adaptive scaling vs Bend 2 on official big sizes ratio vs C (lower is better, log scale)](docs/assets/charts/scaling-bend2-ratio-c.svg?v=01d808d9)

<details>
<summary>Detailed results</summary>

Benchmark (`big`) | Checksum | Hand-written C<br>↓<br>clang -O3 (1c) | Hand-written PureScript<br>↓<br>[gopurs](https://github.com/0x000000000000000000001/gopurs)<br>↓<br>M4 Pro Metal | Hand-written PureScript<br>↓<br>[purust](https://github.com/0x000000000000000000001/purust) + [purwgsl](https://github.com/0x000000000000000000001/purwgsl)<br>↓<br>M4 Pro Metal | [Bend 2](https://github.com/bendlang/bend)<br>↓<br>GPU (pinned M4) | [Bend 2](https://github.com/bendlang/bend)<br>↓<br>GPU (pinned M4 Max)
--- | ---: | ---: | ---: | ---: | ---: | ---:
| `gameoflife/big` | `2016151040` | 6.65 s | **27.42 ms** | 28.73 ms | 85 ms | 63 ms |
| ↳ /C | - | - | 0.0041x | 0.0043x | 0.013x | 0.0095x |
| `mandelbrot/big` | `3101455856` | 3.92 s | 15.47 ms | **15.43 ms** | 67 ms | 57 ms |
| ↳ /C | - | - | 0.0039x | 0.0039x | 0.017x | 0.015x |
| `merkle/big` | `3104235417` | 3.64 s | 78.03 ms | **32.00 ms** | 80 ms | 71 ms |
| ↳ /C | - | - | 0.021x | 0.0088x | 0.022x | 0.019x |
| **Total** | - | <strong>14211.78 ms</strong> | <strong>120.92 ms</strong> | <strong>76.16 ms</strong> | <strong>232 ms</strong> | <strong>191 ms</strong> |
| ↳ /C | - | - | <strong>0.0085x</strong> | <strong>0.0054x</strong> | <strong>0.016x</strong> | <strong>0.013x</strong> |
| ↳ μ/C | - | - | <strong>0.0098x</strong> | <strong>0.0057x</strong> | <strong>0.017x</strong> | <strong>0.015x</strong> |
| ↳ Q₂/C | - | - | <strong>0.0041x</strong> | <strong>0.0043x</strong> | <strong>0.017x</strong> | <strong>0.015x</strong> |
| ↳ Q₄/C | - | - | <strong>0.021x</strong> | <strong>0.0088x</strong> | <strong>0.022x</strong> | <strong>0.019x</strong> |
| ↳ G/C | - | - | <strong>0.0070x</strong> | <strong>0.0053x</strong> | <strong>0.017x</strong> | <strong>0.014x</strong> |

</details>

#### Bend 2 Full Suite (16/16)

![Bend 2 full 16/16 runtime suite total execution time (lower is better, log scale)](docs/assets/charts/scaling-bend2-16.svg?v=57f0a787)

![Bend 2 full 16/16 runtime suite ratio vs C (lower is better, log scale)](docs/assets/charts/scaling-bend2-16-ratio-c.svg?v=f642da83)

<details>
<summary>Detailed results</summary>

Benchmark (`big`) | Checksum | Tier (`purust`) | Hand-written PureScript<br>↓<br>[Arista](https://github.com/aristanetworks/purescript-backend-optimizer)<br>↓<br>JS (V8 1c) | Hand-written C<br>↓<br>clang -O3 (1c) | Hand-written PureScript<br>↓<br>[gopurs](https://github.com/0x000000000000000000001/gopurs)<br>↓<br>Go (1c) | Hand-written PureScript<br>↓<br>[gopurs](https://github.com/0x000000000000000000001/gopurs)<br>↓<br>Go (auto) | Hand-written PureScript<br>↓<br>[purust](https://github.com/0x000000000000000000001/purust)<br>↓<br>Rust (1c) | Hand-written PureScript<br>↓<br>[purust](https://github.com/0x000000000000000000001/purust)<br>↓<br>Rust (auto, no GPU) | Hand-written PureScript<br>↓<br>[purust](https://github.com/0x000000000000000000001/purust) + [purwgsl](https://github.com/0x000000000000000000001/purwgsl)<br>↓<br>Rust + WGSL (auto) | [Bend 2](https://github.com/bendlang/bend)<br>↓<br>M4 Max (pinned)
--- | ---: | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---:
| [`bfs`](src/scaling/bend2-16/Bfs.purs) | `651176970` | 14c CPU | 40.86 s | 3.57 s | 14.24 s | 2.25 s (14c CPU) | 5.27 s | 488.16 ms | **497.35 ms** | 207 ms (GPU) |
| ↳ /C | - | - | 11.45x | - | 3.99x | 0.63x | 1.48x | 0.14x | 0.14x | 0.058x |
| [`editdist`](src/scaling/bend2-16/EditDist.purs) | `2229810577` | 14c CPU | 61.81 s | 2.00 s | 15.13 s | 1.89 s (14c CPU) | 3.20 s | 313.52 ms | **317.69 ms** | 144 ms (GPU) |
| ↳ /C | - | - | 30.94x | - | 7.57x | 0.95x | 1.60x | 0.16x | 0.16x | 0.072x |
| [`gameoflife`](src/scaling/bend2-16/GameOfLife.purs) | `2016151040` | Metal GPU | > 75 s (cap) | 6.84 s | 26.60 s | **27.25 ms** (Metal GPU + CPU-par) | 6.96 s | 680.15 ms | **29.50 ms** | 63 ms (GPU) |
| ↳ /C | - | - | - | - | 3.89x | 0.0040x | 1.02x | 0.099x | 0.0043x | 0.0092x |
| [`hashmap`](src/scaling/bend2-16/HashMap.purs) | `1307803744` | 14c CPU | 7.03 s | 623.80 ms | 3.10 s | 1.61 s (14c CPU) | 837.76 ms | 83.16 ms | **84.51 ms** | 238 ms (CPU) |
| ↳ /C | - | - | 11.27x | - | 4.97x | 2.59x | 1.34x | 0.13x | 0.14x | 0.38x |
| [`kmeans`](src/scaling/bend2-16/KMeans.purs) | `1616398086` | 14c CPU | > 75 s (cap) | 3.13 s | 19.20 s | 1.99 s (14c CPU) | 3.99 s | 437.23 ms | **435.52 ms** | 191 ms (GPU) |
| ↳ /C | - | - | - | - | 6.14x | 0.64x | 1.28x | 0.14x | 0.14x | 0.061x |
| [`lexer`](src/scaling/bend2-16/Lexer.purs) | `2401049475` | 14c CPU | 21.62 s | 1.01 s | 7.73 s | 2.03 s (14c CPU) | 2.29 s | 221.28 ms | **216.71 ms** | 198 ms (CPU) |
| ↳ /C | - | - | 21.42x | - | 7.66x | 2.01x | 2.26x | 0.22x | 0.21x | 0.20x |
| [`mandelbrot`](src/scaling/bend2-16/Mandelbrot.purs) | `3101455856` | Metal GPU | 3.88 s | 3.75 s | 4.98 s | 16.92 ms (Metal GPU) | 3.70 s | 382.59 ms | **16.66 ms** | 57 ms (GPU) |
| ↳ /C | - | - | 1.04x | - | 1.33x | 0.0045x | 0.99x | 0.10x | 0.0044x | 0.015x |
| [`merkle`](src/scaling/bend2-16/Merkle.purs) | `3104235417` | Metal GPU + CPU-par | 8.46 s | 4.96 s | 15.32 s | 83.17 ms (Metal GPU + CPU-par) | 5.34 s | 532.72 ms | **31.98 ms** | 71 ms (GPU) |
| ↳ /C | - | - | 1.71x | - | 3.09x | 0.017x | 1.08x | 0.11x | 0.0065x | 0.014x |
| [`nbody`](src/scaling/bend2-16/NBody.purs) | `3516450380` | Metal GPU | > 75 s (cap) | 5.88 s | 4.90 s | 638.72 ms (14c CPU) | 5.06 s | 498.16 ms | **14.14 ms** | 59 ms (GPU) |
| ↳ /C | - | - | - | - | 0.83x | 0.11x | 0.86x | 0.085x | 0.0024x | 0.010x |
| [`queens`](src/scaling/bend2-16/Queens.purs) | `2063750025` | 14c CPU | 17.44 s | 3.62 s | 4.41 s | 533.53 ms (14c CPU) | 3.73 s | 357.39 ms | **365.62 ms** | 455 ms (CPU) |
| ↳ /C | - | - | 4.82x | - | 1.22x | 0.15x | 1.03x | 0.099x | 0.10x | 0.13x |
| [`raytrace`](src/scaling/bend2-16/Raytrace.purs) | `1924309504` | Metal GPU | > 75 s (cap) | 4.54 s | 11.27 s | 1.28 s (14c CPU) | 3.94 s | 439.70 ms | **78.64 ms** | 151 ms (GPU) |
| ↳ /C | - | - | - | - | 2.48x | 0.28x | 0.87x | 0.097x | 0.017x | 0.033x |
| [`symreg`](src/scaling/bend2-16/SymReg.purs) | `2383953211` | 14c CPU | 14.19 s | 2.18 s | 3.33 s | 376.51 ms (14c CPU) | 2.45 s | 240.98 ms | **241.49 ms** | 266 ms (CPU) |
| ↳ /C | - | - | 6.50x | - | 1.52x | 0.17x | 1.12x | 0.11x | 0.11x | 0.12x |
| [`terrain`](src/scaling/bend2-16/Terrain.purs) | `2572468224` | 14c CPU | 67.74 s | 3.95 s | 6.27 s | 978.30 ms (14c CPU) | 4.60 s | 440.75 ms | **447.53 ms** | 106 ms (GPU) |
| ↳ /C | - | - | 17.14x | - | 1.59x | 0.25x | 1.17x | 0.11x | 0.11x | 0.027x |
| [`tree-bitonic`](src/scaling/bend2-16/TreeBitonic.purs) | `3787129428` | 14c CPU | 69.76 s | 5.86 s | 38.88 s | 12.88 s (14c CPU) | 29.21 s | 6.17 s | **6.07 s** | 450 ms (GPU) |
| ↳ /C | - | - | 11.90x | - | 6.63x | 2.20x | 4.98x | 1.05x | 1.04x | 0.077x |
| [`tree-matmul`](src/scaling/bend2-16/TreeMatMul.purs) | `3797651056` | 14c CPU | 21.13 s | 2.89 s | 8.95 s | 1.81 s (14c CPU) | 4.64 s | 589.86 ms | **567.28 ms** | 226 ms (CPU) |
| ↳ /C | - | - | 7.32x | - | 3.10x | 0.63x | 1.61x | 0.20x | 0.20x | 0.078x |
| [`tree-radix`](src/scaling/bend2-16/TreeRadix.purs) | `1998173798` | 1c | 7.95 s | 3.69 s | 5.22 s | **1.48 s** (14c CPU) | 2.29 s | 2.54 s | **2.52 s** | 314 ms (GPU) |
| ↳ /C | - | - | 2.16x | - | 1.41x | 0.40x | 0.62x | 0.69x | 0.68x | 0.085x |
| **Total** | - | - | <strong>> 600 s</strong> (n=12/16) | <strong>58.48 s</strong> | <strong>189.51 s</strong> | <strong>29.89 s</strong> | <strong>87.51 s</strong> | <strong>14.42 s</strong> | <strong>11.94 s</strong> | <strong>3.20 s</strong> |
| ↳ /C | - | - | - | - | <strong>3.24x</strong> | <strong>0.51x</strong> | <strong>1.50x</strong> | <strong>0.25x</strong> | <strong>0.20x</strong> | <strong>0.055x</strong> |
| ↳ μ/C | - | - | - | - | <strong>3.59x</strong> | <strong>0.69x</strong> | <strong>1.46x</strong> | <strong>0.22x</strong> | <strong>0.19x</strong> | <strong>0.085x</strong> |
| ↳ Q₂/C | - | - | - | - | <strong>3.09x</strong> | <strong>0.34x</strong> | <strong>1.14x</strong> | <strong>0.12x</strong> | <strong>0.12x</strong> | <strong>0.067x</strong> |
| ↳ Q₄/C | - | - | - | - | <strong>7.66x</strong> | <strong>2.59x</strong> | <strong>4.98x</strong> | <strong>1.05x</strong> | <strong>1.04x</strong> | <strong>0.38x</strong> |
| ↳ G/C | - | - | - | - | <strong>2.86x</strong> | <strong>0.23x</strong> | <strong>1.28x</strong> | <strong>0.16x</strong> | <strong>0.064x</strong> | <strong>0.052x</strong> |

</details>

#### SHA3-256 (0-FFI)

![SHA3-256 pure PureScript total execution time (lower is better, log scale)](docs/assets/charts/scaling-sha3.svg?v=cd5ebdbf)

![SHA3-256 pure PureScript ratio vs JS (lower is better, log scale)](docs/assets/charts/scaling-sha3-ratio-js.svg?v=40af7517)

<details>
<summary>Detailed results</summary>

Workload | Tier (`purust`) | Hand-written PureScript<br>↓<br>[Arista](https://github.com/aristanetworks/purescript-backend-optimizer)<br>↓<br>JS (V8 1c) | Hand-written PureScript<br>↓<br>[gopurs](https://github.com/0x000000000000000000001/gopurs)<br>↓<br>Go (1c) | Hand-written PureScript<br>↓<br>[gopurs](https://github.com/0x000000000000000000001/gopurs)<br>↓<br>Go (auto) | Hand-written PureScript<br>↓<br>[purust](https://github.com/0x000000000000000000001/purust)<br>↓<br>Rust (1c) | Hand-written PureScript<br>↓<br>[purust](https://github.com/0x000000000000000000001/purust)<br>↓<br>Rust (auto)
--- | --- | ---: | ---: | ---: | ---: | ---:
| [`stream/64k` (64 KiB)](src/scaling/showcase-sha3/ShowcaseSha3.purs) | 1c | 87.32 ms (0.72 MB/s) | 3.52 ms (17.75 MB/s) | 3.52 ms (17.74 MB/s) | 1.25 ms (49.85 MB/s) | **1.24 ms (50.25 MB/s)** |
| ↳ /JS | - | - | 0.040x | 0.040x | 0.014x | 0.014x |
| [`stream/1m` (1 MiB)](src/scaling/showcase-sha3/ShowcaseSha3.purs) | 1c | 1.25 s (0.80 MB/s) | 56.89 ms (17.58 MB/s) | 57.35 ms (17.44 MB/s) | **19.85 ms (50.38 MB/s)** | 19.87 ms (50.32 MB/s) |
| ↳ /JS | - | - | 0.045x | 0.046x | 0.016x | 0.016x |
| [`batch/small` (16 x 64B)](src/scaling/showcase-sha3/ShowcaseSha3.purs) | 1c | 2.75 ms (0.36 MB/s) | 135.77 μs (7.19 MB/s) | 140.59 μs (6.95 MB/s) | 67.23 μs (14.53 MB/s) | **67.14 μs (14.55 MB/s)** |
| ↳ /JS | - | - | 0.049x | 0.051x | 0.024x | 0.024x |
| [`batch/mid` (512 x 64B)](src/scaling/showcase-sha3/ShowcaseSha3.purs) | 14c CPU | 84.13 ms (0.37 MB/s) | 4.18 ms (7.48 MB/s) | 879.71 μs (35.52 MB/s) | 2.06 ms (15.14 MB/s) | **639.58 μs (48.86 MB/s)** |
| ↳ /JS | - | - | 0.050x | 0.010x | 0.025x | 0.0076x |
| [`batch/big` (8192 x 64B)](src/scaling/showcase-sha3/ShowcaseSha3.purs) | 14c CPU | 1.32 s (0.38 MB/s) | 67.35 ms (7.42 MB/s) | 13.97 ms (35.78 MB/s) | 33.21 ms (15.05 MB/s) | **3.75 ms (133.26 MB/s)** |
| ↳ /JS | - | - | 0.051x | 0.011x | 0.025x | 0.0028x |
| **Total** | - | <strong>2.75 s</strong> | <strong>132.07 ms</strong> | <strong>75.87 ms</strong> | <strong>56.45 ms</strong> | <strong>25.57 ms</strong> |
| ↳ /JS | - | - | <strong>0.048x</strong> | <strong>0.028x</strong> | <strong>0.021x</strong> | <strong>0.0093x</strong> |
| ↳ μ/JS | - | - | <strong>0.047x</strong> | <strong>0.032x</strong> | <strong>0.021x</strong> | <strong>0.013x</strong> |
| ↳ Q₂/JS | - | - | <strong>0.049x</strong> | <strong>0.040x</strong> | <strong>0.024x</strong> | <strong>0.014x</strong> |
| ↳ Q₄/JS | - | - | <strong>0.051x</strong> | <strong>0.051x</strong> | <strong>0.025x</strong> | <strong>0.024x</strong> |
| ↳ G/JS | - | - | <strong>0.047x</strong> | <strong>0.025x</strong> | <strong>0.020x</strong> | <strong>0.010x</strong> |

</details>

#### Linear Algebra & Vectors

![Linear algebra & vectors total execution time (lower is better, log scale)](docs/assets/charts/scaling-linalg.svg?v=314546eb)

![Linear algebra & vectors ratio vs C (lower is better, log scale)](docs/assets/charts/scaling-linalg-ratio-c.svg?v=ad894871)

![Linear algebra & vectors ratio vs JS (lower is better, log scale)](docs/assets/charts/scaling-linalg-ratio-js.svg?v=671a8ede)

<details>
<summary>Detailed results</summary>

Benchmark | Tier (`purust`) | Hand-written PureScript<br>↓<br>[Arista](https://github.com/aristanetworks/purescript-backend-optimizer)<br>↓<br>JS (V8 1c) | Hand-written C<br>↓<br>clang -O3 (1c) | Hand-written PureScript<br>↓<br>[gopurs](https://github.com/0x000000000000000000001/gopurs)<br>↓<br>Go (1c) | Hand-written PureScript<br>↓<br>[gopurs](https://github.com/0x000000000000000000001/gopurs)<br>↓<br>Go (auto) | Hand-written PureScript<br>↓<br>[purust](https://github.com/0x000000000000000000001/purust)<br>↓<br>Rust (1c) | Hand-written PureScript<br>↓<br>[purust](https://github.com/0x000000000000000000001/purust)<br>↓<br>Rust (auto, no GPU) | Hand-written PureScript<br>↓<br>[purust](https://github.com/0x000000000000000000001/purust) + [purwgsl](https://github.com/0x000000000000000000001/purwgsl)<br>↓<br>Rust + WGSL (auto)
--- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---:
| [`dot-int/small`](src/scaling/showcase-linalg/ShowcaseLinAlg.purs) | 1c | 9.85 μs | 0.011 μs | 0.91 μs | 0.88 μs (1c) | 0.027 μs | 0.024 μs | **0.023 μs** |
| ↳ /C | - | 879.69x | - | 81.10x | 78.20x | 2.38x | 2.16x | 2.08x |
| ↳ /JS | - | - | 0.0011x | 0.092x | 0.089x | 0.0027x | 0.0025x | 0.0024x |
| [`dot-int/mid`](src/scaling/showcase-linalg/ShowcaseLinAlg.purs) | 1c | 213.74 μs | 4.34 μs | 144.69 μs | 137.66 μs (1c) | 4.54 μs | 4.57 μs | **4.53 μs** |
| ↳ /C | - | 49.25x | - | 33.34x | 31.72x | 1.05x | 1.05x | 1.04x |
| ↳ /JS | - | - | 0.020x | 0.68x | 0.64x | 0.021x | 0.021x | 0.021x |
| [`dot-int/big`](src/scaling/showcase-linalg/ShowcaseLinAlg.purs) | 14c CPU | 10.68 ms | 296.80 μs | 9.23 ms | 8.62 ms (1c) | 293.50 μs | 154.75 μs | **151.67 μs** |
| ↳ /C | - | 35.99x | - | 31.08x | 29.03x | 0.99x | 0.52x | 0.51x |
| ↳ /JS | - | - | 0.028x | 0.86x | 0.81x | 0.027x | 0.014x | 0.014x |
| [`vec-f64/small`](src/scaling/showcase-linalg/ShowcaseLinAlg.purs) | 1c | 35.58 μs | 0.41 μs | 2.30 μs | 2.15 μs (1c) | 1.01 μs | 1.00 μs | **1.00 μs** |
| ↳ /C | - | 86.36x | - | 5.57x | 5.21x | 2.45x | 2.42x | 2.42x |
| ↳ /JS | - | - | 0.012x | 0.065x | 0.060x | 0.028x | 0.028x | 0.028x |
| [`vec-f64/mid`](src/scaling/showcase-linalg/ShowcaseLinAlg.purs) | 14c CPU | 2.45 ms | 50.00 μs | 218.93 μs | 204.14 μs (14c CPU) | 114.50 μs | 143.30 μs | **142.03 μs** |
| ↳ /C | - | 49.04x | - | 4.38x | 4.08x | 2.29x | 2.87x | 2.84x |
| ↳ /JS | - | - | 0.020x | 0.089x | 0.083x | 0.047x | 0.058x | 0.058x |
| [`vec-f64/big`](src/scaling/showcase-linalg/ShowcaseLinAlg.purs) | 14c CPU | 69.70 ms | 1.66 ms | 7.58 ms | 2.06 ms (14c CPU) | 2.30 ms | 1.15 ms | **1.15 ms** |
| ↳ /C | - | 41.94x | - | 4.56x | 1.24x | 1.38x | 0.69x | 0.69x |
| ↳ /JS | - | - | 0.024x | 0.11x | 0.030x | 0.033x | 0.016x | 0.017x |
| [`vec-f32/small`](src/scaling/showcase-linalg/ShowcaseLinAlg.purs) | 1c | 61.29 μs | 0.22 μs | 134.62 μs | 128.71 μs (1c) | 0.89 μs | 0.91 μs | **0.90 μs** |
| ↳ /C | - | 278.58x | - | 611.93x | 585.03x | 4.04x | 4.14x | 4.08x |
| ↳ /JS | - | - | 0.0036x | 2.20x | 2.10x | 0.015x | 0.015x | 0.015x |
| [`vec-f32/mid`](src/scaling/showcase-linalg/ShowcaseLinAlg.purs) | 14c CPU | 4.25 ms | 28.30 μs | 17.75 ms | 3.35 ms (14c CPU) | 51.28 μs | 93.03 μs | **83.20 μs** |
| ↳ /C | - | 150.02x | - | 627.19x | 118.45x | 1.81x | 3.29x | 2.94x |
| ↳ /JS | - | - | 0.0067x | 4.18x | 0.79x | 0.012x | 0.022x | 0.020x |
| [`vec-f32/big`](src/scaling/showcase-linalg/ShowcaseLinAlg.purs) | Metal GPU + CPU-par | 134.25 ms | 903.00 μs | 581.69 ms | 177.03 ms (14c CPU) | 1.33 ms | 1.02 ms | **2.61 ms** |
| ↳ /C | - | 148.67x | - | 644.18x | 196.05x | 1.47x | 1.13x | 2.89x |
| ↳ /JS | - | - | 0.0067x | 4.33x | 1.32x | 0.0099x | 0.0076x | 0.019x |
| [`matmul-int/small`](src/scaling/showcase-linalg/ShowcaseLinAlg.purs) | 1c | 63.99 μs | 0.75 μs | 4.72 μs | 5.26 μs (1c) | 4.64 μs | 4.68 μs | **4.91 μs** |
| ↳ /C | - | 85.32x | - | 6.29x | 7.01x | 6.19x | 6.24x | 6.55x |
| ↳ /JS | - | - | 0.012x | 0.074x | 0.082x | 0.073x | 0.073x | 0.077x |
| [`matmul-int/mid`](src/scaling/showcase-linalg/ShowcaseLinAlg.purs) | 14c CPU | 8.12 ms | 503.60 μs | 2.47 ms | 336.50 μs (14c CPU) | 2.07 ms | 246.73 μs | **273.60 μs** |
| ↳ /C | - | 16.12x | - | 4.91x | 0.67x | 4.10x | 0.49x | 0.54x |
| ↳ /JS | - | - | 0.062x | 0.30x | 0.041x | 0.25x | 0.030x | 0.034x |
| [`matmul-int/big`](src/scaling/showcase-linalg/ShowcaseLinAlg.purs) | Metal GPU | 489.03 ms | 116.18 ms | 189.60 ms | 7.27 ms (Metal GPU) | 156.15 ms | 16.30 ms | **2.90 ms** |
| ↳ /C | - | 4.21x | - | 1.63x | 0.063x | 1.34x | 0.14x | 0.025x |
| ↳ /JS | - | - | 0.24x | 0.39x | 0.015x | 0.32x | 0.033x | 0.0059x |
| [`matmul-f64/small`](src/scaling/showcase-linalg/ShowcaseLinAlg.purs) | 1c | 71.69 μs | 1.30 μs | 5.78 μs | 5.25 μs (1c) | 3.71 μs | 3.55 μs | **3.46 μs** |
| ↳ /C | - | 54.98x | - | 4.43x | 4.03x | 2.84x | 2.72x | 2.65x |
| ↳ /JS | - | - | 0.018x | 0.081x | 0.073x | 0.052x | 0.049x | 0.048x |
| [`matmul-f64/mid`](src/scaling/showcase-linalg/ShowcaseLinAlg.purs) | 14c CPU | 10.03 ms | 900.40 μs | 2.30 ms | 304.56 μs (14c CPU) | 1.49 ms | 192.69 μs | **205.67 μs** |
| ↳ /C | - | 11.14x | - | 2.55x | 0.34x | 1.65x | 0.21x | 0.23x |
| ↳ /JS | - | - | 0.090x | 0.23x | 0.030x | 0.15x | 0.019x | 0.021x |
| [`matmul-f64/big`](src/scaling/showcase-linalg/ShowcaseLinAlg.purs) | 14c CPU | 638.80 ms | 110.82 ms | 144.52 ms | 16.38 ms (14c CPU) | 118.77 ms | 16.73 ms | **16.80 ms** |
| ↳ /C | - | 5.76x | - | 1.30x | 0.15x | 1.07x | 0.15x | 0.15x |
| ↳ /JS | - | - | 0.17x | 0.23x | 0.026x | 0.19x | 0.026x | 0.026x |
| [`matmul-f32/small`](src/scaling/showcase-linalg/ShowcaseLinAlg.purs) | 1c | 129.25 μs | 1.29 μs | 223.32 μs | 226.04 μs (1c) | 3.48 μs | 3.43 μs | **3.48 μs** |
| ↳ /C | - | 100.19x | - | 173.12x | 175.22x | 2.70x | 2.66x | 2.70x |
| ↳ /JS | - | - | 0.010x | 1.73x | 1.75x | 0.027x | 0.027x | 0.027x |
| [`matmul-f32/mid`](src/scaling/showcase-linalg/ShowcaseLinAlg.purs) | 14c CPU | 26.30 ms | 847.00 μs | 119.92 ms | 32.52 ms (14c CPU) | 1.48 ms | 203.69 μs | **206.69 μs** |
| ↳ /C | - | 31.05x | - | 141.59x | 38.39x | 1.74x | 0.24x | 0.24x |
| ↳ /JS | - | - | 0.032x | 4.56x | 1.24x | 0.056x | 0.0077x | 0.0079x |
| [`matmul-f32/big`](src/scaling/showcase-linalg/ShowcaseLinAlg.purs) | Metal GPU | 1.66 s | 76.75 ms | 9.20 s | 1.88 s (14c CPU) | 92.85 ms | 9.91 ms | **3.05 ms** |
| ↳ /C | - | 21.58x | - | 119.87x | 24.49x | 1.21x | 0.13x | 0.040x |
| ↳ /JS | - | - | 0.046x | 5.56x | 1.14x | 0.056x | 0.0060x | 0.0018x |
| **Total** | - | <strong>3.05 s</strong> | <strong>308.95 ms</strong> | <strong>10.28 s</strong> | <strong>2.13 s</strong> | <strong>376.90 ms</strong> | <strong>46.16 ms</strong> | <strong>27.59 ms</strong> |
| ↳ /C | - | <strong>9.87x</strong> | - | <strong>33.26x</strong> | <strong>6.89x</strong> | <strong>1.22x</strong> | <strong>0.15x</strong> | <strong>0.089x</strong> |
| ↳ μ/C | - | <strong>113.88x</strong> | - | <strong>138.83x</strong> | <strong>72.19x</strong> | <strong>2.26x</strong> | <strong>1.74x</strong> | <strong>1.81x</strong> |
| ↳ Q₂/C | - | <strong>49.14x</strong> | - | <strong>18.69x</strong> | <strong>15.75x</strong> | <strong>1.78x</strong> | <strong>1.09x</strong> | <strong>1.56x</strong> |
| ↳ Q₄/C | - | <strong>879.69x</strong> | - | <strong>644.18x</strong> | <strong>585.03x</strong> | <strong>6.19x</strong> | <strong>6.24x</strong> | <strong>6.55x</strong> |
| ↳ G/C | - | <strong>48.68x</strong> | - | <strong>23.57x</strong> | <strong>9.26x</strong> | <strong>1.97x</strong> | <strong>0.93x</strong> | <strong>0.84x</strong> |
| ↳ /JS | - | - | <strong>0.10x</strong> | <strong>3.37x</strong> | <strong>0.70x</strong> | <strong>0.12x</strong> | <strong>0.015x</strong> | <strong>0.0090x</strong> |
| ↳ μ/JS | - | - | <strong>0.045x</strong> | <strong>1.43x</strong> | <strong>0.57x</strong> | <strong>0.076x</strong> | <strong>0.025x</strong> | <strong>0.025x</strong> |
| ↳ Q₂/JS | - | - | <strong>0.020x</strong> | <strong>0.35x</strong> | <strong>0.086x</strong> | <strong>0.040x</strong> | <strong>0.022x</strong> | <strong>0.020x</strong> |
| ↳ Q₄/JS | - | - | <strong>0.24x</strong> | <strong>5.56x</strong> | <strong>2.10x</strong> | <strong>0.32x</strong> | <strong>0.073x</strong> | <strong>0.077x</strong> |
| ↳ G/JS | - | - | <strong>0.021x</strong> | <strong>0.48x</strong> | <strong>0.19x</strong> | <strong>0.040x</strong> | <strong>0.019x</strong> | <strong>0.017x</strong> |

</details>

> [!NOTE]
> - **`C -O3 (1c)` is single-core:** hand-parallelized C (OpenMP, pthreads, or a manual Metal shader) would match Tier 2 and Tier 3 performance; the goal is reaching those speedups automatically from plain PureScript without regressing on small inputs.
> - **IEEE-754 `Number` (`f64`):** WGSL and Apple Metal run natively in `f32`, so `Number` accelerates on multi-core CPU (`f64-wave`, `vec-f64`, `matmul-f64`) while `Data.Float32` is opt-in.
> - **Zero cost when unused:** `wgpu` is only linked when GPU kernels are emitted (with silent CPU fallback when no GPU is available).
> - **Bend 2 reference figures:** pinned Bend 2 timings on M4 and M4 Max (vs Apple M4 Pro here).

### Extended benchmark results (I/O, mutability, async)

**Extended tests (`src/extended/`)** cover features shared by a smaller subset of targets (`./bin/run --x`). For example, `Aff` is supported by the JavaScript, Go, Rust and PHP backends, but not the Scheme backend.

#### Extended Results

![Extended benchmarks (I/O, mutability, async) total execution time (lower is better)](docs/assets/charts/extended.svg?v=2ac37c64)

![Extended benchmarks (I/O, mutability, async) ratio vs JS (lower is better)](docs/assets/charts/extended-ratio-js.svg?v=ac8e3870)

<details>
<summary>Detailed results</summary>

Benchmark | Hand-written PureScript<br>↓<br>[official](https://github.com/purescript/purescript)<br>↓<br>JS<br>↓<br>V8 JIT | Hand-written PureScript<br>↓<br>[Arista](https://github.com/aristanetworks/purescript-backend-optimizer)<br>↓<br>JS<br>↓<br>V8 JIT | Hand-written PureScript<br>↓<br>[iris](https://github.com/purefunctor/purescript-iris)<br>↓<br>JS<br>↓<br>V8 JIT | Hand-written PureScript<br>↓<br>[purjs](https://github.com/0x000000000000000000001/purjs)<br>↓<br>JS<br>↓<br>V8 JIT | Hand-written PureScript<br>↓<br>[gopurs](https://github.com/0x000000000000000000001/gopurs)<br>↓<br>Go<br>↓<br>go-build | Hand-written PureScript<br>↓<br>[purust](https://github.com/0x000000000000000000001/purust) (WIP)<br>↓<br>Rust<br>↓<br>rustc -O3<br>+ thin LTO | Hand-written PureScript<br>↓<br>[phpurs](https://github.com/0x000000000000000000001/phpurs)<br>↓<br>PHP 8.5<br>↓<br>Zend JIT | Hand-written PureScript<br>↓<br>[pypurs](https://github.com/0x000000000000000000001/pypurs)<br>↓<br>Python 3.13<br>↓<br>CPython
--- | --- | --- | --- | --- | --- | --- | --- | ---
|  |  |  |  |  | <div align="center">**Stable**<br>↓</div> | <div align="center">**WIP**<br>↓</div> | <div align="center">**Stable**<br>↓</div> | <div align="center">**WIP**<br>↓</div> |
[File I/O](src/extended/Test/FileOps/FileOps.purs) | 466899.83 μs | 477117.79 μs | 479575.96 μs | 444259.38 μs | 471353.92 μs | 542377.75 μs | 600872.63 μs | 578118.96 μs |
↳ /C | — | — | — | — | — | — | — | — |
↳ /JS | — | 1.02x | 1.03x | 0.95x | 1.01x | 1.16x | 1.29x | 1.24x |
[STArray Operations](src/extended/Test/STArray.purs) | 0.92 μs | 0.54 μs | 1.00 μs | 0.21 μs | 0.083 μs | 0.29 μs | 0.38 μs | 0.42 μs |
↳ /C | — | — | — | — | — | — | — | — |
↳ /JS | — | 0.59x | 1.09x | 0.23x | 0.090x | 0.32x | 0.41x | 0.45x |
[String Operations](src/extended/Test/StringOps.purs) | 256.71 μs | 232.50 μs | 232.33 μs | 186.33 μs | 85.83 μs | 414.58 μs | 132.25 μs | 1216.54 μs |
↳ /C | — | — | — | — | — | — | — | — |
↳ /JS | — | 0.91x | 0.91x | 0.73x | 0.33x | 1.61x | 0.52x | 4.74x |
[Aff Operations](src/extended/Test/AffOperations.purs) | 10125.21 μs | 11581.83 μs | 10715.62 μs | 12064.08 μs | 10254.04 μs | 10903.21 μs | 14504.33 μs | 10056.88 μs |
↳ /C | — | — | — | — | — | — | — | — |
↳ /JS | — | 1.14x | 1.06x | 1.19x | 1.01x | 1.08x | 1.43x | 0.99x |
[Parallelism](src/extended/Test/Parallelism.purs) | 14275052.04 μs | 14278260.46 μs | 14849381.29 μs | 14596432.42 μs | 655923.33 μs | 478303.67 μs | 51498132.79 μs | — |
↳ /C | — | — | — | — | — | — | — | — |
↳ /JS | — | 1.00x | 1.04x | 1.02x | 0.046x | 0.030x | 3.61x | — |
**Total Execution Time** | <strong>14752.33 ms</strong> | <strong>14767.19 ms</strong> | <strong>15339.91 ms</strong> | <strong>15052.94 ms</strong> | <strong>1137.62 ms</strong> | <strong>1032.00 ms</strong> | <strong>52113.64 ms</strong> | <strong>589.39 ms</strong> (n=4/5) |
↳ /C | — | — | — | — | — | — | — | — |
↳ μ/C | — | — | — | — | — | — | — | — |
↳ Q₂/C | — | — | — | — | — | — | — | — |
↳ Q₄/C | — | — | — | — | — | — | — | — |
↳ G/C | — | — | — | — | — | — | — | — |
↳ /JS | — | <strong>1.00x</strong> | <strong>1.04x</strong> | <strong>1.02x</strong> | <strong>0.077x</strong> | <strong>0.070x</strong> | <strong>3.53x</strong> | <strong>1.23x</strong> |
↳ μ/JS | — | <strong>0.93x</strong> | <strong>1.02x</strong> | <strong>0.82x</strong> | <strong>0.50x</strong> | <strong>0.84x</strong> | <strong>1.45x</strong> | <strong>1.86x</strong> |
↳ Q₂/JS | — | <strong>1.00x</strong> | <strong>1.04x</strong> | <strong>0.95x</strong> | <strong>0.33x</strong> | <strong>1.08x</strong> | <strong>1.29x</strong> | <strong>1.12x</strong> |
↳ Q₄/JS | — | <strong>1.14x</strong> | <strong>1.09x</strong> | <strong>1.19x</strong> | <strong>1.01x</strong> | <strong>1.61x</strong> | <strong>3.61x</strong> | <strong>4.74x</strong> |
↳ G/JS | — | <strong>0.91x</strong> | <strong>1.02x</strong> | <strong>0.72x</strong> | <strong>0.27x</strong> | <strong>0.46x</strong> | <strong>1.07x</strong> | <strong>1.27x</strong> |
</details>

> [!NOTE]
> The extended *Parallelism* row compares JavaScript's and PHP's single-thread schedulers (Node.js V8 / PHP NTS + Revolt) with the Go/Rust multicore runtimes. On single-threaded CPython 3.13 without a JIT, `pypurs` measures the 4 I/O, STArray, String, and `asyncio` `Aff` suites (`n=4/5`; `Parallelism` is excluded from the 5-test summary charts).

<a id="application-benchmark-results"></a>
### Application runtime benchmark results

**Application benchmarks (runtime)** measure execution time of real-world PureScript applications compiled to native targets vs JavaScript (V8), including each runtime's native concurrency (such as multicore goroutines/threads behind `Aff` in Go and Rust).

#### Application Results

![Application runtime benchmarks: purjs, Go & Rust vs official JS (lower is better)](docs/assets/charts/apps-go.svg?v=f6b15739)

![Application runtime benchmarks: purjs, Go & Rust vs official JS, ratio vs JS (lower is better)](docs/assets/charts/apps-go-ratio-js.svg?v=0d8b65fe)

<details>
<summary>Detailed results</summary>

App scenario | Hand-written PureScript<br>↓<br>[official](https://github.com/purescript/purescript)<br>↓<br>JS<br>↓<br>V8 JIT | Hand-written PureScript<br>↓<br>[purjs](https://github.com/0x000000000000000000001/purjs)<br>↓<br>JS<br>↓<br>V8 JIT | Hand-written PureScript<br>↓<br>[gopurs](https://github.com/0x000000000000000000001/gopurs)<br>↓<br>Go<br>↓<br>go-build | Hand-written PureScript<br>↓<br>[purust](https://github.com/0x000000000000000000001/purust)<br>↓<br>Rust<br>↓<br>rustc -O3<br>+ thin LTO
--- | --- | --- | --- | --- |
| | | | <div align="center">**WIP**<br>↓</div> | <div align="center">**WIP**<br>↓</div> |
[CST](https://github.com/natefaubion/purescript-language-cst-parser) (corpus parsing) | 63.74 ms | 35.82 ms | 76.56 ms | 59.87 ms |
↳ /JS | — | 0.56x | 1.20x | 0.94x |
[CST](https://github.com/natefaubion/purescript-language-cst-parser) (fixture parsing) | 9.15 ms | 4.98 ms | 10.04 ms | 9.31 ms |
↳ /JS | — | 0.54x | 1.10x | 1.02x |
[tidy](https://github.com/natefaubion/purescript-tidy) (parsing + formatting) | 14.83 ms | 8.06 ms | 14.60 ms | 12.22 ms |
↳ /JS | — | 0.54x | 0.98x | 0.82x |
[tidy](https://github.com/natefaubion/purescript-tidy) (10 iterations) | 315.09 ms | 249.18 ms | 149.77 ms | 132.24 ms |
↳ /JS | — | 0.79x | 0.48x | 0.42x |
[b8x](https://github.com/0x000000000000000000001/b8x.pub) (287 tests) | 11.67 s | 11.58 s | 11.68 s | 11.66 s |
↳ /JS | — | 0.99x | 1.00x | 1.00x |
[gopurs](https://github.com/0x000000000000000000001/gopurs) ([50 gopurs-* packages](#-to-go)) | 175.75 s | 146.86 s | 28.07 s | 25.54 s |
↳ /JS | — | 0.84x | 0.16x | 0.15x |
[phpurs](https://github.com/0x000000000000000000001/phpurs) ([20 projects](#-to-php)) | 47.44 s | 37.71 s | 8.12 s | 5.89 s |
↳ /JS | — | 0.79x | 0.17x | 0.12x |
**Total** | <strong>235.27 s</strong> | <strong>196.45 s</strong> | <strong>48.12 s</strong> | <strong>43.30 s</strong> |
↳ /JS | — | <strong>0.84x</strong> | <strong>0.20x</strong> | <strong>0.18x</strong> |
↳ μ/JS | — | <strong>0.72x</strong> | <strong>0.73x</strong> | <strong>0.64x</strong> |
↳ Q₂/JS | — | <strong>0.79x</strong> | <strong>0.98x</strong> | <strong>0.82x</strong> |
↳ Q₄/JS | — | <strong>0.99x</strong> | <strong>1.20x</strong> | <strong>1.02x</strong> |
↳ G/JS | — | <strong>0.71x</strong> | <strong>0.56x</strong> | <strong>0.48x</strong> |

</details>

### Rewrite benchmark results

**Rewrite benchmarks (TODO roadmap & compiler stress tests)** track real-world open-source tools rewritten in pure PureScript and measured against their original hand-written implementations. Chasing parity with battle-tested codebases (as [typurs](https://github.com/0x000000000000000000001/typurs) does against TypeScript 7, driving major improvements in `purust`) exposes structural compiler bottlenecks that micro-benchmarks miss: lexers, large ADT ASTs, arenas/ownership, bitstreams, regex engines, template compilers, and VMs. Rows marked `(TODO)` are planned targets, listed with the main compiler dimensions they stress.

#### From PHP

![Rewrite benchmarks: PureScript Go & Rust extensions vs PHP (lower is better)](docs/assets/charts/rewrites-php.svg?v=1589586c)

![Rewrite benchmarks: PureScript Go & Rust extensions vs PHP — ratio vs PHP (lower is better)](docs/assets/charts/rewrites-php-ratio-php.svg?v=d3042c91)

<details>
<summary>Detailed results</summary>

Tool | Hand-written PHP<br>↓<br>Zend / FrankenPHP | Hand-written PureScript<br>↓<br>[gopurs](https://github.com/0x000000000000000000001/gopurs)<br>↓<br>Go (FrankenPHP ext)<br>↓<br>go-build | Hand-written PureScript<br>↓<br>[purust](https://github.com/0x000000000000000000001/purust)<br>↓<br>Rust (PHP ext)<br>↓<br>cargo
--- | --- | --- | --- |
| | | | <div align="center">**Stable**<br>↓<br>Coming soon...</div> |
| | | | <div align="center">**WIP**<br>↓</div> |
[symfony/expression-language](https://github.com/symfony/expression-language) → [sfpurs-expression-language](https://github.com/0x000000000000000000001/sfpurs-expression-language):<br>8 ops, JIT OFF | 237.71 μs | 68.97 μs | 47.13 μs |
↳ /PHP | — | 0.29x | 0.20x |
[symfony/expression-language](https://github.com/symfony/expression-language) → [sfpurs-expression-language](https://github.com/0x000000000000000000001/sfpurs-expression-language):<br>8 ops, JIT ON | 164.85 μs | 63.57 μs | 45.46 μs |
↳ /PHP | — | 0.39x | 0.28x |
| | | | <div align="center">**TODO**<br>↓</div> |
[symfony/routing](https://github.com/symfony/routing) (radix/regex URL matcher: string slicing, prefix trees, zero-alloc dispatch) | (TODO) | (TODO) | (TODO) |
[symfony/yaml](https://github.com/symfony/yaml) (YAML 1.2 parser & dumper: indentation-sensitive lexing, maps, Unicode escapes) | (TODO) | (TODO) | (TODO) |
[twigphp/Twig](https://github.com/twigphp/Twig) (template lexer, parser & compiler: streaming scanner, AST passes, string ropes) | (TODO) | (TODO) | (TODO) |
[league/commonmark](https://github.com/thephpleague/commonmark) (CommonMark + GFM engine: two-phase block/inline parsing, HTML escaping) | (TODO) | (TODO) | (TODO) |
[nikic/PHP-Parser](https://github.com/nikic/PHP-Parser) (PHP 8.4 lexer & AST parser: large sum-type ASTs, heavy pattern matching) | (TODO) | (TODO) | (TODO) |
**Total** | <strong>0.40 ms</strong> | <strong>0.13 ms</strong> | <strong>0.09 ms</strong> |
↳ /PHP | — | <strong>0.33x</strong> | <strong>0.23x</strong> |
↳ μ/PHP | — | <strong>0.34x</strong> | <strong>0.24x</strong> |
↳ Q₂/PHP | — | <strong>0.34x</strong> | <strong>0.24x</strong> |
↳ Q₄/PHP | — | <strong>0.39x</strong> | <strong>0.28x</strong> |
↳ G/PHP | — | <strong>0.33x</strong> | <strong>0.23x</strong> |

</details>

#### From Go

<details>
<summary>Planned targets (TODO)</summary>

Tool | Hand-written Go<br>↓<br>go-build | Hand-written PureScript<br>↓<br>[purjs](https://github.com/0x000000000000000000001/purjs)<br>↓<br>JS<br>↓<br>V8 JIT | Hand-written PureScript<br>↓<br>[gopurs](https://github.com/0x000000000000000000001/gopurs)<br>↓<br>Go<br>↓<br>go-build | Hand-written PureScript<br>↓<br>[purust](https://github.com/0x000000000000000000001/purust)<br>↓<br>Rust<br>↓<br>rustc -O3<br>+ thin LTO
--- | --- | --- | --- | --- |
[microsoft/typescript-go](https://github.com/microsoft/typescript-go) (TypeScript 7) → [typurs](https://github.com/0x000000000000000000001/typurs)<br>(TS lexer, parser, binder, checker, emitter: large ASTs, interning, multicore checking) | (WIP) | (TODO) | (TODO) | (WIP) |
[evanw/esbuild](https://github.com/evanw/esbuild)<br>(JS/TS bundler & minifier: byte lexing, parallel AST walks, VLQ source maps) | (TODO) | (TODO) | (TODO) | (TODO) |
[yuin/goldmark](https://github.com/yuin/goldmark)<br>(CommonMark parser: zero-copy byte-slice scanning, buffered HTML emission) | (TODO) | (TODO) | (TODO) | (TODO) |
[pelletier/go-toml](https://github.com/pelletier/go-toml)<br>(TOML v1.0 parser & encoder: state-machine lexing, UTF-8 validation, numeric parsing) | (TODO) | (TODO) | (TODO) | (TODO) |
[itchyny/gojq](https://github.com/itchyny/gojq)<br>(`jq` JSON query engine: dynamic value interpreter, backtracking streams, bytecode VM) | (TODO) | (TODO) | (TODO) | (TODO) |

</details>

#### From JavaScript / TypeScript

<details>
<summary>Planned targets (TODO)</summary>

Tool | Hand-written JS / TS<br>↓<br>V8 JIT | Hand-written PureScript<br>↓<br>[purjs](https://github.com/0x000000000000000000001/purjs)<br>↓<br>JS<br>↓<br>V8 JIT | Hand-written PureScript<br>↓<br>[gopurs](https://github.com/0x000000000000000000001/gopurs)<br>↓<br>Go<br>↓<br>go-build | Hand-written PureScript<br>↓<br>[purust](https://github.com/0x000000000000000000001/purust)<br>↓<br>Rust<br>↓<br>rustc -O3<br>+ thin LTO
--- | --- | --- | --- | --- |
[prettier/prettier](https://github.com/prettier/prettier)<br>(Doc IR formatter: Wadler-Lindig layout trees, backtracking fits, string ropes) | (TODO) | (TODO) | (TODO) | (TODO) |
[acornjs/acorn](https://github.com/acornjs/acorn)<br>(ECMAScript parser: recursive-descent lexing, hot char-code loops, AST allocation) | (TODO) | (TODO) | (TODO) | (TODO) |
[markedjs/marked](https://github.com/markedjs/marked)<br>(Markdown compiler: sticky regex tokenization, inline rule dispatch, string builders) | (TODO) | (TODO) | (TODO) | (TODO) |
[ajv-validator/ajv](https://github.com/ajv-validator/ajv)<br>(JSON Schema validator: schema compilation, dynamic JSON traversal, `Either` errors) | (TODO) | (TODO) | (TODO) | (TODO) |
[postcss/postcss](https://github.com/postcss/postcss)<br>(CSS tokenizer, AST & transforms: char-code scanning, tree rewrites, source maps) | (TODO) | (TODO) | (TODO) | (TODO) |

</details>

#### From Rust

<details>
<summary>Planned targets (TODO)</summary>

Tool | Hand-written Rust<br>↓<br>rustc -O3 | Hand-written PureScript<br>↓<br>[gopurs](https://github.com/0x000000000000000000001/gopurs)<br>↓<br>Go<br>↓<br>go-build | Hand-written PureScript<br>↓<br>[purust](https://github.com/0x000000000000000000001/purust)<br>↓<br>Rust<br>↓<br>rustc -O3<br>+ thin LTO
--- | --- | --- | --- |
[serde-rs/json](https://github.com/serde-rs/json)<br>(JSON parser & serializer: UTF-8 byte-slice scanning, escape skipping, float formatting) | (TODO) | (TODO) | (TODO) |
[pulldown-cmark/pulldown-cmark](https://github.com/pulldown-cmark/pulldown-cmark)<br>(pull-parser CommonMark engine: streaming event iterators, compact enum state machines) | (TODO) | (TODO) | (TODO) |
[oxc-project/oxc](https://github.com/oxc-project/oxc)<br>(JS/TS parser & linter: compact AST layouts, tight lexer tables, cache-friendly walks) | (TODO) | (TODO) | (TODO) |
[parcel-bundler/lightningcss](https://github.com/parcel-bundler/lightningcss)<br>(CSS parser, minifier & bundler: huge enum ASTs, bitflags, color/calc constant folding) | (TODO) | (TODO) | (TODO) |
[BurntSushi/rust-csv](https://github.com/BurntSushi/rust-csv)<br>(streaming CSV parser/writer: byte-buffer DFA, zero-copy field splitting, tight loops) | (TODO) | (TODO) | (TODO) |

</details>

#### From C / C++

<details>
<summary>Planned targets (TODO)</summary>

Tool | Hand-written C / C++<br>↓<br>clang -O3 | Hand-written PureScript<br>↓<br>[purjs](https://github.com/0x000000000000000000001/purjs)<br>↓<br>JS<br>↓<br>V8 JIT | Hand-written PureScript<br>↓<br>[gopurs](https://github.com/0x000000000000000000001/gopurs)<br>↓<br>Go<br>↓<br>go-build | Hand-written PureScript<br>↓<br>[purust](https://github.com/0x000000000000000000001/purust)<br>↓<br>Rust<br>↓<br>rustc -O3<br>+ thin LTO
--- | --- | --- | --- | --- |
[ebiggers/libdeflate](https://github.com/ebiggers/libdeflate) / [madler/zlib](https://github.com/madler/zlib)<br>(DEFLATE/gzip codec: bitstreams, Huffman lookup tables, LZ77 hash chains, sliding windows) | (TODO) | (TODO) | (TODO) | (TODO) |
[lz4/lz4](https://github.com/lz4/lz4)<br>(LZ4 block/frame codec: hash-table match finding, tight branchless byte-copy loops) | (TODO) | (TODO) | (TODO) | (TODO) |
[simdjson/simdjson](https://github.com/simdjson/simdjson)<br>(structural JSON indexer: bitmasks, branchless UTF-8 & number parsing, SIMD/SWAR) | (TODO) | (TODO) | (TODO) | (TODO) |
[lua/lua](https://github.com/lua/lua)<br>(Lua 5.4 parser & register VM: bytecode dispatch loop, tagged values, hash tables, closures) | (TODO) | (TODO) | (TODO) | (TODO) |
[lvandeve/lodepng](https://github.com/lvandeve/lodepng)<br>(PNG encoder/decoder: CRC32, scanline filtering, zlib pipeline, batch pixel buffers) | (TODO) | (TODO) | (TODO) | (TODO) |

</details>

#### From Python

<details>
<summary>Planned targets (TODO)</summary>

Tool | Hand-written Python<br>↓<br>CPython | Hand-written PureScript<br>↓<br>[purjs](https://github.com/0x000000000000000000001/purjs)<br>↓<br>JS<br>↓<br>V8 JIT | Hand-written PureScript<br>↓<br>[gopurs](https://github.com/0x000000000000000000001/gopurs)<br>↓<br>Go<br>↓<br>go-build | Hand-written PureScript<br>↓<br>[purust](https://github.com/0x000000000000000000001/purust)<br>↓<br>Rust<br>↓<br>rustc -O3<br>+ thin LTO
--- | --- | --- | --- | --- |
[pygments/pygments](https://github.com/pygments/pygments)<br>(syntax highlighter: regex lexer state stacks, token streaming, HTML/ANSI emitters) | (TODO) | (TODO) | (TODO) | (TODO) |
[pallets/jinja](https://github.com/pallets/jinja)<br>(Jinja2 template compiler & evaluator: lexer, AST compilation, context lookup, autoescaping) | (TODO) | (TODO) | (TODO) | (TODO) |
[yaml/pyyaml](https://github.com/yaml/pyyaml)<br>(YAML parser & emitter: full scanner, event composer, anchor/alias resolver) | (TODO) | (TODO) | (TODO) | (TODO) |
[psf/black](https://github.com/psf/black)<br>(Python formatter: CST/AST formatting, line-splitting heuristics, comment attachment) | (TODO) | (TODO) | (TODO) | (TODO) |

</details>

### Compilation times...

#### ... to anything

##### Frontend (`PureScript → CoreFn / TAST`, target-agnostic)

![Frontend compilation time: mu vs iris TAST fork vs purs TAST fork vs purs official (lower is better)](docs/assets/charts/compile-frontend.svg?v=7f7cb10c)

![Frontend compilation: mu vs iris TAST fork vs purs TAST fork vs purs official — ratio vs purs (lower is better)](docs/assets/charts/compile-frontend-ratio-purs.svg?v=24decd85)

<details>
<summary>Detailed results</summary>

Scenario | PS → IR,<br>`purs` official | PS → IR,<br>`purs` TAST fork | PS → IR,<br>[iris](https://github.com/purefunctor/purescript-iris) TAST fork | PS → IR,<br>[mu](https://github.com/0x000000000000000000001/mu) (Go) | PS → IR,<br>[mu](https://github.com/0x000000000000000000001/mu) (Rust) | PS → IR,<br>[bpurs](https://github.com/arazorda/bpurs)
--- | --- | --- | --- | --- | --- | ---
`polypurs` `App` (300 modules) — Cold | **2.52 s** | **1.85 s** | **0.16 s** | **0.21 s** | **0.16 s** | **0.07 s**
↳ /purs | — | 0.73x | 0.06x <sub>(0.15)</sub><br>0.09x <sub>(0.16)</sub> | 0.08x <sub>(0.15)</sub><br>0.12x <sub>(0.16)</sub> | 0.06x <sub>(0.15)</sub><br>0.09x <sub>(0.16)</sub> | 0.03x <sub>(0.15)</sub><br>0.04x <sub>(0.16)</sub>
`polypurs` `AppAll` (414 modules) — Cold | **2.68 s** | **2.00 s** | **0.18 s** | **0.23 s** | **0.21 s** | **0.09 s**
↳ /purs | — | 0.75x | 0.07x <sub>(0.15)</sub><br>0.09x <sub>(0.16)</sub> | 0.09x <sub>(0.15)</sub><br>0.12x <sub>(0.16)</sub> | 0.08x <sub>(0.15)</sub><br>0.10x <sub>(0.16)</sub> | 0.03x <sub>(0.15)</sub><br>0.05x <sub>(0.16)</sub>
[b8x](https://github.com/0x000000000000000000001/b8x.pub) (2,711 modules) — Cold | **36.26 s** | **29.20 s** | **4.64 s** | **2.28 s** | **1.64 s** | —
↳ /purs | — | 0.81x | 0.13x <sub>(0.15)</sub><br>0.16x <sub>(0.16)</sub> | 0.06x <sub>(0.15)</sub><br>0.08x <sub>(0.16)</sub> | 0.05x <sub>(0.15)</sub><br>0.06x <sub>(0.16)</sub> | —
[b8x](https://github.com/0x000000000000000000001/b8x.pub) — Inc 1-file (`Test.Main`) | **1.66 s** | **1.28 s** | **1.25 s** | **0.14 s** | **0.12 s** | —
↳ /purs | — | 0.77x | 0.75x <sub>(0.15)</sub><br>0.98x <sub>(0.16)</sub> | 0.08x <sub>(0.15)</sub><br>0.11x <sub>(0.16)</sub> | 0.07x <sub>(0.15)</sub><br>0.09x <sub>(0.16)</sub> | —
[b8x](https://github.com/0x000000000000000000001/b8x.pub) — Inc shared (`Util.Json.String`) | **28.82 s** | **23.38 s** | **4.51 s** | **0.12 s** | **0.10 s** | —
↳ /purs | — | 0.81x | 0.16x <sub>(0.15)</sub><br>0.19x <sub>(0.16)</sub> | 0.00x <sub>(0.15)</sub><br>0.01x <sub>(0.16)</sub> | 0.00x <sub>(0.15)</sub><br>0.00x <sub>(0.16)</sub> | —
**Total** | <strong>71.94 s</strong> | <strong>57.71 s</strong> | <strong>10.74 s</strong> | <strong>2.98 s</strong> | <strong>2.23 s</strong> | <strong>0.17 s</strong> (n=2/5)
↳ /purs | — | <strong>0.80x</strong> | <strong>0.15x</strong> <sub>(0.15)</sub><br><strong>0.19x</strong> <sub>(0.16)</sub> | <strong>0.04x</strong> <sub>(0.15)</sub><br><strong>0.05x</strong> <sub>(0.16)</sub> | <strong>0.03x</strong> <sub>(0.15)</sub><br><strong>0.04x</strong> <sub>(0.16)</sub> | <strong>0.03x</strong> <sub>(0.15)</sub><br><strong>0.04x</strong> <sub>(0.16)</sub>
↳ μ/purs | — | <strong>0.77x</strong> | <strong>0.23x</strong> <sub>(0.15)</sub><br><strong>0.30x</strong> <sub>(0.16)</sub> | <strong>0.06x</strong> <sub>(0.15)</sub><br><strong>0.08x</strong> <sub>(0.16)</sub> | <strong>0.05x</strong> <sub>(0.15)</sub><br><strong>0.07x</strong> <sub>(0.16)</sub> | <strong>0.03x</strong> <sub>(0.15)</sub><br><strong>0.04x</strong> <sub>(0.16)</sub>
↳ Q₂/purs | — | <strong>0.77x</strong> | <strong>0.13x</strong> <sub>(0.15)</sub><br><strong>0.16x</strong> <sub>(0.16)</sub> | <strong>0.08x</strong> <sub>(0.15)</sub><br><strong>0.11x</strong> <sub>(0.16)</sub> | <strong>0.06x</strong> <sub>(0.15)</sub><br><strong>0.09x</strong> <sub>(0.16)</sub> | <strong>0.03x</strong> <sub>(0.15)</sub><br><strong>0.04x</strong> <sub>(0.16)</sub>
↳ Q₄/purs | — | <strong>0.81x</strong> | <strong>0.75x</strong> <sub>(0.15)</sub><br><strong>0.98x</strong> <sub>(0.16)</sub> | <strong>0.09x</strong> <sub>(0.15)</sub><br><strong>0.12x</strong> <sub>(0.16)</sub> | <strong>0.08x</strong> <sub>(0.15)</sub><br><strong>0.10x</strong> <sub>(0.16)</sub> | <strong>0.03x</strong> <sub>(0.15)</sub><br><strong>0.05x</strong> <sub>(0.16)</sub>
↳ G/purs | — | <strong>0.77x</strong> | <strong>0.15x</strong> <sub>(0.15)</sub><br><strong>0.19x</strong> <sub>(0.16)</sub> | <strong>0.04x</strong> <sub>(0.15)</sub><br><strong>0.06x</strong> <sub>(0.16)</sub> | <strong>0.04x</strong> <sub>(0.15)</sub><br><strong>0.05x</strong> <sub>(0.16)</sub> | <strong>0.03x</strong> <sub>(0.15)</sub><br><strong>0.04x</strong> <sub>(0.16)</sub>

> Note: `bpurs 0.15.17` (`compile -g corefn --no-cache`) fails on `b8x` with `[KindsDoNotUnify]` (`Could not match kind Row Type with kind Type` + 11 additional errors); its `Total` and `/purs` ratios cover the `n=2/5` matched scenarios (`App`, `AppAll`).

</details>

##### Focus on [b8x](https://github.com/0x000000000000000000001/b8x.pub): JS vs Go vs PHP vs Rust vs Python end-to-end compilation (2,711 modules, `Test.Main`)

![b8x end-to-end compilation time: JS vs Go vs PHP vs Rust vs Python across 2,711 modules (lower is better)](docs/assets/charts/compile-b8x.svg?v=55dd6d89)

![b8x end-to-end compilation: JS vs Go vs PHP vs Rust vs Python across 2,711 modules, ratio vs JS (lower is better)](docs/assets/charts/compile-b8x-ratio-js.svg?v=6fee3f88)

<details>
<summary>Detailed results</summary>

Scenario (`fe + be [+ go / cargo build]`) | PS → JS,<br>`purs`<br>(unoptimized) | PS → JS,<br>[iris](https://github.com/purefunctor/purescript-iris)<br>(unoptimized) | PS → JS,<br>[purjs](https://github.com/0x000000000000000000001/purjs) (Release) | PS → JS,<br>[purjs](https://github.com/0x000000000000000000001/purjs) `--dev` | PS → JS,<br>[purjs](https://github.com/0x000000000000000000001/purjs) `--dev --daemon` | PS → IR,<br>[mu](https://github.com/0x000000000000000000001/mu)<br>(TAST) | PS → Go,<br>[gopurs](https://github.com/0x000000000000000000001/gopurs) (Release)<br>+ `go build` | PS → Go,<br>[gopurs](https://github.com/0x000000000000000000001/gopurs) `--dev`<br>+ `go build -N -l` | PS → PHP,<br>[phpurs](https://github.com/0x000000000000000000001/phpurs) (Release) | PS → PHP,<br>[phpurs](https://github.com/0x000000000000000000001/phpurs) `--dev` | PS → Rust,<br>[purust](https://github.com/0x000000000000000000001/purust) (Release)<br>+ `cargo build --release` | PS → Rust,<br>[purust](https://github.com/0x000000000000000000001/purust) `--dev`<br>+ `cargo build` | PS → Rust,<br>[purust](https://github.com/0x000000000000000000001/purust) `--dev --daemon`<br>+ `cargo build` | PS → Python,<br>[pypurs](https://github.com/0x000000000000000000001/pypurs) (Release) | PS → Python,<br>[pypurs](https://github.com/0x000000000000000000001/pypurs) `--dev`
--- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | ---
Cold (fresh `output/`, `GOCACHE` & `target/`) | **25.92 s** | **2.72 s** | **3.34 s**<br><sub>1.00 s + 2.31 s</sub> | **0.52 s**<br><sub>0.51 s + 0.00 s</sub> | **0.55 s**<br><sub>0.54 s + 0.00 s</sub> | **1.64 s** | **14.20 s**<br><sub>1.45 s + 6.71 s + 6.04 s</sub> | **5.96 s**<br><sub>1.44 s + 2.11 s + 2.42 s</sub> | **5.87 s**<br><sub>1.36 s + 4.51 s</sub> | **3.48 s**<br><sub>1.36 s + 2.11 s</sub> | **109.17 s**<br><sub>1.51 s + 11.88 s + 95.79 s</sub> | **22.76 s**<br><sub>1.47 s + 3.27 s + 18.03 s</sub> | **21.82 s**<br><sub>1.51 s + 3.30 s + 17.05 s</sub> | **4.18 s**<br><sub>1.19 s + 2.97 s</sub> | **2.98 s**<br><sub>1.20 s + 1.76 s</sub>
↳ /JS | — | 0.10x | 0.13x | 0.020x | 0.021x | 0.063x | 0.55x | 0.23x | 0.23x | 0.13x | 4.21x | 0.88x | 0.84x | 0.16x | 0.12x
Inc 1-file — entry literal (`Test.Main`) | **1.13 s** | **2.39 s** | **0.19 s**<br><sub>0.10 s + 0.09 s</sub> | **0.09 s**<br><sub>0.08 s + 0.01 s</sub> | **0.06 s**<br><sub>0.05 s + 0.01 s</sub> | **0.12 s** | **0.99 s**<br><sub>0.07 s + 0.27 s + 0.65 s</sub> | **0.68 s**<br><sub>0.07 s + 0.24 s + 0.36 s</sub> | **0.22 s**<br><sub>0.07 s + 0.15 s</sub> | **0.20 s**<br><sub>0.07 s + 0.13 s</sub> | **1.77 s**<br><sub>0.07 s + 0.50 s + 1.21 s</sub> | **1.22 s**<br><sub>0.05 s + 0.28 s + 0.89 s</sub> | **1.15 s**<br><sub>0.06 s + 0.20 s + 0.89 s</sub> | **0.14 s**<br><sub>0.06 s + 0.08 s</sub> | **0.12 s**<br><sub>0.06 s + 0.06 s</sub>
↳ /JS | — | 2.12x | 0.17x | 0.081x | 0.056x | 0.11x | 0.88x | 0.60x | 0.20x | 0.18x | 1.57x | 1.08x | 1.02x | 0.13x | 0.11x
Inc 1-file — entry structural export (`Test.Main`) | **1.14 s** | **2.33 s** | **0.17 s**<br><sub>0.08 s + 0.09 s</sub> | **0.09 s**<br><sub>0.07 s + 0.01 s</sub> | **0.05 s**<br><sub>0.04 s + 0.01 s</sub> | **0.12 s** | **0.39 s**<br><sub>0.07 s + 0.32 s + 0.00 s</sub> | **0.27 s**<br><sub>0.07 s + 0.20 s + 0.00 s</sub> | **0.22 s**<br><sub>0.07 s + 0.15 s</sub> | **0.20 s**<br><sub>0.07 s + 0.13 s</sub> | **1.76 s**<br><sub>0.06 s + 0.50 s + 1.18 s</sub> | **1.23 s**<br><sub>0.05 s + 0.28 s + 0.90 s</sub> | **1.12 s**<br><sub>0.04 s + 0.19 s + 0.89 s</sub> | **0.14 s**<br><sub>0.06 s + 0.08 s</sub> | **0.12 s**<br><sub>0.06 s + 0.06 s</sub>
↳ /JS | — | 2.04x | 0.15x | 0.075x | 0.040x | 0.10x | 0.34x | 0.24x | 0.19x | 0.18x | 1.55x | 1.08x | 0.99x | 0.13x | 0.11x
Inc 1-file — shared utility (`Util.Json.String`) | **20.02 s** | **2.35 s** | **2.29 s**<br><sub>0.07 s + 2.20 s</sub> | **0.07 s**<br><sub>0.06 s + 0.01 s</sub> | **0.05 s**<br><sub>0.04 s + 0.00 s</sub> | **0.10 s** | **2.04 s**<br><sub>0.05 s + 1.06 s + 0.93 s</sub> | **0.76 s**<br><sub>0.05 s + 0.23 s + 0.47 s</sub> | **1.60 s**<br><sub>0.05 s + 1.55 s</sub> | **0.23 s**<br><sub>0.05 s + 0.17 s</sub> | **45.96 s**<br><sub>0.05 s + 6.33 s + 39.58 s</sub> | **3.47 s**<br><sub>0.04 s + 0.31 s + 3.12 s</sub> | **3.41 s**<br><sub>0.04 s + 0.23 s + 3.15 s</sub> | **3.65 s**<br><sub>0.05 s + 3.59 s</sub> | **0.14 s**<br><sub>0.05 s + 0.08 s</sub>
↳ /JS | — | 0.12x | 0.11x | 0.0036x | 0.0024x | 0.0052x | 0.10x | 0.04x | 0.08x | 0.01x | 2.30x | 0.17x | 0.17x | 0.18x | 0.0068x
**Total** | <strong>48.21 s</strong> | <strong>9.79 s</strong> | <strong>5.99 s</strong> | <strong>0.77 s</strong> | <strong>0.71 s</strong> | <strong>1.98 s</strong> | <strong>17.62 s</strong> | <strong>7.67 s</strong> | <strong>7.91 s</strong> | <strong>4.11 s</strong> | <strong>158.66 s</strong> | <strong>28.68 s</strong> | <strong>27.51 s</strong> | <strong>8.12 s</strong> | <strong>3.37 s</strong>
↳ /JS | — | <strong>0.20x</strong> | <strong>0.12x</strong> | <strong>0.016x</strong> | <strong>0.015x</strong> | <strong>0.041x</strong> | <strong>0.37x</strong> | <strong>0.16x</strong> | <strong>0.16x</strong> | <strong>0.09x</strong> | <strong>3.29x</strong> | <strong>0.59x</strong> | <strong>0.57x</strong> | <strong>0.17x</strong> | <strong>0.070x</strong>
↳ μ/JS | — | <strong>1.10x</strong> | <strong>0.14x</strong> | <strong>0.045x</strong> | <strong>0.030x</strong> | <strong>0.069x</strong> | <strong>0.47x</strong> | <strong>0.28x</strong> | <strong>0.17x</strong> | <strong>0.13x</strong> | <strong>2.41x</strong> | <strong>0.80x</strong> | <strong>0.75x</strong> | <strong>0.15x</strong> | <strong>0.085x</strong>
↳ Q₂/JS | — | <strong>1.08x</strong> | <strong>0.14x</strong> | <strong>0.047x</strong> | <strong>0.031x</strong> | <strong>0.082x</strong> | <strong>0.44x</strong> | <strong>0.23x</strong> | <strong>0.19x</strong> | <strong>0.16x</strong> | <strong>1.93x</strong> | <strong>0.98x</strong> | <strong>0.91x</strong> | <strong>0.14x</strong> | <strong>0.11x</strong>
↳ Q₄/JS | — | <strong>2.12x</strong> | <strong>0.17x</strong> | <strong>0.081x</strong> | <strong>0.056x</strong> | <strong>0.11x</strong> | <strong>0.88x</strong> | <strong>0.60x</strong> | <strong>0.23x</strong> | <strong>0.18x</strong> | <strong>4.21x</strong> | <strong>1.08x</strong> | <strong>1.02x</strong> | <strong>0.18x</strong> | <strong>0.12x</strong>
↳ G/JS | — | <strong>0.48x</strong> | <strong>0.14x</strong> | <strong>0.026x</strong> | <strong>0.018x</strong> | <strong>0.043x</strong> | <strong>0.36x</strong> | <strong>0.19x</strong> | <strong>0.16x</strong> | <strong>0.08x</strong> | <strong>2.20x</strong> | <strong>0.65x</strong> | <strong>0.62x</strong> | <strong>0.15x</strong> | <strong>0.055x</strong>

> Note: `purjs --dev` is the default one-shot CLI (fresh process per invocation); `purjs --dev --daemon` uses the opt-in resident Unix socket daemon (measured with a fresh daemon already started and an empty `output/` for `Cold`, followed by the 3 incremental single-file edits on the warm daemon: `63.8 ms`, `45.6 ms`, `48.6 ms`, totaling `0.16 s` across 3 edits, plus `4.87 ms` warm no-op on 2,711-module `b8x`). `bpurs 0.15.17` is omitted from this table because it fails to type-check `b8x` (`[KindsDoNotUnify]: Could not match kind Row Type with kind Type` + 11 additional errors); once it compiles `b8x`, it should be added with the same 3 profiles (`bpurs --release`, `bpurs --dev`, and `bpurs daemon compile --dev`, without `--tier2`).
>
> For multi-tier compilation of the same 2,711-module `b8x` workspace (splitting across JS, Go, Rust, and PHP with per-target 0 ms early cutoff), see [... to Multi-tier (`octopurs`)](#-to-multi-tier-octopurs) and [Focus on `b8x` (multi-tier slicing & 0ms early cutoff)](#focus-on-b8x-multi-tier-slicing--0ms-early-cutoff-2711-modules-js-go-rust-php).
</details>

> Note on `purust` modes: `--dev` runs the default one-shot CLI (no resident process; each run reloads Spago discovery and disk caches). `--dev --daemon` is opt-in and talks to a resident process over a Unix socket, keeping Spago resolution, `mu`, PBO, and metadata caches warm in memory (`Cold` is measured with the daemon already started and empty `output/` and `target/`). On `b8x`, warm no-op latency drops from `370.98 ms` (`217.58 ms` emission-only) with one-shot `--dev` to `7.21 ms` end-to-end with `-o` (`7.23 ms` emission-only) with `--dev --daemon`.

#### ... to JS

![JS backend cold end-to-end compilation time across projects (lower is better)](docs/assets/charts/compile-js.svg?v=53f2a7e3)

![JS backend cold end-to-end compilation across projects (ratio vs JS host, lower is better)](docs/assets/charts/compile-js-ratio-js.svg?v=ca3c27e9)

<details>
<summary>Detailed results</summary>

Benchmark | [purjs](https://github.com/0x000000000000000000001/purjs) JS binary<br>(Node.js V8) | [purjs](https://github.com/0x000000000000000000001/purjs) Rust binary<br>(compiled by [purust](https://github.com/0x000000000000000000001/purust)) | [purjs](https://github.com/0x000000000000000000001/purjs) Rust binary<br>with `--dev`<br>(compiled by [purust](https://github.com/0x000000000000000000001/purust)) | [bpurs](https://github.com/arazorda/bpurs) `--release`<br>(Blood-ML) | [bpurs](https://github.com/arazorda/bpurs) `--dev`<br>(Blood-ML)
--- | --- | --- | --- | --- | ---
[b8x](https://github.com/0x000000000000000000001/b8x.pub) | 35.11 s | 2596.50 ms | 526.80 ms | — | —
↳ /JS | — | 0.074x | 0.015x | — | —
[purjs (self-hosted)](https://github.com/0x000000000000000000001/purjs) | 31.91 s | 3469.70 ms | 370.90 ms | 290.80 ms | 215.90 ms
↳ /JS | — | 0.11x | 0.012x | 0.0091x | 0.0068x
[polypurs AppWip (148)](https://github.com/0x000000000000000000001/polypurs) | 4995.20 ms | 423.60 ms | 91.90 ms | 79.20 ms | 73.30 ms
↳ /JS | — | 0.085x | 0.018x | 0.016x | 0.015x
[polypurs Extended (5)](https://github.com/0x000000000000000000001/polypurs) | 2296.30 ms | 193.90 ms | 61.80 ms | 43.80 ms | 41.60 ms
↳ /JS | — | 0.084x | 0.027x | 0.019x | 0.018x
[polypurs JsonTypedAst](https://github.com/0x000000000000000000001/polypurs) | 4158.10 ms | 505.20 ms | 87.70 ms | 71.20 ms | 62.90 ms
↳ /JS | — | 0.12x | 0.021x | 0.017x | 0.015x
[polypurs JsonDecoding](https://github.com/0x000000000000000000001/polypurs) | 2852.60 ms | 337.90 ms | 65.20 ms | 49.40 ms | 47.60 ms
↳ /JS | — | 0.12x | 0.023x | 0.017x | 0.017x
[Registry 36-pkg suite](https://github.com/0x000000000000000000001/purjs) | 3730.10 ms | 352.00 ms | 73.80 ms | 64.50 ms | 61.70 ms
↳ /JS | — | 0.094x | 0.020x | 0.017x | 0.017x
[task-list-api](https://github.com/0x000000000000000000001/purjs/tree/main/examples/task-list-api) | 204.30 ms | 16.50 ms | 8.30 ms | — | —
↳ /JS | — | 0.081x | 0.041x | — | —
**Total** | <strong>85.26 s</strong> | <strong>7.90 s</strong> | <strong>1.29 s</strong> | <strong>0.60 s</strong> (n=6/8) | <strong>0.50 s</strong> (n=6/8)
↳ /JS | — | <strong>0.093x</strong> | <strong>0.015x</strong> | <strong>0.012x</strong> | <strong>0.010x</strong>
↳ μ/JS | — | <strong>0.096x</strong> | <strong>0.022x</strong> | <strong>0.016x</strong> | <strong>0.015x</strong>
↳ Q₂/JS | — | <strong>0.090x</strong> | <strong>0.020x</strong> | <strong>0.017x</strong> | <strong>0.016x</strong>
↳ Q₄/JS | — | <strong>0.12x</strong> | <strong>0.041x</strong> | <strong>0.019x</strong> | <strong>0.018x</strong>
↳ G/JS | — | <strong>0.094x</strong> | <strong>0.021x</strong> | <strong>0.016x</strong> | <strong>0.014x</strong>

> Note: Every column above measures cold one-shot CLI invocations (`--no-cache`, fresh `output/`, apples-to-apples between `purjs --dev` and `bpurs --dev`). For interactive development, `purjs` also provides an opt-in resident Unix socket daemon (`--dev --daemon` or `PURJS_DAEMON=1`) delivering `4.66 ms` warm no-op / `37.1 ms` 1-file incremental rebuild on `purjs` (418 modules) and `4.87 ms` no-op / `46 to 64 ms` 1-file rebuild on `b8x` (2,711 modules), comparable to `bpurs`'s TCP daemon (see [Focus on `b8x`](#focus-on-b8x-js-vs-go-vs-php-vs-rust-vs-python-end-to-end-compilation-2711-modules-testmain)). `bpurs 0.15.17` fails on `b8x` (`[KindsDoNotUnify]`) and `task-list-api` (`[UnknownName]` for `Unit` in `Server.Http`); its `Total` and `/JS` ratios cover the `n=6/8` matched projects.

</details>

#### ... to Go

![Go backend cold compilation time across projects (lower is better)](docs/assets/charts/compile-go.svg?v=fafa2c91)

![Go backend cold compilation across projects — ratio vs JS host (lower is better)](docs/assets/charts/compile-go-ratio-js.svg?v=578c3a86)

<details>
<summary>Detailed results</summary>

Benchmark   | [gopurs](https://github.com/0x000000000000000000001/gopurs) JS binary<br>(compiled by `purs`) | [gopurs](https://github.com/0x000000000000000000001/gopurs) Go binary<br>(compiled by [gopurs](https://github.com/0x000000000000000000001/gopurs)) | [gopurs](https://github.com/0x000000000000000000001/gopurs) Go binary<br>with `--dev`<br>(compiled by [gopurs](https://github.com/0x000000000000000000001/gopurs)) | [gopurs](https://github.com/0x000000000000000000001/gopurs) Rust binary<br>(compiled by [purust](https://github.com/0x000000000000000000001/purust)) | [gopurs](https://github.com/0x000000000000000000001/gopurs) Rust binary<br>with `--dev`<br>(compiled by [purust](https://github.com/0x000000000000000000001/purust))
----------- | --------- | ------------------ | --------------------- | ------------------ | ---------------------
[b8x](https://github.com/0x000000000000000000001/b8x.pub) | 66.37 s | 9.27 s | 3.20 s | 7.92 s | 2.72 s
↳ /JS | — | 0.14x | 0.05x | 0.12x | 0.04x
[gopurs-aff](https://github.com/0x000000000000000000001/gopurs-aff) | 3274.32 ms | 598.91 ms | 394.26 ms | 551.82 ms | 360.94 ms
↳ /JS | — | 0.18x | 0.12x | 0.17x | 0.11x
[gopurs-argonaut-core](https://github.com/0x000000000000000000001/gopurs-argonaut-core) | 3326.33 ms | 466.75 ms | 291.83 ms | 424.37 ms | 274.86 ms
↳ /JS | — | 0.14x | 0.09x | 0.13x | 0.08x
[gopurs-arrays](https://github.com/0x000000000000000000001/gopurs-arrays) | 8448.89 ms | 1532.41 ms | 608.41 ms | 1405.09 ms | 575.69 ms
↳ /JS | — | 0.18x | 0.07x | 0.17x | 0.07x
[gopurs-assert](https://github.com/0x000000000000000000001/gopurs-assert) | 1462.88 ms | 142.39 ms | 108.46 ms | 145.88 ms | 112.00 ms
↳ /JS | — | 0.10x | 0.07x | 0.10x | 0.08x
[gopurs-avar](https://github.com/0x000000000000000000001/gopurs-avar) | 2326.15 ms | 363.37 ms | 253.12 ms | 318.59 ms | 242.95 ms
↳ /JS | — | 0.16x | 0.11x | 0.14x | 0.10x
[gopurs-catenable-lists](https://github.com/0x000000000000000000001/gopurs-catenable-lists) | 2443.47 ms | 323.34 ms | 213.17 ms | 324.33 ms | 207.88 ms
↳ /JS | — | 0.13x | 0.09x | 0.13x | 0.09x
[gopurs-console](https://github.com/0x000000000000000000001/gopurs-console) | 1224.37 ms | 103.40 ms | 87.74 ms | 111.21 ms | 92.45 ms
↳ /JS | — | 0.08x | 0.07x | 0.09x | 0.08x
[gopurs-datetime](https://github.com/0x000000000000000000001/gopurs-datetime) | 4803.75 ms | 1052.04 ms | 480.78 ms | 854.63 ms | 436.39 ms
↳ /JS | — | 0.22x | 0.10x | 0.18x | 0.09x
[gopurs-effect](https://github.com/0x000000000000000000001/gopurs-effect) | 1593.47 ms | 192.18 ms | 130.92 ms | 168.28 ms | 121.63 ms
↳ /JS | — | 0.12x | 0.08x | 0.11x | 0.08x
[gopurs-enums](https://github.com/0x000000000000000000001/gopurs-enums) | 3923.39 ms | 619.53 ms | 254.51 ms | 547.92 ms | 259.43 ms
↳ /JS | — | 0.16x | 0.06x | 0.14x | 0.07x
[gopurs-exceptions](https://github.com/0x000000000000000000001/gopurs-exceptions) | 1555.67 ms | 184.55 ms | 127.69 ms | 164.75 ms | 124.41 ms
↳ /JS | — | 0.12x | 0.08x | 0.11x | 0.08x
[gopurs-foldable-traversable](https://github.com/0x000000000000000000001/gopurs-foldable-traversable) | 3776.09 ms | 806.68 ms | 451.15 ms | 713.83 ms | 414.30 ms
↳ /JS | — | 0.21x | 0.12x | 0.19x | 0.11x
[gopurs-foreign](https://github.com/0x000000000000000000001/gopurs-foreign) | 2797.30 ms | 444.27 ms | 311.53 ms | 440.88 ms | 305.50 ms
↳ /JS | — | 0.16x | 0.11x | 0.16x | 0.11x
[gopurs-foreign-object](https://github.com/0x000000000000000000001/gopurs-foreign-object) | 5638.73 ms | 1083.46 ms | 403.46 ms | 922.68 ms | 401.89 ms
↳ /JS | — | 0.19x | 0.07x | 0.16x | 0.07x
[gopurs-free](https://github.com/0x000000000000000000001/gopurs-free) | 2491.04 ms | 304.63 ms | 199.50 ms | 280.75 ms | 193.47 ms
↳ /JS | — | 0.12x | 0.08x | 0.11x | 0.08x
[gopurs-functions](https://github.com/0x000000000000000000001/gopurs-functions) | 1529.41 ms | 163.68 ms | 124.96 ms | 151.57 ms | 122.99 ms
↳ /JS | — | 0.11x | 0.08x | 0.10x | 0.08x
[gopurs-integers](https://github.com/0x000000000000000000001/gopurs-integers) | 2334.26 ms | 399.90 ms | 241.98 ms | 363.63 ms | 224.07 ms
↳ /JS | — | 0.17x | 0.10x | 0.16x | 0.10x
[gopurs-js-bigints](https://github.com/0x000000000000000000001/gopurs-js-bigints) | 2614.38 ms | 457.21 ms | 232.36 ms | 432.23 ms | 225.49 ms
↳ /JS | — | 0.17x | 0.09x | 0.17x | 0.09x
[gopurs-js-date](https://github.com/0x000000000000000000001/gopurs-js-date) | 3138.66 ms | 507.18 ms | 346.63 ms | 519.33 ms | 329.19 ms
↳ /JS | — | 0.16x | 0.11x | 0.17x | 0.10x
[gopurs-js-promise](https://github.com/0x000000000000000000001/gopurs-js-promise) | 2025.73 ms | 271.62 ms | 203.33 ms | 255.72 ms | 197.72 ms
↳ /JS | — | 0.13x | 0.10x | 0.13x | 0.10x
[gopurs-js-promise-aff](https://github.com/0x000000000000000000001/gopurs-js-promise-aff) | 3083.45 ms | 473.89 ms | 299.93 ms | 435.83 ms | 294.95 ms
↳ /JS | — | 0.15x | 0.10x | 0.14x | 0.10x
[gopurs-js-uri](https://github.com/0x000000000000000000001/gopurs-js-uri) | 1626.84 ms | 229.87 ms | 120.73 ms | 202.57 ms | 117.58 ms
↳ /JS | — | 0.14x | 0.07x | 0.12x | 0.07x
[gopurs-lazy](https://github.com/0x000000000000000000001/gopurs-lazy) | 2163.89 ms | 320.31 ms | 215.88 ms | 294.48 ms | 213.74 ms
↳ /JS | — | 0.15x | 0.10x | 0.14x | 0.10x
[gopurs-node-buffer](https://github.com/0x000000000000000000001/gopurs-node-buffer) | 3478.83 ms | 694.43 ms | 315.93 ms | 609.50 ms | 310.03 ms
↳ /JS | — | 0.20x | 0.09x | 0.18x | 0.09x
[gopurs-node-event-emitter](https://github.com/0x000000000000000000001/gopurs-node-event-emitter) | 5084.82 ms | 719.44 ms | 403.63 ms | 657.34 ms | 373.02 ms
↳ /JS | — | 0.14x | 0.08x | 0.13x | 0.07x
[gopurs-node-fs](https://github.com/0x000000000000000000001/gopurs-node-fs) | 3199.56 ms | 431.47 ms | 336.37 ms | 398.41 ms | 314.75 ms
↳ /JS | — | 0.13x | 0.11x | 0.12x | 0.10x
[gopurs-node-http](https://github.com/0x000000000000000000001/gopurs-node-http) | 2956.88 ms | 401.55 ms | 330.67 ms | 394.19 ms | 326.45 ms
↳ /JS | — | 0.14x | 0.11x | 0.13x | 0.11x
[gopurs-node-net](https://github.com/0x000000000000000000001/gopurs-node-net) | 2547.21 ms | 336.35 ms | 278.75 ms | 335.09 ms | 280.52 ms
↳ /JS | — | 0.13x | 0.11x | 0.13x | 0.11x
[gopurs-node-path](https://github.com/0x000000000000000000001/gopurs-node-path) | 1688.63 ms | 251.38 ms | 131.00 ms | 217.76 ms | 125.81 ms
↳ /JS | — | 0.15x | 0.08x | 0.13x | 0.07x
[gopurs-node-process](https://github.com/0x000000000000000000001/gopurs-node-process) | 2734.88 ms | 386.83 ms | 310.59 ms | 380.14 ms | 299.88 ms
↳ /JS | — | 0.14x | 0.11x | 0.14x | 0.11x
[gopurs-node-streams](https://github.com/0x000000000000000000001/gopurs-node-streams) | 2124.30 ms | 302.51 ms | 251.31 ms | 298.40 ms | 253.59 ms
↳ /JS | — | 0.14x | 0.12x | 0.14x | 0.12x
[gopurs-now](https://github.com/0x000000000000000000001/gopurs-now) | 2268.67 ms | 307.67 ms | 224.44 ms | 279.30 ms | 215.14 ms
↳ /JS | — | 0.14x | 0.10x | 0.12x | 0.09x
[gopurs-nullable](https://github.com/0x000000000000000000001/gopurs-nullable) | 2732.36 ms | 451.03 ms | 270.89 ms | 432.54 ms | 268.44 ms
↳ /JS | — | 0.17x | 0.10x | 0.16x | 0.10x
[gopurs-numbers](https://github.com/0x000000000000000000001/gopurs-numbers) | 2088.39 ms | 350.26 ms | 231.86 ms | 294.67 ms | 202.01 ms
↳ /JS | — | 0.17x | 0.11x | 0.14x | 0.10x
[gopurs-ordered-collections](https://github.com/0x000000000000000000001/gopurs-ordered-collections) | 6487.46 ms | 1317.21 ms | 493.68 ms | 1228.42 ms | 481.08 ms
↳ /JS | — | 0.20x | 0.08x | 0.19x | 0.07x
[gopurs-partial](https://github.com/0x000000000000000000001/gopurs-partial) | 1420.97 ms | 132.29 ms | 104.32 ms | 138.92 ms | 111.35 ms
↳ /JS | — | 0.09x | 0.07x | 0.10x | 0.08x
[gopurs-prelude](https://github.com/0x000000000000000000001/gopurs-prelude) | 2627.94 ms | 417.28 ms | 262.17 ms | 350.63 ms | 229.19 ms
↳ /JS | — | 0.16x | 0.10x | 0.13x | 0.09x
[gopurs-random](https://github.com/0x000000000000000000001/gopurs-random) | 1408.03 ms | 136.44 ms | 116.74 ms | 141.97 ms | 117.72 ms
↳ /JS | — | 0.10x | 0.08x | 0.10x | 0.08x
[gopurs-record](https://github.com/0x000000000000000000001/gopurs-record) | 1854.23 ms | 279.83 ms | 180.32 ms | 241.86 ms | 171.61 ms
↳ /JS | — | 0.15x | 0.10x | 0.13x | 0.09x
[gopurs-refs](https://github.com/0x000000000000000000001/gopurs-refs) | 1476.33 ms | 156.73 ms | 119.94 ms | 151.43 ms | 121.92 ms
↳ /JS | — | 0.11x | 0.08x | 0.10x | 0.08x
[gopurs-run](https://github.com/0x000000000000000000001/gopurs-run) | 3969.25 ms | 634.49 ms | 323.40 ms | 541.98 ms | 313.37 ms
↳ /JS | — | 0.16x | 0.08x | 0.14x | 0.08x
[gopurs-spec](https://github.com/0x000000000000000000001/gopurs-spec) | 16354.23 ms | 2931.25 ms | 893.26 ms | 2663.75 ms | 848.71 ms
↳ /JS | — | 0.18x | 0.05x | 0.16x | 0.05x
[gopurs-st](https://github.com/0x000000000000000000001/gopurs-st) | 1956.34 ms | 251.63 ms | 176.81 ms | 232.01 ms | 170.23 ms
↳ /JS | — | 0.13x | 0.09x | 0.12x | 0.09x
[gopurs-strings](https://github.com/0x000000000000000000001/gopurs-strings) | 6162.90 ms | 728.60 ms | 592.33 ms | 647.31 ms | 627.40 ms
↳ /JS | — | 0.12x | 0.10x | 0.11x | 0.10x
[gopurs-strings-extra](https://github.com/0x000000000000000000001/gopurs-strings-extra) | 1737.33 ms | 214.73 ms | 162.84 ms | 210.63 ms | 168.50 ms
↳ /JS | — | 0.12x | 0.09x | 0.12x | 0.10x
[gopurs-unfoldable](https://github.com/0x000000000000000000001/gopurs-unfoldable) | 3643.52 ms | 667.56 ms | 282.60 ms | 647.47 ms | 277.69 ms
↳ /JS | — | 0.18x | 0.08x | 0.18x | 0.08x
[gopurs-unsafe-coerce](https://github.com/0x000000000000000000001/gopurs-unsafe-coerce) | 1619.84 ms | 157.09 ms | 121.23 ms | 155.22 ms | 123.14 ms
↳ /JS | — | 0.10x | 0.07x | 0.10x | 0.08x
[gopurs-uuid](https://github.com/0x000000000000000000001/gopurs-uuid) | 5101.16 ms | 729.99 ms | 437.50 ms | 698.91 ms | 396.71 ms
↳ /JS | — | 0.14x | 0.09x | 0.14x | 0.08x
[gopurs-variant](https://github.com/0x000000000000000000001/gopurs-variant) | 4384.22 ms | 901.47 ms | 257.14 ms | 759.00 ms | 246.13 ms
↳ /JS | — | 0.21x | 0.06x | 0.17x | 0.06x
[gopurs-yoga-json](https://github.com/0x000000000000000000001/gopurs-yoga-json) | 17042.81 ms | 2734.08 ms | 994.93 ms | 2400.94 ms | 856.67 ms
↳ /JS | — | 0.16x | 0.06x | 0.14x | 0.05x
**Total gopurs-*** | <strong>175.75 s</strong> | <strong>28.07 s</strong> | <strong>14.71 s</strong> | <strong>25.54 s</strong> | <strong>14.08 s</strong>
↳ /JS | — | <strong>0.16x</strong> | <strong>0.08x</strong> | <strong>0.15x</strong> | <strong>0.08x</strong>
↳ μ/JS | — | <strong>0.15x</strong> | <strong>0.09x</strong> | <strong>0.14x</strong> | <strong>0.09x</strong>
↳ Q₂/JS | — | <strong>0.15x</strong> | <strong>0.09x</strong> | <strong>0.13x</strong> | <strong>0.09x</strong>
↳ Q₄/JS | — | <strong>0.22x</strong> | <strong>0.12x</strong> | <strong>0.19x</strong> | <strong>0.12x</strong>
↳ G/JS | — | <strong>0.14x</strong> | <strong>0.09x</strong> | <strong>0.13x</strong> | <strong>0.09x</strong>
**Total** | <strong>242.12 s</strong> | <strong>37.34 s</strong> | <strong>17.91 s</strong> | <strong>33.46 s</strong> | <strong>16.80 s</strong>
↳ /JS | — | <strong>0.15x</strong> | <strong>0.07x</strong> | <strong>0.14x</strong> | <strong>0.07x</strong>
↳ μ/JS | — | <strong>0.15x</strong> | <strong>0.09x</strong> | <strong>0.14x</strong> | <strong>0.09x</strong>
↳ Q₂/JS | — | <strong>0.14x</strong> | <strong>0.09x</strong> | <strong>0.13x</strong> | <strong>0.09x</strong>
↳ Q₄/JS | — | <strong>0.22x</strong> | <strong>0.12x</strong> | <strong>0.19x</strong> | <strong>0.12x</strong>
↳ G/JS | — | <strong>0.14x</strong> | <strong>0.09x</strong> | <strong>0.13x</strong> | <strong>0.08x</strong>

</details>

##### Focus on [gopurs](https://github.com/0x000000000000000000001/gopurs) & [googoo](https://github.com/i-am-the-slime/iris-go-backend) (where compilation works on both sides)

![Go compilation focus: googoo vs gopurs (lower is better)](docs/assets/charts/compile-gopurs-googoo.svg?v=ee715b14)

![Go compilation focus: googoo vs gopurs — ratio vs googoo (lower is better)](docs/assets/charts/compile-gopurs-googoo-ratio-googoo.svg?v=27b83f7a)

<details>
<summary>Detailed results</summary>

Scenario (`fe + be + go build`) | [gopurs](https://github.com/0x000000000000000000001/gopurs) (Release)<br>+ `go build` | [gopurs](https://github.com/0x000000000000000000001/gopurs) `--dev`<br>+ `go build -N -l` | [googoo](https://github.com/i-am-the-slime/iris-go-backend) ([iris](https://github.com/purefunctor/purescript-iris) fork)<br>+ `go build`
--- | --- | --- | ---
`App` (14 core) — Cold (fresh `GOCACHE`) | **1.62 s**<br><sub>0.12 s + 1.24 s + 0.26 s</sub> | **1.38 s**<br><sub>0.12 s + 1.01 s + 0.25 s</sub> | **1.66 s**<br><sub>0.17 s + 1.49 s</sub>
↳ gopurs/googoo | 0.98x | 0.83x | —
↳ googoo/gopurs | — | — | 1.03x <sub>(Rel)</sub><br>1.21x <sub>(--dev)</sub>
`App` (14 core) — Inc 1-file (literal edit) | **0.22 s**<br><sub>0.01 s + 0.09 s + 0.12 s</sub> | **0.18 s**<br><sub>0.01 s + 0.08 s + 0.10 s</sub> | **0.28 s**<br><sub>0.17 s + 0.11 s</sub>
↳ gopurs/googoo | 0.78x | 0.66x | —
↳ googoo/gopurs | — | — | 1.28x <sub>(Rel)</sub><br>1.53x <sub>(--dev)</sub>
`App` (14 core) — Inc 1-file (structural export) | **0.11 s**<br><sub>0.01 s + 0.10 s + 0.00 s</sub> | **0.07 s**<br><sub>0.01 s + 0.06 s + 0.00 s</sub> | **0.22 s**<br><sub>0.17 s + 0.05 s</sub>
↳ gopurs/googoo | 0.52x | 0.32x | —
↳ googoo/gopurs | — | — | 1.92x <sub>(Rel)</sub><br>3.09x <sub>(--dev)</sub>
`AppAll` (106 total) — Cold (fresh `GOCACHE`) | **2.49 s**<br><sub>0.18 s + 1.39 s + 0.94 s</sub> | **1.82 s**<br><sub>0.17 s + 1.04 s + 0.61 s</sub> | **2.06 s**<br><sub>0.33 s + 1.74 s</sub>
↳ gopurs/googoo | 1.21x | 0.88x | —
↳ googoo/gopurs | — | — | 0.83x <sub>(Rel)</sub><br>1.13x <sub>(--dev)</sub>
`AppAll` (106 total) — Inc 1-file (literal edit) | **0.24 s**<br><sub>0.01 s + 0.08 s + 0.15 s</sub> | **0.20 s**<br><sub>0.01 s + 0.08 s + 0.11 s</sub> | **0.49 s**<br><sub>0.33 s + 0.15 s</sub>
↳ gopurs/googoo | 0.50x | 0.42x | —
↳ googoo/gopurs | — | — | 2.00x <sub>(Rel)</sub><br>2.41x <sub>(--dev)</sub>
`AppAll` (106 total) — Inc 1-file (structural export) | **0.10 s**<br><sub>0.01 s + 0.09 s + 0.00 s</sub> | **0.08 s**<br><sub>0.01 s + 0.07 s + 0.00 s</sub> | **0.40 s**<br><sub>0.34 s + 0.07 s</sub>
↳ gopurs/googoo | 0.25x | 0.21x | —
↳ googoo/gopurs | — | — | 3.94x <sub>(Rel)</sub><br>4.79x <sub>(--dev)</sub>
**Total** | <strong>4.79 s</strong> | <strong>3.74 s</strong> | <strong>5.12 s</strong>
↳ gopurs/googoo | <strong>0.94x</strong> | <strong>0.73x</strong> | —
↳ μ(gopurs/googoo) | <strong>0.71x</strong> | <strong>0.55x</strong> | —
↳ Q₂(gopurs/googoo) | <strong>0.65x</strong> | <strong>0.54x</strong> | —
↳ Q₄(gopurs/googoo) | <strong>1.21x</strong> | <strong>0.88x</strong> | —
↳ G(gopurs/googoo) | <strong>0.63x</strong> | <strong>0.49x</strong> | —
↳ googoo/gopurs | — | — | <strong>1.07x</strong> <sub>(Rel)</sub><br><strong>1.37x</strong> <sub>(--dev)</sub>
↳ μ(googoo/gopurs) | — | — | <strong>1.83x</strong> <sub>(Rel)</sub><br><strong>2.36x</strong> <sub>(--dev)</sub>
↳ Q₂(googoo/gopurs) | — | — | <strong>1.60x</strong> <sub>(Rel)</sub><br><strong>1.97x</strong> <sub>(--dev)</sub>
↳ Q₄(googoo/gopurs) | — | — | <strong>3.94x</strong> <sub>(Rel)</sub><br><strong>4.79x</strong> <sub>(--dev)</sub>
↳ G(googoo/gopurs) | — | — | <strong>1.60x</strong> <sub>(Rel)</sub><br><strong>2.05x</strong> <sub>(--dev)</sub>

</details>

#### ... to Rust

![Rust backend cold compilation time across projects (lower is better)](docs/assets/charts/compile-rust.svg?v=dfa2e0bb)

![Rust backend cold compilation across projects — ratio vs JS host (lower is better)](docs/assets/charts/compile-rust-ratio-js.svg?v=69d97da0)

<details>
<summary>Detailed results</summary>

Benchmark   | [purust](https://github.com/0x000000000000000000001/purust) JS binary<br>(compiled by `purs`) | [purust](https://github.com/0x000000000000000000001/purust) Go binary<br>(compiled by [gopurs](https://github.com/0x000000000000000000001/gopurs)) | [purust](https://github.com/0x000000000000000000001/purust) Go binary<br>with `--dev`<br>(compiled by [gopurs](https://github.com/0x000000000000000000001/gopurs)) | [purust](https://github.com/0x000000000000000000001/purust) Rust binary<br>(compiled by [purust](https://github.com/0x000000000000000000001/purust)) | [purust](https://github.com/0x000000000000000000001/purust) Rust binary<br>with `--dev`<br>(compiled by [purust](https://github.com/0x000000000000000000001/purust))
----------- | --------- | ------------------ | --------------------- | ------------------ | ---------------------
[b8x](https://github.com/0x000000000000000000001/b8x.pub) | 83.46 s | 17.70 s | 6.56 s | 9.87 s | 4.75 s
↳ /JS | — | 0.21x | 0.08x | 0.12x | 0.06x
[purust-aff](https://github.com/0x000000000000000000001/purust-aff) | 5272.21 ms | 1439.27 ms | 919.48 ms | 993.41 ms | 675.97 ms
↳ /JS | — | 0.27x | 0.17x | 0.19x | 0.13x
[purust-argonaut-codecs](https://github.com/0x000000000000000000001/purust-argonaut-codecs) | 7075.40 ms | 2244.77 ms | 894.29 ms | 1578.16 ms | 652.93 ms
↳ /JS | — | 0.32x | 0.13x | 0.22x | 0.09x
[purust-argonaut-core](https://github.com/0x000000000000000000001/purust-argonaut-core) | 5335.25 ms | 1104.20 ms | 706.77 ms | 789.35 ms | 574.34 ms
↳ /JS | — | 0.21x | 0.13x | 0.15x | 0.11x
[purust-arraybuffer-types](https://github.com/0x000000000000000000001/purust-arraybuffer-types) | 875.43 ms | 132.87 ms | 110.67 ms | 113.02 ms | 93.88 ms
↳ /JS | — | 0.15x | 0.13x | 0.13x | 0.11x
[purust-arrays](https://github.com/0x000000000000000000001/purust-arrays) | 9637.66 ms | 3544.00 ms | 4541.89 ms | 2536.42 ms | 3299.25 ms
↳ /JS | — | 0.37x | 0.47x | 0.26x | 0.34x
[purust-assert](https://github.com/0x000000000000000000001/purust-assert) | 911.95 ms | 137.29 ms | 115.01 ms | 114.16 ms | 96.00 ms
↳ /JS | — | 0.15x | 0.13x | 0.13x | 0.11x
[purust-avar](https://github.com/0x000000000000000000001/purust-avar) | 2203.29 ms | 479.85 ms | 344.26 ms | 340.04 ms | 246.36 ms
↳ /JS | — | 0.22x | 0.16x | 0.15x | 0.11x
[purust-catenable-lists](https://github.com/0x000000000000000000001/purust-catenable-lists) | 3327.19 ms | 682.18 ms | 451.72 ms | 511.87 ms | 371.36 ms
↳ /JS | — | 0.21x | 0.14x | 0.15x | 0.11x
[purust-console](https://github.com/0x000000000000000000001/purust-console) | 1062.51 ms | 161.87 ms | 154.90 ms | 197.10 ms | 154.36 ms
↳ /JS | — | 0.15x | 0.15x | 0.19x | 0.15x
[purust-datetime](https://github.com/0x000000000000000000001/purust-datetime) | 5997.68 ms | 1463.02 ms | 1329.76 ms | 1117.24 ms | 989.63 ms
↳ /JS | — | 0.24x | 0.22x | 0.19x | 0.17x
[purust-effect](https://github.com/0x000000000000000000001/purust-effect) | 1893.71 ms | 736.73 ms | 500.80 ms | 518.27 ms | 357.44 ms
↳ /JS | — | 0.39x | 0.26x | 0.27x | 0.19x
[purust-enums](https://github.com/0x000000000000000000001/purust-enums) | 3653.65 ms | 850.45 ms | 398.70 ms | 668.22 ms | 317.27 ms
↳ /JS | — | 0.23x | 0.11x | 0.18x | 0.09x
[purust-exceptions](https://github.com/0x000000000000000000001/purust-exceptions) | 1532.72 ms | 257.72 ms | 191.97 ms | 205.06 ms | 154.58 ms
↳ /JS | — | 0.17x | 0.13x | 0.13x | 0.10x
[purust-exists](https://github.com/0x000000000000000000001/purust-exists) | 833.41 ms | 122.77 ms | 105.61 ms | 110.03 ms | 93.17 ms
↳ /JS | — | 0.15x | 0.13x | 0.13x | 0.11x
[purust-foldable-traversable](https://github.com/0x000000000000000000001/purust-foldable-traversable) | 4456.49 ms | 1543.11 ms | 610.00 ms | 1389.99 ms | 566.66 ms
↳ /JS | — | 0.35x | 0.14x | 0.31x | 0.13x
[purust-foreign](https://github.com/0x000000000000000000001/purust-foreign) | 4450.06 ms | 991.72 ms | 666.70 ms | 805.84 ms | 559.94 ms
↳ /JS | — | 0.22x | 0.15x | 0.18x | 0.13x
[purust-foreign-object](https://github.com/0x000000000000000000001/purust-foreign-object) | 8056.15 ms | 2059.80 ms | 1129.35 ms | 1495.83 ms | 808.27 ms
↳ /JS | — | 0.26x | 0.14x | 0.19x | 0.10x
[purust-free](https://github.com/0x000000000000000000001/purust-free) | 3382.89 ms | 692.83 ms | 465.56 ms | 601.28 ms | 430.11 ms
↳ /JS | — | 0.20x | 0.14x | 0.18x | 0.13x
[purust-functions](https://github.com/0x000000000000000000001/purust-functions) | 1589.75 ms | 571.33 ms | 433.61 ms | 428.00 ms | 324.43 ms
↳ /JS | — | 0.36x | 0.27x | 0.27x | 0.20x
[purust-integers](https://github.com/0x000000000000000000001/purust-integers) | 2132.68 ms | 882.84 ms | 1111.63 ms | 644.91 ms | 781.12 ms
↳ /JS | — | 0.41x | 0.52x | 0.30x | 0.37x
[purust-js-bigints](https://github.com/0x000000000000000000001/purust-js-bigints) | 6297.14 ms | 1594.12 ms | 1251.69 ms | 1408.53 ms | 1054.54 ms
↳ /JS | — | 0.25x | 0.20x | 0.22x | 0.17x
[purust-js-date](https://github.com/0x000000000000000000001/purust-js-date) | 5088.34 ms | 816.61 ms | 570.62 ms | 648.65 ms | 485.18 ms
↳ /JS | — | 0.16x | 0.11x | 0.13x | 0.10x
[purust-js-promise](https://github.com/0x000000000000000000001/purust-js-promise) | 5354.25 ms | 1295.94 ms | 817.61 ms | 854.84 ms | 1061.55 ms
↳ /JS | — | 0.24x | 0.15x | 0.16x | 0.20x
[purust-js-promise-aff](https://github.com/0x000000000000000000001/purust-js-promise-aff) | 5455.31 ms | 1060.47 ms | 713.28 ms | 781.34 ms | 538.13 ms
↳ /JS | — | 0.19x | 0.13x | 0.14x | 0.10x
[purust-lazy](https://github.com/0x000000000000000000001/purust-lazy) | 2497.30 ms | 414.59 ms | 366.53 ms | 332.71 ms | 266.18 ms
↳ /JS | — | 0.17x | 0.15x | 0.13x | 0.11x
[purust-node-buffer](https://github.com/0x000000000000000000001/purust-node-buffer) | 2324.32 ms | 443.75 ms | 335.38 ms | 350.32 ms | 290.38 ms
↳ /JS | — | 0.19x | 0.14x | 0.15x | 0.12x
[purust-node-child-process](https://github.com/0x000000000000000000001/purust-node-child-process) | 6006.09 ms | 1284.91 ms | 733.71 ms | 846.30 ms | 576.78 ms
↳ /JS | — | 0.21x | 0.12x | 0.14x | 0.10x
[purust-node-event-emitter](https://github.com/0x000000000000000000001/purust-node-event-emitter) | 11857.49 ms | 3381.29 ms | 2366.33 ms | 2652.80 ms | 1553.01 ms
↳ /JS | — | 0.29x | 0.20x | 0.22x | 0.13x
[purust-node-fs](https://github.com/0x000000000000000000001/purust-node-fs) | 11115.92 ms | 3428.62 ms | 1619.12 ms | 1128.63 ms | 648.81 ms
↳ /JS | — | 0.31x | 0.15x | 0.10x | 0.06x
[purust-node-http](https://github.com/0x000000000000000000001/purust-node-http) | 5964.47 ms | 1048.32 ms | 684.23 ms | 818.97 ms | 569.20 ms
↳ /JS | — | 0.18x | 0.11x | 0.14x | 0.10x
[purust-node-net](https://github.com/0x000000000000000000001/purust-node-net) | 1909.96 ms | 401.34 ms | 308.28 ms | 311.92 ms | 226.71 ms
↳ /JS | — | 0.21x | 0.16x | 0.16x | 0.12x
[purust-node-os](https://github.com/0x000000000000000000001/purust-node-os) | 4554.08 ms | 963.06 ms | 601.38 ms | 649.76 ms | 514.40 ms
↳ /JS | — | 0.21x | 0.13x | 0.14x | 0.11x
[purust-node-path](https://github.com/0x000000000000000000001/purust-node-path) | 912.52 ms | 153.00 ms | 115.09 ms | 121.42 ms | 95.50 ms
↳ /JS | — | 0.17x | 0.13x | 0.13x | 0.10x
[purust-node-process](https://github.com/0x000000000000000000001/purust-node-process) | 6145.23 ms | 1325.46 ms | 689.92 ms | 1029.55 ms | 570.57 ms
↳ /JS | — | 0.22x | 0.11x | 0.17x | 0.09x
[purust-node-streams](https://github.com/0x000000000000000000001/purust-node-streams) | 3541.58 ms | 710.07 ms | 553.69 ms | 539.27 ms | 421.40 ms
↳ /JS | — | 0.20x | 0.16x | 0.15x | 0.12x
[purust-now](https://github.com/0x000000000000000000001/purust-now) | 5334.28 ms | 961.53 ms | 621.21 ms | 760.47 ms | 537.16 ms
↳ /JS | — | 0.18x | 0.12x | 0.14x | 0.10x
[purust-nullable](https://github.com/0x000000000000000000001/purust-nullable) | 1154.93 ms | 182.75 ms | 153.91 ms | 161.91 ms | 128.55 ms
↳ /JS | — | 0.16x | 0.13x | 0.14x | 0.11x
[purust-numbers](https://github.com/0x000000000000000000001/purust-numbers) | 1508.53 ms | 409.90 ms | 305.16 ms | 299.40 ms | 217.21 ms
↳ /JS | — | 0.27x | 0.20x | 0.20x | 0.14x
[purust-ordered-collections](https://github.com/0x000000000000000000001/purust-ordered-collections) | 7265.96 ms | 2077.36 ms | 1375.78 ms | 1768.98 ms | 1069.98 ms
↳ /JS | — | 0.29x | 0.19x | 0.24x | 0.15x
[purust-partial](https://github.com/0x000000000000000000001/purust-partial) | 1221.69 ms | 212.33 ms | 166.48 ms | 171.02 ms | 138.90 ms
↳ /JS | — | 0.17x | 0.14x | 0.14x | 0.11x
[purust-prelude](https://github.com/0x000000000000000000001/purust-prelude) | 1579.01 ms | 418.95 ms | 251.28 ms | 325.27 ms | 199.97 ms
↳ /JS | — | 0.27x | 0.16x | 0.21x | 0.13x
[purust-quickcheck](https://github.com/0x000000000000000000001/purust-quickcheck) | 4899.00 ms | 950.58 ms | 632.51 ms | 732.75 ms | 512.35 ms
↳ /JS | — | 0.19x | 0.13x | 0.15x | 0.10x
[purust-random](https://github.com/0x000000000000000000001/purust-random) | 1181.15 ms | 195.37 ms | 160.38 ms | 163.26 ms | 142.82 ms
↳ /JS | — | 0.17x | 0.14x | 0.14x | 0.12x
[purust-record](https://github.com/0x000000000000000000001/purust-record) | 961.63 ms | 158.09 ms | 140.11 ms | 133.06 ms | 118.14 ms
↳ /JS | — | 0.16x | 0.15x | 0.14x | 0.12x
[purust-refs](https://github.com/0x000000000000000000001/purust-refs) | 1058.30 ms | 198.48 ms | 144.00 ms | 151.47 ms | 114.71 ms
↳ /JS | — | 0.19x | 0.14x | 0.14x | 0.11x
[purust-run](https://github.com/0x000000000000000000001/purust-run) | 5952.70 ms | 1015.76 ms | 681.97 ms | 814.46 ms | 579.72 ms
↳ /JS | — | 0.17x | 0.11x | 0.14x | 0.10x
[purust-spec](https://github.com/0x000000000000000000001/purust-spec) | 19210.53 ms | 4029.60 ms | 1785.21 ms | 2396.97 ms | 1332.78 ms
↳ /JS | — | 0.21x | 0.09x | 0.12x | 0.07x
[purust-spec-discovery](https://github.com/0x000000000000000000001/purust-spec-discovery) | 21749.38 ms | 4792.14 ms | 2408.75 ms | 4263.42 ms | 2937.00 ms
↳ /JS | — | 0.22x | 0.11x | 0.20x | 0.14x
[purust-spec-node](https://github.com/0x000000000000000000001/purust-spec-node) | 17405.75 ms | 3561.81 ms | 1639.38 ms | 2335.50 ms | 1293.84 ms
↳ /JS | — | 0.20x | 0.09x | 0.13x | 0.07x
[purust-st](https://github.com/0x000000000000000000001/purust-st) | 1467.80 ms | 245.82 ms | 201.65 ms | 204.60 ms | 169.64 ms
↳ /JS | — | 0.17x | 0.14x | 0.14x | 0.12x
[purust-strings](https://github.com/0x000000000000000000001/purust-strings) | 8508.17 ms | 2281.54 ms | 1304.94 ms | 1675.02 ms | 1041.92 ms
↳ /JS | — | 0.27x | 0.15x | 0.20x | 0.12x
[purust-strings-extra](https://github.com/0x000000000000000000001/purust-strings-extra) | 5195.36 ms | 1594.01 ms | 1538.56 ms | 1071.32 ms | 827.60 ms
↳ /JS | — | 0.31x | 0.30x | 0.21x | 0.16x
[purust-unfoldable](https://github.com/0x000000000000000000001/purust-unfoldable) | 3096.00 ms | 641.17 ms | 616.88 ms | 580.08 ms | 618.92 ms
↳ /JS | — | 0.21x | 0.20x | 0.19x | 0.20x
[purust-unsafe-coerce](https://github.com/0x000000000000000000001/purust-unsafe-coerce) | 1726.80 ms | 324.02 ms | 256.99 ms | 245.34 ms | 201.22 ms
↳ /JS | — | 0.19x | 0.15x | 0.14x | 0.12x
[purust-uuid](https://github.com/0x000000000000000000001/purust-uuid) | 11468.06 ms | 2343.74 ms | 963.12 ms | 1607.32 ms | 831.46 ms
↳ /JS | — | 0.20x | 0.08x | 0.14x | 0.07x
[purust-variant](https://github.com/0x000000000000000000001/purust-variant) | 5681.32 ms | 1764.06 ms | 554.42 ms | 1298.87 ms | 424.99 ms
↳ /JS | — | 0.31x | 0.10x | 0.23x | 0.07x
[purust-yoga-json](https://github.com/0x000000000000000000001/purust-yoga-json) | 21767.94 ms | 4499.91 ms | 2522.56 ms | 3275.96 ms | 1694.82 ms
↳ /JS | — | 0.21x | 0.12x | 0.15x | 0.08x
**Total purust-*** | <strong>302.10 s</strong> | <strong>71.28 s</strong> | <strong>45.33 s</strong> | <strong>52.07 s</strong> | <strong>35.55 s</strong>
↳ /JS | — | <strong>0.24x</strong> | <strong>0.15x</strong> | <strong>0.17x</strong> | <strong>0.12x</strong>
↳ μ/JS | — | <strong>0.23x</strong> | <strong>0.16x</strong> | <strong>0.17x</strong> | <strong>0.13x</strong>
↳ Q₂/JS | — | <strong>0.21x</strong> | <strong>0.14x</strong> | <strong>0.15x</strong> | <strong>0.11x</strong>
↳ Q₄/JS | — | <strong>0.41x</strong> | <strong>0.52x</strong> | <strong>0.31x</strong> | <strong>0.37x</strong>
↳ G/JS | — | <strong>0.22x</strong> | <strong>0.15x</strong> | <strong>0.17x</strong> | <strong>0.12x</strong>
**Total** | <strong>385.55 s</strong> | <strong>88.98 s</strong> | <strong>51.90 s</strong> | <strong>61.94 s</strong> | <strong>40.31 s</strong>
↳ /JS | — | <strong>0.23x</strong> | <strong>0.13x</strong> | <strong>0.16x</strong> | <strong>0.10x</strong>
↳ μ/JS | — | <strong>0.23x</strong> | <strong>0.16x</strong> | <strong>0.17x</strong> | <strong>0.12x</strong>
↳ Q₂/JS | — | <strong>0.21x</strong> | <strong>0.14x</strong> | <strong>0.15x</strong> | <strong>0.11x</strong>
↳ Q₄/JS | — | <strong>0.41x</strong> | <strong>0.52x</strong> | <strong>0.31x</strong> | <strong>0.37x</strong>
↳ G/JS | — | <strong>0.22x</strong> | <strong>0.15x</strong> | <strong>0.17x</strong> | <strong>0.12x</strong>

</details>

> Note: all `--dev` columns above measure cold one-shot CLI runs (`--no-cache`, without daemon) for apples-to-apples comparisons; see the `Focus on b8x` section above for resident `--dev --daemon` measurements.

#### ... to PHP

![PHP backend cold end-to-end compilation time across projects (lower is better)](docs/assets/charts/compile-php.svg?v=aa6ebb88)

![PHP backend cold end-to-end compilation across projects — ratio vs JS host (lower is better)](docs/assets/charts/compile-php-ratio-js.svg?v=058dfaa6)

<details>
<summary>Detailed results</summary>

Benchmark   | [phpurs](https://github.com/0x000000000000000000001/phpurs) JS binary<br>(Node.js V8) | [phpurs](https://github.com/0x000000000000000000001/phpurs) Go binary<br>(compiled by [gopurs](https://github.com/0x000000000000000000001/gopurs)) | [phpurs](https://github.com/0x000000000000000000001/phpurs) Go binary<br>with `--dev`<br>(compiled by [gopurs](https://github.com/0x000000000000000000001/gopurs)) | [phpurs](https://github.com/0x000000000000000000001/phpurs) Rust binary<br>(compiled by [purust](https://github.com/0x000000000000000000001/purust)) | [phpurs](https://github.com/0x000000000000000000001/phpurs) Rust binary<br>with `--dev`<br>(compiled by [purust](https://github.com/0x000000000000000000001/purust))
----------- | --------- | ------------------ | --------------------- | ------------------ | ---------------------
[polypurs AppStable (148)](https://github.com/0x000000000000000000001/polypurs) | 6766.80 ms | 1148.30 ms | 726.60 ms | 706.80 ms | 560.40 ms
↳ /JS | — | 0.17x | 0.11x | 0.10x | 0.08x
[phpurs-avar](https://github.com/0x000000000000000000001/phpurs-avar) | 1471.00 ms | 284.30 ms | 194.50 ms | 207.40 ms | 160.50 ms
↳ /JS | — | 0.19x | 0.13x | 0.14x | 0.11x
[phpurs-console](https://github.com/0x000000000000000000001/phpurs-console) | 675.60 ms | 88.90 ms | 78.80 ms | 74.10 ms | 69.90 ms
↳ /JS | — | 0.13x | 0.12x | 0.11x | 0.10x
[phpurs-enums](https://github.com/0x000000000000000000001/phpurs-enums) | 2326.00 ms | 436.20 ms | 265.40 ms | 336.80 ms | 222.90 ms
↳ /JS | — | 0.19x | 0.11x | 0.14x | 0.10x
[phpurs-foldable-traversable](https://github.com/0x000000000000000000001/phpurs-foldable-traversable) | 2160.60 ms | 471.80 ms | 356.20 ms | 371.60 ms | 289.10 ms
↳ /JS | — | 0.22x | 0.16x | 0.17x | 0.13x
[phpurs-js-promise-aff](https://github.com/0x000000000000000000001/phpurs-js-promise-aff) | 3561.70 ms | 624.60 ms | 399.10 ms | 457.40 ms | 336.50 ms
↳ /JS | — | 0.18x | 0.11x | 0.13x | 0.09x
[phpurs-node-fs](https://github.com/0x000000000000000000001/phpurs-node-fs) | 4147.50 ms | 674.10 ms | 471.00 ms | 452.70 ms | 396.30 ms
↳ /JS | — | 0.16x | 0.11x | 0.11x | 0.10x
[phpurs-node-http](https://github.com/0x000000000000000000001/phpurs-node-http) | 3754.90 ms | 601.10 ms | 435.20 ms | 435.70 ms | 371.70 ms
↳ /JS | — | 0.16x | 0.12x | 0.12x | 0.10x
[phpurs-now](https://github.com/0x000000000000000000001/phpurs-now) | 3732.70 ms | 560.20 ms | 422.90 ms | 412.80 ms | 352.00 ms
↳ /JS | — | 0.15x | 0.11x | 0.11x | 0.09x
[phpurs-nullable](https://github.com/0x000000000000000000001/phpurs-nullable) | 957.30 ms | 131.20 ms | 101.20 ms | 105.30 ms | 88.50 ms
↳ /JS | — | 0.14x | 0.11x | 0.11x | 0.09x
[phpurs-partial](https://github.com/0x000000000000000000001/phpurs-partial) | 914.80 ms | 115.40 ms | 105.60 ms | 94.40 ms | 89.20 ms
↳ /JS | — | 0.13x | 0.12x | 0.10x | 0.10x
[phpurs-record](https://github.com/0x000000000000000000001/phpurs-record) | 728.30 ms | 102.80 ms | 94.60 ms | 82.90 ms | 82.70 ms
↳ /JS | — | 0.14x | 0.13x | 0.11x | 0.11x
[phpurs-refs](https://github.com/0x000000000000000000001/phpurs-refs) | 667.30 ms | 90.90 ms | 78.40 ms | 74.50 ms | 70.00 ms
↳ /JS | — | 0.14x | 0.12x | 0.11x | 0.10x
[phpurs-run](https://github.com/0x000000000000000000001/phpurs-run) | 3510.90 ms | 565.00 ms | 408.60 ms | 405.60 ms | 339.70 ms
↳ /JS | — | 0.16x | 0.12x | 0.12x | 0.10x
[phpurs-simple-json](https://github.com/0x000000000000000000001/phpurs-simple-json) | 3805.20 ms | 703.10 ms | 445.80 ms | 523.80 ms | 383.90 ms
↳ /JS | — | 0.18x | 0.12x | 0.14x | 0.10x
[phpurs-st](https://github.com/0x000000000000000000001/phpurs-st) | 1046.20 ms | 144.30 ms | 125.90 ms | 115.60 ms | 109.30 ms
↳ /JS | — | 0.14x | 0.12x | 0.11x | 0.10x
[phpurs-strings-extra](https://github.com/0x000000000000000000001/phpurs-strings-extra) | 3107.60 ms | 717.30 ms | 646.30 ms | 518.90 ms | 489.90 ms
↳ /JS | — | 0.23x | 0.21x | 0.17x | 0.16x
[phpurs-unfoldable](https://github.com/0x000000000000000000001/phpurs-unfoldable) | 1463.50 ms | 249.90 ms | 197.80 ms | 191.70 ms | 165.60 ms
↳ /JS | — | 0.17x | 0.14x | 0.13x | 0.11x
[phpurs-unsafe-coerce](https://github.com/0x000000000000000000001/phpurs-unsafe-coerce) | 673.30 ms | 83.40 ms | 73.40 ms | 67.80 ms | 66.00 ms
↳ /JS | — | 0.12x | 0.11x | 0.10x | 0.10x
[phpurs-uuid](https://github.com/0x000000000000000000001/phpurs-uuid) | 1972.80 ms | 327.40 ms | 277.10 ms | 251.00 ms | 235.60 ms
↳ /JS | — | 0.17x | 0.14x | 0.13x | 0.12x
**Total phpurs-*** | <strong>40.68 s</strong> | <strong>6.97 s</strong> | <strong>5.18 s</strong> | <strong>5.18 s</strong> | <strong>4.32 s</strong>
↳ /JS | — | <strong>0.17x</strong> | <strong>0.13x</strong> | <strong>0.13x</strong> | <strong>0.11x</strong>
↳ μ/JS | — | <strong>0.16x</strong> | <strong>0.13x</strong> | <strong>0.12x</strong> | <strong>0.11x</strong>
↳ Q₂/JS | — | <strong>0.16x</strong> | <strong>0.12x</strong> | <strong>0.12x</strong> | <strong>0.10x</strong>
↳ Q₄/JS | — | <strong>0.23x</strong> | <strong>0.21x</strong> | <strong>0.17x</strong> | <strong>0.16x</strong>
↳ G/JS | — | <strong>0.16x</strong> | <strong>0.12x</strong> | <strong>0.12x</strong> | <strong>0.11x</strong>
**Total** | <strong>47.44 s</strong> | <strong>8.12 s</strong> | <strong>5.90 s</strong> | <strong>5.89 s</strong> | <strong>4.88 s</strong>
↳ /JS | — | <strong>0.17x</strong> | <strong>0.12x</strong> | <strong>0.12x</strong> | <strong>0.10x</strong>
↳ μ/JS | — | <strong>0.16x</strong> | <strong>0.13x</strong> | <strong>0.12x</strong> | <strong>0.11x</strong>
↳ Q₂/JS | — | <strong>0.16x</strong> | <strong>0.12x</strong> | <strong>0.11x</strong> | <strong>0.10x</strong>
↳ Q₄/JS | — | <strong>0.23x</strong> | <strong>0.21x</strong> | <strong>0.17x</strong> | <strong>0.16x</strong>
↳ G/JS | — | <strong>0.16x</strong> | <strong>0.12x</strong> | <strong>0.12x</strong> | <strong>0.10x</strong>

</details>

#### ... to Python

![Python backend cold end-to-end compilation time across projects (lower is better)](docs/assets/charts/compile-python.svg?v=d34f7087)

![Python backend cold end-to-end compilation across projects, ratio vs JS host (lower is better)](docs/assets/charts/compile-python-ratio-js.svg?v=dbb47cc0)

<details>
<summary>Detailed results</summary>

Benchmark | [pypurs](https://github.com/0x000000000000000000001/pypurs) JS binary<br>(Node.js V8) | [pypurs](https://github.com/0x000000000000000000001/pypurs) Rust binary<br>(compiled by [purust](https://github.com/0x000000000000000000001/purust)) | [pypurs](https://github.com/0x000000000000000000001/pypurs) Rust binary<br>with `--dev`<br>(compiled by [purust](https://github.com/0x000000000000000000001/purust))
--- | --- | --- | ---
[hello-world](https://github.com/0x000000000000000000001/pypurs/tree/main/examples/hello-world) | 1445.90 ms | 181.50 ms | 169.50 ms
↳ /JS | — | 0.13x | 0.12x
[task-list-api](https://github.com/0x000000000000000000001/pypurs/tree/main/examples/task-list-api) | 2566.00 ms | 306.90 ms | 265.50 ms
↳ /JS | — | 0.12x | 0.10x
[pypurs-arrays](https://github.com/0x000000000000000000001/pypurs-arrays) | 3307.20 ms | 2498.90 ms | 1078.60 ms
↳ /JS | — | 0.76x | 0.33x
[pypurs-strings](https://github.com/0x000000000000000000001/pypurs-strings) | 3557.90 ms | 720.60 ms | 304.00 ms
↳ /JS | — | 0.20x | 0.085x
[pypurs-ordered-collections](https://github.com/0x000000000000000000001/pypurs-ordered-collections) | 4279.20 ms | 1410.40 ms | 502.60 ms
↳ /JS | — | 0.33x | 0.12x
[pypurs-aff](https://github.com/0x000000000000000000001/pypurs-aff) | 2288.30 ms | 321.00 ms | 271.20 ms
↳ /JS | — | 0.14x | 0.12x
[pypurs-spec](https://github.com/0x000000000000000000001/pypurs-spec) | 7428.20 ms | 787.70 ms | 578.50 ms
↳ /JS | — | 0.11x | 0.078x
[pypurs-node-http](https://github.com/0x000000000000000000001/pypurs-node-http) | 2802.30 ms | 313.80 ms | 273.60 ms
↳ /JS | — | 0.11x | 0.098x
[polypurs-core (150)](https://github.com/0x000000000000000000001/polypurs) | 5172.40 ms | 538.20 ms | 405.90 ms
↳ /JS | — | 0.10x | 0.078x
[b8x (Test.Main)](https://github.com/0x000000000000000000001/b8x.pub) | 40292.10 ms | 3823.70 ms | 2716.40 ms
↳ /JS | — | 0.095x | 0.067x
**Total** | <strong>73.14 s</strong> | <strong>10.90 s</strong> | <strong>6.57 s</strong>
↳ /JS | — | <strong>0.15x</strong> | <strong>0.090x</strong>
↳ μ/JS | — | <strong>0.21x</strong> | <strong>0.12x</strong>
↳ Q₂/JS | — | <strong>0.12x</strong> | <strong>0.10x</strong>
↳ Q₄/JS | — | <strong>0.76x</strong> | <strong>0.33x</strong>
↳ G/JS | — | <strong>0.16x</strong> | <strong>0.11x</strong>

</details>

#### ... to Multi-tier (`octopurs`)

![Multi-tier octopurs end-to-end compilation time across projects: Cold vs Incremental 1-file edit in Release and --dev (lower is better)](docs/assets/charts/compile-octopurs.svg?v=931f0c3e)

![Multi-tier octopurs compilation across projects, ratio vs Cold Release (lower is better)](docs/assets/charts/compile-octopurs-ratio-cold.svg?v=13339801)

<details>
<summary>Detailed results</summary>

Benchmark (`fe + split/emit + backends`) | Active slices (modules) | [octopurs](https://github.com/0x000000000000000000001/octopurs) (Release)<br>Cold | [octopurs](https://github.com/0x000000000000000000001/octopurs) `--dev`<br>Cold | [octopurs](https://github.com/0x000000000000000000001/octopurs) (Release)<br>Inc 1-file | [octopurs](https://github.com/0x000000000000000000001/octopurs) `--dev`<br>Inc 1-file
--- | --- | --- | --- | --- | ---
[b8x](https://github.com/0x000000000000000000001/b8x.pub) (JS + Go + Rust + PHP, 2,711 mods) | JS 1,293 · Go 102 · Rust 102 · PHP 102 | **12.09 s**<br><sub>1.25 s + 833 ms + 9.49 s</sub> | **7.86 s**<br><sub>1.26 s + 787 ms + 5.75 s</sub> | **875 ms**<br><sub>119 ms + 6 ms + 674 ms</sub> | **816 ms**<br><sub>119 ms + 6 ms + 649 ms</sub>
↳ /Cold | — | — | 0.65x | 0.072x | 0.068x
[invoice-pipeline (Go + PHP + JS + Rust)](https://github.com/0x000000000000000000001/octopurs/tree/main/examples/invoice-pipeline) | Go 112 · Rust 105 · PHP 104 · JS 102 | **8.51 s**<br><sub>99 ms + 101 ms + 8.24 s</sub> | **5.55 s**<br><sub>98 ms + 111 ms + 5.30 s</sub> | **706 ms**<br><sub>119 ms + 77 ms + 461 ms</sub> | **582 ms**<br><sub>116 ms + 75 ms + 347 ms</sub>
↳ /Cold | — | — | 0.65x | 0.083x | 0.068x
[real-libs (Go + PHP GD/sodium + Rust + JS)](https://github.com/0x000000000000000000001/octopurs/tree/main/examples/real-libs) | Go 102 · PHP 102 · Rust 102 · JS 102 | **8.37 s**<br><sub>95 ms + 93 ms + 8.12 s</sub> | **5.52 s**<br><sub>94 ms + 95 ms + 5.28 s</sub> | **332 ms**<br><sub>13 ms + 4 ms + 273 ms</sub> | **287 ms**<br><sub>13 ms + 4 ms + 231 ms</sub>
↳ /Cold | — | — | 0.66x | 0.04x | 0.034x
[ecosystem-packages (Cargo + Go + npm + Composer)](https://github.com/0x000000000000000000001/octopurs/tree/main/examples/ecosystem-packages) | Go 103 · Rust 102 · JS 102 · PHP 102 | **8.42 s**<br><sub>95 ms + 93 ms + 8.16 s</sub> | **5.45 s**<br><sub>95 ms + 112 ms + 5.20 s</sub> | **340 ms**<br><sub>14 ms + 3 ms + 279 ms</sub> | **294 ms**<br><sub>14 ms + 4 ms + 236 ms</sub>
↳ /Cold | — | — | 0.65x | 0.04x | 0.035x
[fullstack-browser (Browser + Go + Rust)](https://github.com/0x000000000000000000001/octopurs/tree/main/examples/fullstack-browser) | Browser 103 · Rust 102 · Go 103 | **8.29 s**<br><sub>93 ms + 80 ms + 8.04 s</sub> | **5.35 s**<br><sub>95 ms + 73 ms + 5.14 s</sub> | **506 ms**<br><sub>105 ms + 55 ms + 294 ms</sub> | **447 ms**<br><sub>105 ms + 56 ms + 240 ms</sub>
↳ /Cold | — | — | 0.65x | 0.061x | 0.054x
[docker-deploy (Go + Rust + PHP)](https://github.com/0x000000000000000000001/octopurs/tree/main/examples/docker-deploy) | Go 102 · PHP 102 · Rust 102 | **8.27 s**<br><sub>94 ms + 83 ms + 8.03 s</sub> | **5.36 s**<br><sub>93 ms + 88 ms + 5.15 s</sub> | **651 ms**<br><sub>105 ms + 49 ms + 455 ms</sub> | **535 ms**<br><sub>105 ms + 49 ms + 337 ms</sub>
↳ /Cold | — | — | 0.65x | 0.079x | 0.065x
[ffi-migration step-3 (Rust + Go)](https://github.com/0x000000000000000000001/octopurs/tree/main/examples/ffi-migration/step-3-polyglot-rust-go) | Rust 103 · Go 102 | **8.22 s**<br><sub>93 ms + 49 ms + 8.01 s</sub> | **5.29 s**<br><sub>94 ms + 62 ms + 5.10 s</sub> | **2.52 s**<br><sub>13 ms + 2 ms + 2.46 s</sub> | **582 ms**<br><sub>13 ms + 2 ms + 529 ms</sub>
↳ /Cold | — | — | 0.64x | 0.31x | 0.071x
[strangler-migration step-2 (Go + PHP)](https://github.com/0x000000000000000000001/octopurs/tree/main/examples/strangler-migration/step-2-domain-in-purs) | Go 103 · PHP 102 | **3.28 s**<br><sub>93 ms + 50 ms + 3.06 s</sub> | **2.60 s**<br><sub>93 ms + 51 ms + 2.41 s</sub> | **321 ms**<br><sub>12 ms + 2 ms + 265 ms</sub> | **281 ms**<br><sub>10 ms + 2 ms + 229 ms</sub>
↳ /Cold | — | — | 0.79x | 0.098x | 0.086x
**Total** | — | <strong>65.45 s</strong> | <strong>42.99 s</strong> | <strong>6.25 s</strong> | <strong>3.82 s</strong>
↳ /Cold | — | — | <strong>0.66x</strong> | <strong>0.095x</strong> | <strong>0.058x</strong>
↳ μ/Cold | — | — | <strong>0.67x</strong> | <strong>0.097x</strong> | <strong>0.06x</strong>
↳ Q₂/Cold | — | — | <strong>0.65x</strong> | <strong>0.076x</strong> | <strong>0.066x</strong>
↳ Q₄/Cold | — | — | <strong>0.79x</strong> | <strong>0.31x</strong> | <strong>0.086x</strong>
↳ G/Cold | — | — | <strong>0.67x</strong> | <strong>0.078x</strong> | <strong>0.057x</strong>

> Note: Multi-tier cold compilation runs active slices in parallel (`T_cold ≈ T_mu + T_split/emit + max_t T_backend(slice_t)`). Every project with a Rust slice sits near the ~8.2 s cold `cargo build --release` floor (`~5.3 s` in `--dev`), while Go + PHP (`strangler-migration`, no Rust) builds cold in `3.28 s` (`2.60 s` in `--dev`). Sub-lines break down `fe (mu) + split/emit + backends (parallel)`. Incremental edits on `src/Main.purs` (or `Test.Main` on `b8x`) only recompile the affected slice; untouched slices hit `0 ms` early cutoff.

</details>

##### Focus on [b8x](https://github.com/0x000000000000000000001/b8x.pub): multi-tier slicing & 0ms early cutoff (2,711 modules, JS, Go, Rust, PHP)

![Multi-tier octopurs on b8x (Release): Cold vs per-target 1-file incremental edits across 2,711 modules (lower is better)](docs/assets/charts/compile-octopurs-b8x-release.svg?v=b3370d57)

![Multi-tier octopurs on b8x (--dev): Cold vs per-target 1-file incremental edits across 2,711 modules (lower is better)](docs/assets/charts/compile-octopurs-b8x-dev.svg?v=e5b9a7b0)

<details>
<summary>Detailed results</summary>

Scenario (`fe + split/emit + backends`) | Recompiled targets | [octopurs](https://github.com/0x000000000000000000001/octopurs) (Release) | [octopurs](https://github.com/0x000000000000000000001/octopurs) `--dev`
--- | --- | --- | ---
Cold (fresh `.octopurs/`, `GOCACHE` & `target/`) | JS + Go + Rust + PHP (4/4) | **12.09 s**<br><sub>1.25 s + 833 ms + 9.49 s</sub> | **7.86 s**<br><sub>1.26 s + 787 ms + 5.75 s</sub>
↳ /Cold | — | — | —
Inc 1-file: JS entry literal (`Test.Main`) | JS (Go, Rust, PHP 0 ms) | **875 ms**<br><sub>119 ms + 6 ms + 674 ms</sub> | **816 ms**<br><sub>119 ms + 6 ms + 649 ms</sub>
↳ /Cold | — | 0.072x | 0.10x
Inc 1-file: JS entry structural export (`Test.Main`) | JS (Go, Rust, PHP 0 ms) | **844 ms**<br><sub>99 ms + 6 ms + 666 ms</sub> | **781 ms**<br><sub>99 ms + 6 ms + 635 ms</sub>
↳ /Cold | — | 0.07x | 0.099x
Inc 1-file: JS shared utility (`Util.Json.String`) | JS (Go, Rust, PHP 0 ms) | **2.31 s**<br><sub>83 ms + 4 ms + 2.15 s</sub> | **791 ms**<br><sub>81 ms + 4 ms + 663 ms</sub>
↳ /Cold | — | 0.19x | 0.10x
Inc 1-file: PHP worker FFI | PHP (JS, Go, Rust 0 ms) | **230 ms**<br><sub>74 ms + 4 ms + 75 ms</sub> | **196 ms**<br><sub>77 ms + 4 ms + 75 ms</sub>
↳ /Cold | — | 0.019x | 0.025x
Inc 1-file: Go worker FFI | Go (JS, Rust, PHP 0 ms) | **557 ms**<br><sub>55 ms + 4 ms + 416 ms</sub> | **454 ms**<br><sub>55 ms + 4 ms + 356 ms</sub>
↳ /Cold | — | 0.046x | 0.058x
Inc 1-file: Rust worker FFI | Rust (JS, Go, PHP 0 ms) | **2.66 s**<br><sub>76 ms + 5 ms + 2.50 s</sub> | **651 ms**<br><sub>75 ms + 5 ms + 529 ms</sub>
↳ /Cold | — | 0.22x | 0.083x
Inc 1-file: JS ↔ Rust `call` block | JS + Rust (Go, PHP 0 ms) | **5.14 s**<br><sub>1.73 s + 659 ms + 2.61 s</sub> | **3.25 s**<br><sub>1.76 s + 666 ms + 756 ms</sub>
↳ /Cold | — | 0.42x | 0.41x
**Total** | — | <strong>24.70 s</strong> | <strong>14.80 s</strong>
↳ /Release | — | — | <strong>0.60x</strong>
↳ μ/Release | — | — | <strong>0.67x</strong>
↳ Q₂/Release | — | — | <strong>0.73x</strong>
↳ Q₄/Release | — | — | <strong>0.93x</strong>
↳ G/Release | — | — | <strong>0.62x</strong>

> Note: Real `b8x` workspace (2,711 modules) sliced across 4 runtimes (`JS: 1,293`, `Go: 102`, `Rust: 102`, `PHP: 102` reachable modules for `Test.Main`). Adding a Rust worker slice costs `12.09 s` cold (`7.86 s` in `--dev`) instead of `109.17 s` for 100% Rust, and every single-target edit takes `octopurs`'s `0 ms` `Octo.Split` fast path plus `0 ms` slice cache hits on all 3 untouched runtimes (PHP edit in `196 ms`, Go in `454 ms`, Rust in `651 ms`, JS in `781-816 ms` in `--dev`). Editing a `call @Rust` boundary re-runs `Octo.Split` and recompiles only JS + Rust while Go and PHP still hit `0 ms` slice cache.

</details>
