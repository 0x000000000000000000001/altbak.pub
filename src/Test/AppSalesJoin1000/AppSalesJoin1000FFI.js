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

const pIns = (t, k, v) => {
  if (t === null) return mk(k, v, null, null);
  if (k < t.k) return bal(t.k, t.v, pIns(t.l, k, v), t.r);
  if (k > t.k) return bal(t.k, t.v, t.l, pIns(t.r, k, v));
  return mk(k, v, t.l, t.r);
};

const pLookup = (t, k) => {
  let c = t;
  while (c !== null) {
    if (k < c.k) c = c.l;
    else if (k > c.k) c = c.r;
    else return c.v;
  }
  return null;
};

const cmpKey = (a, b) => {
  if (a[0] !== b[0]) return a[0] < b[0] ? -1 : 1;
  if (a[1] !== b[1]) return a[1] < b[1] ? -1 : 1;
  return 0;
};

const gIns = (t, k, v) => {
  if (t === null) return mk(k, v, null, null);
  const c = cmpKey(k, t.k);
  if (c < 0) return bal(t.k, t.v, gIns(t.l, k, v), t.r);
  if (c > 0) return bal(t.k, t.v, t.l, gIns(t.r, k, v));
  return mk(k, v, t.l, t.r);
};

const gLookup = (t, k) => {
  let c = t;
  while (c !== null) {
    const cmp = cmpKey(k, c.k);
    if (cmp < 0) c = c.l;
    else if (cmp > 0) c = c.r;
    else return c.v;
  }
  return null;
};

const gValuesGo = (t, dst) => {
  if (t === null) return;
  gValuesGo(t.l, dst);
  dst.push(t.v);
  gValuesGo(t.r, dst);
};

export const makeAction = (size) => () => {
  const prods = Array.from({ length: 100 }, (_, i) => {
    const cost = 20 + ((i * 19 + 5) % 180);
    return {
      prodId: i,
      cat: i % 10,
      unitPrice: cost + 10 + ((i * 13) % 90),
      cost,
    };
  });
  const sales = Array.from({ length: size }, (_, i) => ({
    prodId: (i * 37 + 11) % 120,
    region: (i * 7 + 3) % 8,
    qty: 1 + ((i * 5) % 12),
  }));

  return (count) => {
    const prodMap = prods.reduce((m, p) => pIns(m, p.prodId, p), null);
    const slice = count === sales.length ? sales : sales.slice(0, count);
    const grouped = slice.reduce((m, s) => {
      const p = pLookup(prodMap, s.prodId);
      if (p === null) return m;
      const key = [s.region, p.cat];
      const rev = s.qty * p.unitPrice;
      const prof = s.qty * (p.unitPrice - p.cost);
      const g = gLookup(m, key);
      if (g === null) {
        return gIns(m, key, { revenue: rev, profit: prof, units: s.qty });
      }
      return gIns(m, key, {
        revenue: g.revenue + rev,
        profit: g.profit + prof,
        units: g.units + s.qty,
      });
    }, null);

    const sorted = [];
    gValuesGo(grouped, sorted);
    sorted.sort((a, b) => b.profit - a.profit);
    return sorted.reduce(
      (acc, g) => (acc * 31 + g.revenue + g.profit * 3 + g.units) % 1000003,
      0,
    );
  };
};
