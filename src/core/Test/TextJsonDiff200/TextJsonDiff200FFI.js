// FP-style native JS implementation (persistent AVL ordered maps); preparation is outside the timed action.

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

const toListGo = (t, dst) => {
  if (t === null) return;
  toListGo(t.l, dst);
  dst.push([t.k, t.v]);
  toListGo(t.r, dst);
};

const toList = (t) => {
  const dst = [];
  toListGo(t, dst);
  return dst;
};

const eqJVal = (a, b) => {
  if (a.tag !== b.tag) return false;
  const tag = a.tag;
  if (tag === 0) return true;
  if (tag === 1) return a.b === b.b;
  if (tag === 2) return a.n === b.n;
  if (tag === 3) return a.s === b.s;
  if (tag === 4) {
    const na = a.xs.length;
    if (na !== b.xs.length) return false;
    for (let i = 0; i < na; i++) {
      if (!eqJVal(a.xs[i], b.xs[i])) return false;
    }
    return true;
  }
  const sa = toList(a.m);
  const sb = toList(b.m);
  const na = sa.length;
  if (na !== sb.length) return false;
  for (let i = 0; i < na; i++) {
    if (sa[i][0] !== sb[i][0] || !eqJVal(sa[i][1], sb[i][1])) return false;
  }
  return true;
};

const diffObj = (a, b) => {
  const onA = toList(a).reduce((acc, [k, va]) => {
    const vb = lookup(b, k);
    if (vb === null) {
      return acc.concat([{ tag: 1, k }]);
    }
    if (eqJVal(va, vb)) {
      return acc;
    }
    if (va.tag === 5 && vb.tag === 5) {
      const sub = diffObj(va.m, vb.m);
      return sub.length > 0 ? acc.concat([{ tag: 3, k, ps: sub }]) : acc;
    }
    return acc.concat([{ tag: 2, k, v: vb }]);
  }, []);
  return toList(b).reduce(
    (acc, [k, vb]) => (lookup(a, k) === null ? acc.concat([{ tag: 0, k, v: vb }]) : acc),
    onA,
  );
};

const scorePatch = (p) => {
  const tag = p.tag;
  if (tag === 0) return 3;
  if (tag === 1) return 5;
  if (tag === 2) {
    const v = p.v;
    if (v.tag === 2) return 7 + (((v.n % 19) + 19) % 19);
    if (v.tag === 1) return v.b ? 11 : 13;
    return 17;
  }
  return p.ps.reduce((a, sp) => (a * 3 + scorePatch(sp)) % 1000003, 1);
};

const mkNode = (variant, i) => {
  const ver = variant === 1 && i % 4 === 0 ? 2 : 1;
  const tag = variant === 1 && i % 6 === 0 ? 'new' : 'old';
  let meta = null;
  meta = ins(meta, 'ver', { tag: 2, n: ver });
  meta = ins(meta, 'tag', { tag: 3, s: tag });

  const scoreAdd = i % 5 === 0 ? 7 : 0;
  const flagAdd = i % 9 === 0 ? 1 : 0;
  let base = null;
  base = ins(base, 'id', { tag: 2, n: i });
  base = ins(base, 'score', { tag: 2, n: (i * 13 + variant * scoreAdd) % 500 });
  base = ins(base, 'flag', { tag: 1, b: (i + variant * flagAdd) % 2 === 0 });
  base = ins(base, 'meta', { tag: 5, m: meta });
  if (variant === 0 && i % 11 === 0) {
    return ins(base, 'legacy', { tag: 0 });
  }
  if (variant === 1 && i % 13 === 0) {
    return ins(base, 'extra', { tag: 2, n: i + 1 });
  }
  return base;
};

export const makeAction = (size) => () => {
  const lefts = Array.from({ length: size }, (_, i) => mkNode(0, i));
  const rights = Array.from({ length: size }, (_, i) => mkNode(1, i));

  return (count) => {
    let total = 0;
    for (let i = 0; i < count; i++) {
      const ps = diffObj(lefts[i], rights[i]);
      for (let j = 0; j < ps.length; j++) {
        total = (total * 7 + scorePatch(ps[j])) % 1000003;
      }
    }
    return total;
  };
};
