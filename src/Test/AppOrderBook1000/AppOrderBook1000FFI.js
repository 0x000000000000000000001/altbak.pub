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

const popMin = (t) => {
  if (t.l === null) return [t.k, t.v, t.r];
  const [mk0, mv0, nl] = popMin(t.l);
  return [mk0, mv0, bal(t.k, t.v, nl, t.r)];
};

const del = (t, k) => {
  if (t === null) return null;
  if (k < t.k) return bal(t.k, t.v, del(t.l, k), t.r);
  if (k > t.k) return bal(t.k, t.v, t.l, del(t.r, k));
  if (t.l === null) return t.r;
  if (t.r === null) return t.l;
  const [mk0, mv0, nr] = popMin(t.r);
  return bal(mk0, mv0, t.l, nr);
};

const findMin = (t) => {
  if (t === null) return null;
  let c = t;
  while (c.l !== null) c = c.l;
  return [c.k, c.v];
};

const findMax = (t) => {
  if (t === null) return null;
  let c = t;
  while (c.r !== null) c = c.r;
  return [c.k, c.v];
};

const countOrders = (t) => {
  if (t === null) return 0;
  return countOrders(t.l) + t.v.length + countOrders(t.r);
};

const addLevel = (price, ord, m) => {
  const xs = lookup(m, price);
  if (xs === null) return ins(m, price, [ord]);
  return ins(m, price, xs.concat([ord]));
};

const matchLevel = (qty0, queue) => {
  let rem = qty0;
  let filled = 0;
  const kept = [];
  for (let i = 0; i < queue.length; i++) {
    const o = queue[i];
    if (rem <= 0) {
      kept.push(o);
    } else if (o.qty <= rem) {
      rem -= o.qty;
      filled += o.qty;
    } else {
      filled += rem;
      kept.push({ id: o.id, side: o.side, price: o.price, qty: o.qty - rem });
      rem = 0;
    }
  }
  return [rem, kept, filled];
};

const matchBuy = (ord, bk) => {
  if (ord.qty <= 0) return bk;
  const minAsk = findMin(bk.asks);
  if (minAsk !== null && minAsk[0] <= ord.price) {
    const askPrice = minAsk[0];
    const [rem, rest, filled] = matchLevel(ord.qty, minAsk[1]);
    const asks2 = rest.length === 0 ? del(bk.asks, askPrice) : ins(bk.asks, askPrice, rest);
    const bk2 = {
      bids: bk.bids,
      asks: asks2,
      volume: (bk.volume + filled) % 1000003,
      turnover: (bk.turnover + filled * askPrice) % 1000003,
    };
    return matchBuy({ id: ord.id, side: ord.side, price: ord.price, qty: rem }, bk2);
  }
  return {
    bids: addLevel(ord.price, ord, bk.bids),
    asks: bk.asks,
    volume: bk.volume,
    turnover: bk.turnover,
  };
};

const matchSell = (ord, bk) => {
  if (ord.qty <= 0) return bk;
  const maxBid = findMax(bk.bids);
  if (maxBid !== null && maxBid[0] >= ord.price) {
    const bidPrice = maxBid[0];
    const [rem, rest, filled] = matchLevel(ord.qty, maxBid[1]);
    const bids2 = rest.length === 0 ? del(bk.bids, bidPrice) : ins(bk.bids, bidPrice, rest);
    const bk2 = {
      bids: bids2,
      asks: bk.asks,
      volume: (bk.volume + filled) % 1000003,
      turnover: (bk.turnover + filled * bidPrice) % 1000003,
    };
    return matchSell({ id: ord.id, side: ord.side, price: ord.price, qty: rem }, bk2);
  }
  return {
    bids: bk.bids,
    asks: addLevel(ord.price, ord, bk.asks),
    volume: bk.volume,
    turnover: bk.turnover,
  };
};

const processOrder = (bk, ord) => (ord.side === 0 ? matchBuy(ord, bk) : matchSell(ord, bk));

export const makeAction = (size) => () => {
  const orders = Array.from({ length: size }, (_, i) => ({
    id: i,
    side: i % 2 === 0 ? 0 : 1,
    price: 95 + ((i * 17 + 3) % 20),
    qty: 1 + ((i * 7 + 2) % 15),
  }));

  return (count) => {
    const slice = count === orders.length ? orders : orders.slice(0, count);
    const final = slice.reduce(processOrder, {
      bids: null,
      asks: null,
      volume: 0,
      turnover: 0,
    });
    const bidCount = countOrders(final.bids);
    const askCount = countOrders(final.asks);
    return (final.turnover + final.volume * 7 + bidCount * 13 + askCount * 19) % 1000003;
  };
};
