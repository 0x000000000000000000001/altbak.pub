// FP-style native implementation; preparation is outside the timed action.
const build = (n, seed) => {
  if (n <= 1) return seed % 3 === 0 ? { t: 1, v: seed % 31 } : { t: 0, v: seed % 7 };
  if (n === 2) return { t: 2, a: build(1, (seed + 1) % 100003) };
  switch (seed % 4) {
    case 0: { const l = (n - 1) >> 1; return { t: 3, a: build(l, (seed * 3 + 1) % 100003), b: build(n - 1 - l, (seed * 5 + 2) % 100003) }; }
    case 1: { const l = (n - 1) >> 1; return { t: 4, a: build(l, (seed * 7 + 3) % 100003), b: build(n - 1 - l, (seed * 11 + 4) % 100003) }; }
    case 2: return { t: 2, a: build(n - 1, (seed + 13) % 100003) };
    default: {
      const a = Math.floor((n - 1) / 3), b = (n - 1 - a) >> 1;
      return { t: 5, a: build(a, (seed + 1) % 100003), b: build(b, (seed + 2) % 100003), c: build(n - 1 - a - b, (seed + 3) % 100003) };
    }
  }
};
const rewrite = e => {
  switch (e.t) {
    case 0: return { t: 0, v: e.v };
    case 1: return { t: 1, v: e.v + 1 };
    case 2: {
      const r = rewrite(e.a);
      if (r.t === 2) return r.a;
      if (r.t === 0) return { t: 0, v: (10007 - r.v) % 10007 };
      return { t: 2, a: r };
    }
    case 3: {
      const l = rewrite(e.a), r = rewrite(e.b);
      if (l.t === 0 && r.t === 0) return { t: 0, v: (l.v + r.v) % 10007 };
      if (r.t === 0 && r.v === 0) return l;
      if (l.t === 0 && l.v === 0) return r;
      return { t: 3, a: l, b: r };
    }
    case 4: {
      const l = rewrite(e.a), r = rewrite(e.b);
      if (l.t === 0 && r.t === 0) return { t: 0, v: (l.v * r.v) % 10007 };
      if ((r.t === 0 && r.v === 0) || (l.t === 0 && l.v === 0)) return { t: 0, v: 0 };
      if (r.t === 0 && r.v === 1) return l;
      if (l.t === 0 && l.v === 1) return r;
      return { t: 4, a: l, b: r };
    }
    default: {
      const c = rewrite(e.a);
      if (c.t === 0) return c.v === 0 ? rewrite(e.c) : rewrite(e.b);
      return { t: 5, a: c, b: rewrite(e.b), c: rewrite(e.c) };
    }
  }
};
const hash = e => {
  switch (e.t) {
    case 0: return (e.v * 3 + 1) % 1000003;
    case 1: return (e.v * 5 + 2) % 1000003;
    case 2: return (hash(e.a) * 7 + 3) % 1000003;
    case 3: return (hash(e.a) * 11 + hash(e.b) * 13 + 5) % 1000003;
    case 4: return (hash(e.a) * 17 + hash(e.b) * 19 + 7) % 1000003;
    default: return (hash(e.a) * 23 + hash(e.b) * 29 + hash(e.c) * 31 + 11) % 1000003;
  }
};
export const makeAction = size => () => {
  const ast = build(size, 17);
  return _count => hash(rewrite(ast));
};
