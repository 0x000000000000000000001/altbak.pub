# Compilation times to anything: Frontend (`purs` vs `iris`) & `b8x` JS vs Go end-to-end (2 December 2026)

Two fully interleaved benchmark campaigns (4 rounds each: 1 warmup + 3 measured, median reported) measuring:
1. **Target-agnostic frontend compilation** (`PureScript → CoreFn / TAST`) comparing official `purs` (`0.15.15`, GHC 9.2.5), our TAST fork `purs` (`0.15.16`, GHC 9.8.4), and Rust `iris` (`tcorefn`) across `altbak.pub` (`App`: 300 modules, `AppAll`: 414 modules) and `b8x` (2,711 modules).
2. **End-to-end `b8x` compilation** (2,711 modules, entrypoint `Test.Main`, 287-test suite) comparing `purs → JS` against `purs + gopurs` (Release / `--dev`) and `iris + gopurs` (Release / `--dev`), all one-shot disk (`GOPURS_DAEMON=0`).

## 1. Frontend (`PureScript → CoreFn / TAST`, target-agnostic)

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

## 2. Focus on `b8x`: JS vs Go end-to-end compilation (2,711 modules, `Test.Main`)

Scenario (`fe + be + go build`) | `purs` → JS<br>(unoptimized) | `purs`<br>+ [gopurs](https://github.com/0x000000000000000000001/gopurs) (Release)<br>+ `go build` | `purs`<br>+ [gopurs](https://github.com/0x000000000000000000001/gopurs) `--dev`<br>+ `go build -N -l` | [iris](https://github.com/purefunctor/purescript-iris)<br>+ [gopurs](https://github.com/0x000000000000000000001/gopurs) (Release)<br>+ `go build` | [iris](https://github.com/purefunctor/purescript-iris)<br>+ [gopurs](https://github.com/0x000000000000000000001/gopurs) `--dev`<br>+ `go build -N -l`
--- | --- | --- | --- | --- | ---
Cold (fresh `output/` & `GOCACHE`) | **26.23 s** | **65.91 s**<br><sub>29.55 s + 21.23 s + 15.09 s</sub> | **49.14 s**<br><sub>29.39 s + 13.23 s + 6.65 s</sub> | **35.56 s**<br><sub>4.72 s + 16.22 s + 14.55 s</sub> | **19.79 s**<br><sub>4.75 s + 8.15 s + 7.09 s</sub>
↳ /JS | — | 2.51x | 1.87x | 1.36x | 0.75x
Inc 1-file — entry literal (`Test.Main`) | **1.20 s** | **5.88 s**<br><sub>1.23 s + 1.78 s + 2.90 s</sub> | **2.59 s**<br><sub>1.23 s + 0.76 s + 0.59 s</sub> | **6.05 s**<br><sub>1.23 s + 1.77 s + 2.96 s</sub> | **2.76 s**<br><sub>1.34 s + 0.79 s + 0.60 s</sub>
↳ /JS | — | 4.89x | 2.15x | 5.02x | 2.30x
Inc 1-file — entry structural export (`Test.Main`) | **1.14 s** | **2.06 s**<br><sub>1.11 s + 0.82 s + 0.13 s</sub> | **2.06 s**<br><sub>1.16 s + 0.77 s + 0.13 s</sub> | **2.22 s**<br><sub>1.24 s + 0.85 s + 0.13 s</sub> | **2.17 s**<br><sub>1.26 s + 0.79 s + 0.13 s</sub>
↳ /JS | — | 1.81x | 1.81x | 1.96x | 1.91x
Inc 1-file — shared utility (`Util.Json.String`) | **19.61 s** | **47.05 s**<br><sub>23.04 s + 15.01 s + 9.26 s</sub> | **27.39 s**<br><sub>23.48 s + 1.48 s + 2.43 s</sub> | **21.03 s**<br><sub>4.35 s + 10.10 s + 6.51 s</sub> | **7.68 s**<br><sub>4.49 s + 1.47 s + 1.92 s</sub>
↳ /JS | — | 2.40x | 1.40x | 1.07x | 0.39x
**Total** | <strong>48.17 s</strong> | <strong>120.91 s</strong> | <strong>81.17 s</strong> | <strong>64.86 s</strong> | <strong>32.40 s</strong>
↳ /JS | — | <strong>2.51x</strong> | <strong>1.69x</strong> | <strong>1.35x</strong> | <strong>0.67x</strong>
↳ μ/JS | — | <strong>2.90x</strong> | <strong>1.81x</strong> | <strong>2.35x</strong> | <strong>1.34x</strong>
↳ Q₂/JS | — | <strong>2.46x</strong> | <strong>1.84x</strong> | <strong>1.66x</strong> | <strong>1.33x</strong>
↳ Q₄/JS | — | <strong>4.89x</strong> | <strong>2.15x</strong> | <strong>5.02x</strong> | <strong>2.30x</strong>
↳ G/JS | — | <strong>2.70x</strong> | <strong>1.79x</strong> | <strong>1.94x</strong> | <strong>1.07x</strong>

## Generated Go & binary statistics (`b8x`, `--main Test.Main`)

| Toolchain | Generated Go lines (`purescript` + `runtime`) | Go packages / files | Standalone arm64 binary |
| --- | ---: | ---: | ---: |
| `purs` + `gopurs` Release | 588,337 (580,015 + 8,322) | 93 / 191 | 55.8 MiB |
| `purs` + `gopurs --dev` | 312,495 (304,212 + 8,283) | 92 / 189 | 41.9 MiB |
| `iris` + `gopurs` Release | 568,029 (559,707 + 8,322) | 93 / 191 | 55.3 MiB |
| `iris` + `gopurs --dev` | 344,817 (336,534 + 8,283) | 98 / 201 | 44.0 MiB |

## Measurement protocol & notes

- **Interleaving & isolation:** Both campaigns ran sequentially (zero CPU contention), 4 interleaved rounds in rotating order (round 0 warmup, rounds 1–3 measured, median reported). Every variant runs in its own isolated APFS workspace with `GOPURS_DAEMON=0`, fresh `output/` & `GOCACHE` on Cold, and warm caches on incremental edits.
- **Fair JS baseline:** On `b8x` end-to-end, `purs → JS` uses the faster GHC 9.8.4 `purs 0.15.16` binary (`-g js`, `26.23 s` cold vs `39.55 s` for official GHC 9.2.5 `purs 0.15.15`) without bundler overhead (`esbuild` adds ~`0.10 s`).
- **Optimizing JS backend (`purs-backend-es`):** Tested on official `purs 0.15.15` standard CoreFn with `NODE_OPTIONS=--max-old-space-size=16384` (matching Go's `GOMEMLIMIT=16GiB`). `purs-backend-es v1.4.3` ran out of JS heap memory (`>16 GiB`) after `149.79 s`, whereas `iris + gopurs` Release completed end-to-end (frontend + PBO + codegen + `go build`) in `35.56 s` within `16 GiB`.
- **Runtime verification:** `iris + gopurs --dev` compiled `b8x` passes **287/287** tests (`12.91 s`).
- **Environment:** macOS-26.1-arm64-arm-64bit, `go version go1.27.0 darwin/arm64`, Node `v24.8.0`, `iris` SHA-256 `ba87c5ced73305e1217ad3c522f3c77f66e55c935fbe7e15a6b6460ea2b6f243`, `bin/gopurs-native` SHA-256 `05771fed5b72b086cfd11f57c3678bc924ec2d5249d804544ae22c8cf0247bda`.

## Evidence

- [Raw round-by-round samples and aggregates](2026-12-02-to-anything-compilation.json).
