# Gopurs compilation refresh — 2 December 2026 (post-Chantier 14: non-blocking cache, stat-cache, PruneRuntime, balanced packages & parallel prepare)

All 51 existing project rows (`b8x` + 50 `gopurs-*` libraries) have fresh, fully interleaved cold JS Release, Go Release and Go Dev measurements on the frozen 25 October TAST corpus. **The Rust Release column is estimated from historical per-project Rust/Go ratios.** A dedicated end-to-end (`frontend + backend + go build`, one-shot disk without daemon) comparison between `iris + gopurs` (Release / `--dev`) and `googoo` on the common `altbak.pub` (`App` and `AppAll`) corpora is included below.

## Summary vs 25 October 2026 baseline

| Aggregate | Host / profile | 25 Oct 2026 | 2 Dec 2026 (Chantier 14) | Delta |
| --- | --- | ---: | ---: | ---: |
| **b8x** (2,707 modules, batch) | JS Release | 146.39 s | 211.72 s | 44.6% |
| **b8x** (2,707 modules, batch) | Go Release | 78.04 s | 52.63 s | -32.6% |
| **b8x** (2,707 modules, batch) | Go `--dev` | 53.61 s | 17.72 s | -66.9% |
| **b8x** (2,707 modules, batch) | Rust Release (est.) | 52.92 s | 35.69 s | -32.6% |
| **Total `gopurs-*`** (50 libs, `--main`) | JS Release | 666.09 s | 159.48 s | -76.1% |
| **Total `gopurs-*`** (50 libs, `--main`) | Go Release | 254.68 s | 31.92 s | -87.5% |
| **Total `gopurs-*`** (50 libs, `--main`) | Go `--dev` | 212.02 s | 16.24 s | -92.3% |
| **Total `gopurs-*`** (50 libs, `--main`) | Rust Release (est.) | 203.99 s | 25.46 s | -87.5% |
| **Total** (all 51) | JS Release | 812.48 s | 371.20 s | -54.3% |
| **Total** (all 51) | Go Release | 332.71 s | 84.55 s | -74.6% |
| **Total** (all 51) | Go `--dev` | 265.63 s | 33.97 s | -87.2% |
| **Total** (all 51) | Rust Release (est.) | 256.92 s | 61.15 s | -76.2% |

## Focus on `gopurs` & `googoo` (end-to-end on common `altbak.pub` corpus, one-shot disk)

