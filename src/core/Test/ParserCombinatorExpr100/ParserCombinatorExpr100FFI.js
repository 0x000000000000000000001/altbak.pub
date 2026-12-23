// FP-style native implementation; preparation is outside the timed action.
const evalExpr = e => e.tag === 0 ? e.v : e.tag === 1 ? evalExpr(e.l) + evalExpr(e.r) : e.tag === 2 ? evalExpr(e.l) - evalExpr(e.r) : evalExpr(e.l) * evalExpr(e.r);
const parseNat = (s, i) => {
  let j = i, v = 0;
  while (j < s.length) {
    const c = s.charCodeAt(j) - 48;
    if (c < 0 || c > 9) break;
    v = v * 10 + c;
    j++;
  }
  return j > i ? { ok: true, i: j, v } : { ok: false, i };
};
const parseAtom = (s, i) => {
  if (i < s.length && s.charCodeAt(i) === 40) {
    const r = parseExpr(s, i + 1);
    if (r.ok && r.i < s.length && s.charCodeAt(r.i) === 41) return { ok: true, i: r.i + 1, v: r.v };
    return { ok: false, i };
  }
  const n = parseNat(s, i);
  return n.ok ? { ok: true, i: n.i, v: { tag: 0, v: n.v } } : { ok: false, i };
};
const parseTerm = (s, i) => {
  let r = parseAtom(s, i);
  if (!r.ok) return r;
  while (r.i < s.length && s.charCodeAt(r.i) === 42) {
    const rhs = parseAtom(s, r.i + 1);
    if (!rhs.ok) break;
    r = { ok: true, i: rhs.i, v: { tag: 3, l: r.v, r: rhs.v } };
  }
  return r;
};
const parseExpr = (s, i) => {
  let r = parseTerm(s, i);
  if (!r.ok) return r;
  while (r.i < s.length) {
    const ch = s.charCodeAt(r.i);
    if (ch !== 43 && ch !== 45) break;
    const rhs = parseTerm(s, r.i + 1);
    if (!rhs.ok) break;
    r = { ok: true, i: rhs.i, v: { tag: ch === 43 ? 1 : 2, l: r.v, r: rhs.v } };
  }
  return r;
};
export const makeAction = size => () => {
  const exprs = Array.from({ length: size }, (_, i) => {
    const a = (i * 7 + 3) % 40 + 1, b = (i * 11 + 5) % 30 + 1, c = (i * 13 + 2) % 15 + 1, d = (i * 5 + 1) % 12 + 1;
    return `(${a}+${b})*${c}-(${d}*${c + 1}+${a})+(${b}+${d})*3`;
  });
  return _count => exprs.reduce((acc, s) => {
    const r = parseExpr(s, 0);
    return r.ok ? (((acc + evalExpr(r.v) + 1000003) % 1000003) + 1000003) % 1000003 : acc - 1;
  }, 0);
};
