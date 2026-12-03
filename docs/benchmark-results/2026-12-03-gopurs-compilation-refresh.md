# Gopurs compilation refresh — 3 December 2026 (post-Chantier 15: incremental delta, single-pass Go scanning, dead FFI wrapper pruning, runtime hub split, async cold writes, zero-alloc metadata & GOGC=800)

All 51 existing project rows (`b8x` + 50 `gopurs-*` libraries) have fresh, fully interleaved cold JS Release, Go Release and Go Dev measurements on the frozen 25 October TAST corpus, with 51/51 byte-identical JS/Go Release outputs. **The Rust Release column is estimated from historical per-project Rust/Go ratios.** A fresh 4-round interleaved end-to-end (`frontend + backend + go build`, one-shot disk without daemon) comparison between `iris + gopurs` (Release / `--dev`) and `googoo` on the common `altbak.pub` (`App` and `AppAll`) corpora is included below.

## Summary vs 25 October & 2 December 2026 (Chantier 14)

| Aggregate | Host / profile | 25 Oct 2026 | 2 Dec 2026 (C14) | 3 Dec 2026 (C15) | Delta vs C14 | Delta vs Oct 25 |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| **b8x** (2,707 modules, batch) | JS Release | 146.39 s | 211.72 s | **176.28 s** | -16.7% | +20.4% |
| **b8x** (2,707 modules, batch) | Go Release | 78.04 s | 52.63 s | **42.95 s** | -18.4% | -45.0% |
| **b8x** (2,707 modules, batch) | Go `--dev` | 53.61 s | 17.72 s | **11.29 s** | -36.3% | -78.9% |
| **b8x** (2,707 modules, batch) | Rust Release (est.) | 52.92 s | 35.69 s | **29.13 s** | -18.4% | -45.0% |
| **Total `gopurs-*`** (50 libs, `--main`) | JS Release | 666.09 s | 159.48 s | **144.08 s** | -9.7% | -78.4% |
| **Total `gopurs-*`** (50 libs, `--main`) | Go Release | 254.68 s | 31.92 s | **24.68 s** | -22.7% | -90.3% |
| **Total `gopurs-*`** (50 libs, `--main`) | Go `--dev` | 212.02 s | 16.24 s | **12.32 s** | -24.1% | -94.2% |
| **Total `gopurs-*`** (50 libs, `--main`) | Rust Release (est.) | 203.99 s | 25.46 s | **19.65 s** | -22.8% | -90.4% |
| **Total** (all 51) | JS Release | 812.48 s | 371.20 s | **320.36 s** | -13.7% | -60.6% |
| **Total** (all 51) | Go Release | 332.71 s | 84.55 s | **67.63 s** | -20.0% | -79.7% |
| **Total** (all 51) | Go `--dev` | 265.63 s | 33.97 s | **23.61 s** | -30.5% | -91.1% |
| **Total** (all 51) | Rust Release (est.) | 256.92 s | 61.15 s | **48.78 s** | -20.2% | -81.0% |

## Focus on `gopurs` & `googoo` (end-to-end on common `altbak.pub` corpus, one-shot disk)

