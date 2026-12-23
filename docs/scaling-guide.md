# Auto-Scaling: Multi-Core CPU & GPU Guidelines

This document defines the strict separation between `Core stresstest` (`src/core/`, 153 single-core benchmarks) and the dedicated `Auto-Scaling: Multi-Core CPU & GPU` suite (`src/scaling/`). Contributors and automated agents must follow these rules without exception.

## 1. Separation of concerns (never mix `Core` and `Auto-Scaling`)

- **`Core stresstest` (`src/core/`)** measures single-core pure computational efficiency across all 13 target languages. Heavy multi-core or GPU workloads must **never** be added to `Core stresstest`, and no `Core` benchmark may be migrated into or out of `Auto-Scaling` by hand.
- **`Auto-Scaling` (`src/scaling/`, runners in `bin/benchmark/scaling-*/` and `bin/benchmark/showcase-*/`)** lives in its own dedicated section of [README.md](../README.md) with sober column names and an explicit methodological note stating that `C -O3 (1c)` is single-core, that hand-parallelized C (OpenMP/pthreads or a manual Metal shader) would match Tier 2 and Tier 3 performance, and that the result demonstrated is obtaining these gains automatically from unmodified standard PureScript.

## 2. Standard PureScript only (source opacity)

- Every scaling benchmark `.purs` file must use **100% standard PureScript** (`Data.Array`, `Data.Int.Bits`, `Data.Number`, etc.).
- Forbidden in `src/scaling/`:
  - Any import or reference to `Purwgsl`, `Purust`, `WebGPU`, `WGSL`, `Metal`, `CUDA`, `OpenCL`, `Rayon`, or `ParArray`.
  - Any `foreign import` declaration or sibling `.rs` / `.go` / `.wgsl` / `.js` FFI file.
  - Any silent `f64 -> f32` downgrade (`Number` must remain exact IEEE-754 `f64` on CPU; `Data.Float32` is opt-in only).

## 3. Mandatory 3 scales + CPU witness

- Every compute workload in `scaling-bend2` must be measured across **3 scales** (`small`, `mid`, `big`):
  - `small` must stay on **1 CPU core** (zero thread-pool or GPU dispatch overhead).
  - `mid` exercises multi-core CPU routing (`14c CPU`).
  - `big` matches the official reference size and exercises GPU WGSL routing (`Metal GPU`).
- The suite must include a CPU-favorable exact `Number` (`f64`) witness (`f64-wave`) verifying that floating-point workloads stay on CPU with zero GPU dispatch and bit-exact IEEE-754 parity.

## 4. Mechanical verification before publishing tables

Run the mechanical guardrail checker before updating `README.md`:

```bash
python3 bin/benchmark/check_scaling_guardrails.py --results <results.json>
```

It automatically enforces:
1. Source opacity across all `src/scaling/**/*.purs` files.
2. Zero hidden routing on `Core stresstest` (`Stable`): compiling `Test.ArrayOps` emits 0 `wgpu`/`pollster`/`purust_gpu` dependencies and 0 lines under `PURUST_ROUTE_TRACE=1` (and 0 parallel dispatches under `GOPURS_ROUTE_TRACE=1`).
3. Untimed per-row route trace attribution (`PURUST_ROUTE_TRACE=1` / `GOPURS_ROUTE_TRACE=1`), confirming `small -> 1c`, `f64-wave -> CPU`, and Bend 2 `big -> Metal GPU`.
4. 100% bit-exact oracle parity across all 12 rows and all 7 columns before generating or embedding any Markdown table.

## 5. Multi-backend architecture & extended suites

Detailed architecture notes and auxiliary measurements (Apple M4 Pro, 10P + 4E cores, Metal GPU, 3-run medians, bit-exact parity):

