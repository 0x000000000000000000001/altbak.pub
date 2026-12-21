// Imperative native implementation; preparation is outside the timed action.
const build = (n, seed, nodes) => {
  const id = nodes.length;
  nodes.push(null);
  if (n <= 1) { nodes[id] = seed % 3 === 0 ? [1, seed % 31, -1, -1] : [0, seed % 7, -1, -1]; return id; }
  if (n === 2) { nodes[id] = [2, build(1, (seed + 1) % 100003, nodes), -1, -1]; return id; }
  const r = seed % 4;
  if (r === 0) { const l = (n - 1) >> 1; nodes[id] = [3, build(l, (seed * 3 + 1) % 100003, nodes), build(n - 1 - l, (seed * 5 + 2) % 100003, nodes), -1]; }
  else if (r === 1) { const l = (n - 1) >> 1; nodes[id] = [4, build(l, (seed * 7 + 3) % 100003, nodes), build(n - 1 - l, (seed * 11 + 4) % 100003, nodes), -1]; }
  else if (r === 2) { nodes[id] = [2, build(n - 1, (seed + 13) % 100003, nodes), -1, -1]; }
  else { const a = Math.floor((n - 1) / 3), b = (n - 1 - a) >> 1; nodes[id] = [5, build(a, (seed + 1) % 100003, nodes), build(b, (seed + 2) % 100003, nodes), build(n - 1 - a - b, (seed + 3) % 100003, nodes)]; }
  return id;
};
export const makeAction = size => () => {
  const src = [];
  const root = build(size, 17, src);
  return _count => {
    const out = [];
    const emit = (t, a, b, c) => { const id = out.length; out.push([t, a, b, c]); return id; };
    const rw = id => {
      const nd = src[id];
      const t = nd[0];
      if (t === 0) return emit(0, nd[1], -1, -1);
      if (t === 1) return emit(1, nd[1] + 1, -1, -1);
      if (t === 2) {
        const r = rw(nd[1]), rn = out[r];
        if (rn[0] === 2) return rn[1];
        if (rn[0] === 0) return emit(0, (10007 - rn[1]) % 10007, -1, -1);
        return emit(2, r, -1, -1);
      }
      if (t === 3) {
        const l = rw(nd[1]), r = rw(nd[2]), ln = out[l], rn = out[r];
        if (ln[0] === 0 && rn[0] === 0) return emit(0, (ln[1] + rn[1]) % 10007, -1, -1);
        if (rn[0] === 0 && rn[1] === 0) return l;
        if (ln[0] === 0 && ln[1] === 0) return r;
        return emit(3, l, r, -1);
      }
      if (t === 4) {
        const l = rw(nd[1]), r = rw(nd[2]), ln = out[l], rn = out[r];
        if (ln[0] === 0 && rn[0] === 0) return emit(0, (ln[1] * rn[1]) % 10007, -1, -1);
        if ((rn[0] === 0 && rn[1] === 0) || (ln[0] === 0 && ln[1] === 0)) return emit(0, 0, -1, -1);
        if (rn[0] === 0 && rn[1] === 1) return l;
        if (ln[0] === 0 && ln[1] === 1) return r;
        return emit(4, l, r, -1);
      }
      const c = rw(nd[1]), cn = out[c];
      if (cn[0] === 0) return cn[1] === 0 ? rw(nd[3]) : rw(nd[2]);
      return emit(5, c, rw(nd[2]), rw(nd[3]));
    };
    const h = id => {
      const nd = out[id];
      switch (nd[0]) {
        case 0: return (nd[1] * 3 + 1) % 1000003;
        case 1: return (nd[1] * 5 + 2) % 1000003;
        case 2: return (h(nd[1]) * 7 + 3) % 1000003;
        case 3: return (h(nd[1]) * 11 + h(nd[2]) * 13 + 5) % 1000003;
        case 4: return (h(nd[1]) * 17 + h(nd[2]) * 19 + 7) % 1000003;
        default: return (h(nd[1]) * 23 + h(nd[2]) * 29 + h(nd[3]) * 31 + 11) % 1000003;
      }
    };
    return h(rw(root));
  };
};
