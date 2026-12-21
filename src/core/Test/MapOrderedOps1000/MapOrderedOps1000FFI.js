// FP-style native implementation (persistent AVL ordered map); preparation is outside the timed action.
const mkKey = i => (i * 7919 + 104729) % 100003;
const ht = t => t ? t.h : 0;
const mk = (k, v, l, r) => ({ k, v, l, r, h: 1 + Math.max(ht(l), ht(r)) });
const rotR = n => { const l = n.l; return mk(l.k, l.v, l.l, mk(n.k, n.v, l.r, n.r)); };
const rotL = n => { const r = n.r; return mk(r.k, r.v, mk(n.k, n.v, n.l, r.l), r.r); };
const bal = (k, v, l, r) => {
  const d = ht(l) - ht(r);
  if (d > 1) {
    if (ht(l.l) >= ht(l.r)) return rotR(mk(k, v, l, r));
    return rotR(mk(k, v, rotL(l), r));
  }
  if (d < -1) {
    if (ht(r.r) >= ht(r.l)) return rotL(mk(k, v, l, r));
    return rotL(mk(k, v, l, rotR(r)));
  }
  return mk(k, v, l, r);
};
const ins = (t, k, v) => {
  if (!t) return mk(k, v, null, null);
  if (k < t.k) return bal(t.k, t.v, ins(t.l, k, v), t.r);
  if (k > t.k) return bal(t.k, t.v, t.l, ins(t.r, k, v));
  return mk(k, v, t.l, t.r);
};
const lookup = (t, k) => {
  let c = t;
  while (c) {
    if (k < c.k) c = c.l;
    else if (k > c.k) c = c.r;
    else return c.v;
  }
  return 0;
};
const popMin = t => {
  if (!t.l) return [t.k, t.v, t.r];
  const [mk0, mv0, nl] = popMin(t.l);
  return [mk0, mv0, bal(t.k, t.v, nl, t.r)];
};
const del = (t, k) => {
  if (!t) return null;
  if (k < t.k) return bal(t.k, t.v, del(t.l, k), t.r);
  if (k > t.k) return bal(t.k, t.v, t.l, del(t.r, k));
  if (!t.l) return t.r;
  if (!t.r) return t.l;
  const [mk0, mv0, nr] = popMin(t.r);
  return bal(mk0, mv0, t.l, nr);
};
const sumSize = t => {
  if (!t) return [0, 0];
  const [ls, lc] = sumSize(t.l);
  const [rs, rc] = sumSize(t.r);
  return [ls + t.v + rs, lc + 1 + rc];
};
export const makeAction = size => () => {
  const pairs = Array.from({ length: size }, (_, i) => [mkKey(i), i + 1]);
  const queries = Array.from({ length: size }, (_, i) => i % 2 === 0 ? mkKey(i) : mkKey(i + size));
  const deletes = Array.from({ length: size >> 2 }, (_, i) => mkKey(i * 4));
  return _count => {
    const m0 = pairs.reduce((m, [k, v]) => ins(m, k, v), null);
    const lsum = queries.reduce((acc, k) => acc + lookup(m0, k), 0);
    const m1 = deletes.reduce((m, k) => del(m, k), m0);
    const [rsum, sz] = sumSize(m1);
    return lsum + rsum + sz;
  };
};
