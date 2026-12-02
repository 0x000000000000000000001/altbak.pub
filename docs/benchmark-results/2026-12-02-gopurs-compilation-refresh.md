# Gopurs compilation refresh — 2 December 2026

All 51 existing project rows (`b8x` + 50 `gopurs-*` libraries) have fresh, fully interleaved cold JS Release, Go Release and Go Dev measurements on the frozen 25 October TAST corpus. **The Rust Release column is estimated from historical per-project Rust/Go ratios.**

## Summary vs 25 October 2026 baseline

| Aggregate | Host / profile | 25 Oct 2026 | 2 Dec 2026 | Delta |
| --- | --- | ---: | ---: | ---: |
| **b8x** (2,707 modules, batch) | JS Release | 146.39 s | 240.22 s | 64.1% |
| **b8x** (2,707 modules, batch) | Go Release | 78.04 s | 69.10 s | -11.5% |
| **b8x** (2,707 modules, batch) | Go `--dev` | 53.61 s | 29.23 s | -45.5% |
| **b8x** (2,707 modules, batch) | Rust Release (est.) | 52.92 s | 46.86 s | -11.5% |
| **Total `gopurs-*`** (50 libs, `--main`) | JS Release | 666.09 s | 218.61 s | -67.2% |
| **Total `gopurs-*`** (50 libs, `--main`) | Go Release | 254.68 s | 91.45 s | -64.1% |
| **Total `gopurs-*`** (50 libs, `--main`) | Go `--dev` | 212.02 s | 73.42 s | -65.4% |
| **Total `gopurs-*`** (50 libs, `--main`) | Rust Release (est.) | 203.99 s | 72.76 s | -64.3% |
| **Total** (all 51) | JS Release | 812.48 s | 458.83 s | -43.5% |
| **Total** (all 51) | Go Release | 332.71 s | 160.55 s | -51.7% |
| **Total** (all 51) | Go `--dev` | 265.63 s | 102.65 s | -61.4% |
| **Total** (all 51) | Rust Release (est.) | 256.92 s | 119.62 s | -53.4% |

## Backend measurements and estimates

