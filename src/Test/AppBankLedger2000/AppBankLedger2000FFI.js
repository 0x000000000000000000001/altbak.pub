// FP-style native JS implementation (persistent AVL ordered map); preparation is outside the timed action.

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
  return 0;
};

const foldBalances = (t, acc) => {
  if (t === null) return acc;
  const a1 = foldBalances(t.l, acc);
  const a2 = (a1 * 3 + t.v) % 1000003;
  return foldBalances(t.r, a2);
};

const applyTx = (st, tx) => {
  if (tx.tag === 0) {
    const cur = lookup(st.balances, tx.acc);
    return {
      balances: ins(st.balances, tx.acc, cur + tx.amt),
      rejected: st.rejected,
      fees: st.fees,
    };
  }
  if (tx.tag === 1) {
    const cur = lookup(st.balances, tx.acc);
    if (cur < tx.amt) {
      return {
        balances: st.balances,
        rejected: st.rejected + 1,
        fees: st.fees,
      };
    }
    return {
      balances: ins(st.balances, tx.acc, cur - tx.amt),
      rejected: st.rejected,
      fees: st.fees,
    };
  }
  let fee = Math.trunc(tx.amt / 50);
  if (fee < 1) fee = 1;
  const curSrc = lookup(st.balances, tx.src);
  if (tx.src === tx.dst || curSrc < tx.amt + fee) {
    return {
      balances: st.balances,
      rejected: st.rejected + 1,
      fees: st.fees,
    };
  }
  const curDst = lookup(st.balances, tx.dst);
  const b1 = ins(st.balances, tx.src, curSrc - tx.amt - fee);
  const b2 = ins(b1, tx.dst, curDst + tx.amt);
  return {
    balances: b2,
    rejected: st.rejected,
    fees: (st.fees + fee) % 1000003,
  };
};

export const makeAction = (size) => () => {
  const accts = Array.from({ length: 64 }, (_, i) => 'acct_' + i);
  const txs = Array.from({ length: size }, (_, i) => {
    if (i < 64) {
      return { tag: 0, acc: accts[i], amt: 500 + ((i * 37) % 500) };
    }
    const m = i % 5;
    if (m === 0) {
      return { tag: 0, acc: accts[(i * 7) % 64], amt: 50 + ((i * 13) % 200) };
    }
    if (m === 1) {
      return { tag: 1, acc: accts[(i * 11) % 64], amt: 30 + ((i * 17) % 300) };
    }
    return {
      tag: 2,
      src: accts[(i * 13 + 3) % 64],
      dst: accts[(i * 29 + 7) % 64],
      amt: 20 + ((i * 19) % 180),
    };
  });

  return (count) => {
    const slice = count === txs.length ? txs : txs.slice(0, count);
    const final = slice.reduce(applyTx, { balances: null, rejected: 0, fees: 0 });
    const balSum = foldBalances(final.balances, 0);
    return (balSum + final.fees * 7 + final.rejected * 19) % 1000003;
  };
};
