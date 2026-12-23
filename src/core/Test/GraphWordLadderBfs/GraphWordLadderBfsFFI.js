// FP-style native JS implementation (persistent AVL map/set and two-list queue); preparation is outside the timed action.

export const makeAction = (size) => () => {
  const alphabet = ['a', 'b', 'c', 'd'];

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
  const mapMember = (t, k) => {
    let c = t;
    while (c !== null) {
      if (k < c.k) {
        c = c.l;
      } else if (k > c.k) {
        c = c.r;
      } else {
        return true;
      }
    }
    return false;
  };
  const mapFoldl = (t, acc, f) => {
    if (t === null) return acc;
    const acc1 = mapFoldl(t.l, acc, f);
    const acc2 = f(acc1, t.v);
    return mapFoldl(t.r, acc2, f);
  };

  const neighbors = (dict, word) => {
    const out = [];
    for (let pos = 0; pos < 4; pos++) {
      const orig = word[pos];
      const pre = word.slice(0, pos);
      const suf = word.slice(pos + 1);
      for (let i = 0; i < 4; i++) {
        const ch = alphabet[i];
        if (ch === orig) continue;
        const cand = pre + ch + suf;
        if (mapMember(dict, cand)) {
          out.push(cand);
        }
      }
    }
    return out;
  };

  const n0 = size > 0 ? size | 0 : 0;
  const vocab = [];
  for (let i = 0; i < n0; i++) {
    if (((i * 7 + 3) % 10) < 7 || i === 0 || i === n0 - 1) {
      vocab.push(
        alphabet[(i >> 6) & 3] +
        alphabet[(i >> 4) & 3] +
        alphabet[(i >> 2) & 3] +
        alphabet[i & 3]
      );
    }
  }

  return (count) => {
    if (count <= 0) return 0;
    const nw = count < vocab.length ? count | 0 : vocab.length;
    const slice = nw === vocab.length ? vocab : vocab.slice(0, nw);
    const dict = slice.reduce((m, w) => mapIns(m, w, 1), null);

    let front = { h: ['aaaa', 0], t: null };
    let back = null;
    let dists = mapIns(null, 'aaaa', 0);

    for (;;) {
      if (front === null) {
        if (back === null) break;
        while (back !== null) {
          front = { h: back.h, t: front };
          back = back.t;
        }
      }
      const [w, d] = front.h;
      front = front.t;
      const nextD = d + 1;
      [dists, back] = neighbors(dict, w).reduce(
        (st, nb) => {
          const [dm, bk] = st;
          if (mapMember(dm, nb)) {
            return st;
          }
          return [mapIns(dm, nb, nextD), { h: [nb, nextD], t: bk }];
        },
        [dists, back]
      );
    }

    const res = mapFoldl(dists, 0, (acc, d) => (acc * 31 + d + 1) % 1000003);
    return res | 0;
  };
};
