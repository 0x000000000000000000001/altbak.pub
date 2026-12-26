# `polypurs` Agent & Benchmark Table Conventions

## Compile-time Profiles (`Release`, `--dev`, `--dev --daemon`)

Always keep one-shot CLI (`--dev`) and resident daemon (`--dev --daemon`) strictly separate:

1. **Cold-only tables (`--no-cache`, e.g. `... to JS`, `... to Go`, `... to Rust`, `... to PHP`, `... to Python`)**:
   - Show only `Release` and `--dev` (one-shot CLI, fresh process per invocation).
   - Never mix daemon runs into cold columns.
   - For `bpurs`, show `bpurs --release` and `bpurs --dev`. Do not add `--tier2`.

2. **Tables with incremental scenarios (e.g. `Focus on b8x`)**:
   - Show exactly **3 profiles** per compatible compiler (never display `Release + --daemon`):
     1. `Release`
     2. `--dev` (one-shot CLI)
     3. `--dev --daemon` (resident daemon: fresh daemon started with empty `output/` for `Cold`, then warm daemon for the 3 incremental edits, plus warm no-op reported in the note)
   - This 3-profile rule applies symmetrically to **`bpurs`** (`bpurs --release`, `bpurs --dev`, and `bpurs daemon compile --dev`) as soon as `bpurs` compiles `b8x` without errors. Do not benchmark or display `bpurs --tier2`.

## Runtime JS Benchmarks (`bpurs`)

- Measure `bpurs --release` only (ignore `--tier2`).

## SVG Charts

- Always regenerate and verify charts via `node bin/gen-readme-charts.mjs` and `node bin/gen-readme-charts.mjs --check`.
- Keep bar colors computed automatically by `gen-readme-charts.mjs` (never hardcode colors per row; partial-coverage `(a/b)` rows with `a < b` never act as the color `min` or receive the top-row bold highlight when a complete row exists).
