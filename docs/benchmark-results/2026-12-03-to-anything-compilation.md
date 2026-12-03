# Compilation times to anything: `b8x` JS vs Go end-to-end refresh (3 December 2026, Chantier 15)

Post-Chantier 15 refresh of the end-to-end `b8x` compilation campaign (4 interleaved rounds: 1 warmup + 3 measured, median reported, one-shot disk `GOPURS_DAEMON=0`, 2,711 modules, entrypoint `Test.Main`, 287-test suite) comparing `purs → JS` against `purs + gopurs` (Release / `--dev`) and `iris + gopurs` (Release / `--dev`).

The target-agnostic frontend table (`PureScript → CoreFn / TAST`) is unchanged from the [2 December 2026 report](2026-12-02-to-anything-compilation.md) and repeated below for reference.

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

## 2. Focus on `b8x`: JS vs Go end-to-end compilation (2,711 modules, `Test.Main` — 3 December post-Chantier 15)

Scenario (`fe + be + go build`) | `purs` → JS<br>(unoptimized) | `purs`<br>+ [gopurs](https://github.com/0x000000000000000000001/gopurs) (Release)<br>+ `go build` | `purs`<br>+ [gopurs](https://github.com/0x000000000000000000001/gopurs) `--dev`<br>+ `go build -N -l` | [iris](https://github.com/purefunctor/purescript-iris)<br>+ [gopurs](https://github.com/0x000000000000000000001/gopurs) (Release)<br>+ `go build` | [iris](https://github.com/purefunctor/purescript-iris)<br>+ [gopurs](https://github.com/0x000000000000000000001/gopurs) `--dev`<br>+ `go build -N -l`
--- | --- | --- | --- | --- | ---
Cold (fresh `output/` & `GOCACHE`) | **24.93 s** | **54.77 s**<br><sub>28.02 s + 13.13 s + 13.54 s</sub> | **40.20 s**<br><sub>27.99 s + 6.19 s + 5.96 s</sub> | **29.92 s**<br><sub>4.18 s + 12.01 s + 13.53 s</sub> | **15.14 s**<br><sub>4.47 s + 4.63 s + 5.98 s</sub>
↳ /JS | — | 2.20x | 1.61x | 1.20x | 0.61x
Inc 1-file — entry literal (`Test.Main`) | **1.10 s** | **5.29 s**<br><sub>1.15 s + 1.40 s + 2.75 s</sub> | **2.15 s**<br><sub>1.13 s + 0.48 s + 0.54 s</sub> | **5.39 s**<br><sub>1.17 s + 1.41 s + 2.80 s</sub> | **2.24 s**<br><sub>1.16 s + 0.50 s + 0.57 s</sub>
↳ /JS | — | 4.81x | 1.96x | 4.90x | 2.04x
Inc 1-file — entry structural export (`Test.Main`) | **1.08 s** | **1.75 s**<br><sub>1.10 s + 0.52 s + 0.12 s</sub> | **1.69 s**<br><sub>1.10 s + 0.47 s + 0.12 s</sub> | **1.83 s**<br><sub>1.20 s + 0.53 s + 0.13 s</sub> | **1.79 s**<br><sub>1.20 s + 0.47 s + 0.12 s</sub>
↳ /JS | — | 1.62x | 1.57x | 1.70x | 1.67x
Inc 1-file — shared utility (`Util.Json.String`) | **18.80 s** | **35.62 s**<br><sub>22.18 s + 8.73 s + 4.53 s</sub> | **25.90 s**<br><sub>22.64 s + 1.03 s + 2.21 s</sub> | **16.61 s**<br><sub>4.01 s + 6.66 s + 6.00 s</sub> | **6.97 s**<br><sub>4.18 s + 1.03 s + 1.77 s</sub>
↳ /JS | — | 1.89x | 1.38x | 0.88x | 0.37x
**Total** | <strong>45.91 s</strong> | <strong>97.42 s</strong> | <strong>69.93 s</strong> | <strong>53.75 s</strong> | <strong>26.14 s</strong>
↳ /JS | — | <strong>2.12x</strong> | <strong>1.52x</strong> | <strong>1.17x</strong> | <strong>0.57x</strong>
↳ μ/JS | — | <strong>2.63x</strong> | <strong>1.63x</strong> | <strong>2.17x</strong> | <strong>1.17x</strong>
↳ Q₂/JS | — | <strong>2.05x</strong> | <strong>1.59x</strong> | <strong>1.45x</strong> | <strong>1.14x</strong>
↳ Q₄/JS | — | <strong>4.81x</strong> | <strong>1.96x</strong> | <strong>4.90x</strong> | <strong>2.04x</strong>
↳ G/JS | — | <strong>2.39x</strong> | <strong>1.62x</strong> | <strong>1.72x</strong> | <strong>0.94x</strong>

### Delta vs 2 December baseline (`Focus on b8x` Total across 4 scenarios)

| Toolchain | 2 Dec Total (vs JS) | 3 Dec Total (vs JS) | Delta |
| --- | ---: | ---: | ---: |
| `purs` → JS | 48.17 s (1.00x) | 45.91 s (1.00x) | -4.7% |
| `purs` + `gopurs` Release | 120.91 s (2.51x) | 97.42 s (2.12x) | -19.4% |
| `purs` + `gopurs --dev` | 81.17 s (1.69x) | 69.93 s (1.52x) | -13.9% |
| `iris` + `gopurs` Release | 64.86 s (1.35x) | 53.75 s (1.17x) | -17.1% |
| `iris` + `gopurs --dev` | 32.40 s (0.67x) | 26.14 s (0.57x) | -19.3% |

## Generated Go & binary statistics (`b8x`, `--main Test.Main`)

| Toolchain | Generated Go lines (`purescript` + `runtime`) | Go packages / files | Standalone arm64 binary |
| --- | ---: | ---: | ---: |
| `purs` + `gopurs` Release | 577,641 (569,823 + 7,818) | 97 / 199 | 53.9 MiB |
| `purs` + `gopurs --dev` | 301,674 (293,895 + 7,779) | 90 / 185 | 39.8 MiB |
| `iris` + `gopurs` Release | 557,034 (549,216 + 7,818) | 92 / 189 | 53.3 MiB |
| `iris` + `gopurs --dev` | 333,802 (326,023 + 7,779) | 94 / 193 | 42.0 MiB |

## Measurement protocol & notes

- **Interleaving & isolation:** Sequential execution (zero CPU contention), 4 interleaved rounds in rotating order (round 0 warmup, rounds 1–3 measured, median reported). Identical script, edits, and flags to the 2 December campaign. Every variant runs in its own isolated APFS workspace with `GOPURS_DAEMON=0`, fresh `output/` & `GOCACHE` on Cold, and warm caches on incremental edits.
- **Fair JS baseline:** `purs → JS` uses the faster GHC 9.8.4 `purs 0.15.16` binary (`-g js`, `24.93 s` cold vs `39.55 s` for official GHC 9.2.5 `purs 0.15.15`) without bundler overhead (`esbuild` adds ~`0.10 s`).
- **Optimizing JS backend (`purs-backend-es`):** Tested on official `purs 0.15.15` standard CoreFn with `NODE_OPTIONS=--max-old-space-size=16384` (matching Go's `GOMEMLIMIT=16GiB`). `purs-backend-es v1.4.3` ran out of JS heap memory (`>16 GiB`) after `149.79 s`, whereas `iris + gopurs` Release completed end-to-end (frontend + PBO + codegen + `go build`) in `29.92 s` within `16 GiB`.
- **Runtime verification:** `iris + gopurs --dev` compiled `b8x` passes **287/287** tests (`12.53 s`).
- **Environment:** macOS-26.1-arm64-arm-64bit, `go version go1.27.0 darwin/arm64`, Node `v24.8.0`, `iris` SHA-256 `ba87c5ced73305e1217ad3c522f3c77f66e55c935fbe7e15a6b6460ea2b6f243`, `bin/gopurs-native` SHA-256 `222b8486f28d600c5d9ed233be3f12fb5b4db1fe33b1dff56bd9f3f656f5becd` (launcher default `GOGC=800`, `GOMEMLIMIT=16GiB`).

## Evidence

- [Raw round-by-round samples and aggregates](2026-12-03-to-anything-compilation.json).
