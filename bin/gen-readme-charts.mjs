#!/usr/bin/env node
// Generate dark and light SVG bar charts for altbak.pub/README.md.
// Parses every value directly from README.md (zero hardcoded benchmark numbers).
import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

const ROOT = fileURLToPath(new URL("../", import.meta.url));
const README_PATH = join(ROOT, "README.md");
const OUT_DIR = join(ROOT, "docs/assets/charts");
mkdirSync(OUT_DIR, { recursive: true });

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

const totalRowOf = (table) => {
  const row = [...table.rows].reverse().find((r) => /^Total(\s+Execution\s+Time)?$/i.test(stripHtml(r[0])));
  if (!row) throw new Error(`Total row not found in table: ${table.heading}`);
  return row;
};

const countDataRows = (table) =>
  table.rows.filter((r) => {
    const first = stripHtml(r[0]);
    if (!first || first.startsWith("↳") || /^Total\b/i.test(first)) return false;
    // Count only non-empty benchmark rows (ignore Backlog or pure-separator rows)
    return r.slice(1).some((c) => parseTime(c) !== null);
  }).length;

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
  const appGoT = findTable(tables, "#### ... to Go (instead of JS)");
  const rwPhpT = findTable(tables, "#### From PHP");
  const feT = findTable(tables, "##### Frontend (");
  const b8xT = findTable(tables, "##### Focus on [b8x]");
  const compGoT = findTable(tables, "#### ... to Go");
  const compGgT = findTable(tables, "##### Focus on [gopurs]");
  const compRsT = findTable(tables, "#### ... to Rust");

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

  const totalVal = (table, colIdx, targetUnit) => {
    const row = totalRowOf(table);
    const t = parseTime(row[colIdx]);
    if (!t) throw new Error(`No numeric Total in ${table.heading} col ${colIdx}: ${row[colIdx]}`);
    return targetUnit === "s" ? t.ms / 1000 : t.ms;
  };

  const fromTotals = (table, unit, colDefs) =>
    colDefs.map(([colIdx, label, opts = {}]) => ({
      label,
      value: totalVal(table, colIdx, unit),
      ...opts,
    }));

  const c14 = sum14Ms(cT, 1);
  const js14 = sum14Ms(jsT, 1);
  const arista14 = sum14Ms(jsT, 2);
  const gopurs14 = sum14Ms(goT, 1);
  const googoo14 = sum14Ms(goT, 4);

  const n14 = common14.size;
  const n106 = countDataRows(cT);

  return [
    {
      id: "core-overview",
      ariaLabel: `Core stresstest across all runtimes on ${n14} common tests (lower is better, log scale)`,
      unit: "ms",
      caption: `${n14} common tests`,
      rows: [
        { label: "gopurs (Go)",            value: gopurs14 },
        { label: "C -O3 (ref)",            value: c14 },
        { label: "purust (Rust, WIP)",     value: totalVal(rustT, 1, "ms") },
        { label: "Haskell (GHC -O2)",      value: totalVal(hsT, 1, "ms") },
        { label: "javapurs (Java, WIP)",   value: totalVal(javaT, 1, "ms") },
        { label: "googoo (Go)",            value: googoo14 },
        { label: "OCaml (ocamlopt)",       value: totalVal(mlT, 1, "ms") },
        { label: "sharpurs (F#/C#, WIP)",  value: totalVal(fsT, 1, "ms") },
        { label: "pscm (Scheme)",          value: totalVal(scmT, 1, "ms") },
        { label: "Koka (-O3)",             value: totalVal(kokaT, 1, "ms") },
        { label: "phpurs (PHP, WIP)",      value: totalVal(phpT, 1, "ms") },
        { label: "backend-es (JS)",        value: arista14 },
        { label: "purerl (Erlang)",        value: totalVal(erlT, 1, "ms") },
        { label: "purs (JS)",              value: js14 },
        { label: "pscpp (C++)",            value: totalVal(cppT, 1, "ms") },
      ],
    },
    {
      id: "core-javascript",
      ariaLabel: `JavaScript core benchmarks total across ${n106} tests (lower is better)`,
      unit: "ms",
      caption: `${n106} tests`,
      rows: fromTotals(jsT, "ms", [
        [1, "purs official"],
        [2, "Arista backend-es"],
        [3, "JS FFI (FP)"],
        [4, "JS FFI (imp.)"],
      ]),
    },
    {
      id: "core-go",
      ariaLabel: `Go core benchmarks total across ${n106} tests (lower is better, log scale)`,
      unit: "ms",
      caption: `${n106} tests`,
      rows: fromTotals(goT, "ms", [
        [1, "gopurs"],
        [2, "gopurs --dev"],
        [3, "psgo"],
        [4, "googoo (103/106)"],
        [5, "Go FFI (FP)"],
        [6, "Go FFI (imp.)"],
      ]),
    },
    {
      id: "core-scheme",
      ariaLabel: `Scheme core benchmarks total across ${n14} tests (lower is better)`,
      unit: "ms",
      caption: `${n14} tests`,
      rows: fromTotals(scmT, "ms", [
        [1, "pscm (PureScript)"],
        [2, "Scheme FFI (FP)"],
        [3, "Scheme FFI"],
      ]),
    },
    {
      id: "core-erlang",
      ariaLabel: `Erlang core benchmarks total across ${n14} tests (lower is better)`,
      unit: "ms",
      caption: `${n14} tests`,
      rows: fromTotals(erlT, "ms", [
        [1, "purerl (PureScript)"],
        [2, "Erlang FFI (FP)"],
        [3, "Erlang FFI (imp.)"],
      ]),
    },
    {
      id: "core-php",
      ariaLabel: `PHP core benchmarks total across ${n14} tests (lower is better)`,
      unit: "ms",
      caption: `${n14} tests`,
      rows: fromTotals(phpT, "ms", [
        [1, "phpurs (WIP)"],
        [2, "PHP FFI (FP)"],
        [3, "PHP FFI (imp.)"],
      ]),
    },
    {
      id: "core-rust",
      ariaLabel: `Rust core benchmarks total across ${n14} tests (lower is better, log scale)`,
      unit: "ms",
      caption: `${n14} tests`,
      rows: fromTotals(rustT, "ms", [
        [1, "purust (WIP)"],
        [2, "sharpurs → Fable → Rust"],
        [3, "F# → Fable → Rust"],
        [4, "Rust FFI (FP)"],
        [5, "Rust FFI (imp.)"],
      ]),
    },
    {
      id: "core-fsharp",
      ariaLabel: `F#/C# core benchmarks total across ${n14} tests (lower is better)`,
      unit: "ms",
      caption: `${n14} tests`,
      rows: fromTotals(fsT, "ms", [
        [1, "sharpurs (WIP)"],
        [2, "F#/C# FFI (FP)"],
        [3, "F#/C# FFI"],
      ]),
    },
    {
      id: "core-java",
      ariaLabel: `Java core benchmarks total across ${n14} tests (lower is better)`,
      unit: "ms",
      caption: `${n14} tests`,
      rows: fromTotals(javaT, "ms", [
        [1, "javapurs (WIP)"],
        [2, "Java FFI (FP)"],
        [3, "Java FFI (imp.)"],
      ]),
    },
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
    {
      id: "core-c-ref",
      ariaLabel: `C reference vs full-suite ${n106}-test targets (lower is better)`,
      unit: "ms",
      caption: `${n106} tests · vs refs`,
      highlight: "C -O3 (ref)",
      rows: [
        { label: "gopurs",           value: totalVal(goT, 1, "ms") },
        { label: "C -O3 (ref)",      value: totalVal(cT, 1, "ms") },
        { label: "googoo (103/106)", value: totalVal(goT, 4, "ms") },
        { label: "JS FFI (imp.)",    value: totalVal(jsT, 4, "ms") },
        { label: "backend-es",       value: totalVal(jsT, 2, "ms") },
        { label: "purs JS",          value: totalVal(jsT, 1, "ms") },
      ],
    },
    {
      id: "extended",
      ariaLabel: "Extended benchmarks (I/O, mutability, async) total execution time (lower is better)",
      unit: "ms",
      caption: `${countDataRows(extT)} tests`,
      rows: fromTotals(extT, "ms", [
        [1, "purs JS"],
        [2, "backend-es"],
        [3, "gopurs (Go)"],
        [4, "purust (Rust, WIP)"],
      ]),
    },
    {
      id: "apps-go",
      ariaLabel: "Application benchmarks: PureScript to Go vs JS (lower is better)",
      unit: "s",
      caption: `${countDataRows(appGoT)} apps`,
      rows: fromTotals(appGoT, "s", [
        [1, "purs (JS)"],
        [2, "gopurs (Go)"],
      ]),
    },
    {
      id: "rewrites-php",
      ariaLabel: "Rewrite benchmarks: PureScript Go extension vs PHP (lower is better)",
      unit: "ms",
      caption: `${countDataRows(rwPhpT)} tools`,
      rows: fromTotals(rwPhpT, "ms", [
        [1, "PHP (FrankenPHP)"],
        [2, "gopurs (Go ext)"],
      ]),
    },
    {
      id: "compile-frontend",
      ariaLabel: "Frontend compilation time: iris vs purs TAST vs purs official (lower is better)",
      unit: "s",
      caption: `${countDataRows(feT)} scenarios`,
      rows: fromTotals(feT, "s", [
        [1, "purs official (0.15.15)"],
        [2, "purs TAST (0.15.16)"],
        [3, "iris (Rust)"],
      ]),
    },
    {
      id: "compile-b8x",
      ariaLabel: "b8x end-to-end compilation time: JS vs Go across 2,711 modules (lower is better)",
      unit: "s",
      caption: "2,711 modules",
      rows: fromTotals(b8xT, "s", [
        [1, "purs → JS"],
        [2, "purs + gopurs"],
        [3, "purs + gopurs --dev"],
        [4, "iris + gopurs"],
        [5, "iris + gopurs --dev"],
      ]),
    },
    {
      id: "compile-go",
      ariaLabel: "Go backend cold compilation time across projects (lower is better)",
      unit: "s",
      caption: `${countDataRows(compGoT)} projects`,
      rows: fromTotals(compGoT, "s", [
        [1, "gopurs JS host"],
        [2, "gopurs Go host"],
        [3, "gopurs Go --dev"],
        [4, "gopurs Rust host"],
      ]),
    },
    {
      id: "compile-gopurs-googoo",
      ariaLabel: "Go compilation focus: googoo vs gopurs (lower is better)",
      unit: "s",
      caption: `${countDataRows(compGgT)} scenarios`,
      rows: fromTotals(compGgT, "s", [
        [1, "iris + gopurs"],
        [2, "iris + gopurs --dev"],
        [3, "googoo"],
      ]),
    },
    {
      id: "compile-rust",
      ariaLabel: "Rust backend cold compilation time across projects (lower is better)",
      unit: "s",
      caption: `${countDataRows(compRsT)} projects`,
      rows: fromTotals(compRsT, "s", [
        [1, "purust JS host"],
        [2, "purust Rust host"],
      ]),
    },
  ];
}