Scenario (`fe + be + go build`) | [iris](https://github.com/purefunctor/purescript-iris)<br>+ [gopurs](https://github.com/0x000000000000000000001/gopurs) (Release)<br>+ `go build` | [iris](https://github.com/purefunctor/purescript-iris)<br>+ [gopurs](https://github.com/0x000000000000000000001/gopurs) `--dev`<br>+ `go build -N -l` | [googoo](https://github.com/i-am-the-slime/iris-go-backend) ([iris](https://github.com/purefunctor/purescript-iris) fork)<br>+ `go build`
--- | --- | --- | ---
`App` (14 core) — Cold (fresh `GOCACHE`) | **1.86 s**<br><sub>0.15 s + 0.29 s + 1.42 s</sub> | **1.55 s**<br><sub>0.15 s + 0.20 s + 1.18 s</sub> | **1.56 s**<br><sub>0.12 s + 1.44 s</sub>
↳ gopurs/googoo | 1.19x | 0.99x | —
↳ googoo/gopurs | — | — | 0.84x <sub>(Release)</sub><br>1.01x <sub>(--dev)</sub>
`App` (14 core) — Inc 1-file (literal edit) | **0.32 s**<br><sub>0.06 s + 0.12 s + 0.13 s</sub> | **0.28 s**<br><sub>0.06 s + 0.11 s + 0.11 s</sub> | **0.22 s**<br><sub>0.12 s + 0.10 s</sub>
↳ gopurs/googoo | 1.45x | 1.28x | —
↳ googoo/gopurs | — | — | 0.69x <sub>(Release)</sub><br>0.78x <sub>(--dev)</sub>
`App` (14 core) — Inc 1-file (structural export) | **0.22 s**<br><sub>0.06 s + 0.11 s + 0.04 s</sub> | **0.20 s**<br><sub>0.06 s + 0.10 s + 0.04 s</sub> | **0.16 s**<br><sub>0.12 s + 0.04 s</sub>
↳ gopurs/googoo | 1.38x | 1.25x | —
↳ googoo/gopurs | — | — | 0.72x <sub>(Release)</sub><br>0.80x <sub>(--dev)</sub>
`AppAll` (106 total) — Cold (fresh `GOCACHE`) | **3.12 s**<br><sub>0.17 s + 0.82 s + 2.12 s</sub> | **2.16 s**<br><sub>0.17 s + 0.46 s + 1.52 s</sub> | **1.92 s**<br><sub>0.26 s + 1.67 s</sub>
↳ gopurs/googoo | 1.62x | 1.13x | —
↳ googoo/gopurs | — | — | 0.62x <sub>(Release)</sub><br>0.89x <sub>(--dev)</sub>
`AppAll` (106 total) — Inc 1-file (literal edit) | **0.39 s**<br><sub>0.10 s + 0.14 s + 0.15 s</sub> | **0.38 s**<br><sub>0.10 s + 0.13 s + 0.14 s</sub> | **0.40 s**<br><sub>0.25 s + 0.15 s</sub>
↳ gopurs/googoo | 0.97x | 0.94x | —
↳ googoo/gopurs | — | — | 1.03x <sub>(Release)</sub><br>1.07x <sub>(--dev)</sub>
`AppAll` (106 total) — Inc 1-file (structural export) | **0.29 s**<br><sub>0.10 s + 0.14 s + 0.05 s</sub> | **0.28 s**<br><sub>0.10 s + 0.13 s + 0.05 s</sub> | **0.33 s**<br><sub>0.26 s + 0.07 s</sub>
↳ gopurs/googoo | 0.88x | 0.86x | —
↳ googoo/gopurs | — | — | 1.14x <sub>(Release)</sub><br>1.16x <sub>(--dev)</sub>
**Total** | <strong>6.19 s</strong> | <strong>4.85 s</strong> | <strong>4.59 s</strong>
↳ gopurs/googoo | <strong>1.35x</strong> | <strong>1.06x</strong> | —
↳ μ(gopurs/googoo) | <strong>1.25x</strong> | <strong>1.07x</strong> | —
↳ Q₂(gopurs/googoo) | <strong>1.29x</strong> | <strong>1.06x</strong> | —
↳ Q₄(gopurs/googoo) | <strong>1.62x</strong> | <strong>1.28x</strong> | —
↳ G(gopurs/googoo) | <strong>1.22x</strong> | <strong>1.06x</strong> | —
↳ googoo/gopurs | — | — | <strong>0.74x</strong> <sub>(Release)</sub><br><strong>0.95x</strong> <sub>(--dev)</sub>
↳ μ(googoo/gopurs) | — | — | <strong>0.84x</strong> <sub>(Release)</sub><br><strong>0.95x</strong> <sub>(--dev)</sub>
↳ Q₂(googoo/gopurs) | — | — | <strong>0.78x</strong> <sub>(Release)</sub><br><strong>0.95x</strong> <sub>(--dev)</sub>
↳ Q₄(googoo/gopurs) | — | — | <strong>1.14x</strong> <sub>(Release)</sub><br><strong>1.16x</strong> <sub>(--dev)</sub>
↳ G(googoo/gopurs) | — | — | <strong>0.82x</strong> <sub>(Release)</sub><br><strong>0.94x</strong> <sub>(--dev)</sub>

## Backend measurements and estimates (51 frozen Oct 25 corpora)

| Project | JS Release (measured) | Go Release (measured) | Rust Release (estimated) | Go Dev (measured) |
| --- | ---: | ---: | ---: | ---: |
| b8x | 176278 ms | 42950 ms | 29126 ms (est.) | 11293 ms |
| gopurs-aff | 3240 ms | 625 ms | 495 ms (est.) | 419 ms |
| gopurs-argonaut-core | 3116 ms | 416 ms | 337 ms (est.) | 278 ms |
| gopurs-arrays | 7601 ms | 2114 ms | 1668 ms (est.) | 634 ms |
| gopurs-assert | 1978 ms | 218 ms | 154 ms (est.) | 138 ms |
| gopurs-avar | 1613 ms | 233 ms | 190 ms (est.) | 167 ms |
| gopurs-catenable-lists | 2379 ms | 306 ms | 236 ms (est.) | 205 ms |
| gopurs-console | 1078 ms | 97 ms | 76 ms (est.) | 80 ms |
| gopurs-datetime | 4285 ms | 851 ms | 662 ms (est.) | 426 ms |
| gopurs-effect | 1060 ms | 88 ms | 63 ms (est.) | 76 ms |
| gopurs-enums | 2990 ms | 549 ms | 436 ms (est.) | 228 ms |
| gopurs-exceptions | 1145 ms | 99 ms | 71 ms (est.) | 89 ms |
| gopurs-foldable-traversable | 3065 ms | 678 ms | 540 ms (est.) | 358 ms |
| gopurs-foreign | 2094 ms | 245 ms | 201 ms (est.) | 195 ms |
| gopurs-foreign-object | 5026 ms | 1129 ms | 931 ms (est.) | 394 ms |
| gopurs-free | 1545 ms | 154 ms | 123 ms (est.) | 127 ms |
| gopurs-functions | 1115 ms | 127 ms | 86 ms (est.) | 96 ms |
| gopurs-integers | 1778 ms | 361 ms | 282 ms (est.) | 194 ms |
| gopurs-js-bigints | 1135 ms | 98 ms | 72 ms (est.) | 91 ms |
| gopurs-js-date | 2397 ms | 284 ms | 228 ms (est.) | 235 ms |
| gopurs-js-promise | 1672 ms | 247 ms | 195 ms (est.) | 160 ms |
| gopurs-js-promise-aff | 2612 ms | 309 ms | 248 ms (est.) | 222 ms |
| gopurs-js-uri | 1192 ms | 106 ms | 83 ms (est.) | 93 ms |
| gopurs-lazy | 1506 ms | 138 ms | 109 ms (est.) | 126 ms |
| gopurs-node-buffer | 2276 ms | 278 ms | 227 ms (est.) | 216 ms |
| gopurs-node-event-emitter | 4973 ms | 695 ms | 592 ms (est.) | 397 ms |
| gopurs-node-fs | 3169 ms | 467 ms | 379 ms (est.) | 317 ms |
| gopurs-node-http | 2711 ms | 354 ms | 292 ms (est.) | 279 ms |
| gopurs-node-net | 2142 ms | 251 ms | 203 ms (est.) | 203 ms |
| gopurs-node-path | 1098 ms | 92 ms | 65 ms (est.) | 83 ms |
| gopurs-node-process | 2152 ms | 239 ms | 193 ms (est.) | 212 ms |
| gopurs-node-streams | 2126 ms | 266 ms | 229 ms (est.) | 210 ms |
| gopurs-now | 2474 ms | 291 ms | 236 ms (est.) | 239 ms |
| gopurs-nullable | 1855 ms | 185 ms | 152 ms (est.) | 161 ms |
| gopurs-numbers | 1787 ms | 326 ms | 256 ms (est.) | 221 ms |
| gopurs-ordered-collections | 7687 ms | 2337 ms | 1829 ms (est.) | 521 ms |
| gopurs-partial | 681 ms | 39 ms | 30 ms (est.) | 38 ms |
| gopurs-prelude | 2351 ms | 415 ms | 326 ms (est.) | 234 ms |
| gopurs-random | 1239 ms | 115 ms | 90 ms (est.) | 100 ms |
| gopurs-record | 1265 ms | 128 ms | 100 ms (est.) | 110 ms |
| gopurs-refs | 1114 ms | 94 ms | 74 ms (est.) | 83 ms |
| gopurs-run | 2912 ms | 374 ms | 300 ms (est.) | 269 ms |
| gopurs-spec | 10897 ms | 1792 ms | 1531 ms (est.) | 824 ms |
| gopurs-st | 1348 ms | 139 ms | 109 ms (est.) | 118 ms |
| gopurs-strings | 4316 ms | 649 ms | 550 ms (est.) | 366 ms |
| gopurs-strings-extra | 1385 ms | 168 ms | 116 ms (est.) | 140 ms |
| gopurs-unfoldable | 1668 ms | 187 ms | 147 ms (est.) | 146 ms |
| gopurs-unsafe-coerce | 1255 ms | 107 ms | 83 ms (est.) | 101 ms |
| gopurs-uuid | 4959 ms | 733 ms | 615 ms (est.) | 398 ms |
| gopurs-variant | 5114 ms | 2002 ms | 1475 ms (est.) | 422 ms |
| gopurs-yoga-json | 13505 ms | 2484 ms | 1969 ms (est.) | 882 ms |

<details>
<summary>Technical reference: Chantier 15 optimizations, protocol & artifact fingerprints</summary>

## Key compiler changes reflected since 2 December 2026 (Chantier 15)

- **True incremental delta (15.1):** Delta `ProjectionDelta` overlay (`proofSchema = 8`), short-circuited `FFI validation` (`ffi-valid-v1.json`), in-memory deep-cloned manifest/pack indexes, per-snapshot `dirEvalCache`, `verifySnapshotUnchanged` across `plan`/`packages`/`publish`, inline object retirement, `owners-v2.json`, `overlay-names-v1.json`, native `ReadSnapshotStamp` / `ReadProofEnvelopeHash`, and synchronous `computePreparedFingerprints` / `lookupHeaders`.
- **Single-pass zero-AST Go scanning (15.2):** `go/scanner` token scans replacing full `go/parser` AST builds in `CollectRuntimeRefs` (with disk-cached `runtimeIndex`), demand-driven reverse-reachability `validateSessionFFI` with stage-scoped source cache, single-pass `sourceSignatureAndImports` in `packages.go`, and shared AST across `OptimizeGeneratedSource` passes.
- **Dead FFI wrapper pruning & runtime hub split (15.3):** Pure runtime constructors and compiler-generated FFI bridge vars (`_Gopurs_*`, `GopursRecordKeys_*`, `GopursRecordShape_*`) pruned under `--main` (`App --dev` Go LOC `10,951 → 6,411`); eliminated `fmt`, `reflect`, and `sort` from `gopurs_runtime/runtime.go` via `rtItoa` + non-generic `coerceRecordIntoStruct` + `unboxCompositeSlow`; removed unconditional `os` and `runtime/pprof` from generated `main/main.go` (opt-in via `GOPURS_EMIT_PPROF=1`).
- **Async cold GW2 writes, zero-alloc metadata, ClosedScalar fast-path & `GOGC=800` (15.4):** Raised DAG `slotSem` headroom, bounded background worker pool for cold-miss `GW2` cache serialization overlapping with FFI validation / Go packages / proof publish (`module cache flush: 0 ms`), eliminated O(N²) `Array.nubBy` + triple sort in `SharedRecordLayout.visibleFields` with fused work-stealing `sourceMetadataParallel`, pure candidate pre-filter + lazy `maximumLevel` in `ClosedScalar.optimize`, and switched native launcher default from `GOGC=off` to `GOGC=800` (faster across `App`, `AppAll` and `b8x`).

## Compiler artifact fingerprints

- `gopurs` git HEAD: `ec980d88dca6c7f4ccd5ac8b181d9f718c7d4255` (dirty: true)
- `purescript-backend-optimizer` git HEAD: `d0c35428c3fd7e1e73e910e341963727c4774ace` (dirty: false)
- `bin/gopurs` SHA-256: `f8cdcb606423a56d0462cefc70c5d6eb44d35834872ed7f2dc59f386e36bbdb1`
- `bin/gopurs.js` SHA-256: `a4e9676f6becadd1fd9333b774f248becf7852c3a04ecd495b6ab73d65c444d8`
- `bin/gopurs-native` SHA-256: `222b8486f28d600c5d9ed233be3f12fb5b4db1fe33b1dff56bd9f3f656f5becd`
- `tools/ffi_gen.wasm` SHA-256: `a438cea7d2bac7ede53734bf015170a94ce3cf2d2d52d239e7058326e307f549`
- `tools/ffi-runner.mjs` SHA-256: `72f0d039e9d414e73c4394a34a53f4ffb651155cd1abba9c78d8a8a08cb4e1e1`
- `tools/build-cache/store.go` SHA-256: `474f0cf39efc7cb713fb988a795f820b2b884e1cf15ee0602093b82d826146a9`
- `tools/build-cache/session.go` SHA-256: `77e19079cab95f7136277290acc26f82a7a9939ec15f641588751602984a8f9e`
- `tools/c1c/runtime_prune.go` SHA-256: `49ad37e4d93a3a8320d6de0fe942960a1c35a3c99eb96828e9a77d55bc1b2efb`
- `tools/ffi-gen/packages_fast.go` SHA-256: `68c292e08ee1fdd5bdc93f9e5cdab4e7963f607d1353449eb4fdec149fdc7296`
- `runtime/runtime.go` SHA-256: `52edafe80c5317cb93f09c27b0f9f557b7f19ec2e3434c43b3599e8f491b5576`

## Evidence

- [Measured samples, phase breakdowns, end-to-end timings, compiler hashes and estimation inputs](2026-12-03-gopurs-compilation-refresh.json).
- Previous refresh report: [2 December 2026](2026-12-02-gopurs-compilation-refresh.md) (JSON SHA-256 `27c0b00c379549a6201d072e82f4a28cbec080fcd3a73e28912ad31f330aa26a`).

</details>
