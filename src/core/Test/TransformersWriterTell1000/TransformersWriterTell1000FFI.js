// FP-style native implementation; preparation is outside the timed action.
const buildTree = (d, seed) =>
  d <= 0 ? { leaf: true, v: (seed * 17 + 3) % 997 }
         : { leaf: false, v: (seed * 31 + d) % 997, l: buildTree(d - 1, seed * 2 + 1), r: buildTree(d - 1, seed * 2 + 2) };
const collect = t => t.leaf
  ? tail => ({ h: t.v, t: tail })
  : tail => ({ h: t.v, t: collect(t.l)(collect(t.r)(tail)) });
export const makeAction = depth => () => {
  const tree = buildTree(depth, 5);
  return _count => {
    let xs = collect(tree)(null), acc = 0;
    while (xs !== null) { acc = (acc * 31 + xs.h) % 1000003; xs = xs.t; }
    return acc;
  };
};
