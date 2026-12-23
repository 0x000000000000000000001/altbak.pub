// Imperative native implementation; preparation is outside the timed action.
const buildTree = (d, seed) =>
  d <= 0 ? { leaf: true, v: (seed * 17 + 3) % 997 }
         : { leaf: false, v: (seed * 31 + d) % 997, l: buildTree(d - 1, seed * 2 + 1), r: buildTree(d - 1, seed * 2 + 2) };
export const makeAction = depth => () => {
  const tree = buildTree(depth, 5);
  return _count => {
    const out = [];
    const stack = [tree];
    while (stack.length > 0) {
      const n = stack.pop();
      out.push(n.v);
      if (!n.leaf) { stack.push(n.r); stack.push(n.l); }
    }
    let acc = 0;
    for (let i = 0; i < out.length; i++) acc = (acc * 31 + out[i]) % 1000003;
    return acc;
  };
};
