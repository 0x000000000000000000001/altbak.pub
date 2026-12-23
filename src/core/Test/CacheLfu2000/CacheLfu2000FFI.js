// FP-style native JS implementation; preparation is outside the timed action.

export const makeAction = (size) => () => {
  const mod = (a, b) => {
    const r = a % b;
    return r < 0 ? r + b : r;
  };

  const rkCmp = (af, at, bf, bt) => {
    if (af !== bf) return af < bf ? -1 : 1;
    if (at !== bt) return at < bt ? -1 : 1;
    return 0;
  };

  const knH = (t) => (t === null ? 0 : t.h);
  const knSz = (t) => (t === null ? 0 : t.sz);
  const knMk = (k, val, freq, tick, l, r) => {
    const hl = knH(l);
    const hr = knH(r);
    return {
      k,
      val,
      freq,
      tick,
      h: 1 + (hl > hr ? hl : hr),
      sz: knSz(l) + 1 + knSz(r),
      l,
      r,
    };
  };
  const knRotR = (n) => {
    const l = n.l;
    return knMk(l.k, l.val, l.freq, l.tick, l.l, knMk(n.k, n.val, n.freq, n.tick, l.r, n.r));
  };
  const knRotL = (n) => {
    const r = n.r;
    return knMk(r.k, r.val, r.freq, r.tick, knMk(n.k, n.val, n.freq, n.tick, n.l, r.l), r.r);
  };
  const knBal = (k, val, freq, tick, l, r) => {
    const d = knH(l) - knH(r);
    if (d > 1) {
      if (knH(l.l) >= knH(l.r)) {
        return knRotR(knMk(k, val, freq, tick, l, r));
      }
      return knRotR(knMk(k, val, freq, tick, knRotL(l), r));
    }
    if (d < -1) {
      if (knH(r.r) >= knH(r.l)) {
        return knRotL(knMk(k, val, freq, tick, l, r));
      }
      return knRotL(knMk(k, val, freq, tick, l, knRotR(r)));
    }
    return knMk(k, val, freq, tick, l, r);
  };
  const knLookup = (t, k) => {
    let c = t;
    while (c !== null) {
      if (k < c.k) {
        c = c.l;
      } else if (k > c.k) {
        c = c.r;
      } else {
        return c;
      }
    }
    return null;
  };
  const knInsert = (t, k, val, freq, tick) => {
    if (t === null) {
      return knMk(k, val, freq, tick, null, null);
    }
    if (k < t.k) {
      return knBal(t.k, t.val, t.freq, t.tick, knInsert(t.l, k, val, freq, tick), t.r);
    }
    if (k > t.k) {
      return knBal(t.k, t.val, t.freq, t.tick, t.l, knInsert(t.r, k, val, freq, tick));
    }
    return knMk(k, val, freq, tick, t.l, t.r);
  };
  const knPopMin = (t) => {
    if (t.l === null) {
      return [t.k, t.val, t.freq, t.tick, t.r];
    }
    const [mk, mv, mf, mt, nl] = knPopMin(t.l);
    return [mk, mv, mf, mt, knBal(t.k, t.val, t.freq, t.tick, nl, t.r)];
  };
  const knDelete = (t, k) => {
    if (t === null) return null;
    if (k < t.k) {
      return knBal(t.k, t.val, t.freq, t.tick, knDelete(t.l, k), t.r);
    }
    if (k > t.k) {
      return knBal(t.k, t.val, t.freq, t.tick, t.l, knDelete(t.r, k));
    }
    if (t.l === null) return t.r;
    if (t.r === null) return t.l;
    const [mk, mv, mf, mt, nr] = knPopMin(t.r);
    return knBal(mk, mv, mf, mt, t.l, nr);
  };

  const rnH = (t) => (t === null ? 0 : t.h);
  const rnMk = (freq, tick, key, l, r) => {
    const hl = rnH(l);
    const hr = rnH(r);
    return { freq, tick, key, h: 1 + (hl > hr ? hl : hr), l, r };
  };
  const rnRotR = (n) => {
    const l = n.l;
    return rnMk(l.freq, l.tick, l.key, l.l, rnMk(n.freq, n.tick, n.key, l.r, n.r));
  };
  const rnRotL = (n) => {
    const r = n.r;
    return rnMk(r.freq, r.tick, r.key, rnMk(n.freq, n.tick, n.key, n.l, r.l), r.r);
  };
  const rnBal = (freq, tick, key, l, r) => {
    const d = rnH(l) - rnH(r);
    if (d > 1) {
      if (rnH(l.l) >= rnH(l.r)) {
        return rnRotR(rnMk(freq, tick, key, l, r));
      }
      return rnRotR(rnMk(freq, tick, key, rnRotL(l), r));
    }
    if (d < -1) {
      if (rnH(r.r) >= rnH(r.l)) {
        return rnRotL(rnMk(freq, tick, key, l, r));
      }
      return rnRotL(rnMk(freq, tick, key, l, rnRotR(r)));
    }
    return rnMk(freq, tick, key, l, r);
  };
  const rnInsert = (t, freq, tick, key) => {
    if (t === null) {
      return rnMk(freq, tick, key, null, null);
    }
    const c = rkCmp(freq, tick, t.freq, t.tick);
    if (c < 0) {
      return rnBal(t.freq, t.tick, t.key, rnInsert(t.l, freq, tick, key), t.r);
    }
    if (c > 0) {
      return rnBal(t.freq, t.tick, t.key, t.l, rnInsert(t.r, freq, tick, key));
    }
    return rnMk(freq, tick, key, t.l, t.r);
  };
  const rnFindMin = (t) => {
    if (t === null) return null;
    let c = t;
    while (c.l !== null) c = c.l;
    return c;
  };
  const rnPopMin = (t) => {
    if (t.l === null) {
      return [t.freq, t.tick, t.key, t.r];
    }
    const [mf, mt, mk, nl] = rnPopMin(t.l);
    return [mf, mt, mk, rnBal(t.freq, t.tick, t.key, nl, t.r)];
  };
  const rnDelete = (t, freq, tick) => {
    if (t === null) return null;
    const c = rkCmp(freq, tick, t.freq, t.tick);
    if (c < 0) {
      return rnBal(t.freq, t.tick, t.key, rnDelete(t.l, freq, tick), t.r);
    }
    if (c > 0) {
      return rnBal(t.freq, t.tick, t.key, t.l, rnDelete(t.r, freq, tick));
    }
    if (t.l === null) return t.r;
    if (t.r === null) return t.l;
    const [mf, mt, mk, nr] = rnPopMin(t.r);
    return rnBal(mf, mt, mk, t.l, nr);
  };

  const lfuGet = (k, st) => {
    const e = knLookup(st.byKey, k);
    if (e === null) {
      return {
        cap: st.cap,
        tick: st.tick,
        byKey: st.byKey,
        byRank: st.byRank,
        acc: mod(st.acc * 5 + 1, 1000003),
      };
    }
    const t = st.tick + 1;
    const f = e.freq + 1;
    const byRank = rnInsert(rnDelete(st.byRank, e.freq, e.tick), f, t, k);
    const byKey = knInsert(st.byKey, k, e.val, f, t);
    return {
      cap: st.cap,
      tick: t,
      byKey,
      byRank,
      acc: mod(st.acc * 5 + e.val, 1000003),
    };
  };

  const lfuPut = (k, val, st) => {
    const t = st.tick + 1;
    const e = knLookup(st.byKey, k);
    if (e !== null) {
      const f = e.freq + 1;
      const byRank = rnInsert(rnDelete(st.byRank, e.freq, e.tick), f, t, k);
      const byKey = knInsert(st.byKey, k, val, f, t);
      return { cap: st.cap, tick: t, byKey, byRank, acc: st.acc };
    }
    let byKey1 = st.byKey;
    let byRank1 = st.byRank;
    if (knSz(st.byKey) >= st.cap) {
      const minNode = rnFindMin(st.byRank);
      if (minNode !== null) {
        byKey1 = knDelete(st.byKey, minNode.key);
        byRank1 = rnDelete(st.byRank, minNode.freq, minNode.tick);
      }
    }
    return {
      cap: st.cap,
      tick: t,
      byKey: knInsert(byKey1, k, val, 1, t),
      byRank: rnInsert(byRank1, 1, t, k),
      acc: st.acc,
    };
  };

  const stepOp = (st, op) => (op.isPut ? lfuPut(op.k, op.v, st) : lfuGet(op.k, st));

  const ops = [];
  for (let i = 0; i < size; i++) {
    const k = mod(i * 29 + 7, 180);
    if (i % 3 === 0) {
      ops.push({ isPut: true, k, v: mod(i * 13 + 3, 997) });
    } else {
      ops.push({ isPut: false, k, v: 0 });
    }
  }

  return (count) => {
    const slice = count === ops.length ? ops : ops.slice(0, count);
    const init = { cap: 128, tick: 0, byKey: null, byRank: null, acc: 0 };
    const final = slice.reduce(stepOp, init);
    return final.acc | 0;
  };
};
