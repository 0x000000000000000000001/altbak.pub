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