Scenario (`fe + be + go build`) | [iris](https://github.com/purefunctor/purescript-iris)<br>+ [gopurs](https://github.com/0x000000000000000000001/gopurs) (Release)<br>+ `go build` | [iris](https://github.com/purefunctor/purescript-iris)<br>+ [gopurs](https://github.com/0x000000000000000000001/gopurs) `--dev`<br>+ `go build -N -l` | [googoo](https://github.com/i-am-the-slime/iris-go-backend) ([iris](https://github.com/purefunctor/purescript-iris) fork)<br>+ `go build`
--- | --- | --- | ---
`App` (14 core) — Cold (fresh `GOCACHE`) | **2.43 s**<br><sub>0.17 s + 0.42 s + 1.84 s</sub> | **1.87 s**<br><sub>0.16 s + 0.27 s + 1.44 s</sub> | **1.63 s**<br><sub>0.12 s + 1.51 s</sub>
↳ gopurs/googoo | 1.49x | 1.14x | —
↳ googoo/gopurs | — | — | 0.67x <sub>(Release)</sub><br>0.87x <sub>(--dev)</sub>
`App` (14 core) — Inc 1-file (literal edit) | **0.37 s**<br><sub>0.07 s + 0.15 s + 0.15 s</sub> | **0.33 s**<br><sub>0.07 s + 0.13 s + 0.14 s</sub> | **0.23 s**<br><sub>0.12 s + 0.11 s</sub>
↳ gopurs/googoo | 1.64x | 1.46x | —
↳ googoo/gopurs | — | — | 0.61x <sub>(Release)</sub><br>0.68x <sub>(--dev)</sub>
`App` (14 core) — Inc 1-file (structural export) | **0.26 s**<br><sub>0.07 s + 0.14 s + 0.05 s</sub> | **0.24 s**<br><sub>0.07 s + 0.12 s + 0.05 s</sub> | **0.16 s**<br><sub>0.12 s + 0.05 s</sub>
↳ gopurs/googoo | 1.59x | 1.45x | —
↳ googoo/gopurs | — | — | 0.63x <sub>(Release)</sub><br>0.69x <sub>(--dev)</sub>
`AppAll` (106 total) — Cold (fresh `GOCACHE`) | **3.84 s**<br><sub>0.18 s + 1.16 s + 2.50 s</sub> | **2.68 s**<br><sub>0.19 s + 0.65 s + 1.84 s</sub> | **2.06 s**<br><sub>0.30 s + 1.76 s</sub>
↳ gopurs/googoo | 1.87x | 1.30x | —
↳ googoo/gopurs | — | — | 0.54x <sub>(Release)</sub><br>0.77x <sub>(--dev)</sub>
`AppAll` (106 total) — Inc 1-file (literal edit) | **0.47 s**<br><sub>0.10 s + 0.19 s + 0.18 s</sub> | **0.45 s**<br><sub>0.11 s + 0.17 s + 0.17 s</sub> | **0.43 s**<br><sub>0.28 s + 0.16 s</sub>
↳ gopurs/googoo | 1.09x | 1.04x | —
↳ googoo/gopurs | — | — | 0.92x <sub>(Release)</sub><br>0.96x <sub>(--dev)</sub>
`AppAll` (106 total) — Inc 1-file (structural export) | **0.35 s**<br><sub>0.11 s + 0.19 s + 0.05 s</sub> | **0.34 s**<br><sub>0.11 s + 0.18 s + 0.05 s</sub> | **0.34 s**<br><sub>0.27 s + 0.07 s</sub>
↳ gopurs/googoo | 1.00x | 0.98x | —
↳ googoo/gopurs | — | — | 1.00x <sub>(Release)</sub><br>1.02x <sub>(--dev)</sub>
**Total** | <strong>7.73 s</strong> | <strong>5.90 s</strong> | <strong>4.86 s</strong>
↳ gopurs/googoo | <strong>1.59x</strong> | <strong>1.21x</strong> | —
↳ μ(gopurs/googoo) | <strong>1.44x</strong> | <strong>1.23x</strong> | —
↳ Q₂(gopurs/googoo) | <strong>1.54x</strong> | <strong>1.22x</strong> | —
↳ Q₄(gopurs/googoo) | <strong>1.87x</strong> | <strong>1.46x</strong> | —
↳ G(gopurs/googoo) | <strong>1.41x</strong> | <strong>1.21x</strong> | —
↳ googoo/gopurs | — | — | <strong>0.63x</strong> <sub>(Release)</sub><br><strong>0.82x</strong> <sub>(--dev)</sub>
↳ μ(googoo/gopurs) | — | — | <strong>0.73x</strong> <sub>(Release)</sub><br><strong>0.83x</strong> <sub>(--dev)</sub>
↳ Q₂(googoo/gopurs) | — | — | <strong>0.65x</strong> <sub>(Release)</sub><br><strong>0.82x</strong> <sub>(--dev)</sub>
↳ Q₄(googoo/gopurs) | — | — | <strong>1.00x</strong> <sub>(Release)</sub><br><strong>1.02x</strong> <sub>(--dev)</sub>
↳ G(googoo/gopurs) | — | — | <strong>0.71x</strong> <sub>(Release)</sub><br><strong>0.82x</strong> <sub>(--dev)</sub>

## Backend measurements and estimates (51 frozen Oct 25 corpora)

| Project | JS Release (measured) | Go Release (measured) | Rust Release (estimated) | Go Dev (measured) |
| --- | ---: | ---: | ---: | ---: |
| b8x | 211724 ms | 52626 ms | 35688 ms (est.) | 17724 ms |
| gopurs-aff | 3581 ms | 838 ms | 664 ms (est.) | 539 ms |
| gopurs-argonaut-core | 3354 ms | 544 ms | 440 ms (est.) | 352 ms |
| gopurs-arrays | 8710 ms | 2774 ms | 2188 ms (est.) | 991 ms |
| gopurs-assert | 2166 ms | 269 ms | 190 ms (est.) | 166 ms |
| gopurs-avar | 1720 ms | 276 ms | 224 ms (est.) | 196 ms |
| gopurs-catenable-lists | 2582 ms | 419 ms | 323 ms (est.) | 255 ms |
| gopurs-console | 1241 ms | 121 ms | 95 ms (est.) | 98 ms |
| gopurs-datetime | 4613 ms | 1105 ms | 859 ms (est.) | 549 ms |
| gopurs-effect | 1100 ms | 114 ms | 82 ms (est.) | 99 ms |
| gopurs-enums | 3237 ms | 703 ms | 558 ms (est.) | 295 ms |
| gopurs-exceptions | 1217 ms | 126 ms | 90 ms (est.) | 114 ms |
| gopurs-foldable-traversable | 3301 ms | 811 ms | 645 ms (est.) | 448 ms |
| gopurs-foreign | 2137 ms | 306 ms | 251 ms (est.) | 244 ms |
| gopurs-foreign-object | 5561 ms | 1404 ms | 1158 ms (est.) | 522 ms |
| gopurs-free | 1606 ms | 193 ms | 155 ms (est.) | 152 ms |
| gopurs-functions | 1336 ms | 151 ms | 102 ms (est.) | 119 ms |
| gopurs-integers | 1934 ms | 428 ms | 334 ms (est.) | 264 ms |
| gopurs-js-bigints | 1207 ms | 125 ms | 92 ms (est.) | 114 ms |
| gopurs-js-date | 2592 ms | 372 ms | 299 ms (est.) | 302 ms |
| gopurs-js-promise | 2054 ms | 264 ms | 208 ms (est.) | 188 ms |
| gopurs-js-promise-aff | 2952 ms | 400 ms | 321 ms (est.) | 286 ms |
| gopurs-js-uri | 1302 ms | 127 ms | 100 ms (est.) | 114 ms |
| gopurs-lazy | 1574 ms | 170 ms | 134 ms (est.) | 156 ms |
| gopurs-node-buffer | 2476 ms | 362 ms | 295 ms (est.) | 274 ms |
| gopurs-node-event-emitter | 5471 ms | 969 ms | 825 ms (est.) | 538 ms |
| gopurs-node-fs | 3513 ms | 608 ms | 494 ms (est.) | 419 ms |
| gopurs-node-http | 2983 ms | 445 ms | 367 ms (est.) | 356 ms |
| gopurs-node-net | 2327 ms | 315 ms | 255 ms (est.) | 254 ms |
| gopurs-node-path | 1133 ms | 118 ms | 83 ms (est.) | 106 ms |
| gopurs-node-process | 2333 ms | 299 ms | 241 ms (est.) | 261 ms |
| gopurs-node-streams | 2365 ms | 331 ms | 285 ms (est.) | 262 ms |
| gopurs-now | 2698 ms | 367 ms | 298 ms (est.) | 305 ms |
| gopurs-nullable | 1997 ms | 231 ms | 190 ms (est.) | 201 ms |
| gopurs-numbers | 1871 ms | 386 ms | 303 ms (est.) | 287 ms |
| gopurs-ordered-collections | 9031 ms | 2842 ms | 2224 ms (est.) | 734 ms |
| gopurs-partial | 686 ms | 48 ms | 38 ms (est.) | 48 ms |
| gopurs-prelude | 2644 ms | 533 ms | 418 ms (est.) | 279 ms |
| gopurs-random | 1313 ms | 144 ms | 113 ms (est.) | 123 ms |
| gopurs-record | 1382 ms | 152 ms | 119 ms (est.) | 141 ms |
| gopurs-refs | 1243 ms | 120 ms | 94 ms (est.) | 104 ms |
| gopurs-run | 3316 ms | 468 ms | 375 ms (est.) | 342 ms |
| gopurs-spec | 12115 ms | 2545 ms | 2174 ms (est.) | 1137 ms |
| gopurs-st | 1431 ms | 167 ms | 131 ms (est.) | 140 ms |
| gopurs-strings | 4728 ms | 871 ms | 738 ms (est.) | 528 ms |
| gopurs-strings-extra | 1496 ms | 194 ms | 134 ms (est.) | 177 ms |
| gopurs-unfoldable | 1738 ms | 234 ms | 184 ms (est.) | 175 ms |
| gopurs-unsafe-coerce | 1365 ms | 136 ms | 106 ms (est.) | 129 ms |
| gopurs-uuid | 5488 ms | 953 ms | 800 ms (est.) | 535 ms |
| gopurs-variant | 5807 ms | 2292 ms | 1688 ms (est.) | 581 ms |
| gopurs-yoga-json | 15449 ms | 3754 ms | 2975 ms (est.) | 1245 ms |
| **Total gopurs-*** | 159.48 s | 31.92 s | 25.46 s (est.) | 16.24 s |
| **Total** | 371.20 s | 84.55 s | 61.15 s (est.) | 33.97 s |

<details>
<summary>Technical reference: protocol, compiler changes, FFI overlays and estimation method</summary>

## Measurement protocol

- **51-project backend campaign:** 51 corpora, 612 successful fresh-process compilations (153 warmups + 459 measured samples). Every project ran 4 interleaved rounds in rotating order (`go/js/dev`, `go/dev/js`, `dev/js/go`, `js/go/dev`); round 0 is warmup and rounds 1–3 are measured (median reported). Metric: internal `[gopurs] backend total: <N> ms`.
- **End-to-end `altbak.pub` campaign (`App` & `AppAll`):** 4 interleaved rounds (1 warmup + 3 measured, median wall-clock reported) with `GOPURS_DAEMON=0` (one-shot disk, no daemon), fresh `GOCACHE` on cold builds, warm `GOCACHE` on 1-file incremental edits, shared pure `.purs` sources, Rust `iris` frontend (`iris tcorefn compile` for `gopurs`, built-in `iris` for `googoo`), and `go build -buildvcs=false -pgo=off` (`-gcflags=all=-N -l` for `gopurs --dev`, `-mod=mod` for `googoo`).
- **Workers & flags:** `GOPURS_GO_PACKAGES=1`, `GOPURS_GO_PACKAGE_OVERLAY=1`, `GOPURS_BUILD_MANIFEST=1`, `GOPURS_DAEMON=0`, `GOPURS_PIPELINE=1`, `GOPURS_JOBS=8`, `GOPURS_PREPARE_JOBS=8`, `GOPURS_PBO_JOBS=8`, `GOPURS_EMIT_JOBS=8`. Native Go Release and Go `--dev` explicitly set `GOGC=off` and `GOMEMLIMIT=16GiB`; `GOMAXPROCS` remains unset.
- **Byte-exactness oracle:** On all 51/51 projects, generated Go file manifests match byte-for-byte across all JS Release and Go Release repetitions (8 runs/project), and independently across all Go `--dev` repetitions (4 runs/project).
- **Machine:** Apple M4 Pro (14 logical CPUs, 48 GiB RAM), Node v24.8.0, `go version go1.27.0 darwin/arm64`.

## Key compiler changes reflected since 25 October 2026

- **Zero-`go/types` syntactic Go package planner (Verrou 1 / 12.3c)** (`tools/ffi-gen/packages_fast.go`, exported record field ABI `P_`/`PX_`, skipping `go list -deps -export` when the fast path applies).
- **Delta incremental preparation & monomorphization (Verrou 2 / 12.2c)** (`Proof.permitsStructuralEdit`, `LookupTable.overrideModule`, local delta monomorphization).
- **Compact binary-ASCII `Wire` v2 (`GW2`) cache codec & parallel `build-cache` disk I/O (12.2d & 14.1)** (`Gopurs.Cache.Wire`, zero `Generic.Rep`/JSON on cache writes and hashing, zero-alloc `validateWireV2`, parallel `packWriter.flush`, atomic-rename non-blocking cache writes by default with `GOPURS_CACHE_FSYNC=1` opt-in, concurrent `reads-v1` mirror publication, 16-worker `removeAllParallel`).
- **Stat-cache, shared frozen input store & in-memory native staging (14.2 & 14.4)** (`.gopurs-cache/stat-cache-v1.json` with `(dev, ino)` hardlink index & `GOPURS_VERIFY_HASHES=1` bypass, per-user tool/env cache, persistent content-addressed `input-store-v1.pack`, consolidated `ffi-reach-v2.json`, stat-verified `owners-v1.json`, `WriteStagedFile` + `ReadFrozenInput` eliminating ~2,300 temporary staging files per cold build).
- **Sound Go AST `gopurs_runtime` pruning under `--main` (`PruneRuntime`, 14.3)** (`tools/c1c/runtime_prune.go`, exact transitive declaration + method + interface + SIMD dependency closure with disk caches `runtime-refs-v2.json` / `runtime-pruned-v2.{json,go}` and `GOPURS_PRUNE_RUNTIME=0` opt-out; `-72%` lines on `App --dev`, `-96%` on minimal apps).
- **Balanced Go package coalescing, parallel `TreeShake`, lazy `ModuleProof` & `--dev` fast emit (14.4)**: raised package coalescing density (`384`, 220-decl / 100 KB split cap: `AppAll` `82 → 19` packages, `App` `23 → 7` packages), 8-worker parallel `TreeShake`, lazy `ModuleProof` backed by `input-store-v1.pack` with overlapped `proofFiber`, parallel `planSession` FFI resolution, and `--dev` skip of Release-only post-emit optimizations.
- **Generated Go & native binary shrinkage (12.3d & 13)**: stateless/alias `Get_*` without `sync.Once` (`-88%`), direct `FuncN(Call_X)` wrappers, `RegisterValueDict`, constant-folded `Maybe`/`Tuple`/`Either` boxing, `BoxStructPtrSlice`/`UnboxStructPtrSlice`/`MapBoxSlice` (`bin/gopurs-native` stripped: `44.7 MiB`).
- **Whole-program `--main` module & declaration tree-shaking**, **persistent `worker_threads` WASM FFI parser** on JS, **bounded `AVar` DAG emitter drain**, **profile-gated PBO & `--dev` optimization**, and **O(N²) elimination** in `purescript-backend-optimizer`.

## Minimal Go FFI overlays on frozen 25 October corpora

| Package | Overlaid `.go` FFI file | SHA-256 | Provenance |
| --- | --- | --- | --- |
| `gopurs-node-http` | `test/Main.go` | `143e6349c6b9e45c…` | Nov 1 commit 9b11034 (native stdout stream required by CheckMissingFFI) |
| `gopurs-spec` | `src/Node/ChildProcess.go` | `71314e0abfe39d5e…` | Nov 12 commit de7f8d1 (child-process undefined value helper required by CheckMissingFFI) |
| `gopurs-spec` | `src/Node/ChildProcess/Types.go` | `3e7f7511119db6af…` | Nov 12 commit de7f8d1 (child-process kill-signal helper required by CheckMissingFFI) |
| `gopurs-node-net` | `src/Node/Buffer.go` | `9672be269a6e5ce9…` | Nov 12 node-buffer Go port mapping (from frozen Oct 25 sibling gopurs-node-buffer, required by CheckMissingFFI) |
| `gopurs-node-net` | `src/Node/Buffer/Constants.go` | `7b75ad63b52b6a6f…` | Nov 12 node-buffer Go port mapping (from frozen Oct 25 sibling gopurs-node-buffer, required by CheckMissingFFI) |
| `gopurs-node-net` | `src/Node/Buffer/Immutable.go` | `f92ad93656998af3…` | Nov 12 node-buffer Go port mapping (from frozen Oct 25 sibling gopurs-node-buffer, required by CheckMissingFFI) |
| `gopurs-node-streams` | `src/Node/Buffer.go` | `9672be269a6e5ce9…` | Nov 12 node-buffer Go port mapping (from frozen Oct 25 sibling gopurs-node-buffer, required by CheckMissingFFI) |
| `gopurs-node-streams` | `src/Node/Buffer/Constants.go` | `7b75ad63b52b6a6f…` | Nov 12 node-buffer Go port mapping (from frozen Oct 25 sibling gopurs-node-buffer, required by CheckMissingFFI) |
| `gopurs-node-streams` | `src/Node/Buffer/Immutable.go` | `f92ad93656998af3…` | Nov 12 node-buffer Go port mapping (from frozen Oct 25 sibling gopurs-node-buffer, required by CheckMissingFFI) |

## Compiler artifact fingerprints

- `gopurs` git HEAD: `b664f89b73d5471de1d39ceb5a107b1e4fb0e95a` (dirty: true)
- `purescript-backend-optimizer` git HEAD: `d0c35428c3fd7e1e73e910e341963727c4774ace` (dirty: false)
- `bin/gopurs` SHA-256: `b97918ee1f0dbf318f76b33ed0ce306f0db1bb53549feaa7329556a88219814c`
- `bin/gopurs.js` SHA-256: `fd7f1c0f0f8053a9d6320defa38a38bbbb6125e9fbf1b26476030072883722b1`
- `bin/gopurs-native` SHA-256: `05771fed5b72b086cfd11f57c3678bc924ec2d5249d804544ae22c8cf0247bda`
- `tools/ffi_gen.wasm` SHA-256: `a2736aa472cce8e70b411609b19de026e82b7cf8b0d0f815aa5088e93d3e110c`
- `tools/ffi-runner.mjs` SHA-256: `72f0d039e9d414e73c4394a34a53f4ffb651155cd1abba9c78d8a8a08cb4e1e1`
- `tools/build-cache/store.go` SHA-256: `a6b1d6be9a8bc3776a2049319992fa33b5ddd5ed4913b390485df60c7e2b0cd8`
- `tools/build-cache/session.go` SHA-256: `1e0007be0faf7f9d5435d58a8313bb60ce3cd0229a3e9f52cf09d5378958417f`

## Rust estimation

`estimated Rust ms = new Go Release median ms × historical Rust ms / historical Go ms`

- Per-project ratios are taken from the immutable 25 October snapshot (`historical-gopurs-compilation-ratios.json`, SHA-256 `446e6f2a724bd43734985d5de1c6c6368921198454dbeed5929c0cd9ff67ff48`).
- Rust totals are sums of the unrounded per-row estimates.
- Rust values are not new measurements and carry no new Rust execution or output-equality validation.
- JS, Go and Dev totals are sums of their measured per-project medians.

## Evidence

- [Measured samples, phase breakdowns, end-to-end timings, compiler hashes and estimation inputs](2026-12-02-gopurs-compilation-refresh.json).
- Previous refresh report: [25 October 2026](2026-10-25-gopurs-compilation-refresh.md) (JSON SHA-256 `0381d61d58402ac0679d43421254b61a39eb323ffedd13ea4a776700d6f9912a`).

</details>
