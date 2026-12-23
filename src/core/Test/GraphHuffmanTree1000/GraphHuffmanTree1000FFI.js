// FP-style native JS implementation (persistent AVL freq map, leftist min-heap, immutable Huffman tree); preparation is outside the timed action.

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
  const mapInc = (t, k) => {
    if (t === null) {
      return mkMap(k, 1, null, null);
    }
    if (k < t.k) {
      return bal(t.k, t.v, mapInc(t.l, k), t.r);
    }
    if (k > t.k) {
      return bal(t.k, t.v, t.l, mapInc(t.r, k));
    }
    return mkMap(k, t.v + 1, t.l, t.r);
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
    return 0;
  };

  const heapRank = (h) => (h === null ? 0 : h.rk);
  const mkHeap = (val, a, b) => {
    const ra = heapRank(a);
    const rb = heapRank(b);
    if (ra >= rb) {
      return { rk: rb + 1, val, l: a, r: b };
    }
    return { rk: ra + 1, val, l: b, r: a };
  };
  const heapMerge = (h1, h2) => {
    if (h1 === null) return h2;
    if (h2 === null) return h1;
    if (h1.val.w <= h2.val.w) {
      return mkHeap(h1.val, h1.l, heapMerge(h1.r, h2));
    }
    return mkHeap(h2.val, h2.l, heapMerge(h1, h2.r));
  };
  const heapPush = (h, val) => heapMerge({ rk: 1, val, l: null, r: null }, h);

  const buildTree = (heap) => {
    if (heap === null) {
      return { leaf: true, w: 0, sym: 0 };
    }
    const a = heap.val;
    const h1 = heapMerge(heap.l, heap.r);
    if (h1 === null) {
      return a;
    }
    const b = h1.val;
    const h2 = heapMerge(h1.l, h1.r);
    const combined = { leaf: false, w: a.w + b.w, l: a, r: b };
    return buildTree(heapPush(h2, combined));
  };

  const weightedDepthSum = (depth, t) => {
    if (t.leaf) {
      return (t.w * depth + t.sym) % 1000003;
    }
    return (weightedDepthSum(depth + 1, t.l) + weightedDepthSum(depth + 1, t.r)) % 1000003;
  };

  const n0 = size > 0 ? size | 0 : 0;
  const syms = Array.from({ length: n0 }, (_, i) => (i * 37 + 11) % 256);
  const symRange = Array.from({ length: 256 }, (_, i) => i);

  return (count) => {
    const total = syms.length;
    const k = count < 0 ? 0 : (count > total ? total : count | 0);
    const slice = k === total ? syms : syms.slice(0, k);
    const freqs = slice.reduce((m, s) => mapInc(m, s), null);
    const initHeap = symRange.reduce((hp, sym) => {
      const w = mapGet(freqs, sym);
      if (w > 0) {
        return heapPush(hp, { leaf: true, w, sym });
      }
      return hp;
    }, null);
    const tree = buildTree(initHeap);
    const bits = weightedDepthSum(0, tree);
    const res = symRange.reduce(
      (acc, sym) => (acc * 3 + mapGet(freqs, sym)) % 1000003,
      bits
    );
    return res | 0;
  };
};
