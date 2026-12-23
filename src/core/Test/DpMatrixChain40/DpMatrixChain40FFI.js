// FP-style native JS implementation (persistent AVL DP table); preparation is outside the timed action.

class FpAvl {
  constructor(k, v, l, r, h) {
    this.k = k;
    this.v = v;
    this.l = l;
    this.r = r;
    this.h = h;
  }
}

export const makeAction = (size) => () => {
  const ht = (t) => (t === null ? 0 : t.h);

  const mk = (k, v, l, r) => {
    const hl = ht(l);
    const hr = ht(r);
    return new FpAvl(k, v, l, r, 1 + (hl > hr ? hl : hr));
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
    if (t === null) {
      return mk(k, v, null, null);
    }
    if (k < t.k) {
      return bal(t.k, t.v, ins(t.l, k, v), t.r);
    }
    if (k > t.k) {
      return bal(t.k, t.v, t.l, ins(t.r, k, v));
    }
    return mk(k, v, t.l, t.r);
  };

  const lookup = (t, k) => {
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

  const range = (lo, hi) =>
    lo > hi ? [] : Array.from({ length: hi - lo + 1 }, (_, i) => lo + i);

  const maxN = size > 0 ? size | 0 : 0;
  const dims = Array.from({ length: maxN + 1 }, (_, i) => 5 + ((i * 17 + 11) % 43));

  return (count) => {
    const n = count < 0 ? 0 : (count > maxN ? maxN : count | 0);
    if (n <= 1) {
      return 0;
    }
    const dp = range(2, n).reduce((dpLen, chainLen) => {
      const maxI = n - chainLen;
      return range(0, maxI).reduce((dpI, i) => {
        const j = i + chainLen - 1;
        const di = dims[i];
        const dj1 = dims[j + 1];
        const best = range(i, j - 1).reduce((acc, k) => {
          const leftCost = i === k ? 0 : lookup(dpI, i * n + k);
          const rightCost = k + 1 === j ? 0 : lookup(dpI, (k + 1) * n + j);
          const cost = leftCost + rightCost + di * dims[k + 1] * dj1;
          return cost < acc ? cost : acc;
        }, 1000000000);
        return ins(dpI, i * n + j, best);
      }, dpLen);
    }, null);
    const res = lookup(dp, n - 1);
    return (((res % 1000003) + 1000003) % 1000003) | 0;
  };
};