| Project | JS Release (measured) | Go Release (measured) | Rust Release (estimated) | Go Dev (measured) |
| --- | ---: | ---: | ---: | ---: |
| b8x | 240220 ms | 69097 ms | 46858 ms (est.) | 29231 ms |
| gopurs-aff | 5077 ms | 2138 ms | 1694 ms (est.) | 1752 ms |
| gopurs-argonaut-core | 4865 ms | 1947 ms | 1576 ms (est.) | 1684 ms |
| gopurs-arrays | 10226 ms | 4296 ms | 3389 ms (est.) | 2349 ms |
| gopurs-assert | 3111 ms | 1322 ms | 934 ms (est.) | 1170 ms |
| gopurs-avar | 2619 ms | 1277 ms | 1039 ms (est.) | 1168 ms |
| gopurs-catenable-lists | 3682 ms | 1609 ms | 1242 ms (est.) | 1378 ms |
| gopurs-console | 1808 ms | 986 ms | 773 ms (est.) | 938 ms |
| gopurs-datetime | 6437 ms | 2646 ms | 2058 ms (est.) | 2040 ms |
| gopurs-effect | 1806 ms | 957 ms | 684 ms (est.) | 930 ms |
| gopurs-enums | 4506 ms | 1960 ms | 1556 ms (est.) | 1406 ms |
| gopurs-exceptions | 1946 ms | 1054 ms | 757 ms (est.) | 1032 ms |
| gopurs-foldable-traversable | 4629 ms | 2044 ms | 1627 ms (est.) | 1616 ms |
| gopurs-foreign | 3373 ms | 1470 ms | 1204 ms (est.) | 1359 ms |
| gopurs-foreign-object | 7243 ms | 2984 ms | 2461 ms (est.) | 2012 ms |
| gopurs-free | 2514 ms | 1195 ms | 958 ms (est.) | 1129 ms |
| gopurs-functions | 1905 ms | 1008 ms | 683 ms (est.) | 957 ms |
| gopurs-integers | 2720 ms | 1406 ms | 1097 ms (est.) | 1217 ms |
| gopurs-js-bigints | 1997 ms | 1104 ms | 815 ms (est.) | 1028 ms |
| gopurs-js-date | 3778 ms | 1624 ms | 1306 ms (est.) | 1493 ms |
| gopurs-js-promise | 2724 ms | 1262 ms | 994 ms (est.) | 1170 ms |
| gopurs-js-promise-aff | 4116 ms | 1633 ms | 1309 ms (est.) | 1508 ms |
| gopurs-js-uri | 1979 ms | 1064 ms | 835 ms (est.) | 1039 ms |
| gopurs-lazy | 2476 ms | 1152 ms | 910 ms (est.) | 1119 ms |
| gopurs-node-buffer | 3650 ms | 1558 ms | 1271 ms (est.) | 1450 ms |
| gopurs-node-event-emitter | 7640 ms | 2629 ms | 2238 ms (est.) | 2080 ms |
| gopurs-node-fs | 5000 ms | 2045 ms | 1661 ms (est.) | 1812 ms |
| gopurs-node-http | 4548 ms | 1947 ms | 1608 ms (est.) | 1801 ms |
| gopurs-node-net | 3508 ms | 1571 ms | 1274 ms (est.) | 1471 ms |
| gopurs-node-path | 1847 ms | 1008 ms | 707 ms (est.) | 940 ms |
| gopurs-node-process | 3578 ms | 1563 ms | 1261 ms (est.) | 1504 ms |
| gopurs-node-streams | 3439 ms | 1484 ms | 1280 ms (est.) | 1424 ms |
| gopurs-now | 4063 ms | 1675 ms | 1359 ms (est.) | 1572 ms |
| gopurs-nullable | 3022 ms | 1363 ms | 1122 ms (est.) | 1312 ms |
| gopurs-numbers | 2750 ms | 1360 ms | 1066 ms (est.) | 1248 ms |
| gopurs-ordered-collections | 10180 ms | 4357 ms | 3410 ms (est.) | 2182 ms |
| gopurs-partial | 1022 ms | 535 ms | 418 ms (est.) | 552 ms |
| gopurs-prelude | 3515 ms | 1559 ms | 1224 ms (est.) | 1211 ms |
| gopurs-random | 2098 ms | 1097 ms | 859 ms (est.) | 1063 ms |
| gopurs-record | 2085 ms | 1046 ms | 819 ms (est.) | 1008 ms |
| gopurs-refs | 1848 ms | 965 ms | 758 ms (est.) | 940 ms |
| gopurs-run | 4626 ms | 1751 ms | 1404 ms (est.) | 1584 ms |
| gopurs-spec | 16086 ms | 5085 ms | 4345 ms (est.) | 3226 ms |
| gopurs-st | 2263 ms | 1144 ms | 900 ms (est.) | 1102 ms |
| gopurs-strings | 5978 ms | 2205 ms | 1869 ms (est.) | 1790 ms |
| gopurs-strings-extra | 2235 ms | 1160 ms | 801 ms (est.) | 1107 ms |
| gopurs-unfoldable | 2705 ms | 1271 ms | 998 ms (est.) | 1170 ms |
| gopurs-unsafe-coerce | 2100 ms | 1080 ms | 841 ms (est.) | 1045 ms |
| gopurs-uuid | 7556 ms | 2609 ms | 2189 ms (est.) | 2051 ms |
| gopurs-variant | 6077 ms | 2652 ms | 1953 ms (est.) | 1763 ms |
| gopurs-yoga-json | 19658 ms | 6597 ms | 5229 ms (est.) | 3516 ms |
| **Total gopurs-*** | 218.61 s | 91.45 s | 72.76 s (est.) | 73.42 s |
| **Total** | 458.83 s | 160.55 s | 119.62 s (est.) | 102.65 s |

<details>
<summary>Technical reference: protocol, compiler changes, FFI overlays and estimation method</summary>

## Measurement protocol

- **Campaign:** 51 corpora, 612 successful fresh-process compilations (153 warmups + 459 measured samples). Every project ran 4 interleaved rounds in rotating order (`go/js/dev`, `go/dev/js`, `dev/js/go`, `js/go/dev`); round 0 is warmup and rounds 1–3 are measured (median reported).
- **Metric:** Internal `[gopurs] backend total: <N> ms` timer (excludes frontend `purs` / `spago`, compiler bootstrap, final `go build`, application execution, and process startup/exit).
- **Cold-cache discipline:** Fresh generated Go output and fresh `.gopurs-cache` / `.cache` / `.purmeta` before every single run, cloned via APFS copy-on-write from the read-only 25 October frozen TAST archive. Operating-system page cache remains warm.
- **Workers & flags:** `GOPURS_GO_PACKAGES=1`, `GOPURS_GO_PACKAGE_OVERLAY=1`, `GOPURS_BUILD_MANIFEST=1`, `GOPURS_DAEMON=0`, `GOPURS_PIPELINE=1`, `GOPURS_JOBS=8`, `GOPURS_PREPARE_JOBS=8`, `GOPURS_PBO_JOBS=8`, `GOPURS_EMIT_JOBS=8`. Native Go Release and Go `--dev` explicitly set `GOGC=off` and `GOMEMLIMIT=16GiB`; `GOMAXPROCS` remains unset.
- **Byte-exactness oracle:** On all 51/51 projects, generated Go file manifests match byte-for-byte across all JS Release and Go Release repetitions (8 runs/project), and independently across all Go `--dev` repetitions (4 runs/project).
- **Machine:** Apple M4 Pro (14 logical CPUs, 48 GiB RAM), Node v24.8.0, `go version go1.27.0 darwin/arm64`.

