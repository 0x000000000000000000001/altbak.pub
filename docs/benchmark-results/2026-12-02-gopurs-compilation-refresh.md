# Gopurs compilation refresh — 2 December 2026 (post-Verrou 1/2, Wire v2 GW2 & codegen shrinkage)

All 51 existing project rows (`b8x` + 50 `gopurs-*` libraries) have fresh, fully interleaved cold JS Release, Go Release and Go Dev measurements on the frozen 25 October TAST corpus. **The Rust Release column is estimated from historical per-project Rust/Go ratios.** A dedicated end-to-end (`frontend + backend + go build`, one-shot disk without daemon) comparison between `iris + gopurs` (Release / `--dev`) and `googoo` on the common `altbak.pub` (`App` and `AppAll`) corpora is included below.

## Summary vs 25 October 2026 baseline

| Aggregate | Host / profile | 25 Oct 2026 | 2 Dec 2026 (final) | Delta |
| --- | --- | ---: | ---: | ---: |
| **b8x** (2,707 modules, batch) | JS Release | 146.39 s | 209.36 s | 43.0% |
| **b8x** (2,707 modules, batch) | Go Release | 78.04 s | 59.10 s | -24.3% |
| **b8x** (2,707 modules, batch) | Go `--dev` | 53.61 s | 23.64 s | -55.9% |
| **b8x** (2,707 modules, batch) | Rust Release (est.) | 52.92 s | 40.08 s | -24.3% |
| **Total `gopurs-*`** (50 libs, `--main`) | JS Release | 666.09 s | 181.84 s | -72.7% |
| **Total `gopurs-*`** (50 libs, `--main`) | Go Release | 254.68 s | 60.11 s | -76.4% |
| **Total `gopurs-*`** (50 libs, `--main`) | Go `--dev` | 212.02 s | 43.97 s | -79.3% |
| **Total `gopurs-*`** (50 libs, `--main`) | Rust Release (est.) | 203.99 s | 47.95 s | -76.5% |
| **Total** (all 51) | JS Release | 812.48 s | 391.20 s | -51.9% |
| **Total** (all 51) | Go Release | 332.71 s | 119.21 s | -64.2% |
| **Total** (all 51) | Go `--dev` | 265.63 s | 67.61 s | -74.5% |
| **Total** (all 51) | Rust Release (est.) | 256.92 s | 88.03 s | -65.7% |

## End-to-end Go compilation on common `altbak.pub` corpus (`App` / `AppAll`, one-shot disk)


