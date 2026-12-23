// FP-style native JS implementation (persistent AVL map and leftist min-heap); preparation is outside the timed action.

export const makeAction = (size) => () => {
  const inf = 1000000000;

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
  const mapGet = (t, k) => {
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
    return inf;
  };

  const heapRank = (h) => (h === null ? 0 : h.rk);
  const mkHeap = (d, u, a, b) => {
    const ra = heapRank(a);
    const rb = heapRank(b);
    if (ra >= rb) {
      return { rk: rb + 1, d, u, l: a, r: b };
    }
    return { rk: ra + 1, d, u, l: b, r: a };
  };
  const heapMerge = (h1, h2) => {
    if (h1 === null) return h2;
    if (h2 === null) return h1;
    if (h1.d <= h2.d) {
      return mkHeap(h1.d, h1.u, h1.l, heapMerge(h1.r, h2));
    }
    return mkHeap(h2.d, h2.u, h2.l, heapMerge(h1, h2.r));
  };
  const heapPush = (h, d, u) => heapMerge({ rk: 1, d, u, l: null, r: null }, h);

  const fixtureSize = size > 0 ? size | 0 : 0;
  const total0 = fixtureSize * fixtureSize;
  const weights = Array.from({ length: total0 }, (_, i) => 1 + ((i * 29 + 13) % 19));

  return (count) => {
    const sz = count < 0 ? 0 : (count > fixtureSize ? fixtureSize : count | 0);
    if (sz === 0) return 0;
    const total = sz * sz;
    const w0 = weights[0];
    let dist = mapIns(null, 0, w0);
    let heap = heapPush(null, w0, 0);

    while (heap !== null) {
      const d = heap.d;
      const u = heap.u;
      heap = heapMerge(heap.l, heap.r);
      if (d > mapGet(dist, u)) {
        continue;
      }
      const r = (u / sz) | 0;
      const c = u - r * sz;
      const nbs = [];
      if (r > 0) nbs.push(u - sz);
      if (r + 1 < sz) nbs.push(u + sz);
      if (c > 0) nbs.push(u - 1);
      if (c + 1 < sz) nbs.push(u + 1);
      [dist, heap] = nbs.reduce(
        (st, v) => {
          const [dm, hp] = st;
          const nd = d + weights[v];
          if (nd < mapGet(dm, v)) {
            return [mapIns(dm, v, nd), heapPush(hp, nd, v)];
          }
          return st;
        },
        [dist, heap]
      );
    }

    let res = 0;
    for (let i = 0; i < total; i++) {
      res = (res * 7 + mapGet(dist, i)) % 1000003;
    }
    return res | 0;
  };
};