// ---------------------------------------------------------------------------
// 3. Automatic axis layout (linear + log) & perceptual color assignment
// ---------------------------------------------------------------------------
const esc = (s) => s.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;").replace(/"/g, "&quot;");

function fmtTick(v) {
  if (v === 0) return "0";
  if (v >= 1000 && v % 1000 === 0) return `${v / 1000}k`;
  if (v < 1) return Number(v.toFixed(2)).toString();
  return String(v);
}

function fitLinearAxis(maxVal, plotWidth, labelReservePx) {
  const minAxisMax = maxVal * (plotWidth / (plotWidth - labelReservePx));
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
  for (let exp = -2; exp <= 6; exp++) {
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
  if (spread <= 1.8) return t <= 0.5 ? "lime" : "yellow";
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

function renderSvg(spec, mode) {
  const th = THEMES[mode];
  const rows = [...spec.rows].sort((a, b) => a.value - b.value);
  const minVal = rows[0].value;
  const maxVal = rows[rows.length - 1].value;
  const isLog = maxVal / minVal > 40;
  const fullCaption = [spec.caption, isLog ? "log scale" : ""].filter(Boolean).join(" · ");

  const width = 860;
  const padTop = 22;
  const padBottom = 38;
  const compact = rows.length >= 10;
  const rowPitch = compact ? 34 : 40;
  const barHeight = compact ? 20 : 24;
  const plotLeft = 200;
  const plotWidth = 632;
  const rowsHeight = rows.length * rowPitch;
  const height = padTop + rowsHeight + padBottom;
  const axisY = padTop + rowsHeight + 4;

  const maxValStr = `${maxVal.toFixed(2)} ${spec.unit}`;
  const labelReservePx = maxValStr.length * 7.8 + 28;
  const axis = isLog
    ? fitLogAxis(minVal, maxVal, plotWidth, labelReservePx)
    : fitLinearAxis(maxVal, plotWidth, labelReservePx);

  const coloredRows = rows.map((r, i) => ({
    ...r,
    color: assignColor(r.value, minVal, maxVal, isLog),
    bold: spec.highlight ? r.label === spec.highlight : i === 0,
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

  const gridLines = [];
  for (let idx = 0; idx < axis.ticks.length; idx++) {
    const tick = axis.ticks[idx];
    const isFirst = idx === 0;
    const isLast = idx === axis.ticks.length - 1;
    const x = plotLeft + axis.toX(tick);
    const anchor = isLast ? "end" : "middle";
    const tickLabel = `${fmtTick(tick)}${isLast ? " " + spec.unit : ""}`;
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

  const bars = [];
  coloredRows.forEach((row, i) => {
    const rowTop = padTop + i * rowPitch;
    const barY = rowTop + (rowPitch - barHeight) / 2;
    const textY = barY + barHeight / 2 + 4.3;
    const barW = Math.max(axis.toX(row.value), 8);
    const valX = plotLeft + barW + 10;
    const valStr = `${row.value.toFixed(2)} ${spec.unit}`;

    bars.push(
      `  <text x="${plotLeft - 14}" y="${textY.toFixed(1)}" text-anchor="end" font-family="${font}" font-size="${compact ? "12.5" : "13"}" font-weight="${row.bold ? "600" : "400"}" fill="${row.bold ? th.labelBold : th.label}">${esc(row.label)}</text>`,
      `  <rect x="${plotLeft}" y="${barY.toFixed(1)}" width="${plotWidth}" height="${barHeight}" rx="${compact ? "5" : "6"}" fill="${th.track}"/>`,
      `  <rect x="${plotLeft}" y="${barY.toFixed(1)}" width="${barW.toFixed(1)}" height="${barHeight}" rx="${compact ? "5" : "6"}" fill="url(#grad-${row.color})"/>`,
      `  <text x="${valX.toFixed(1)}" y="${textY.toFixed(1)}" text-anchor="start" font-family="${mono}" font-size="${compact ? "12" : "12.5"}" font-weight="${row.bold ? "600" : "500"}" fill="${row.bold ? th.value : th.valueMuted}">${esc(valStr)}</text>`
    );
  });

  return [
    `<svg xmlns="http://www.w3.org/2000/svg" width="${width}" height="${height}" viewBox="0 0 ${width} ${height}" role="img" aria-label="${esc(spec.ariaLabel)}">`,
    `  <defs>`,
    ...defs,
    `  </defs>`,
    `  <rect x="0.5" y="0.5" width="${width - 1}" height="${height - 1}" rx="12" fill="${th.bg}" stroke="${th.border}"/>`,
    ...gridLines,
    ...bars,
    `</svg>`,
    "",
  ].join("\n");
}

// ---------------------------------------------------------------------------
// 4. Run generator
// ---------------------------------------------------------------------------
const md = readFileSync(README_PATH, "utf8");
const tables = parseTables(md);
const specs = buildChartSpecs(tables);

for (const spec of specs) {
  for (const mode of ["dark", "light"]) {
    writeFileSync(join(OUT_DIR, `${spec.id}-${mode}.svg`), renderSvg(spec, mode));
  }
  const sorted = [...spec.rows].sort((a, b) => a.value - b.value);
  const spread = sorted[sorted.length - 1].value / sorted[0].value;
  const isLog = spread > 40;
  const cap = [spec.caption, isLog ? "log scale" : ""].filter(Boolean).join(" · ");
  console.log(
    `${spec.id.padEnd(22)} ${String(sorted.length).padStart(2)} bars  ` +
    `${sorted[0].value.toFixed(2).padStart(7)}..${sorted[sorted.length - 1].value.toFixed(2).padStart(8)} ${spec.unit.padEnd(2)}  ` +
    `(${spread.toFixed(1).padStart(5)}x${isLog ? " LOG" : " lin"})  [${cap}]`
  );
}
console.log(`\nGenerated ${specs.length * 2} SVGs in ${OUT_DIR}`);
