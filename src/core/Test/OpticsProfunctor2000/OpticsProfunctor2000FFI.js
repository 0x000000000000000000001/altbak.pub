// FP-style native JS implementation (composed lenses, affines, traversals); preparation is outside the timed action.

const mkItem = (i) => {
  const m = i % 3;
  const disc =
    m === 0
      ? { tag: 2, val: 10 + i }
      : m === 1
        ? { tag: 3, val: 5 + i }
        : { tag: 0, val: 0 };
  return {
    sku: 100 + i,
    qty: (i % 5) + 1,
    price: {
      base: 50 + i * 17,
      tax: (i * 7 + 3) % 41,
      discount: disc,
    },
  };
};

const composeLens = (outer, inner) => ({
  get: (s) => inner.get(outer.get(s)),
  set: (s, a) => outer.set(s, inner.set(outer.get(s), a)),
});

const overLens = (l, f, s) => l.set(s, f(l.get(s)));

const metaLens = {
  get: (o) => o.meta,
  set: (o, m) => ({ ...o, meta: m }),
};

const priorityLens = {
  get: (m) => m.priority,
  set: (m, v) => ({ region: m.region, priority: v }),
};

const regionLens = {
  get: (m) => m.region,
  set: (m, v) => ({ region: v, priority: m.priority }),
};

const orderPriority = composeLens(metaLens, priorityLens);
const orderRegion = composeLens(metaLens, regionLens);

const primaryBase = {
  preview: (o) => (o.hasPrimary ? o.primary.price.base : null),
  over: (o, f) => {
    if (!o.hasPrimary) return o;
    const p = o.primary.price;
    const nextPrice = { base: f(p.base), tax: p.tax, discount: p.discount };
    const nextPrimary = { sku: o.primary.sku, qty: o.primary.qty, price: nextPrice };
    return { ...o, primary: nextPrimary };
  },
};

const primaryFlat = {
  preview: (o) =>
    o.hasPrimary && o.primary.price.discount.tag === 2 ? o.primary.price.discount.val : null,
  over: (o, f) => {
    if (!o.hasPrimary || o.primary.price.discount.tag !== 2) return o;
    const p = o.primary.price;
    const nextDisc = { tag: 2, val: f(p.discount.val) };
    const nextPrice = { base: p.base, tax: p.tax, discount: nextDisc };
    const nextPrimary = { sku: o.primary.sku, qty: o.primary.qty, price: nextPrice };
    return { ...o, primary: nextPrimary };
  },
};

const allItemBases = {
  over: (o, f) => ({
    ...o,
    items: o.items.map((it) => ({
      sku: it.sku,
      qty: it.qty,
      price: { base: f(it.price.base), tax: it.price.tax, discount: it.price.discount },
    })),
  }),
  foldSum: (o) => o.items.reduce((sum, it) => sum + it.price.base, 0),
};

const allItemTaxes = {
  traverseOk: (o, f) => {
    const nextItems = [];
    for (let i = 0; i < o.items.length; i++) {
      const it = o.items[i];
      const p = it.price;
      const v = f(p.tax);
      if (v === null) return null;
      nextItems.push({
        sku: it.sku,
        qty: it.qty,
        price: { base: p.base, tax: v, discount: p.discount },
      });
    }
    return { ...o, items: nextItems };
  },
};

const allItemQtys = {
  foldSum: (o) => o.items.reduce((sum, it) => sum + it.qty, 0),
};

export const makeAction = (_size) => () => {
  const items0 = Array.from({ length: 6 }, (_, i) => mkItem(i + 1));
  const ord0 = {
    id: 42,
    meta: { region: 7, priority: 3 },
    hasPrimary: true,
    primary: mkItem(0),
    items: items0,
  };

  return (n) => {
    let ord = ord0;
    let acc = 0;
    for (let i = 0; i < n; i++) {
      const idx = i;
      const o1 = overLens(orderPriority, (p) => (p + idx * 3 + 1) % 1009, ord);
      const o2 = orderRegion.set(o1, (orderPriority.get(o1) + idx) % 97);
      const reg = orderRegion.get(o2);
      const o3 = primaryBase.over(o2, (b) => (b + reg + 7) % 1000003);
      const o4 = primaryFlat.over(o3, (d) => (d + 5) % 251);
      const flatVal = primaryFlat.preview(o4) ?? 0;
      const o5 = allItemBases.over(o4, (b) => (b + flatVal + 1) % 1000003);
      const updated = allItemTaxes.traverseOk(o5, (t) => {
        if (idx % 16 === 15 && t % 5 === 0) return null;
        return (t + 1) % 503;
      });
      const o6 = updated ?? o5;
      const baseSum = allItemBases.foldSum(o6);
      const qtySum = allItemQtys.foldSum(o6);
      const pBase = primaryBase.preview(o6) ?? 0;
      const prio = orderPriority.get(o6);
      acc = (acc + baseSum + qtySum * 3 + pBase + prio + flatVal) % 1000003;
      ord = o6;
    }
    return acc;
  };
};
