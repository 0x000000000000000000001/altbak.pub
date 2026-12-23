// FP-style native JS implementation (merge sort and persistent AVL union-find); preparation is outside the timed action.

export const makeAction = (size) => () => {
  const ht = (t) => (t === null ? 0 : t.h);
  const mkMap = (k, v, l, r) => {
    const hl = ht(l);
    const hr = ht(r);
    return { k, v, l, r, h: 1 + (hl > hr ? hl : hr) };
  };
  const rotR = (n) => {
    const l = n.l;
    return mkMap(l.k, l.v, l.l, mkMap(n.k, n.v, l.r, n.r));
  };
  const rotL = (n) => {
    const r = n.r;
    return mkMap(r.k, r.v, mkMap(n.k, n.v, n.l, r.l), r.r);
  };
  const bal = (k, v, l, r) => {
    const d = ht(l) - ht(r);
    if (d > 1) {
      if (ht(l.l) >= ht(l.r)) {
        return rotR(mkMap(k, v, l, r));
      }
      return rotR(mkMap(k, v, rotL(l), r));
    }
    if (d < -1) {
      if (ht(r.r) >= ht(r.l)) {
        return rotL(mkMap(k, v, l, r));
      }
      return rotL(mkMap(k, v, l, rotR(r)));
    }
    return mkMap(k, v, l, r);
  };
  const mapIns = (t, k, v) => {
    if (t === null) {
      return mkMap(k, v, null, null);
    }
    if (k < t.k) {
      return bal(t.k, t.v, mapIns(t.l, k, v), t.r);
    }
    if (k > t.k) {
      return bal(t.k, t.v, t.l, mapIns(t.r, k, v));
    }
    return mkMap(k, v, t.l, t.r);
  };
  const mapGetOr = (t, k, def) => {
    let c = t;
    while (c !== null) {
      if (k < c.k) {
        c = c.l;
      } else if (k > c.k) {
        c = c.r;
      } else {
        return c.v;
      }
    }
    return def;
  };

  const mergeSort = (xs) => {
    const len = xs.length;
    if (len <= 1) return xs;
    const mid = len >> 1;
    const left = mergeSort(xs.slice(0, mid));
    const right = mergeSort(xs.slice(mid));
    const out = [];
    let i = 0;
    let j = 0;
    const nl = left.length;
    const nr = right.length;
    while (i < nl && j < nr) {
      if (left[i].w <= right[j].w) {
        out.push(left[i++]);
      } else {
        out.push(right[j++]);
      }
    }
    while (i < nl) out.push(left[i++]);
    while (j < nr) out.push(right[j++]);
    return out;
  };

  const findRoot = (x, parent) => {
    const p = mapGetOr(parent, x, x);
    if (p === x) return [x, parent];
    const [root, parent1] = findRoot(p, parent);
    const parent2 = root === p ? parent1 : mapIns(parent1, x, root);
    return [root, parent2];
  };

  const fixtureN = size > 0 ? size | 0 : 0;
  const edges = [];
  for (let u = 0; u < fixtureN; u++) {
    edges.push({ u, v: (u + 1) % fixtureN, w: 1 + ((u * 17 + 3) % 997) });
    edges.push({ u, v: (u * 7 + 13) % fixtureN, w: 1 + ((u * 31 + 11) % 997) });
    edges.push({ u, v: (u * 13 + 29) % fixtureN, w: 1 + ((u * 47 + 5) % 997) });
  }

  return (count) => {
    const n = count < 0 ? 0 : (count > fixtureN ? fixtureN : count | 0);
    if (n <= 1) return 0;
    const m = n * 3;
    const slice = m === edges.length ? edges : edges.slice(0, m);
    const sorted = mergeSort(slice);
    const limit = n - 1;
    const st = sorted.reduce(
      (cur, e) => {
        if (cur.taken >= limit || e.u >= n || e.v >= n) {
          return cur;
        }
        const [ru, p1] = findRoot(e.u, cur.parent);
        const [rv, p2] = findRoot(e.v, p1);
        if (ru === rv) {
          return { parent: p2, rank: cur.rank, taken: cur.taken, total: cur.total };
        }
        const rku = mapGetOr(cur.rank, ru, 0);
        const rkv = mapGetOr(cur.rank, rv, 0);
        let p3;
        let r3;
        if (rku < rkv) {
          p3 = mapIns(p2, ru, rv);
          r3 = cur.rank;
        } else if (rku > rkv) {
          p3 = mapIns(p2, rv, ru);
          r3 = cur.rank;
        } else {
          p3 = mapIns(p2, rv, ru);
          r3 = mapIns(cur.rank, ru, rku + 1);
        }
        return {
          parent: p3,
          rank: r3,
          taken: cur.taken + 1,
          total: (cur.total + e.w) % 1000003,
        };
      },
      { parent: null, rank: null, taken: 0, total: 0 }
    );
    return ((st.total * 13 + st.taken) % 1000003) | 0;
  };
};
