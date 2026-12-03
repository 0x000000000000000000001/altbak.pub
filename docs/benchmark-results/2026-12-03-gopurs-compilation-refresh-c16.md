# Gopurs compilation refresh — 3 December 2026 (Chantier 16: balanced packages, Release overlay, compact prep, record aliases & PBO structural sharing)

Post-Chantier 16 interleaved campaign covering: (1) all 51 frozen Oct 25 corpora (`b8x` + 50 `gopurs-*` libraries, **51/51 byte-identical JS/Go Release output**), and (2) the 6-scenario end-to-end (`frontend + backend + go build`, one-shot disk `GOPURS_DAEMON=0`, identical `go build` flags) comparison between `iris + gopurs` (Release / `--dev`) and `googoo` on `altbak.pub` (`App` & `AppAll`).

## Focus on `gopurs` & `googoo` (end-to-end on common `altbak.pub` corpus, one-shot disk)

Scenario (`fe + be + go build`) | [iris](https://github.com/purefunctor/purescript-iris)<br>+ [gopurs](https://github.com/0x000000000000000000001/gopurs) (Release)<br>+ `go build` | [iris](https://github.com/purefunctor/purescript-iris)<br>+ [gopurs](https://github.com/0x000000000000000000001/gopurs) `--dev`<br>+ `go build -N -l` | [googoo](https://github.com/i-am-the-slime/iris-go-backend) ([iris](https://github.com/purefunctor/purescript-iris) fork)<br>+ `go build`
--- | --- | --- | ---
`App` (14 core) — Cold (fresh `GOCACHE`) | **1.91 s**<br><sub>0.16 s + 0.28 s + 1.46 s</sub> | **1.51 s**<br><sub>0.16 s + 0.19 s + 1.16 s</sub> | **1.60 s**<br><sub>0.12 s + 1.49 s</sub>
↳ gopurs/googoo | 1.19x | 0.94x | —
↳ googoo/gopurs | — | — | 0.84x <sub>(Release)</sub><br>1.06x <sub>(--dev)</sub>
`App` (14 core) — Inc 1-file (literal edit) | **0.32 s**<br><sub>0.07 s + 0.13 s + 0.14 s</sub> | **0.30 s**<br><sub>0.07 s + 0.12 s + 0.12 s</sub> | **0.22 s**<br><sub>0.11 s + 0.11 s</sub>
↳ gopurs/googoo | 1.48x | 1.38x | —
↳ googoo/gopurs | — | — | 0.68x <sub>(Release)</sub><br>0.72x <sub>(--dev)</sub>
`App` (14 core) — Inc 1-file (structural export) | **0.22 s**<br><sub>0.06 s + 0.11 s + 0.04 s</sub> | **0.21 s**<br><sub>0.07 s + 0.10 s + 0.04 s</sub> | **0.16 s**<br><sub>0.12 s + 0.05 s</sub>
↳ gopurs/googoo | 1.33x | 1.28x | —
↳ googoo/gopurs | — | — | 0.75x <sub>(Release)</sub><br>0.78x <sub>(--dev)</sub>
`AppAll` (106 total) — Cold (fresh `GOCACHE`) | **3.13 s**<br><sub>0.17 s + 0.82 s + 2.14 s</sub> | **2.10 s**<br><sub>0.18 s + 0.43 s + 1.49 s</sub> | **1.96 s**<br><sub>0.28 s + 1.69 s</sub>
↳ gopurs/googoo | 1.59x | 1.07x | —
↳ googoo/gopurs | — | — | 0.63x <sub>(Release)</sub><br>0.93x <sub>(--dev)</sub>
`AppAll` (106 total) — Inc 1-file (literal edit) | **0.39 s**<br><sub>0.10 s + 0.14 s + 0.15 s</sub> | **0.39 s**<br><sub>0.10 s + 0.13 s + 0.15 s</sub> | **0.43 s**<br><sub>0.27 s + 0.16 s</sub>
↳ gopurs/googoo | 0.91x | 0.91x | —
↳ googoo/gopurs | — | — | 1.10x <sub>(Release)</sub><br>1.10x <sub>(--dev)</sub>
`AppAll` (106 total) — Inc 1-file (structural export) | **0.28 s**<br><sub>0.10 s + 0.14 s + 0.05 s</sub> | **0.28 s**<br><sub>0.10 s + 0.13 s + 0.05 s</sub> | **0.35 s**<br><sub>0.27 s + 0.07 s</sub>
↳ gopurs/googoo | 0.82x | 0.82x | —
↳ googoo/gopurs | — | — | 1.22x <sub>(Release)</sub><br>1.23x <sub>(--dev)</sub>
**Total** | <strong>6.25 s</strong> | <strong>4.80 s</strong> | <strong>4.73 s</strong>
↳ gopurs/googoo | <strong>1.32x</strong> | <strong>1.02x</strong> | —
↳ μ(gopurs/googoo) | <strong>1.22x</strong> | <strong>1.07x</strong> | —
↳ Q₂(gopurs/googoo) | <strong>1.26x</strong> | <strong>1.01x</strong> | —
↳ Q₄(gopurs/googoo) | <strong>1.59x</strong> | <strong>1.38x</strong> | —
↳ G(gopurs/googoo) | <strong>1.19x</strong> | <strong>1.05x</strong> | —
↳ googoo/gopurs | — | — | <strong>0.76x</strong> <sub>(Release)</sub><br><strong>0.99x</strong> <sub>(--dev)</sub>
↳ μ(googoo/gopurs) | — | — | <strong>0.87x</strong> <sub>(Release)</sub><br><strong>0.97x</strong> <sub>(--dev)</sub>
↳ Q₂(googoo/gopurs) | — | — | <strong>0.79x</strong> <sub>(Release)</sub><br><strong>1.00x</strong> <sub>(--dev)</sub>
↳ Q₄(googoo/gopurs) | — | — | <strong>1.22x</strong> <sub>(Release)</sub><br><strong>1.23x</strong> <sub>(--dev)</sub>
↳ G(googoo/gopurs) | — | — | <strong>0.84x</strong> <sub>(Release)</sub><br><strong>0.96x</strong> <sub>(--dev)</sub>

## Summary vs 25 October 2026 baseline (51 frozen Oct 25 corpora, backend-only)

| Aggregate | Host / profile | 25 Oct 2026 | 3 Dec 2026 (Chantier 16) | Delta |
| --- | --- | ---: | ---: | ---: |
| **b8x** (2,707 modules, batch) | JS Release | 146.39 s | 187.85 s | 28.3% |
| **b8x** (2,707 modules, batch) | Go Release | 78.04 s | 42.67 s | -45.3% |
| **b8x** (2,707 modules, batch) | Go `--dev` | 53.61 s | 10.91 s | -79.7% |
| **b8x** (2,707 modules, batch) | Rust Release (est.) | 52.92 s | 28.93 s | -45.3% |
| **Total `gopurs-*`** (50 libs, `--main`) | JS Release | 666.09 s | 158.97 s | -76.1% |
| **Total `gopurs-*`** (50 libs, `--main`) | Go Release | 254.68 s | 26.15 s | -89.7% |
| **Total `gopurs-*`** (50 libs, `--main`) | Go `--dev` | 212.02 s | 12.13 s | -94.3% |
| **Total `gopurs-*`** (50 libs, `--main`) | Rust Release (est.) | 203.99 s | 20.80 s | -89.8% |
| **Total** (all 51) | JS Release | 812.48 s | 346.83 s | -57.3% |
| **Total** (all 51) | Go Release | 332.71 s | 68.81 s | -79.3% |
| **Total** (all 51) | Go `--dev` | 265.63 s | 23.03 s | -91.3% |
| **Total** (all 51) | Rust Release (est.) | 256.92 s | 49.74 s | -80.6% |

## Backend measurements and estimates (51 frozen Oct 25 corpora)

| Project | JS Release (measured) | Go Release (measured) | Rust Release (estimated) | Go Dev (measured) |
| --- | ---: | ---: | ---: | ---: |
| b8x | 187853 ms | 42666 ms | 28934 ms (est.) | 10906 ms |
| gopurs-aff | 4681 ms | 722 ms | 572 ms (est.) | 451 ms |
| gopurs-argonaut-core | 3325 ms | 440 ms | 356 ms (est.) | 273 ms |
| gopurs-arrays | 8533 ms | 2321 ms | 1831 ms (est.) | 732 ms |
| gopurs-assert | 2101 ms | 240 ms | 170 ms (est.) | 139 ms |
| gopurs-avar | 1696 ms | 229 ms | 186 ms (est.) | 154 ms |
| gopurs-catenable-lists | 2502 ms | 329 ms | 254 ms (est.) | 199 ms |
| gopurs-console | 1093 ms | 94 ms | 74 ms (est.) | 77 ms |
| gopurs-datetime | 4668 ms | 904 ms | 703 ms (est.) | 430 ms |
| gopurs-effect | 1162 ms | 89 ms | 64 ms (est.) | 74 ms |
| gopurs-enums | 3153 ms | 602 ms | 478 ms (est.) | 228 ms |
| gopurs-exceptions | 1646 ms | 94 ms | 67 ms (est.) | 84 ms |
| gopurs-foldable-traversable | 3314 ms | 712 ms | 567 ms (est.) | 348 ms |
| gopurs-foreign | 2255 ms | 236 ms | 193 ms (est.) | 182 ms |
| gopurs-foreign-object | 5570 ms | 1219 ms | 1005 ms (est.) | 384 ms |
| gopurs-free | 1677 ms | 141 ms | 113 ms (est.) | 112 ms |
| gopurs-functions | 1143 ms | 127 ms | 86 ms (est.) | 93 ms |
| gopurs-integers | 2069 ms | 413 ms | 322 ms (est.) | 210 ms |
| gopurs-js-bigints | 1380 ms | 96 ms | 71 ms (est.) | 88 ms |
| gopurs-js-date | 2548 ms | 309 ms | 248 ms (est.) | 251 ms |
| gopurs-js-promise | 1691 ms | 250 ms | 197 ms (est.) | 150 ms |
| gopurs-js-promise-aff | 3071 ms | 348 ms | 279 ms (est.) | 211 ms |
| gopurs-js-uri | 1200 ms | 103 ms | 81 ms (est.) | 90 ms |
| gopurs-lazy | 1686 ms | 128 ms | 101 ms (est.) | 118 ms |
| gopurs-node-buffer | 2387 ms | 278 ms | 227 ms (est.) | 211 ms |
| gopurs-node-event-emitter | 5250 ms | 681 ms | 580 ms (est.) | 357 ms |
| gopurs-node-fs | 3378 ms | 456 ms | 370 ms (est.) | 294 ms |
| gopurs-node-http | 2803 ms | 326 ms | 269 ms (est.) | 248 ms |
| gopurs-node-net | 2208 ms | 229 ms | 186 ms (est.) | 178 ms |
| gopurs-node-path | 1335 ms | 92 ms | 65 ms (est.) | 79 ms |
| gopurs-node-process | 2461 ms | 221 ms | 178 ms (est.) | 189 ms |
| gopurs-node-streams | 2256 ms | 252 ms | 217 ms (est.) | 189 ms |
| gopurs-now | 2616 ms | 270 ms | 219 ms (est.) | 216 ms |
| gopurs-nullable | 2001 ms | 168 ms | 138 ms (est.) | 141 ms |
| gopurs-numbers | 2643 ms | 347 ms | 272 ms (est.) | 230 ms |
| gopurs-ordered-collections | 8857 ms | 2610 ms | 2042 ms (est.) | 530 ms |
| gopurs-partial | 1246 ms | 39 ms | 30 ms (est.) | 39 ms |
| gopurs-prelude | 2470 ms | 456 ms | 358 ms (est.) | 235 ms |
| gopurs-random | 1295 ms | 109 ms | 85 ms (est.) | 93 ms |
| gopurs-record | 1284 ms | 123 ms | 96 ms (est.) | 110 ms |
| gopurs-refs | 1236 ms | 92 ms | 72 ms (est.) | 79 ms |
| gopurs-run | 3279 ms | 351 ms | 281 ms (est.) | 242 ms |
| gopurs-spec | 12142 ms | 1932 ms | 1651 ms (est.) | 847 ms |
| gopurs-st | 1516 ms | 130 ms | 102 ms (est.) | 109 ms |
| gopurs-strings | 4815 ms | 722 ms | 612 ms (est.) | 386 ms |
| gopurs-strings-extra | 1437 ms | 160 ms | 110 ms (est.) | 131 ms |
| gopurs-unfoldable | 1818 ms | 187 ms | 147 ms (est.) | 135 ms |
| gopurs-unsafe-coerce | 1268 ms | 99 ms | 77 ms (est.) | 87 ms |
| gopurs-uuid | 5136 ms | 702 ms | 589 ms (est.) | 363 ms |
| gopurs-variant | 5529 ms | 2274 ms | 1675 ms (est.) | 476 ms |
| gopurs-yoga-json | 14143 ms | 2694 ms | 2135 ms (est.) | 854 ms |
| **Total gopurs-*** | 158.97 s | 26.15 s | 20.80 s (est.) | 12.13 s |
| **Total** | 346.83 s | 68.81 s | 49.74 s (est.) | 23.03 s |

## Evidence & fingerprints

- `bin/gopurs-native` stripped size: `44.0 MiB`
- `bin/gopurs` SHA-256: `894b14b4ebde48883dbfe5cbbcbfcfe5a6a3f4e9dedae32b7748a76b0d309711`
- `bin/gopurs.js` SHA-256: `98e6a475592f2d9c8d81b0b3a70a3ff6f0305d0a66196fdd1be0ce14937ba587`
- `bin/gopurs-native` SHA-256: `204b75bfa806abbfec201a0310ed6adbec2df6b372a341f221afb4bfd8c13da1`
- `tools/ffi_gen.wasm` SHA-256: `44f6d93d82fffed3534f0bf151c808405d04e3ec5bd60edbe3066dbe8850009f`
- `tools/ffi-runner.mjs` SHA-256: `72f0d039e9d414e73c4394a34a53f4ffb651155cd1abba9c78d8a8a08cb4e1e1`
- `tools/build-cache/store.go` SHA-256: `474f0cf39efc7cb713fb988a795f820b2b884e1cf15ee0602093b82d826146a9`
- `tools/build-cache/session.go` SHA-256: `9bfe2d8fde252b8c65ea67dc0c0dd38be3aa198fadff22795a384e2792d2a15b`
- [Raw samples, phase breakdowns, end-to-end timings, compiler hashes and estimation inputs](2026-12-03-gopurs-compilation-refresh-c16.json).
