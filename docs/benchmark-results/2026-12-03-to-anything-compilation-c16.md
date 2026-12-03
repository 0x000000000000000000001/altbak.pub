# Compilation times to anything: `b8x` JS vs Go end-to-end refresh (3 December 2026, Chantier 16)

Post-Chantier 16 refresh of the end-to-end `b8x` compilation campaign (4 interleaved rounds: 1 warmup + 3 measured, median reported, one-shot disk `GOPURS_DAEMON=0`, 2,711 modules, entrypoint `Test.Main`, 287/287 tests passing in both Release and `--dev`) comparing `purs → JS` against `purs + gopurs` (Release / `--dev`) and `iris + gopurs` (Release / `--dev`).

**Headline milestone:** `iris + gopurs` **Release** (`39.28 s`, `0.81x`) is now **19% faster end-to-end than `purs → JS` (`48.21 s`)** across the 4-scenario suite — even with full monomorphization, PBO optimization, and `go build` — while `iris + gopurs --dev` reaches **`24.52 s` (`0.51x`, nearly 2× faster than `purs → JS`)**.

## 1. Frontend (`PureScript → CoreFn / TAST`, target-agnostic — 2 December baseline)

Scenario | `purs` official<br>(`0.15.15`, GHC 9.2.5) | `purs` TAST fork<br>(`0.15.16`, GHC 9.8.4) | [iris](https://github.com/purefunctor/purescript-iris)<br>(Rust, `tcorefn`)
--- | --- | --- | ---
`altbak.pub` `App` (300 modules) — Cold | **2.52 s** | **1.85 s** | **0.16 s**
↳ /purs | — | 0.73x | 0.06x <sub>(0.15)</sub><br>0.08x <sub>(0.16)</sub>
`altbak.pub` `AppAll` (414 modules) — Cold | **2.68 s** | **2.00 s** | **0.18 s**
↳ /purs | — | 0.75x | 0.07x <sub>(0.15)</sub><br>0.09x <sub>(0.16)</sub>
[b8x](https://github.com/0x000000000000000000001/b8x.pub) (2,711 modules) — Cold | **36.26 s** | **29.20 s** | **4.64 s**
↳ /purs | — | 0.81x | 0.13x <sub>(0.15)</sub><br>0.16x <sub>(0.16)</sub>
[b8x](https://github.com/0x000000000000000000001/b8x.pub) — Inc 1-file (`Test.Main`) | **1.66 s** | **1.28 s** | **1.25 s**
↳ /purs | — | 0.77x | 0.75x <sub>(0.15)</sub><br>0.97x <sub>(0.16)</sub>
[b8x](https://github.com/0x000000000000000000001/b8x.pub) — Inc shared (`Util.Json.String`) | **28.82 s** | **23.38 s** | **4.51 s**
↳ /purs | — | 0.81x | 0.16x <sub>(0.15)</sub><br>0.19x <sub>(0.16)</sub>
**Total** | <strong>71.94 s</strong> | <strong>57.72 s</strong> | <strong>10.74 s</strong>
↳ /purs | — | <strong>0.80x</strong> | <strong>0.15x</strong> <sub>(0.15)</sub><br><strong>0.19x</strong> <sub>(0.16)</sub>
↳ μ/purs | — | <strong>0.77x</strong> | <strong>0.23x</strong> <sub>(0.15)</sub><br><strong>0.30x</strong> <sub>(0.16)</sub>
↳ Q₂/purs | — | <strong>0.77x</strong> | <strong>0.13x</strong> <sub>(0.15)</sub><br><strong>0.16x</strong> <sub>(0.16)</sub>
↳ Q₄/purs | — | <strong>0.81x</strong> | <strong>0.75x</strong> <sub>(0.15)</sub><br><strong>0.97x</strong> <sub>(0.16)</sub>
↳ G/purs | — | <strong>0.77x</strong> | <strong>0.14x</strong> <sub>(0.15)</sub><br><strong>0.19x</strong> <sub>(0.16)</sub>

## 2. Focus on `b8x`: JS vs Go end-to-end compilation (2,711 modules, `Test.Main` — 3 December post-Chantier 16)

Scenario (`fe + be + go build`) | `purs` → JS<br>(unoptimized) | `purs`<br>+ [gopurs](https://github.com/0x000000000000000000001/gopurs) (Release)<br>+ `go build` | `purs`<br>+ [gopurs](https://github.com/0x000000000000000000001/gopurs) `--dev`<br>+ `go build -N -l` | [iris](https://github.com/purefunctor/purescript-iris)<br>+ [gopurs](https://github.com/0x000000000000000000001/gopurs) (Release)<br>+ `go build` | [iris](https://github.com/purefunctor/purescript-iris)<br>+ [gopurs](https://github.com/0x000000000000000000001/gopurs) `--dev`<br>+ `go build -N -l`
--- | --- | --- | --- | --- | ---
Cold (fresh `output/` & `GOCACHE`) | **25.92 s** | **53.26 s**<br><sub>29.90 s + 12.08 s + 11.23 s</sub> | **40.16 s**<br><sub>29.19 s + 4.89 s + 5.94 s</sub> | **26.07 s**<br><sub>4.66 s + 10.54 s + 10.81 s</sub> | **14.07 s**<br><sub>4.61 s + 3.39 s + 5.97 s</sub>
↳ /JS | — | 2.05x | 1.55x | 1.01x | 0.54x
Inc 1-file — entry literal (`Test.Main`) | **1.13 s** | **2.50 s**<br><sub>1.16 s + 0.55 s + 0.78 s</sub> | **2.23 s**<br><sub>1.16 s + 0.50 s + 0.56 s</sub> | **2.49 s**<br><sub>1.21 s + 0.55 s + 0.73 s</sub> | **2.32 s**<br><sub>1.22 s + 0.52 s + 0.60 s</sub>
↳ /JS | — | 2.22x | 1.97x | 2.20x | 2.06x
Inc 1-file — entry structural export (`Test.Main`) | **1.14 s** | **1.82 s**<br><sub>1.14 s + 0.55 s + 0.14 s</sub> | **1.77 s**<br><sub>1.14 s + 0.51 s + 0.13 s</sub> | **1.95 s**<br><sub>1.24 s + 0.57 s + 0.14 s</sub> | **1.84 s**<br><sub>1.21 s + 0.50 s + 0.13 s</sub>
↳ /JS | — | 1.60x | 1.55x | 1.71x | 1.61x
Inc 1-file — shared utility (`Util.Json.String`) | **20.02 s** | **29.71 s**<br><sub>22.80 s + 3.63 s + 3.37 s</sub> | **26.13 s**<br><sub>23.05 s + 1.05 s + 2.01 s</sub> | **8.77 s**<br><sub>4.03 s + 2.33 s + 2.39 s</sub> | **6.29 s**<br><sub>4.01 s + 1.06 s + 1.24 s</sub>
↳ /JS | — | 1.48x | 1.31x | 0.44x | 0.31x
**Total** | <strong>48.21 s</strong> | <strong>87.29 s</strong> | <strong>70.29 s</strong> | <strong>39.28 s</strong> | <strong>24.53 s</strong>
↳ /JS | — | <strong>1.81x</strong> | <strong>1.46x</strong> | <strong>0.81x</strong> | <strong>0.51x</strong>
↳ μ/JS | — | <strong>1.84x</strong> | <strong>1.59x</strong> | <strong>1.34x</strong> | <strong>1.13x</strong>
↳ Q₂/JS | — | <strong>1.83x</strong> | <strong>1.55x</strong> | <strong>1.36x</strong> | <strong>1.08x</strong>
↳ Q₄/JS | — | <strong>2.22x</strong> | <strong>1.97x</strong> | <strong>2.20x</strong> | <strong>2.06x</strong>
↳ G/JS | — | <strong>1.81x</strong> | <strong>1.58x</strong> | <strong>1.13x</strong> | <strong>0.87x</strong>

### Delta vs Chantier 15 baseline (`Focus on b8x` Total across 4 scenarios)

| Toolchain | Pre-Chantier 16 (vs JS) | Post-Chantier 16 (vs JS) | Delta |
| --- | ---: | ---: | ---: |
| `purs` → JS | 45.91 s (1.00x) | 48.21 s (1.00x) | 5.0% |
| `purs` + `gopurs` Release | 97.42 s (2.12x) | 87.29 s (1.81x) | -10.4% |
| `purs` + `gopurs --dev` | 69.93 s (1.52x) | 70.29 s (1.46x) | 0.5% |
| `iris` + `gopurs` Release | 53.75 s (1.17x) | 39.28 s (0.81x) | -26.9% |
| `iris` + `gopurs --dev` | 26.14 s (0.57x) | 24.53 s (0.51x) | -6.2% |

## Generated Go & binary statistics (`b8x`, `--main Test.Main`)

| Toolchain | Generated Go lines (`purescript` + `runtime`) | Go packages / files | Standalone arm64 binary |
| --- | ---: | ---: | ---: |
| `purs` + `gopurs` Release | 398,952 (391,134 + 7,818) | 190 / 385 | 53.9 MiB |
| `purs` + `gopurs --dev` | 206,729 (198,950 + 7,779) | 137 / 279 | 39.8 MiB |
| `iris` + `gopurs` Release | 368,496 (360,678 + 7,818) | 180 / 365 | 53.3 MiB |
| `iris` + `gopurs --dev` | 223,043 (215,264 + 7,779) | 151 / 307 | 42.0 MiB |

## Key Chantier 16 improvements reflected

- **Balanced Go package planner (`tools/ffi-gen/packages.go`) & Release overlay (`tools/build-cache/overlay_sections.go`):** fixed `!seenModules[mod]` short-circuit (eliminating 125k/95k/76k mega-packages on `b8x`) and enabled untouched-partition skip in `preparePackageSectionsProven`, cutting `b8x` Release `Inc lit` from `5.39 s` to `2.49 s` (`-53.8%`) and Release Cold `go build` from `13.53 s` to `10.81 s`.
- **Compact preparation for literals inside specialized non-dictionary functions (`PBO/Monomorphize.purs`):** separated `lookupOwn` from `lookupBody`, cutting `b8x` Release `Inc shared` (`Util.Json.String`) from `16.61 s` (`6.66 s` be) to `8.77 s` (`2.33 s` be, `-47.2%` total).
- **Compact generated Go (`Printer.purs` + `native_callback_workers.go`):** top-down `GRec_*` structural record type aliases, zero-alloc conservative `_ =` elimination, and empty `else {}` omission cut `b8x` generated Go LOC by `-35%` (`555k → 361k` Release, `329k → 215k` Dev).
- **1-pass FFI token scanner (`tools/build-cache/session.go`), launcher fork trimming (`bin/gopurs`), structural-sharing PBO `TypeSubstitution`/`Semantics`/`Substitute`/`Monomorphize`, and concurrent Cold `metadata`/`manifest` overlap (`Modules.purs`, `Driver.purs`).**
- **Environment:** macOS-26.1-arm64-arm-64bit, `go version go1.27.0 darwin/arm64`, Node `v24.8.0`, `iris` SHA-256 `ba87c5ced73305e1217ad3c522f3c77f66e55c935fbe7e15a6b6460ea2b6f243`, `bin/gopurs-native` SHA-256 `204b75bfa806abbfec201a0310ed6adbec2df6b372a341f221afb4bfd8c13da1`.

## Evidence

- [Raw round-by-round samples and aggregates](2026-12-03-to-anything-compilation-c16.json).
