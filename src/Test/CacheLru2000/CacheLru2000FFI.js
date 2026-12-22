// FP-style native JS implementation; preparation is outside the timed action.

export const makeAction = (size) => () => {
  const mod = (a, b) => {
    const r = a % b;
    return r < 0 ? r + b : r;
  };

  const kvH = (t) => (t === null ? 0 : t.h);
  const kvSz = (t) => (t === null ? 0 : t.sz);
  const kvMk = (k, val, tick, l, r) => {
    const hl = kvH(l);
    const hr = kvH(r);
    return {
      k,
      val,
      tick,
      h: 1 + (hl > hr ? hl : hr),
      sz: kvSz(l) + 1 + kvSz(r),
      l,
      r,
    };
  };
  const kvRotR = (n) => {
    const l = n.l;
    return kvMk(l.k, l.val, l.tick, l.l, kvMk(n.k, n.val, n.tick, l.r, n.r));
  };
  const kvRotL = (n) => {
    const r = n.r;
    return kvMk(r.k, r.val, r.tick, kvMk(n.k, n.val, n.tick, n.l, r.l), r.r);
  };
  const kvBal = (k, val, tick, l, r) => {
    const d = kvH(l) - kvH(r);
    if (d > 1) {
      if (kvH(l.l) >= kvH(l.r)) {
        return kvRotR(kvMk(k, val, tick, l, r));
      }
      return kvRotR(kvMk(k, val, tick, kvRotL(l), r));
    }
    if (d < -1) {
      if (kvH(r.r) >= kvH(r.l)) {
        return kvRotL(kvMk(k, val, tick, l, r));
      }
      return kvRotL(kvMk(k, val, tick, l, kvRotR(r)));
    }
    return kvMk(k, val, tick, l, r);
  };
  const kvLookup = (t, k) => {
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
  const kvInsert = (t, k, val, tick) => {
    if (t === null) {
      return kvMk(k, val, tick, null, null);
    }
    if (k < t.k) {
      return kvBal(t.k, t.val, t.tick, kvInsert(t.l, k, val, tick), t.r);
    }
    if (k > t.k) {
      return kvBal(t.k, t.val, t.tick, t.l, kvInsert(t.r, k, val, tick));
    }
    return kvMk(k, val, tick, t.l, t.r);
  };
  const kvPopMin = (t) => {
    if (t.l === null) {
      return [t.k, t.val, t.tick, t.r];
    }
    const [mk, mv, mt, nl] = kvPopMin(t.l);
    return [mk, mv, mt, kvBal(t.k, t.val, t.tick, nl, t.r)];
  };
  const kvDelete = (t, k) => {
    if (t === null) return null;
    if (k < t.k) {
      return kvBal(t.k, t.val, t.tick, kvDelete(t.l, k), t.r);
    }
    if (k > t.k) {
      return kvBal(t.k, t.val, t.tick, t.l, kvDelete(t.r, k));
    }
    if (t.l === null) return t.r;
    if (t.r === null) return t.l;
    const [mk, mv, mt, nr] = kvPopMin(t.r);
    return kvBal(mk, mv, mt, t.l, nr);
  };

  const tkH = (t) => (t === null ? 0 : t.h);
  const tkMk = (tick, key, l, r) => {
    const hl = tkH(l);
    const hr = tkH(r);
    return { tick, key, h: 1 + (hl > hr ? hl : hr), l, r };
  };
  const tkRotR = (n) => {
    const l = n.l;
    return tkMk(l.tick, l.key, l.l, tkMk(n.tick, n.key, l.r, n.r));
  };
  const tkRotL = (n) => {
    const r = n.r;
    return tkMk(r.tick, r.key, tkMk(n.tick, n.key, n.l, r.l), r.r);
  };
  const tkBal = (tick, key, l, r) => {
    const d = tkH(l) - tkH(r);
    if (d > 1) {
      if (tkH(l.l) >= tkH(l.r)) {
        return tkRotR(tkMk(tick, key, l, r));
      }
      return tkRotR(tkMk(tick, key, tkRotL(l), r));
    }
    if (d < -1) {
      if (tkH(r.r) >= tkH(r.l)) {
        return tkRotL(tkMk(tick, key, l, r));
      }
      return tkRotL(tkMk(tick, key, l, tkRotR(r)));
    }
    return tkMk(tick, key, l, r);
  };
  const tkInsert = (t, tick, key) => {
    if (t === null) {
      return tkMk(tick, key, null, null);
    }
    if (tick < t.tick) {
      return tkBal(t.tick, t.key, tkInsert(t.l, tick, key), t.r);
    }
    if (tick > t.tick) {
      return tkBal(t.tick, t.key, t.l, tkInsert(t.r, tick, key));
    }
    return tkMk(tick, key, t.l, t.r);
  };
  const tkFindMin = (t) => {
    if (t === null) return null;
    let c = t;
    while (c.l !== null) c = c.l;
    return c;
  };
  const tkPopMin = (t) => {
    if (t.l === null) {
      return [t.tick, t.key, t.r];
    }
    const [mt, mk, nl] = tkPopMin(t.l);
    return [mt, mk, tkBal(t.tick, t.key, nl, t.r)];
  };
  const tkDelete = (t, tick) => {
    if (t === null) return null;
    if (tick < t.tick) {
      return tkBal(t.tick, t.key, tkDelete(t.l, tick), t.r);
    }
    if (tick > t.tick) {
      return tkBal(t.tick, t.key, t.l, tkDelete(t.r, tick));
    }
    if (t.l === null) return t.r;
    if (t.r === null) return t.l;
    const [mt, mk, nr] = tkPopMin(t.r);
    return tkBal(mt, mk, t.l, nr);
  };

  const lruGet = (k, st) => {
    const found = kvLookup(st.byKey, k);
    if (found === null) {
      return {
        cap: st.cap,
        tick: st.tick,
        byKey: st.byKey,
        byTick: st.byTick,
        acc: mod(st.acc * 3 + 1, 1000003),
      };
    }
    const t = st.tick + 1;
    const byTick = tkInsert(tkDelete(st.byTick, found.tick), t, k);
    const byKey = kvInsert(st.byKey, k, found.val, t);
    return {
      cap: st.cap,
      tick: t,
      byKey,
      byTick,
      acc: mod(st.acc * 3 + found.val, 1000003),
    };
  };

  const lruPut = (k, val, st) => {
    const t = st.tick + 1;
    const found = kvLookup(st.byKey, k);
    if (found !== null) {
      const byTick = tkInsert(tkDelete(st.byTick, found.tick), t, k);
      const byKey = kvInsert(st.byKey, k, val, t);
      return { cap: st.cap, tick: t, byKey, byTick, acc: st.acc };
    }
    let byKey1 = st.byKey;
    let byTick1 = st.byTick;
    if (kvSz(st.byKey) >= st.cap) {
      const oldest = tkFindMin(st.byTick);
      if (oldest !== null) {
        byKey1 = kvDelete(st.byKey, oldest.key);
        byTick1 = tkDelete(st.byTick, oldest.tick);
      }
    }
    return {
      cap: st.cap,
      tick: t,
      byKey: kvInsert(byKey1, k, val, t),
      byTick: tkInsert(byTick1, t, k),
      acc: st.acc,
    };
  };

  const stepOp = (st, op) => (op.isPut ? lruPut(op.k, op.v, st) : lruGet(op.k, st));

  const ops = [];
  for (let i = 0; i < size; i++) {
    const k = mod(i * 37 + 13, 192);
    if (i % 3 === 0) {
      ops.push({ isPut: true, k, v: mod(i * 11 + 5, 997) });
    } else {
      ops.push({ isPut: false, k, v: 0 });
    }
  }

  return (count) => {
    const slice = count === ops.length ? ops : ops.slice(0, count);
    const init = { cap: 128, tick: 0, byKey: null, byTick: null, acc: 0 };
    const final = slice.reduce(stepOp, init);
    return final.acc | 0;
  };
};
