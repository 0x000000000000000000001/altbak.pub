// FP-style native JS implementation (persistent AVL memo map); preparation is outside the timed action.

const ht = (t) => (t === null ? 0 : t.h);

const mk = (k, v, l, r) => {
  const hl = ht(l);
  const hr = ht(r);
  return { k, v, l, r, h: 1 + (hl > hr ? hl : hr) };
};

const rotR = (n) => {
  const l = n.l;
  return mk(l.k, l.v, l.l, mk(n.k, n.v, l.r, n.r));
};

const rotL = (n) => {
  const r = n.r;
  return mk(r.k, r.v, mk(n.k, n.v, n.l, r.l), r.r);
};

const bal = (k, v, l, r) => {
  const d = ht(l) - ht(r);
  if (d > 1) {
    if (ht(l.l) >= ht(l.r)) {
      return rotR(mk(k, v, l, r));
    }
    return rotR(mk(k, v, rotL(l), r));
  }
  if (d < -1) {
    if (ht(r.r) >= ht(r.l)) {
      return rotL(mk(k, v, l, r));
    }
    return rotL(mk(k, v, l, rotR(r)));
  }
  return mk(k, v, l, r);
};

const ins = (t, k, v) => {
  if (t === null) return mk(k, v, null, null);
  if (k < t.k) return bal(t.k, t.v, ins(t.l, k, v), t.r);
  if (k > t.k) return bal(t.k, t.v, t.l, ins(t.r, k, v));
  return mk(k, v, t.l, t.r);
};

const lookup = (t, k) => {
  let c = t;
  while (c !== null) {
    if (k < c.k) c = c.l;
    else if (k > c.k) c = c.r;
    else return c.v;
  }
  return null;
};

const mod = (a, b) => {
  const r = a % b;
  return r < 0 ? r + b : r;
};

const evalCell = (sheet, idx, memo) => {
  const cached = lookup(memo, idx);
  if (cached !== null) return [cached, memo];
  if (idx < 0 || idx >= sheet.length) return [0, memo];
  const [v, memo1] = evalFormula(sheet, sheet[idx], memo);
  return [v, ins(memo1, idx, v)];
};

const evalFormula = (sheet, f, memo) => {
  const tag = f.tag;
  if (tag === 0) return [f.v, memo];
  if (tag === 1) return evalCell(sheet, f.idx, memo);
  if (tag === 2) {
    const [va, m1] = evalFormula(sheet, f.a, memo);
    const [vb, m2] = evalFormula(sheet, f.b, m1);
    return [mod(va + vb, 1000003), m2];
  }
  if (tag === 3) {
    const [va, m1] = evalFormula(sheet, f.a, memo);
    const [vb, m2] = evalFormula(sheet, f.b, m1);
    return [mod(va * vb, 1000003), m2];
  }
  if (tag === 4) {
    let acc = 0;
    let m = memo;
    for (let i = f.lo; i <= f.hi; i++) {
      const [v, m1] = evalCell(sheet, i, m);
      m = m1;
      acc = mod(acc + v, 1000003);
    }
    return [acc, m];
  }
  const [vc, m1] = evalFormula(sheet, f.c, memo);
  if (mod(vc, 2) === 0) {
    return evalFormula(sheet, f.t, m1);
  }
  return evalFormula(sheet, f.e, m1);
};

export const makeAction = (size) => () => {
  const sheet = Array.from({ length: size }, (_, i) => {
    if (i < 20) {
      return { tag: 0, v: 3 + ((i * 11 + 5) % 47) };
    }
    const m = i % 5;
    if (m === 0) {
      return {
        tag: 2,
        a: { tag: 1, idx: i - 1 },
        b: {
          tag: 3,
          a: { tag: 1, idx: i - 7 },
          b: { tag: 0, v: 3 },
        },
      };
    }
    if (m === 1) {
      return { tag: 4, lo: i > 8 ? i - 8 : 0, hi: i - 1 };
    }
    if (m === 2) {
      return {
        tag: 5,
        c: { tag: 1, idx: i - 3 },
        t: {
          tag: 2,
          a: { tag: 1, idx: i - 2 },
          b: { tag: 0, v: 11 },
        },
        e: {
          tag: 3,
          a: { tag: 1, idx: i - 5 },
          b: { tag: 0, v: 2 },
        },
      };
    }
    if (m === 3) {
      return {
        tag: 3,
        a: { tag: 1, idx: (i * 3) % i },
        b: {
          tag: 2,
          a: { tag: 1, idx: i - 1 },
          b: { tag: 0, v: 1 },
        },
      };
    }
    return {
      tag: 2,
      a: { tag: 4, lo: i > 5 ? i - 5 : 0, hi: i - 1 },
      b: { tag: 1, idx: i - 9 },
    };
  });

  return (count) => {
    const slice = count === sheet.length ? sheet : sheet.slice(0, count);
    const n = slice.length;
    let memo = null;
    let acc = 0;
    for (let i = 0; i < n; i++) {
      const [v, m1] = evalCell(slice, i, memo);
      memo = m1;
      acc = mod(acc * 7 + v, 1000003);
    }
    return acc;
  };
};
