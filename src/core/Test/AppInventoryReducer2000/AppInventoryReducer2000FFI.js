// FP-style native JS implementation (persistent AVL ordered map); preparation is outside the timed action.

const ht = (t) => (t === null ? 0 : t.h);
const sz = (t) => (t === null ? 0 : t.sz);

const mk = (k, v, l, r) => {
  const hl = ht(l);
  const hr = ht(r);
  return {
    k,
    v,
    l,
    r,
    h: 1 + (hl > hr ? hl : hr),
    sz: 1 + sz(l) + sz(r),
  };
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

const mapTree = (t, fn) => {
  if (t === null) return null;
  return {
    k: t.k,
    v: fn(t.v),
    l: mapTree(t.l, fn),
    r: mapTree(t.r, fn),
    h: t.h,
    sz: t.sz,
  };
};

const foldStockHash = (t, acc) => {
  if (t === null) return acc;
  const a1 = foldStockHash(t.l, acc);
  const it = t.v;
  const a2 = (a1 * 7 + it.qty * 3 + it.reserved + it.priceCents + it.bin) % 1000003;
  return foldStockHash(t.r, a2);
};

const reduce = (st, act) => {
  const tag = act.tag;
  if (tag === 0) {
    const item = {
      sku: act.sku,
      name: act.name,
      qty: 10,
      reserved: 0,
      priceCents: act.priceCents,
      bin: act.bin,
      category: act.category,
    };
    return {
      items: ins(st.items, act.sku, item),
      revenue: st.revenue,
      audits: st.audits,
    };
  }
  if (tag === 1) {
    const it = lookup(st.items, act.sku);
    if (it === null) return st;
    return {
      items: ins(st.items, act.sku, { ...it, qty: it.qty + act.delta }),
      revenue: st.revenue,
      audits: st.audits,
    };
  }
  if (tag === 2) {
    const it = lookup(st.items, act.sku);
    if (it === null) return st;
    const avail = it.qty - it.reserved;
    const sold = avail < act.delta ? avail : act.delta;
    if (sold <= 0) return st;
    return {
      items: ins(st.items, act.sku, { ...it, qty: it.qty - sold }),
      revenue: (st.revenue + sold * it.priceCents) % 1000003,
      audits: st.audits,
    };
  }
  if (tag === 3) {
    const it = lookup(st.items, act.sku);
    if (it === null) return st;
    const avail = it.qty - it.reserved;
    const takeAmt = avail < act.delta ? avail : act.delta;
    return {
      items: ins(st.items, act.sku, { ...it, reserved: it.reserved + takeAmt }),
      revenue: st.revenue,
      audits: st.audits,
    };
  }
  if (tag === 4) {
    const it = lookup(st.items, act.sku);
    if (it === null) return st;
    const rel = it.reserved < act.delta ? it.reserved : act.delta;
    return {
      items: ins(st.items, act.sku, { ...it, reserved: it.reserved - rel }),
      revenue: st.revenue,
      audits: st.audits,
    };
  }
  if (tag === 5) {
    const it = lookup(st.items, act.sku);
    if (it === null) return st;
    return {
      items: ins(st.items, act.sku, { ...it, priceCents: act.newPrice }),
      revenue: st.revenue,
      audits: st.audits,
    };
  }
  if (tag === 6) {
    const it = lookup(st.items, act.sku);
    if (it === null) return st;
    return {
      items: ins(st.items, act.sku, { ...it, bin: act.newBin }),
      revenue: st.revenue,
      audits: st.audits,
    };
  }
  if (tag === 7) {
    const it = lookup(st.items, act.sku);
    if (it === null) return st;
    return {
      items: ins(st.items, act.sku, { ...it, name: act.newName }),
      revenue: st.revenue,
      audits: st.audits,
    };
  }
  if (tag === 8) {
    const cat = act.category;
    const mult = 100 - act.pct;
    const newItems = mapTree(st.items, (it) => {
      if (it.category !== cat) return it;
      let np = Math.trunc((it.priceCents * mult) / 100);
      if (np < 10) np = 10;
      return { ...it, priceCents: np };
    });
    return {
      items: newItems,
      revenue: st.revenue,
      audits: st.audits,
    };
  }
  return {
    items: st.items,
    revenue: st.revenue,
    audits: (st.audits + act.tagVal + sz(st.items)) % 1000003,
  };
};

export const makeAction = (size) => () => {
  const acts = Array.from({ length: size }, (_, i) => {
    if (i < 64) {
      return {
        tag: 0,
        sku: i,
        name: 'sku_' + i,
        priceCents: 100 + ((i * 37) % 900),
        category: i % 6,
        bin: i % 16,
      };
    }
    const sku = (i * 23 + 7) % 64;
    const m = i % 10;
    if (m === 0) return { tag: 1, sku, delta: 1 + (i % 12) };
    if (m === 1) return { tag: 2, sku, delta: 1 + (i % 7) };
    if (m === 2) return { tag: 3, sku, delta: 1 + (i % 5) };
    if (m === 3) return { tag: 4, sku, delta: 1 + (i % 4) };
    if (m === 4) return { tag: 5, sku, newPrice: 120 + ((i * 19) % 800) };
    if (m === 5) return { tag: 6, sku, newBin: (i * 5) % 16 };
    if (m === 6) return { tag: 7, sku, newName: 'rn_' + (i % 31) };
    if (m === 7) return { tag: 2, sku, delta: 2 };
    if (m === 8) {
      if (i % 40 === 8) return { tag: 8, category: i % 6, pct: 5 };
      return { tag: 1, sku, delta: 3 };
    }
    return { tag: 9, tagVal: i % 97 };
  });

  return (count) => {
    const slice = count === acts.length ? acts : acts.slice(0, count);
    const final = slice.reduce(reduce, { items: null, revenue: 0, audits: 0 });
    const stockHash = foldStockHash(final.items, 0);
    return (final.revenue + final.audits * 13 + stockHash) % 1000003;
  };
};