Scenario (`fe + be + go build`) | `iris` + [gopurs](https://github.com/0x000000000000000000001/gopurs) (Release)<br>+ `go build` | `iris` + [gopurs](https://github.com/0x000000000000000000001/gopurs) `--dev`<br>+ `go build -N -l` | [googoo](https://github.com/i-am-the-slime/iris-go-backend) (single profile)<br>+ `go build`
--- | --- | --- | ---
`App` (14 core) — Cold (fresh `GOCACHE`) | **4.19 s**<br><sub>0.18 s + 1.49 s + 2.51 s</sub> | **3.51 s**<br><sub>0.18 s + 1.39 s + 1.96 s</sub> | **1.82 s**<br><sub>0.12 s + 1.70 s</sub>
↳ /googoo | 2.30x | 1.92x | —
`App` (14 core) — Inc 1-file (literal edit) | **1.39 s**<br><sub>0.06 s + 1.12 s + 0.20 s</sub> | **1.35 s**<br><sub>0.06 s + 1.14 s + 0.16 s</sub> | **0.24 s**<br><sub>0.12 s + 0.12 s</sub>
↳ /googoo | 5.79x | 5.63x | —
`App` (14 core) — Inc 1-file (structural export) | **1.53 s**<br><sub>0.07 s + 1.42 s + 0.05 s</sub> | **1.40 s**<br><sub>0.07 s + 1.28 s + 0.05 s</sub> | **0.17 s**<br><sub>0.12 s + 0.05 s</sub>
↳ /googoo | 9.12x | 8.33x | —
`AppAll` (106 total) — Cold (fresh `GOCACHE`) | **7.23 s**<br><sub>0.20 s + 2.85 s + 4.19 s</sub> | **5.07 s**<br><sub>0.20 s + 2.20 s + 2.64 s</sub> | **2.28 s**<br><sub>0.28 s + 1.99 s</sub>
↳ /googoo | 3.17x | 2.22x | —
`AppAll` (106 total) — Inc 1-file (literal edit) | **1.88 s**<br><sub>0.10 s + 1.35 s + 0.43 s</sub> | **1.68 s**<br><sub>0.10 s + 1.35 s + 0.23 s</sub> | **0.47 s**<br><sub>0.28 s + 0.18 s</sub>
↳ /googoo | 3.99x | 3.57x | —
`AppAll` (106 total) — Inc 1-file (structural export) | **2.70 s**<br><sub>0.11 s + 2.49 s + 0.08 s</sub> | **2.14 s**<br><sub>0.11 s + 1.95 s + 0.08 s</sub> | **0.36 s**<br><sub>0.29 s + 0.08 s</sub>
↳ /googoo | 7.44x | 5.88x | —

## Backend measurements and estimates (51 frozen Oct 25 corpora)

| Project | JS Release (measured) | Go Release (measured) | Rust Release (estimated) | Go Dev (measured) |
| --- | ---: | ---: | ---: | ---: |
| b8x | 209360 ms | 59103 ms | 40081 ms (est.) | 23639 ms |
| gopurs-aff | 4210 ms | 1535 ms | 1217 ms (est.) | 1174 ms |
| gopurs-argonaut-core | 4039 ms | 1232 ms | 997 ms (est.) | 995 ms |
| gopurs-arrays | 9652 ms | 3810 ms | 3005 ms (est.) | 1775 ms |
| gopurs-assert | 2598 ms | 668 ms | 472 ms (est.) | 572 ms |
| gopurs-avar | 1955 ms | 697 ms | 567 ms (est.) | 613 ms |
| gopurs-catenable-lists | 2987 ms | 926 ms | 715 ms (est.) | 755 ms |
| gopurs-console | 2261 ms | 473 ms | 371 ms (est.) | 429 ms |
| gopurs-datetime | 5399 ms | 1897 ms | 1475 ms (est.) | 1322 ms |
| gopurs-effect | 1750 ms | 426 ms | 305 ms (est.) | 447 ms |
| gopurs-enums | 3921 ms | 1355 ms | 1076 ms (est.) | 844 ms |
| gopurs-exceptions | 1753 ms | 548 ms | 393 ms (est.) | 531 ms |
| gopurs-foldable-traversable | 3859 ms | 1415 ms | 1126 ms (est.) | 1015 ms |
| gopurs-foreign | 2703 ms | 876 ms | 717 ms (est.) | 805 ms |
| gopurs-foreign-object | 6386 ms | 2290 ms | 1888 ms (est.) | 1407 ms |
| gopurs-free | 2023 ms | 646 ms | 518 ms (est.) | 612 ms |
| gopurs-functions | 1394 ms | 505 ms | 342 ms (est.) | 463 ms |
| gopurs-integers | 2258 ms | 892 ms | 696 ms (est.) | 724 ms |
| gopurs-js-bigints | 1482 ms | 521 ms | 385 ms (est.) | 539 ms |
| gopurs-js-date | 3086 ms | 963 ms | 774 ms (est.) | 838 ms |
| gopurs-js-promise | 2141 ms | 748 ms | 589 ms (est.) | 664 ms |
| gopurs-js-promise-aff | 3296 ms | 1028 ms | 824 ms (est.) | 922 ms |
| gopurs-js-uri | 1498 ms | 527 ms | 413 ms (est.) | 513 ms |
| gopurs-lazy | 1896 ms | 625 ms | 494 ms (est.) | 590 ms |
| gopurs-node-buffer | 2955 ms | 931 ms | 760 ms (est.) | 828 ms |
| gopurs-node-event-emitter | 6567 ms | 1920 ms | 1634 ms (est.) | 1421 ms |
| gopurs-node-fs | 4172 ms | 1376 ms | 1118 ms (est.) | 1138 ms |
| gopurs-node-http | 3457 ms | 1153 ms | 952 ms (est.) | 1048 ms |
| gopurs-node-net | 2751 ms | 929 ms | 753 ms (est.) | 802 ms |
| gopurs-node-path | 1445 ms | 457 ms | 321 ms (est.) | 488 ms |
| gopurs-node-process | 2811 ms | 897 ms | 723 ms (est.) | 871 ms |
| gopurs-node-streams | 2888 ms | 830 ms | 716 ms (est.) | 745 ms |
| gopurs-now | 3073 ms | 979 ms | 794 ms (est.) | 890 ms |
| gopurs-nullable | 2278 ms | 743 ms | 612 ms (est.) | 705 ms |
| gopurs-numbers | 2202 ms | 824 ms | 646 ms (est.) | 735 ms |
| gopurs-ordered-collections | 8977 ms | 3603 ms | 2820 ms (est.) | 1475 ms |
| gopurs-partial | 848 ms | 342 ms | 267 ms (est.) | 354 ms |
| gopurs-prelude | 2971 ms | 1039 ms | 815 ms (est.) | 696 ms |
| gopurs-random | 1611 ms | 559 ms | 438 ms (est.) | 556 ms |
| gopurs-record | 1560 ms | 537 ms | 420 ms (est.) | 517 ms |
| gopurs-refs | 1378 ms | 498 ms | 391 ms (est.) | 467 ms |
| gopurs-run | 3967 ms | 1140 ms | 914 ms (est.) | 944 ms |
| gopurs-spec | 13540 ms | 3952 ms | 3377 ms (est.) | 2389 ms |
| gopurs-st | 2203 ms | 604 ms | 475 ms (est.) | 582 ms |
| gopurs-strings | 4921 ms | 1468 ms | 1244 ms (est.) | 1135 ms |
| gopurs-strings-extra | 1868 ms | 636 ms | 439 ms (est.) | 605 ms |
| gopurs-unfoldable | 2082 ms | 715 ms | 561 ms (est.) | 618 ms |
| gopurs-unsafe-coerce | 1600 ms | 549 ms | 428 ms (est.) | 529 ms |
| gopurs-uuid | 5975 ms | 1807 ms | 1516 ms (est.) | 1336 ms |
| gopurs-variant | 5051 ms | 2000 ms | 1473 ms (est.) | 1103 ms |
| gopurs-yoga-json | 16143 ms | 5019 ms | 3978 ms (est.) | 2444 ms |
| **Total gopurs-*** | 181.84 s | 60.11 s | 47.95 s (est.) | 43.97 s |
| **Total** | 391.20 s | 119.21 s | 88.03 s (est.) | 67.61 s |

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
- **Compact binary-ASCII `Wire` v2 (`GW2`) cache codec & parallel `build-cache` disk I/O (12.2d)** (`Gopurs.Cache.Wire`, zero `Generic.Rep`/JSON on cache writes and hashing, zero-alloc `validateWireV2`, parallel `packWriter.flush`, bottom-up `syncDirectory`, `removeAllParallel`).
- **Generated Go & native binary shrinkage (12.3d)**: stateless/alias `Get_*` without `sync.Once` (`-88%`), direct `FuncN(Call_X)` wrappers, `RegisterValueDict` for all-`Value` dictionaries, constant-folded `Maybe`/`Tuple`/`Either` boxing, `BoxStructPtrSlice`/`UnboxStructPtrSlice`/`BoxReboxedStructPtrSlice`/`UnboxReboxedStructPtrSlice`/`MapBoxSlice` (`-59%` IIFEs, `-15%` generated Go lines on self-host, `bin/gopurs-native` stripped `76.7 → 45 MiB`).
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

- `gopurs` git HEAD: `23eb1d21ca5c96333f0622721812910a8a555679` (dirty: true)
- `purescript-backend-optimizer` git HEAD: `b3401e499b8651c065b334f04bfaaf3e32e3ecbc` (dirty: false)
- `bin/gopurs` SHA-256: `b97918ee1f0dbf318f76b33ed0ce306f0db1bb53549feaa7329556a88219814c`
- `bin/gopurs.js` SHA-256: `765c8146a1f67b9d6da15606e74056813aca9c96643efe9e448d8253fec6cdc5`
- `bin/gopurs-native` SHA-256: `5a196c66a1fd133c784ff12605bd51ebb4f38dc904ed7503e60e720f3fa8d088`
- `tools/ffi_gen.wasm` SHA-256: `7fad72cfbc596699b4aba2b0c75c8e9b877d7d07fe50005d916161304312544b`
- `tools/ffi-runner.mjs` SHA-256: `72f0d039e9d414e73c4394a34a53f4ffb651155cd1abba9c78d8a8a08cb4e1e1`
- `tools/build-cache/store.go` SHA-256: `e8f5d902e61a6e4f0acc7b3dd3c5c881c959c94dbf4ac8f30296208dcd62bcd6`
- `tools/build-cache/session.go` SHA-256: `884a5d5f04b011fafaf2a53d53d59eff6d7e592c08438e54cf2d98ef84d30c86`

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