## Key compiler changes reflected since 25 October 2026

- **Whole-program `--main` module & declaration tree-shaking** (with FFI-aware reachability in `tools/build-cache/store.go` and `Gopurs.Driver.TreeShake`), cutting cold `gopurs-*` compilation times by ~2.8–3.0× across all hosts.
- **Persistent `worker_threads` WASM FFI parser worker** on the JS host (`FfiSupport.js` / `ffi-runner.mjs`), eliminating hundreds of cold Node + Go WASM subprocess spawns per build.
- **Bounded `AVar` DAG emitter drain** (`Gopurs.Emission`) removing closure retention and 16 GiB GC thrashing on large projects (`b8x` emitter drain reduced from >60 s to ~1 s).
- **Adaptive Go package partitioning** (`tools/ffi-gen/packages.go`) preventing over-fragmentation on very large projects (`b8x`: ~180 packages / 357 files).
- **Profile-gated PBO optimization & bounded `InlineAlways`** (`purescript-backend-optimizer`: `Convert.purs`, `Semantics.purs`), keeping `--dev` fast (`b8x --dev`: 53.61 s → 29.23 s) and bounding code expansion on `b8x` Release (69.10 s vs 78.04 s on Oct 25) without runtime regressions on the `altbak.pub` suite.
- Note on `b8x` JS Release (146.39 s → 240.22 s): `b8x` compiles all 2,707 modules in batch mode (no `--main` tree-shaking), so the new Release optimization passes added since October execute single-threaded in V8 on the JS host, whereas the native Go host executes them in parallel across 8 workers and finishes 11.5% faster than October (69.10 s vs 78.04 s).

## Minimal Go FFI overlays on frozen 25 October corpora

The 25 October frozen TAST archive (`output/*/corefn.json`) is read-only and was used byte-identically for all 51 projects. Because strict reachable missing-FFI validation (`CheckMissingFFI`) was enabled in `gopurs` after 25 October, 4 pre-November library clones required only the missing handwritten `.go` FFI files that were later committed to those repositories (no TAST or `.purs` file was altered):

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

- `gopurs` git HEAD: `6322c116eb97e0ad2c08ea98229baa4ec0e1c97c` (dirty: true)
- `purescript-backend-optimizer` git HEAD: `e9c647d1dd0a8e7b1afe0d3ca1aee9a65b882ee9` (dirty: true)
- `bin/gopurs` SHA-256: `b97918ee1f0dbf318f76b33ed0ce306f0db1bb53549feaa7329556a88219814c`
- `bin/gopurs.js` SHA-256: `adb13251d582b110d6b9632109f010fac8db45783ef864f290b8f3fb10e4a7b9`
- `bin/gopurs-native` SHA-256: `7cdcabc65c9341c00658c85b2dd01efd48a0a594e2b22e34b031001a99220dbe`
- `tools/ffi_gen.wasm` SHA-256: `d3aa160a81d644654bfe932800cdc5cf7f6b14dd50119166183ef6fbc5b5bbf7`
- `tools/ffi-runner.mjs` SHA-256: `72f0d039e9d414e73c4394a34a53f4ffb651155cd1abba9c78d8a8a08cb4e1e1`
- `tools/build-cache/store.go` SHA-256: `a7fa0279b2aa04ec735e6cff88bf4a04e511406f6c028e5d0d801675f8a24ffe`
- `tools/build-cache/session.go` SHA-256: `f8d1187c0435c0185a50bb269cb985fd4f875d5e6ab21f4e9184f21c212dabc7`

## Rust estimation

`estimated Rust ms = new Go Release median ms × historical Rust ms / historical Go ms`

- Per-project ratios are taken from the immutable 25 October snapshot (`historical-gopurs-compilation-ratios.json`, SHA-256 `446e6f2a724bd43734985d5de1c6c6368921198454dbeed5929c0cd9ff67ff48`).
- Rust totals are sums of the unrounded per-row estimates.
- Rust values are not new measurements and carry no new Rust execution or output-equality validation.
- JS, Go and Dev totals are sums of their measured per-project medians.

## Evidence

- [Measured samples, phase breakdowns, compiler hashes and estimation inputs](2026-12-02-gopurs-compilation-refresh.json).
- Previous refresh report: [25 October 2026](2026-10-25-gopurs-compilation-refresh.md) (JSON SHA-256 `0381d61d58402ac0679d43421254b61a39eb323ffedd13ea4a776700d6f9912a`).

</details>
