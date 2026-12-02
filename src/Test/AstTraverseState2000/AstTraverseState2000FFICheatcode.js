const build = (n, seed) => {
  if (n <= 1) return seed % 2 === 0 ? { tag: 0, iv: seed % 19 } : { tag: 1, iv: seed % 31 };
  const m = seed % 3;
  if (m === 0) {
    const k = n - 1, a = (k / 3) | 0, b = ((k - a) / 2) | 0, c = k - a - b;
    return { tag: 2, a: build(a, (seed * 3 + 1) % 1000003), args: [build(b, (seed * 5 + 2) % 1000003), build(c, (seed * 7 + 3) % 1000003)] };
  }
  if (m === 1) {
    const leftN = ((n - 1) / 2) | 0, rightN = n - 1 - leftN;
    return { tag: 3, iv: seed % 97, a: build(leftN, (seed * 11 + 5) % 1000003), b: build(rightN, (seed * 13 + 7) % 1000003) };
  }
  const k = n - 1, a = (k / 3) | 0, b = ((k - a) / 2) | 0, c = k - a - b;
  return { tag: 4, pairs: [[build(a, (seed * 17 + 1) % 1000003), build(b, (seed * 19 + 2) % 1000003)]], a: build(c, (seed * 23 + 3) % 1000003) };
};
const hash = n => {
  if (n.tag === 0) return (n.iv * 3 + 1) % 1000003;
  if (n.tag === 1) return (n.iv * 5 + 2) % 1000003;
  if (n.tag === 2) {
    let acc = hash(n.a) * 7 + 3;
    for (const ch of n.args) acc = (acc * 31 + hash(ch)) % 1000003;
    return acc;
  }
  if (n.tag === 3) return (n.iv * 11 + hash(n.a) * 13 + hash(n.b) * 17 + 5) % 1000003;
  let acc = hash(n.a) + 7;
  for (const [c, b] of n.pairs) acc = (acc * 29 + hash(c) * 19 + hash(b) * 23) % 1000003;
  return acc;
};
export const makeAction = size => () => {
  const tree = build(size, 17);
  return _count => {
    let st = 1;
    const rw = n => {
      if (n.tag <= 1) return { tag: n.tag, iv: n.iv };
      if (n.tag === 2) return { tag: 2, a: rw(n.a), args: n.args.map(rw) };
      if (n.tag === 3) {
        const a = rw(n.a), b = rw(n.b), v = n.iv + st;
        st++;
        return { tag: 3, iv: v, a, b };
      }
      return { tag: 4, pairs: n.pairs.map(([c, b]) => [rw(c), rw(b)]), a: rw(n.a) };
    };
    return hash(rw(tree));
  };
};
