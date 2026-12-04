# Unified self-hosted `gopurs = mu + pbo + gopurs` compilation campaign (4 December 2026, M10)

Official benchmark refresh (1 warmup + 5 measured runs, median reported, pure one-shot CLI `GOPURS_DAEMON=0`, zero hidden daemon, isolated workspaces) for:
1. **Standalone `mu`** (`PureScript → tcorefn` JSON, 300 / 414 / 2,710 modules)
2. **Unified self-hosted `gopurs`** (`mu + pbo + gopurs` single 100% PureScript static Go binary, zero `purs`, zero `iris`, zero `spago`, zero `node`, zero `corefn.json` on disk, Stage 1 == Stage 2 bit-for-bit identical with 0 bytes diff) on `b8x` (2,711 modules, `Test.Main`, **287/287 tests passing in both Release and `--dev`**) and `altbak.pub` (`App` & `AppAll`, 6 scenarios).

Raw samples, binary SHA-256 digests, and platform metadata are archived in [`2026-12-04-gopurs-unified-m10.json`](2026-12-04-gopurs-unified-m10.json).

## Headline Results vs Official Baselines

| Suite | Baseline (`iris` / `iris + gopurs` / `googoo`) | Previous M6 (`mu` CLI + `gopurs`) | **Unified M10 (`mu + pbo + gopurs`)** | Delta vs Baseline |
|---|---:|---:|---:|---:|
| Frontend (5 scenarios, `mu` standalone → `corefn.json`) | `iris`: **10.74 s** | 19.44 s | **8.65 s** | **-19.5%** |
| `b8x` E2E Release (4 scenarios, 287/287 PASS) | `iris + gopurs`: **39.28 s** (`purs→JS`: 48.21 s) | 56.93 s | **37.40 s** | **-4.8%** (`0.78x` vs JS) |
| `b8x` E2E `--dev` (4 scenarios, 287/287 PASS) | `iris + gopurs`: **24.53 s** (`purs→JS`: 48.21 s) | 35.75 s | **21.39 s** | **-12.8%** (`0.44x` vs JS) |
| `App` + `AppAll` E2E Release (6 scenarios) | `iris + gopurs`: **6.25 s** | 7.98 s | **5.79 s** | **-7.4%** |
| `App` + `AppAll` E2E `--dev` (6 scenarios) | `iris + gopurs`: **4.80 s** (`googoo`: 4.73 s) | 7.09 s | **4.63 s** | **-3.5%** (`-2.1%` vs `googoo`) |

## Key Engineering Drivers (M9–M10)

- **Zero-JSON in-memory TAST bridge (`Mu.Api` → `MuBridge` → `PBO` → `gopurs`)** with per-module `PtrMemo` structural sharing (fixing a 4.68 GB live-heap blowup and 3.1 s cache flush on `b8x`).
- **Pre-typecheck `--main` module graph pruning + scoped `.mu-cache` fast path** (scanning and typechecking only the 1,292 reachable modules of `b8x` `Test.Main`, 108 of `App`, 255 of `AppAll`).
- **Call-by-name partial newtype unwrapping with `PtrMemo` sharing** in `mu` (`Mu.Type.Types`, `Mu.CoreFn.Types`), eliminating 114 bogus higher-kinded monomorphizations (cutting `gopurs-native` warm startup from `525 ms → 29 ms`) while preserving full monad transformer soundness (`ExceptT e Identity a`, `287/287` Release + `--dev` parity).
- **Capture-avoiding type substitution (`substituteExprTypeScoped`) & local monomorphization fix** in `purescript-backend-optimizer`, restoring 100% Release `compact preparation` cache hits across `b8x` (`1,291/1,292` modules proven reusable on demand).
- **Self-hosted pure Go bootstrap (`tools/bootstrap-selfhosted.sh`)** verified in a restricted Go-only `PATH` (`purs`, `spago`, `node` absent): 0 `corefn.json` files on disk, Stage 1 == Stage 2 **0 bytes diff**.
