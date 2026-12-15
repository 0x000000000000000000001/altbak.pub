#!/usr/bin/env node
// Generate dark and light SVG bar charts for altbak.pub/README.md.
// Parses every value directly from README.md (zero hardcoded benchmark numbers).
import { createHash } from "node:crypto";
import { existsSync, mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const ROOT = fileURLToPath(new URL("../", import.meta.url));
const README_PATH = join(ROOT, "README.md");
const OUT_DIR = join(ROOT, "docs/assets/charts");
const checkOnly = process.argv.includes("--check");
if (!checkOnly) mkdirSync(OUT_DIR, { recursive: true });

// Color stops (fast green -> lime -> yellow -> orange -> slow red)
const PALETTE = {
  green:  { dark: ["#34d399", "#16a34a"], light: ["#22c55e", "#15803d"] },
  lime:   { dark: ["#a3e635", "#65a30d"], light: ["#84cc16", "#4d7c0f"] },
  yellow: { dark: ["#facc15", "#ca8a04"], light: ["#eab308", "#a16207"] },
  orange: { dark: ["#fb923c", "#ea580c"], light: ["#f97316", "#c2410c"] },
  red:    { dark: ["#f87171", "#dc2626"], light: ["#ef4444", "#b91c1c"] },
};

const THEMES = {
  dark: {
    bg: "#0d1117",
    border: "#30363d",
    track: "#161b22",
    grid: "#21262d",
    axisText: "#8b949e",
    label: "#c9d1d9",
    labelBold: "#f0f6fc",
    value: "#f0f6fc",
    valueMuted: "#b1bac4",
    refLine: "#ffffff",
    refLineOpacity: "0.95",
    refHalo: "#0d1117",
    refText: "#ffffff",
  },
  light: {
    bg: "#ffffff",
    border: "#d0d7de",
    track: "#f3f4f6",
    grid: "#e5e9ef",
    axisText: "#656d76",
    label: "#424a53",
    labelBold: "#1f2328",
    value: "#1f2328",
    valueMuted: "#424a53",
    refLine: "#1f2328",
    refLineOpacity: "0.9",
    refHalo: "#ffffff",
    refText: "#1f2328",
  },
};

// ---------------------------------------------------------------------------
// 1. Parse all Markdown tables from README.md
// ---------------------------------------------------------------------------
const splitRow = (line) => {
  const parts = line.split("|").map((s) => s.trim());
  if (parts[0] === "") parts.shift();
  if (parts[parts.length - 1] === "") parts.pop();
  return parts;
};

const stripHtml = (s) => (s || "").replace(/<br\s*\/?>/gi, " ").replace(/<[^>]+>/g, "").replace(/\*\*/g, "").trim();

const parseTime = (cell) => {
  const clean = stripHtml(cell);
  const m = clean.match(/^([\d.]+)\s*(μs|us|ms|s)\b/);
  if (!m) return null;
  const val = Number.parseFloat(m[1]);
  const unit = m[2] === "us" ? "μs" : m[2];
  const ms = unit === "s" ? val * 1000 : unit === "ms" ? val : val / 1000;
  return { val, unit, ms, raw: clean };
};

const parseRatio = (cell) => {
  const clean = stripHtml(cell);
  if (clean === "—" || clean === "-") return { isRef: true, val: 1, display: "1.00x" };
  const m = clean.match(/^([\d.]+)x\b/);
  if (!m) return null;
  return { isRef: false, val: Number.parseFloat(m[1]), display: `${m[1]}x` };
};

const fmtRatio = (v) => (v >= 0.1 ? `${v.toFixed(2)}x` : `${v.toPrecision(2)}x`);

function parseTables(md) {
  const lines = md.split("\n");
  const tables = [];
  let heading = "";
  for (let i = 0; i < lines.length; i++) {
    const line = lines[i];
    if (/^#{2,5}\s/.test(line)) {
      heading = line.trim();
      continue;
    }
    if (line.includes("|") && i + 1 < lines.length && /^\s*\|?[\s:-]+\|[\s|:-]+$/.test(lines[i + 1])) {
      const start = i;
      let end = i + 2;
      while (end < lines.length && lines[end].includes("|") && lines[end].trim() !== "") end++;
      const headers = splitRow(lines[start]);
      const rows = lines.slice(start + 2, end).map(splitRow);
      tables.push({ heading, startLine: start + 1, endLine: end, headers, rows });
      i = end - 1;
    }
  }
  return tables;
}

const findTable = (tables, prefix) => {
  const t = tables.find((tbl) => tbl.heading === prefix) || tables.find((tbl) => tbl.heading.startsWith(prefix));
  if (!t) throw new Error(`Table not found for heading: ${prefix}`);
  return t;
};

const totalRowIndexOf = (table) => {
  for (let i = table.rows.length - 1; i >= 0; i--) {
    if (/^Total(\s+Execution\s+Time)?$/i.test(stripHtml(table.rows[i][0]))) return i;
  }
  throw new Error(`Total row not found in table: ${table.heading}`);
};

const totalRowOf = (table) => table.rows[totalRowIndexOf(table)];

const ratioRowAt = (table, totIdx, ratioLabel) => {
  const target = `↳ ${ratioLabel}`;
  for (let i = totIdx + 1; i < table.rows.length; i++) {
    const first = stripHtml(table.rows[i][0]);
    if (first === target) return table.rows[i];
    if (!first.startsWith("↳")) break;
  }
  throw new Error(`Ratio row "${target}" not found after row ${totIdx} in table: ${table.heading}`);
};

const ratioRowOf = (table, ratioLabel) => ratioRowAt(table, totalRowIndexOf(table), ratioLabel);

const countDataRows = (table, endIdx = table.rows.length) =>
  table.rows.slice(0, endIdx).filter((r) => {
    const first = stripHtml(r[0]);
    if (!first || first.startsWith("↳") || /^Total\b/i.test(first)) return false;
    // Count only non-empty benchmark rows (ignore unmeasured or pure-separator rows)
    return r.slice(1).some((c) => parseTime(c) !== null);
  }).length;

// Select the Stable subtotal row when a table has >= 1 Stable benchmark;
// otherwise fall back to its overall WIP / Total row.
const statusSelectionOf = (table) => {
  for (let i = 0; i < table.rows.length; i++) {
    const first = stripHtml(table.rows[i][0]);
    if (/^Total Stable$/i.test(first) || /^Total\s*\(\s*Stable\b/i.test(first)) {
      const count = countDataRows(table, i);
      if (count > 0) {
        return { rowIndex: i, kind: "Stable", count, caption: "stable" };
      }
    }
  }
  const hasWipBanner = table.rows.some((r) =>
    stripHtml(r[0]) === "" && /\bWIP\b/.test(stripHtml(r[1] || ""))
  );
  const count = countDataRows(table);
  return {
    rowIndex: totalRowIndexOf(table),
    kind: hasWipBanner ? "WIP" : "all",
    count,
    caption: hasWipBanner ? "wip" : `${count} tests`,
  };
};

const withCoverageLabel = (baseLabel, cell) => {
  const m = stripHtml(cell).match(/\(n=(\d+\/\d+)\)/);
  return m ? `${baseLabel} (${m[1]})` : baseLabel;
};

// ---------------------------------------------------------------------------
// 2. Build the 22 chart specs dynamically from parsed README data
// ---------------------------------------------------------------------------
function buildChartSpecs(tables) {
  const jsT = findTable(tables, "#### JavaScript");
  const goT = findTable(tables, "#### Go");
  const scmT = findTable(tables, "#### Scheme");
  const erlT = findTable(tables, "#### Erlang");
  const phpT = findTable(tables, "#### PHP");
  const rustT = findTable(tables, "#### Rust");
  const fsT = findTable(tables, "#### F#/C#");
  const javaT = findTable(tables, "#### Java");
  const kokaT = findTable(tables, "#### Koka");
  const hsT = findTable(tables, "#### Haskell");
  const mlT = findTable(tables, "#### OCaml");
  const cppT = findTable(tables, "#### C++");
  const cT = findTable(tables, "#### C (reference)");
  const extT = findTable(tables, "#### Extended Results");
  const appGoT = findTable(tables, "#### Application Results");
  const rwPhpT = findTable(tables, "#### From PHP");
  const feT = findTable(tables, "##### Frontend (");
  const b8xT = findTable(tables, "##### Focus on [b8x]");
  const compGoT = findTable(tables, "#### ... to Go");
  const compGgT = findTable(tables, "##### Focus on [gopurs]");
  const compRsT = findTable(tables, "#### ... to Rust");
  const compPhpT = findTable(tables, "#### ... to PHP");

  // Discover the exact common 14-test set measured by Koka (same 14 across all n=14 tables)
  const common14 = new Set();
  for (const r of kokaT.rows) {
    if (r[0].startsWith("[") && parseTime(r[1]) !== null) common14.add(r[0]);
  }
  const sum14Ms = (table, colIdx) => {
    let sum = 0;
    let count = 0;
    for (const r of table.rows) {
      if (common14.has(r[0])) {
        const t = parseTime(r[colIdx]);
        if (t !== null) {
          sum += t.ms;
          count++;
        }
      }
    }
    if (count !== common14.size) {
      throw new Error(`Expected ${common14.size} common tests in ${table.heading} col ${colIdx}, got ${count}`);
    }
    return sum;
  };

  const totalValAt = (table, rowIndex, colIdx, targetUnit) => {
    const row = table.rows[rowIndex];
    const t = parseTime(row[colIdx]);
    if (!t) throw new Error(`No numeric Total at row ${rowIndex} in ${table.heading} col ${colIdx}: ${row[colIdx]}`);
    return targetUnit === "s" ? t.ms / 1000 : t.ms;
  };

  const totalVal = (table, colIdx, targetUnit) => totalValAt(table, totalRowIndexOf(table), colIdx, targetUnit);

  const fromTotals = (table, unit, colDefs, rowIndex = totalRowIndexOf(table)) => {
    const row = table.rows[rowIndex];
    return colDefs.map(([colIdx, label, opts = {}]) => ({
      label: opts.keepLabel ? label : withCoverageLabel(label, row[colIdx]),
      value: totalValAt(table, rowIndex, colIdx, unit),
      ...opts,
    }));
  };

  const ratioValAt = (table, rowIndex, ratioLabel, colIdx) => {
    const row = ratioRowAt(table, rowIndex, ratioLabel);
    const parsed = parseRatio(row[colIdx]);
    if (!parsed) throw new Error(`No numeric ratio "${ratioLabel}" in ${table.heading} col ${colIdx}: ${row[colIdx]}`);
    return { value: parsed.val, display: parsed.display };
  };

  const ratioVal = (table, ratioLabel, colIdx) => ratioValAt(table, totalRowIndexOf(table), ratioLabel, colIdx);

  const fromRatios = (table, ratioLabel, colDefs, rowIndex = totalRowIndexOf(table)) => {
    const row = table.rows[rowIndex];
    return colDefs.map(([colIdx, label, opts = {}]) => ({
      label: opts.keepLabel ? label : withCoverageLabel(label, row[colIdx]),
      ...ratioValAt(table, rowIndex, ratioLabel, colIdx),
      ...opts,
    }));
  };

  const c14 = sum14Ms(cT, 1);
  const js14 = sum14Ms(jsT, 1);
  const js14OverC = { value: js14 / c14, display: fmtRatio(js14 / c14) };
  const c14OverJs = { value: c14 / js14, display: fmtRatio(c14 / js14) };

  const n14 = common14.size;
  const nAll = countDataRows(cT);

  const ratioMeta = (ratioLabel) => {
    switch (ratioLabel) {
      case "/C":
        return { suffix: "ratio-c", title: "Ratio /C", refLabel: "1× C", ariaDesc: "ratio vs C (-O3)" };
      case "/JS":
        return { suffix: "ratio-js", title: "Ratio /JS", refLabel: "1× JS", ariaDesc: "ratio vs purs JS" };
      case "/PHP":
        return { suffix: "ratio-php", title: "Ratio /PHP", refLabel: "1× PHP", ariaDesc: "ratio vs PHP" };
      case "/purs":
        return { suffix: "ratio-purs", title: "Ratio /purs", refLabel: "1× purs", ariaDesc: "ratio vs purs official" };
      case "gopurs/googoo":
        return { suffix: "ratio-googoo", title: "Ratio /googoo", refLabel: "1× googoo", ariaDesc: "ratio vs googoo" };
      default:
        throw new Error(`Unknown ratio label: ${ratioLabel}`);
    }
  };

  const makeTableRatios = (baseId, titlePrefix, table, caption, colDefs, ratioLabels, rowIndex = totalRowIndexOf(table)) =>
    ratioLabels.map((ratioLabel) => {
      const m = ratioMeta(ratioLabel);
      return {
        id: `${baseId}-${m.suffix}`,
        ariaLabel: `${titlePrefix} ${m.ariaDesc} (lower is better)`,
        unit: "x",
        title: m.title,
        refValue: 1,
        refLabel: m.refLabel,
        caption,
        rows: fromRatios(table, ratioLabel, colDefs, rowIndex),
      };
    });

  const makeStatusCharts = (baseId, titlePrefix, table, colDefs, ratioLabels = ["/C", "/JS"]) => {
    const sel = statusSelectionOf(table);
    return [
      {
        id: baseId,
        ariaLabel: `${titlePrefix} (${sel.caption}, lower is better)`,
        unit: "ms",
        caption: sel.caption,
        rows: fromTotals(table, "ms", colDefs, sel.rowIndex),
      },
      ...makeTableRatios(baseId, `${titlePrefix} (${sel.caption})`, table, sel.caption, colDefs, ratioLabels, sel.rowIndex),
    ];
  };

  const makeSingleLangRatios = (baseId, langName, highlightLabel, table, caption = `${n14} tests · vs refs`) => [
    {
      id: `${baseId}-ratio-c`,
      ariaLabel: `${langName} vs C and purs JS across ${n14} tests — ratio vs C (-O3) (lower is better)`,
      unit: "x",
      title: "Ratio /C",
      refValue: 1,
      refLabel: "1× C",
      caption,
      highlight: highlightLabel,
      rows: [
        { label: "C -O3 (ref)", value: 1, display: "1.00x" },
        { label: highlightLabel, ...ratioVal(table, "/C", 1) },
        { label: "purs JS (ref)", ...js14OverC },
      ],
    },
    {
      id: `${baseId}-ratio-js`,
      ariaLabel: `${langName} vs C and purs JS across ${n14} tests — ratio vs purs JS (lower is better)`,
      unit: "x",
      title: "Ratio /JS",
      refValue: 1,
      refLabel: "1× JS",
      caption,
      highlight: highlightLabel,
      rows: [
        { label: "C -O3 (ref)", ...c14OverJs },
        { label: highlightLabel, ...ratioVal(table, "/JS", 1) },
        { label: "purs JS (ref)", value: 1, display: "1.00x" },
      ],
    },
  ];

  const jsCols = [
    [1, "purs official"],
    [2, "Arista backend-es"],
    [3, "JS FFI (FP)"],
    [4, "JS FFI (imp.)"],
  ];
  const goCols = [
    [1, "gopurs"],
    [2, "gopurs --dev"],
    [3, "psgo"],
    [4, "googoo"],
    [5, "Go FFI (FP)"],
    [6, "Go FFI (imp.)"],
  ];
  const scmCols = [
    [1, "pscm (PureScript)"],
    [2, "Scheme FFI (FP)"],
    [3, "Scheme FFI"],
  ];
  const erlCols = [
    [1, "purerl (PureScript)"],
    [2, "Erlang FFI (FP)"],
    [3, "Erlang FFI (imp.)"],
  ];
  const phpCols = [
    [1, "phpurs"],
    [2, "PHP FFI (FP)"],
    [3, "PHP FFI (imp.)"],
  ];
  const rustCols = [
    [1, "purust"],
    [2, "sharpurs→Fable"],
    [3, "F#→Fable"],
    [4, "Rust FFI (FP)"],
    [5, "Rust FFI (imp.)"],
  ];
  const fsCols = [
    [1, "sharpurs (WIP)"],
    [2, "F#/C# FFI (FP)"],
    [3, "F#/C# FFI"],
  ];
  const javaCols = [
    [1, "javapurs (WIP)"],
    [2, "Java FFI (FP)"],
    [3, "Java FFI (imp.)"],
  ];
  const extCols = [
    [1, "purs JS"],
    [2, "backend-es"],
    [3, "gopurs (Go)"],
    [4, "purust (Rust, WIP)"],
    [5, "phpurs (PHP)"],
  ];
  const appGoCols = [
    [1, "purs (JS)"],
    [2, "gopurs (Go)"],
    [3, "purust (Rust)"],
  ];
  const rwPhpCols = [
    [1, "PHP (FrankenPHP)"],
    [2, "gopurs (Go ext)"],
    [3, "purust (Rust ext)"],
  ];
  const feCols = [
    [1, "PS → IR, purs official"],
    [2, "PS → IR, purs TAST fork"],
    [3, "PS → IR, iris TAST fork"],
    [4, "PS → IR, mu (Go)"],
    [5, "PS → IR, mu (Rust)"],
  ];
  const b8xCols = [
    [1, "PS → JS, purs", { color: "yellow" }],
    [2, "PS → JS, iris", { color: "green" }],
    [3, "PS → IR, mu", { color: "green" }],
    [4, "PS → Go, gopurs", { color: "lime" }],
    [5, "PS → Go, gopurs --dev", { color: "green" }],
    [6, "PS → PHP, phpurs", { color: "lime" }],
    [7, "PS → PHP, phpurs --dev", { color: "green" }],
    [8, "PS → Rust, purust", { color: "orange" }],
    [9, "PS → Rust, purust --dev", { color: "lime" }],
  ];
  const compGoCols = [
    [1, "gopurs JS host"],
    [2, "gopurs Go host"],
    [3, "gopurs Go --dev"],
    [4, "gopurs Rust host"],
  ];
  const compGgCols = [
    [1, "gopurs"],
    [2, "gopurs --dev"],
    [3, "googoo"],
  ];
  const compRsCols = [
    [1, "purust JS host"],
    [2, "purust Go host"],
    [3, "purust Go --dev"],
    [4, "purust Rust host"],
    [5, "purust Rust --dev"],
  ];
  const compPhpCols = [
    [1, "phpurs JS host"],
    [2, "phpurs Go host"],
    [3, "phpurs Go --dev"],
  ];

  return [
    ...makeStatusCharts("core-javascript", "JavaScript benchmarks", jsT, jsCols),
    ...makeStatusCharts("core-go", "Go benchmarks", goT, goCols),
    ...makeStatusCharts("core-scheme", "Scheme benchmarks", scmT, scmCols),
    ...makeStatusCharts("core-erlang", "Erlang benchmarks", erlT, erlCols),
    ...makeStatusCharts("core-php", "PHP benchmarks", phpT, phpCols),
    ...makeStatusCharts("core-rust", "Rust benchmarks", rustT, rustCols),
    ...makeStatusCharts("core-fsharp", "F#/C# benchmarks", fsT, fsCols),
    ...makeStatusCharts("core-java", "Java benchmarks", javaT, javaCols),
    {
      id: "core-koka",
      ariaLabel: `Koka vs C and purs JS across ${n14} tests (lower is better)`,
      unit: "ms",
      caption: `${n14} tests · vs refs`,
      highlight: "Koka (-O3)",
      rows: [
        { label: "C -O3 (ref)",  value: c14 },
        { label: "Koka (-O3)",   value: totalVal(kokaT, 1, "ms") },
        { label: "purs JS (ref)", value: js14 },
      ],
    },
    ...makeSingleLangRatios("core-koka", "Koka", "Koka (-O3)", kokaT),
    {
      id: "core-haskell",
      ariaLabel: `Haskell vs C and purs JS across ${n14} tests (lower is better)`,
      unit: "ms",
      caption: `${n14} tests · vs refs`,
      highlight: "Haskell (GHC -O2)",
      rows: [
        { label: "C -O3 (ref)",       value: c14 },
        { label: "Haskell (GHC -O2)", value: totalVal(hsT, 1, "ms") },
        { label: "purs JS (ref)",     value: js14 },
      ],
    },
    ...makeSingleLangRatios("core-haskell", "Haskell", "Haskell (GHC -O2)", hsT),
    {
      id: "core-ocaml",
      ariaLabel: `OCaml vs C and purs JS across ${n14} tests (lower is better)`,
      unit: "ms",
      caption: `${n14} tests · vs refs`,
      highlight: "OCaml (ocamlopt)",
      rows: [
        { label: "C -O3 (ref)",      value: c14 },
        { label: "OCaml (ocamlopt)", value: totalVal(mlT, 1, "ms") },
        { label: "purs JS (ref)",    value: js14 },
      ],
    },
    ...makeSingleLangRatios("core-ocaml", "OCaml", "OCaml (ocamlopt)", mlT),
    {
      id: "core-cpp",
      ariaLabel: `C++ pscpp vs C and purs JS across ${n14} tests (lower is better, log scale)`,
      unit: "ms",
      caption: `${n14} tests`,
      highlight: "pscpp (C++)",
      rows: [
        { label: "C -O3 (ref)",   value: c14 },
        { label: "purs JS (ref)", value: js14 },
        { label: "pscpp (C++)",   value: totalVal(cppT, 1, "ms") },
      ],
    },
    ...makeSingleLangRatios("core-cpp", "C++ pscpp", "pscpp (C++)", cppT, `${n14} tests`),
    {
      id: "core-c-ref",
      ariaLabel: `C reference vs full-suite ${nAll}-test targets (lower is better)`,
      unit: "ms",
      caption: `${nAll} tests · vs refs`,
      highlight: "C -O3 (ref)",
      rows: [
        { label: withCoverageLabel("gopurs", totalRowOf(goT)[1]),       value: totalVal(goT, 1, "ms") },
        { label: "C -O3 (ref)",                                         value: totalVal(cT, 1, "ms") },
        { label: withCoverageLabel("googoo", totalRowOf(goT)[4]),       value: totalVal(goT, 4, "ms") },
        { label: withCoverageLabel("JS FFI (imp.)", totalRowOf(jsT)[4]), value: totalVal(jsT, 4, "ms") },
        { label: withCoverageLabel("purust", totalRowOf(rustT)[1]),     value: totalVal(rustT, 1, "ms") },
        { label: withCoverageLabel("backend-es", totalRowOf(jsT)[2]),   value: totalVal(jsT, 2, "ms") },
        { label: withCoverageLabel("phpurs", totalRowOf(phpT)[1]),      value: totalVal(phpT, 1, "ms") },
        { label: withCoverageLabel("purs JS", totalRowOf(jsT)[1]),      value: totalVal(jsT, 1, "ms") },
      ],
    },
    {
      id: "core-c-ref-ratio-c",
      ariaLabel: `C reference vs full-suite ${nAll}-test targets: ratio vs C (-O3) (lower is better)`,
      unit: "x",
      title: "Ratio /C",
      refValue: 1,
      refLabel: "1× C",
      caption: `${nAll} tests · vs refs`,
      highlight: "C -O3 (ref)",
      rows: [
        { label: withCoverageLabel("gopurs", totalRowOf(goT)[1]),       ...ratioVal(goT, "/C", 1) },
        { label: "C -O3 (ref)",                                         value: 1, display: "1.00x" },
        { label: withCoverageLabel("googoo", totalRowOf(goT)[4]),       ...ratioVal(goT, "/C", 4) },
        { label: withCoverageLabel("JS FFI (imp.)", totalRowOf(jsT)[4]), ...ratioVal(jsT, "/C", 4) },
        { label: withCoverageLabel("purust", totalRowOf(rustT)[1]),     ...ratioVal(rustT, "/C", 1) },
        { label: withCoverageLabel("backend-es", totalRowOf(jsT)[2]),   ...ratioVal(jsT, "/C", 2) },
        { label: withCoverageLabel("phpurs", totalRowOf(phpT)[1]),      ...ratioVal(phpT, "/C", 1) },
        { label: withCoverageLabel("purs JS", totalRowOf(jsT)[1]),      ...ratioVal(jsT, "/C", 1) },
      ],
    },
    {
      id: "core-c-ref-ratio-js",
      ariaLabel: `C reference vs full-suite ${nAll}-test targets: ratio vs purs JS (lower is better)`,
      unit: "x",
      title: "Ratio /JS",
      refValue: 1,
      refLabel: "1× JS",
      caption: `${nAll} tests · vs refs`,
      highlight: "C -O3 (ref)",
      rows: [
        { label: withCoverageLabel("gopurs", totalRowOf(goT)[1]),       ...ratioVal(goT, "/JS", 1) },
        { label: "C -O3 (ref)",                                         ...ratioVal(cT, "/JS", 1) },
        { label: withCoverageLabel("googoo", totalRowOf(goT)[4]),       ...ratioVal(goT, "/JS", 4) },
        { label: withCoverageLabel("JS FFI (imp.)", totalRowOf(jsT)[4]), ...ratioVal(jsT, "/JS", 4) },
        { label: withCoverageLabel("purust", totalRowOf(rustT)[1]),     ...ratioVal(rustT, "/JS", 1) },
        { label: withCoverageLabel("backend-es", totalRowOf(jsT)[2]),   ...ratioVal(jsT, "/JS", 2) },
        { label: withCoverageLabel("phpurs", totalRowOf(phpT)[1]),      ...ratioVal(phpT, "/JS", 1) },
        { label: withCoverageLabel("purs JS", totalRowOf(jsT)[1]),      value: 1, display: "1.00x" },
      ],
    },
    {
      id: "extended",
      ariaLabel: "Extended benchmarks (I/O, mutability, async) total execution time (lower is better)",
      unit: "ms",
      caption: `${countDataRows(extT)} tests`,
      rows: fromTotals(extT, "ms", extCols),
    },
    ...makeTableRatios("extended", "Extended benchmarks", extT, `${countDataRows(extT)} tests`, extCols, ["/JS"]),
    {
      id: "apps-go",
      ariaLabel: "Application runtime benchmarks: PureScript on Go & Rust vs JS (lower is better)",
      unit: "s",
      caption: `${countDataRows(appGoT)} apps`,
      rows: fromTotals(appGoT, "s", appGoCols),
    },
    ...makeTableRatios("apps-go", "Application runtime benchmarks (Go & Rust vs JS)", appGoT, `${countDataRows(appGoT)} apps`, appGoCols, ["/JS"]),
    {
      id: "rewrites-php",
      ariaLabel: "Rewrite benchmarks: PureScript Go & Rust extensions vs PHP (lower is better)",
      unit: "ms",
      caption: `${countDataRows(rwPhpT)} tools`,
      rows: fromTotals(rwPhpT, "ms", rwPhpCols),
    },
    ...makeTableRatios("rewrites-php", "Rewrite benchmarks (Go & Rust ext vs PHP)", rwPhpT, `${countDataRows(rwPhpT)} tools`, rwPhpCols, ["/PHP"]),
    {
      id: "compile-frontend",
      ariaLabel: "Frontend compilation time: mu vs iris TAST fork vs purs TAST fork vs purs official (lower is better)",
      unit: "s",
      caption: `${countDataRows(feT)} scenarios`,
      rows: fromTotals(feT, "s", feCols),
    },
    ...makeTableRatios("compile-frontend", "Frontend compilation", feT, `${countDataRows(feT)} scenarios`, feCols, ["/purs"]),
    {
      id: "compile-b8x",
      ariaLabel: "b8x end-to-end compilation time: JS vs Go vs PHP vs Rust across 2,711 modules (lower is better)",
      unit: "s",
      caption: "2,711 modules",
      rows: fromTotals(b8xT, "s", b8xCols),
    },
    ...makeTableRatios("compile-b8x", "b8x end-to-end compilation", b8xT, "2,711 modules", b8xCols, ["/JS"]),
    {
      id: "compile-go",
      ariaLabel: "Go backend cold compilation time across projects (lower is better)",
      unit: "s",
      caption: `${countDataRows(compGoT)} projects`,
      rows: fromTotals(compGoT, "s", compGoCols),
    },
    ...makeTableRatios("compile-go", "Go backend cold compilation", compGoT, `${countDataRows(compGoT)} projects`, compGoCols, ["/JS"]),
    {
      id: "compile-gopurs-googoo",
      ariaLabel: "Go compilation focus: googoo vs gopurs (lower is better)",
      unit: "s",
      caption: `${countDataRows(compGgT)} scenarios`,
      rows: fromTotals(compGgT, "s", compGgCols),
    },
    ...makeTableRatios("compile-gopurs-googoo", "Go compilation focus (gopurs vs googoo)", compGgT, `${countDataRows(compGgT)} scenarios`, compGgCols, ["gopurs/googoo"]),
    {
      id: "compile-rust",
      ariaLabel: "Rust backend cold compilation time across projects (lower is better)",
      unit: "s",
      caption: `${countDataRows(compRsT)} projects`,
      rows: fromTotals(compRsT, "s", compRsCols),
    },
    ...makeTableRatios("compile-rust", "Rust backend cold compilation", compRsT, `${countDataRows(compRsT)} projects`, compRsCols, ["/JS"]),
    {
      id: "compile-php",
      ariaLabel: "PHP backend cold end-to-end compilation time across projects (lower is better)",
      unit: "s",
      caption: `${countDataRows(compPhpT)} projects`,
      rows: fromTotals(compPhpT, "s", compPhpCols),
    },
    ...makeTableRatios("compile-php", "PHP backend cold end-to-end compilation", compPhpT, `${countDataRows(compPhpT)} projects`, compPhpCols, ["/JS"]),
  ];
}

// ---------------------------------------------------------------------------
// 3. Automatic axis layout (linear + log) & perceptual color assignment
// ---------------------------------------------------------------------------
const esc = (s) => s.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;").replace(/"/g, "&quot;");

function fmtTick(v, isRatio = false) {
  if (v === 0) return "0";
  if (!isRatio && v >= 1000 && v % 1000 === 0) return `${v / 1000}k`;
  if (v < 1) return Number(v.toPrecision(2)).toString();
  return String(v);
}

function fitLinearAxis(maxVal, plotWidth, labelReservePx, minFloorAxisMax = 0) {
  const minAxisMax = Math.max(maxVal * (plotWidth / (plotWidth - labelReservePx)), minFloorAxisMax);
  const rawStep = minAxisMax / 5;
  const mag = 10 ** Math.floor(Math.log10(rawStep));
  const candidates = [1, 2, 2.5, 5, 10];
  let best = null;
  for (const mult of candidates) {
    const step = mult * mag;
    const count = Math.ceil(minAxisMax / step);
    if (count >= 4 && count <= 7) {
      const axisMax = Number((count * step).toPrecision(10));
      const ticks = [];
      for (let i = 0; i <= count; i++) ticks.push(Number((i * step).toPrecision(10)));
      best = { axisMax, ticks };
      break;
    }
  }
  if (!best) {
    const step = mag * 2;
    const count = Math.ceil(minAxisMax / step);
    const axisMax = Number((count * step).toPrecision(10));
    const ticks = [];
    for (let i = 0; i <= count; i++) ticks.push(Number((i * step).toPrecision(10)));
    best = { axisMax, ticks };
  }
  return {
    isLog: false,
    ticks: best.ticks,
    axisMax: best.axisMax,
    toX: (v) => (v / best.axisMax) * plotWidth,
  };
}

function fitLogAxis(minVal, maxVal, plotWidth, labelReservePx) {
  // Choose a clean 1x or 3x 10^k floor strictly below minVal with visible head start
  const niceLogPoints = [];
  for (let exp = -3; exp <= 6; exp++) {
    niceLogPoints.push(10 ** exp);
    niceLogPoints.push(3 * 10 ** exp);
  }
  // Pick largest nice point such that log10(minVal) - log10(p) >= 0.20
  let floorVal = niceLogPoints[0];
  for (const p of niceLogPoints) {
    if (Math.log10(minVal) - Math.log10(p) >= 0.20) floorVal = p;
  }
  const logMin = Math.log10(floorVal);
  const barFracMax = (plotWidth - labelReservePx) / plotWidth;
  const reqLogMax = logMin + (Math.log10(maxVal) - logMin) / barFracMax;

  // Prefer pure power-of-10 ceiling if span > 3.6 decades, else allow 1x/3x ceiling
  const decadeCeil = 10 ** Math.ceil(reqLogMax);
  let ceilVal = decadeCeil;
  for (const p of niceLogPoints) {
    if (Math.log10(p) >= reqLogMax) {
      ceilVal = p;
      break;
    }
  }
  // If using pure decades gives clean 4-5 ticks and fits nicely, prefer decade ceiling
  let useDecadesOnly = Math.log10(ceilVal) - logMin > 3.6;
  if (useDecadesOnly) {
    floorVal = 10 ** Math.floor(Math.log10(minVal));
    if (Math.log10(minVal) - Math.log10(floorVal) < 0.15) floorVal /= 10;
    const lm = Math.log10(floorVal);
    const rlm = lm + (Math.log10(maxVal) - lm) / barFracMax;
    ceilVal = 10 ** Math.ceil(rlm);
  }

  const finalLogMin = Math.log10(floorVal);
  const finalLogMax = Math.log10(ceilVal);
  const ticks = useDecadesOnly
    ? niceLogPoints.filter((p) => {
        const lp = Math.log10(p);
        return Math.abs(lp - Math.round(lp)) < 1e-6 && lp >= finalLogMin - 1e-6 && lp <= finalLogMax + 1e-6;
      })
    : niceLogPoints.filter((p) => {
        const lp = Math.log10(p);
        return lp >= finalLogMin - 1e-6 && lp <= finalLogMax + 1e-6;
      });

  return {
    isLog: true,
    ticks,
    axisMin: floorVal,
    axisMax: ceilVal,
    toX: (v) => ((Math.log10(v) - finalLogMin) / (finalLogMax - finalLogMin)) * plotWidth,
  };
}

function assignColor(v, minVal, maxVal, isLog) {
  const ratio = v / minVal;
  const spread = maxVal / minVal;
  if (v === minVal || ratio <= 1.15) return "green";
  const t = isLog
    ? (Math.log10(v) - Math.log10(minVal)) / (Math.log10(maxVal) - Math.log10(minVal))
    : (v - minVal) / (maxVal - minVal);
  if (spread <= 1.8) return ratio <= 1.5 ? "lime" : "yellow";
  if (isLog) {
    if (t < 0.30) return "lime";
    if (t < 0.54) return "yellow";
    if (t < 0.80) return "orange";
    return "red";
  }
  if (t >= 0.82) return "red";
  if (t >= 0.52) return "orange";
  if (t >= 0.28 || ratio >= 2.2) return "yellow";
  return "lime";
}

function formatRowValue(row, unit) {
  if (row.display) return row.display;
  if (unit === "x") return fmtRatio(row.value);
  return `${row.value.toFixed(2)} ${unit}`;
}

function renderSvg(spec, mode) {
  const th = THEMES[mode];
  const rows = [...spec.rows].sort((a, b) => a.value - b.value);
  const minVal = rows[0].value;
  const maxVal = rows[rows.length - 1].value;
  const isLog = maxVal / minVal > 40;
  const isRatio = spec.unit === "x";
  const fullCaption = [spec.caption, isLog ? "log scale" : ""].filter(Boolean).join(" · ");

  const width = 860;
  const padTop = spec.title ? 36 : 22;
  const padBottom = 38;
  const compact = rows.length >= 10;
  const rowPitch = compact ? 34 : 40;
  const barHeight = compact ? 20 : 24;
  const plotLeft = 200;
  const plotWidth = 632;
  const rowsHeight = rows.length * rowPitch;
  const height = padTop + rowsHeight + padBottom;
  const axisY = padTop + rowsHeight + 4;

  const maxRow = rows[rows.length - 1];
  const maxValStr = formatRowValue(maxRow, spec.unit);
  const labelReservePx = maxValStr.length * 7.8 + 28;
  const axis = isLog
    ? fitLogAxis(minVal, maxVal, plotWidth, labelReservePx)
    : fitLinearAxis(maxVal, plotWidth, labelReservePx, spec.refValue || 0);

  const firstBoldIdx = spec.highlight
    ? rows.findIndex((r) => r.label === spec.highlight)
    : 0;
  const coloredRows = rows.map((r, i) => ({
    ...r,
    color: r.color ?? assignColor(r.value, minVal, maxVal, isLog),
    bold: i === firstBoldIdx,
  }));

  const font = `-apple-system, BlinkMacSystemFont, 'Segoe UI', Helvetica, Arial, sans-serif`;
  const mono = `ui-monospace, SFMono-Regular, SF Mono, Menlo, Consolas, monospace`;

  const defs = [];
  const usedColors = [...new Set(coloredRows.map((r) => r.color))];
  for (const c of usedColors) {
    const [c0, c1] = PALETTE[c][mode];
    defs.push(
      `    <linearGradient id="grad-${c}" x1="0%" y1="0%" x2="100%" y2="0%">`,
      `      <stop offset="0%" stop-color="${c0}"/>`,
      `      <stop offset="100%" stop-color="${c1}"/>`,
      `    </linearGradient>`
    );
  }

  const unitSuffix = isRatio ? "x" : ` ${spec.unit}`;
  const gridLines = [];
  for (let idx = 0; idx < axis.ticks.length; idx++) {
    const tick = axis.ticks[idx];
    const isFirst = idx === 0;
    const isLast = idx === axis.ticks.length - 1;
    const x = plotLeft + axis.toX(tick);
    const anchor = isLast ? "end" : "middle";
    const tickLabel = `${fmtTick(tick, isRatio)}${isLast ? unitSuffix : ""}`;
    gridLines.push(
      `  <line x1="${x.toFixed(1)}" y1="${padTop - 4}" x2="${x.toFixed(1)}" y2="${axisY}" stroke="${th.grid}" stroke-width="1"${!isFirst ? ' stroke-dasharray="3 4"' : ""}/>`,
      `  <text x="${x.toFixed(1)}" y="${axisY + 18}" text-anchor="${anchor}" font-family="${font}" font-size="11.5" fill="${th.axisText}">${tickLabel}</text>`
    );
  }

  if (fullCaption) {
    gridLines.push(
      `  <text x="${plotLeft - 18}" y="${axisY + 18}" text-anchor="end" font-family="${font}" font-size="11" fill="${th.axisText}">${esc(fullCaption)}</text>`
    );
  }

  const headerAndRef = [];
  if (spec.title) {
    headerAndRef.push(
      `  <text x="${plotLeft - 14}" y="22" text-anchor="end" font-family="${font}" font-size="12" font-weight="600" fill="${th.labelBold}">${esc(spec.title)}</text>`
    );
  }

  const refOverlay = [];
  let refX = null;
  if (spec.refValue != null && spec.refLabel) {
    const refRelX = axis.toX(spec.refValue);
    const showRef = (refRelX >= 12 || (axis.isLog && refRelX >= -0.5)) && refRelX <= plotWidth + 0.5;
    if (showRef) {
      refX = plotLeft + Math.max(0, refRelX);
      const refAnchor = refRelX < 24 ? "start" : refRelX > plotWidth - 36 ? "end" : "middle";
      refOverlay.push(
        `  <line x1="${refX.toFixed(1)}" y1="${padTop - 6}" x2="${refX.toFixed(1)}" y2="${axisY}" stroke="${th.refHalo}" stroke-opacity="0.45" stroke-width="3" stroke-dasharray="4 3"/>`,
        `  <line x1="${refX.toFixed(1)}" y1="${padTop - 6}" x2="${refX.toFixed(1)}" y2="${axisY}" stroke="${th.refLine}" stroke-opacity="${th.refLineOpacity}" stroke-width="1.5" stroke-dasharray="4 3"/>`,
        `  <text x="${refX.toFixed(1)}" y="22" text-anchor="${refAnchor}" font-family="${font}" font-size="11.5" font-weight="600" fill="${th.refText}">${esc(spec.refLabel)}</text>`
      );
    }
  }

  const bars = [];
  const rowTexts = [];
  coloredRows.forEach((row, i) => {
    const rowTop = padTop + i * rowPitch;
    const barY = rowTop + (rowPitch - barHeight) / 2;
    const textY = barY + barHeight / 2 + 4.3;
    const barW = Math.max(axis.toX(row.value), 8);
    const valX = plotLeft + barW + 10;
    const valStr = formatRowValue(row, spec.unit);

    const labelEl = `  <text x="${plotLeft - 14}" y="${textY.toFixed(1)}" text-anchor="end" font-family="${font}" font-size="${compact ? "12.5" : "13"}" font-weight="${row.bold ? "600" : "400"}" fill="${row.bold ? th.labelBold : th.label}">${esc(row.label)}</text>`;
    const trackEl = `  <rect x="${plotLeft}" y="${barY.toFixed(1)}" width="${plotWidth}" height="${barHeight}" rx="${compact ? "5" : "6"}" fill="${th.track}"/>`;
    const fillEl = `  <rect x="${plotLeft}" y="${barY.toFixed(1)}" width="${barW.toFixed(1)}" height="${barHeight}" rx="${compact ? "5" : "6"}" fill="url(#grad-${row.color})"/>`;
    const valEl = `  <text x="${valX.toFixed(1)}" y="${textY.toFixed(1)}" text-anchor="start" font-family="${mono}" font-size="${compact ? "12" : "12.5"}" font-weight="${row.bold ? "600" : "500"}" fill="${row.bold ? th.value : th.valueMuted}">${esc(valStr)}</text>`;

    if (refOverlay.length > 0) {
      bars.push(trackEl, fillEl);
      rowTexts.push(labelEl);
      const valW = valStr.length * (compact ? 7.2 : 7.6);
      if (refX !== null && refX >= valX - 4 && refX <= valX + valW + 4) {
        const bgX = valX - 3;
        const bgW = Math.min(plotLeft + plotWidth - bgX, valW + 6);
        rowTexts.push(
          `  <rect x="${bgX.toFixed(1)}" y="${(barY + 2).toFixed(1)}" width="${bgW.toFixed(1)}" height="${barHeight - 4}" rx="3" fill="${th.track}"/>`
        );
      }
      rowTexts.push(valEl);
    } else {
      bars.push(labelEl, trackEl, fillEl, valEl);
    }
  });

  return [
    `<svg xmlns="http://www.w3.org/2000/svg" width="${width}" height="${height}" viewBox="0 0 ${width} ${height}" role="img" aria-label="${esc(spec.ariaLabel)}">`,
    `  <defs>`,
    ...defs,
    `  </defs>`,
    `  <rect x="0.5" y="0.5" width="${width - 1}" height="${height - 1}" rx="12" fill="${th.bg}" stroke="${th.border}"/>`,
    ...gridLines,
    ...headerAndRef,
    ...bars,
    ...refOverlay,
    ...rowTexts,
    `</svg>`,
    "",
  ].join("\n");
}

// ---------------------------------------------------------------------------
// 4. Stamp ?v=<sha8> cache-busting query params on local SVG refs in README.md
// ---------------------------------------------------------------------------
const EXTERNAL_URL = /^(?:[a-z][a-z0-9+.-]*:|\/\/)/i;

function stampSvgReferences(markdown, readmePath, renderedSvgs) {
  const baseDir = dirname(readmePath);
  const hashCache = new Map();

  const sha8For = (absPath) => {
    if (hashCache.has(absPath)) return hashCache.get(absPath);
    let data = renderedSvgs.get(absPath);
    if (data === undefined) {
      if (!existsSync(absPath)) return null;
      data = readFileSync(absPath);
    }
    const sha8 = createHash("sha256").update(data).digest("hex").slice(0, 8);
    hashCache.set(absPath, sha8);
    return sha8;
  };

  const stampUrl = (rawUrl) => {
    if (!rawUrl || EXTERNAL_URL.test(rawUrl)) return rawUrl;
    const hashIdx = rawUrl.indexOf("#");
    const beforeHash = hashIdx >= 0 ? rawUrl.slice(0, hashIdx) : rawUrl;
    const hashPart = hashIdx >= 0 ? rawUrl.slice(hashIdx) : "";
    const queryIdx = beforeHash.indexOf("?");
    const cleanPath = queryIdx >= 0 ? beforeHash.slice(0, queryIdx) : beforeHash;
    const queryPart = queryIdx >= 0 ? beforeHash.slice(queryIdx + 1) : "";
    if (!/\.svg$/i.test(cleanPath)) return rawUrl;
    let decodedPath;
    try {
      decodedPath = decodeURIComponent(cleanPath);
    } catch {
      return rawUrl;
    }
    const absPath = decodedPath.startsWith("/")
      ? join(ROOT, decodedPath.slice(1))
      : resolve(baseDir, decodedPath);
    const sha8 = sha8For(absPath);
    if (!sha8) return rawUrl;
    const params = queryPart ? queryPart.split("&").filter((p) => p && !p.startsWith("v=")) : [];
    params.push(`v=${sha8}`);
    return `${cleanPath}?${params.join("&")}${hashPart}`;
  };

  const stampHtmlAttr = (tag, attrRe, isSrcset) =>
    tag.replace(attrRe, (full, prefix, quote, value) => {
      if (isSrcset) {
        const updated = value
          .split(",")
          .map((entry) =>
            entry.replace(/^(\s*)(\S+)([\s\S]*)$/, (_, lead, url, rest) => `${lead}${stampUrl(url)}${rest}`)
          )
          .join(",");
        return `${prefix}${quote}${updated}${quote}`;
      }
      return `${prefix}${quote}${stampUrl(value)}${quote}`;
    });

  const stampProse = (text) =>
    text
      .replace(/<source\b[^>]*>/gi, (tag) => stampHtmlAttr(tag, /(\bsrcset\s*=\s*)(["'])([^"']+)\2/gi, true))
      .replace(/<img\b[^>]*>/gi, (tag) => stampHtmlAttr(tag, /(\bsrc\s*=\s*)(["'])([^"']+)\2/gi, false))
      .replace(
        /(!\[[^\]]*\]\(\s*)(<)?([^)\s>]+)(>?)((?:\s+(?:"[^"]*"|'[^']*'))?\s*\))/g,
        (full, pre, open, url, close, post) => {
          const next = stampUrl(url);
          return next === url ? full : `${pre}${open || ""}${next}${close || ""}${post}`;
        }
      );

  const codePattern = /(^[ \t]*(`{3,}|~{3,})[^\n]*\n[\s\S]*?^[ \t]*\2[ \t]*(?:\n|$)|(`+)[^\n`]*?\3)/gm;
  let result = "";
  let lastIndex = 0;
  for (const match of markdown.matchAll(codePattern)) {
    result += stampProse(markdown.slice(lastIndex, match.index)) + match[0];
    lastIndex = match.index + match[0].length;
  }
  result += stampProse(markdown.slice(lastIndex));
  return result;
}

// ---------------------------------------------------------------------------
// 5. Run generator
// ---------------------------------------------------------------------------
const md = readFileSync(README_PATH, "utf8");
const tables = parseTables(md);
const specs = buildChartSpecs(tables);
const renderedSvgs = new Map();
const staleSvgs = [];

for (const spec of specs) {
  for (const mode of ["dark", "light"]) {
    const fileName = `${spec.id}-${mode}.svg`;
    const outPath = join(OUT_DIR, fileName);
    const rendered = renderSvg(spec, mode);
    renderedSvgs.set(resolve(outPath), rendered);
    if (checkOnly) {
      const current = existsSync(outPath) ? readFileSync(outPath, "utf8") : "";
      if (current !== rendered) staleSvgs.push(fileName);
    } else {
      const current = existsSync(outPath) ? readFileSync(outPath, "utf8") : null;
      if (current !== rendered) writeFileSync(outPath, rendered);
    }
  }
  if (!checkOnly) {
    const sorted = [...spec.rows].sort((a, b) => a.value - b.value);
    const spread = sorted[sorted.length - 1].value / sorted[0].value;
    const isLog = spread > 40;
    const cap = [spec.caption, isLog ? "log scale" : ""].filter(Boolean).join(" · ");
    const minDisp = formatRowValue(sorted[0], spec.unit);
    const maxDisp = formatRowValue(sorted[sorted.length - 1], spec.unit);
    console.log(
      `${spec.id.padEnd(36)} ${String(sorted.length).padStart(2)} bars  ` +
      `${minDisp.padStart(10)} .. ${maxDisp.padEnd(10)}  ` +
      `(${spread.toFixed(1).padStart(5)}x${isLog ? " LOG" : " lin"})  [${cap}]`
    );
  }
}

const stampedMd = stampSvgReferences(md, README_PATH, renderedSvgs);
if (checkOnly) {
  const readmeDrifted = stampedMd !== md;
  if (staleSvgs.length > 0 || readmeDrifted) {
    if (staleSvgs.length > 0) {
      console.error(`README chart SVG drift detected (${staleSvgs.join(", ")}); run node bin/gen-readme-charts.mjs`);
    }
    if (readmeDrifted) {
      console.error("README.md SVG cache-busting query params (?v=<sha8>) are out of sync; run node bin/gen-readme-charts.mjs");
    }
    process.exit(1);
  }
  console.log(`README charts: ${specs.length * 2} SVGs and README.md cache-busting refs up to date.`);
} else {
  if (stampedMd !== md) writeFileSync(README_PATH, stampedMd);
  console.log(`\nGenerated ${specs.length * 2} SVGs in ${OUT_DIR} and synced README.md cache-busting refs`);
}