| Backend / Suite | Tier Architecture | Key Verified Results | Zero-leak / Fallback Guarantee |
| :--- | :--- | :--- | :--- |
| `purust` (`scaling-bend2`) | 3-tier (`1c -> 14c -> Metal GPU`) | Combined 3 `big` **76.16 ms** (**186.6x** vs C `-O3`, **2.51x** vs Bend 2 M4 Max); `f64-wave/big` `3.00 ms` (14c CPU NEON, 0 GPU) | 0 `wgpu` crate on `Stable` / `--no-gpu`; silent CPU fallback |
| `purust` (`scaling-bend2-16`) | 3-tier (`1c -> 14c -> Metal GPU`) | Combined 16/16 **11.94 s** (**0.20x** vs C `-O3`, 5 Metal GPU / 10 14c CPU / 1 1c); beats Bend 2 M4 Max on 8/16 workloads (`nbody`, `mandelbrot`, `hashmap`, `merkle`, `gameoflife`, `raytrace`, `queens`, `symreg`) | Bit-exact on `small` (`0.9 ms` total) and `big`; silent CPU fallback |
| `purust` (`scaling-phase9`) | 3-tier + VRAM residence + tiling | `matmul/big` (`1024^3`) **5.47-7.43 ms** (**160x-216x** vs 1c), `rec-auto/big` **8.9x-13.8x**, `histogram/big` **9.0x-11.1x**, `zipfold/big` **4.0x-5.3x**, `compact/big` **2.3x-2.6x** | 0 `wgpu` on non-GPU; `sort` stays 2-tier 14c LSD radix |
| `purust` (`scaling-phase10`) | 2-tier work-stealing + P-cores + Fork-Join | `queens/mid` **13.12x**, `queens/big` **11.24x**, `tree-fold/big` **8.35x**, `mergesort/big` **2.98x** P-cores, `par-ctrl/big` **1.71x**; pure `Rc` witness **9.74x** / **7.69x** | 0 GPU dispatch, 0 `wgpu` in `Cargo.toml` |
| `purust` (`scaling-phase11`) | `SHADER_F64` probe + opt-in `Data.Float32` | `matmul32/big` (`1024^3`) **6.81 ms** (**211.27x** vs 1c), `nbody/big` **43.18x**, `raytrace/big` **29.48x**, `kmeans/big` **20.74x**, `f64-heavy/big` `5.33 ms` (14c NEON, 0 GPU) | Bounded pools (`64/32 MiB`); `Number` never demoted to `f32` |
| `gopurs` (`scaling-bend2-16`) | 3-tier (`1c -> 14c goroutines -> zero-CGo Metal GPU`) | Combined 16/16 **29.89 s** (**0.51x** vs C `-O3`, 3 Metal GPU / 13 14c CPU); `gameoflife/big` `27.25 ms`, `mandelbrot/big` `16.92 ms`, `tree-radix/big` `1.48 s` | `CGO_ENABLED=0`, 100% `-race` safe, 0 `gpu_*` files on `Stable`, `linux/amd64` cross-build clean, silent fallback |
| `javapurs` | 2-tier (`1c -> ForkJoinPool.commonPool()`) | OpenJDK 26 spikes: `map-int/big` **8.16x**, `fold-int/big` **8.74x**, `map-f64/big` **7.12x**; compiled PureScript (`3x 1M x 128r x 3 ops`) `2,791.8 -> 670.4 ms` (**4.16x** wall-clock incl. JVM startup) | Runtime `<clinit>` deadlock guard; IEEE-754 bit-exact parity (`NaN`/`-0.0`/`±Inf`) |
| `sharpurs` | 2-tier (`1c -> .NET Parallel.For` + Server GC) | .NET 8 spikes: `map-f64-boxed/big` **12.34x** (`40.93 -> 3.32 ms`), `fold-int/big` **5.99x**; compiled PureScript `3,882.8 -> 1,344.1 ms` (**2.89x** wall-clock incl. serial stages) | Runtime `.cctor` deadlock guard; `<ServerGarbageCollection>true</ServerGarbageCollection>` |

## 6. Real-world ecosystem showcase notes

- **SHA3-256 (`purescript-sha3` verbatim 0-FFI, `f4b2af4:src/SHA3.purs`):** verified 100% bit-exact against NIST FIPS 202 / Python `hashlib.sha3_256`. Published upstream references (`rowtype-yoga/purescript-sha3`, 1 MiB sequential): Pure PS to JS `0.14 MB/s`, Pure PS to WasmGC `0.96 MB/s`, Node FFI `28.1 MB/s`, Chez Scheme FFI `50.4 MB/s`. Compiled with `purust` (flat contiguous unboxed `Array Record` storage + Perceus unique-owner in-place overwrite), verbatim pure PureScript reaches `50.38 MB/s` on 1 core and `133.26 MB/s` on `batch/big` (14c CPU); `gopurs` (native constant array/record CAFs + safe `-race`-clean `OwnedArrayPipelines` reuse) reaches `17.58 MB/s` sequential and `35.78 MB/s` on `batch/big`. With unboxed closed-record codegen in `purust`, the companion zero-FFI `Crypto.SHA3.Pure` implementation (13/13 NIST + parity) reaches `166.1 MB/s` sequential (`6.02 ms`), `40.2 μs` on `batch/small` (1c), `158.6 μs` on `batch/mid` (1,024 inputs, 14c), `6.09 ms` (`172.2 MH/s`, Metal GPU) on `batch/huge` (1M), and `23.68 ms` (`44.3 MH/s`, Metal GPU) on `digestBatch/huge`.
- **Linear Algebra & Vectors (`src/scaling/showcase-linalg/ShowcaseLinAlg.purs`):** polymorphic `Semiring` `dot`/`axpy`, Chebyshev `T_16`, and `matMul` across `Array Int`, exact IEEE-754 `Array Number`, and opt-in `Array Float32`, verified against `clang -O3 -ffp-contract=off`. In the recorded `showcase-linalg.json` snapshot, `gopurs` used boxed `Float32` (predating native unboxed `Data.Float32` in `gopurs`), while `matmul-int/big` (`7.27 ms`, Metal GPU) and `matmul-f64/big` (`16.38 ms`, 14c CPU) already scaled across tiers.

## 7. Snapshots & runners

- Snapshots: [scaling-bend2.json](benchmark-results/scaling-bend2.json) · [scaling-bend2-16.json](benchmark-results/scaling-bend2-16.json) · [showcase-sha3.json](benchmark-results/showcase-sha3.json) · [showcase-linalg.json](benchmark-results/showcase-linalg.json)
- Runners & guardrails: [scaling-bend2/run.py](../bin/benchmark/scaling-bend2/run.py) · [scaling-bend2-16/run.py](../bin/benchmark/scaling-bend2-16/run.py) · [showcase-sha3/run.py](../bin/benchmark/showcase-sha3/run.py) · [showcase-linalg/run.py](../bin/benchmark/showcase-linalg/run.py) · [check_scaling_guardrails.py](../bin/benchmark/check_scaling_guardrails.py)
