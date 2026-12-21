// FP-style native implementation; preparation is outside the timed action.
export const makeAction = n => () => {
  const graph = new Map();
  for (let u = 0; u < n; u++) graph.set(u, [(u * 3 + 1) % n, (u * 7 + 5) % n, (u + 13) % n]);
  return _count => {
    const visited = new Set([0]);
    let front = null, back = { h: [0, 0], t: null }, acc = 0;
    for (;;) {
      if (front === null) {
        if (back === null) break;
        while (back !== null) { front = { h: back.h, t: front }; back = back.t; }
      }
      const [node, depth] = front.h;
      front = front.t;
      for (const next of graph.get(node) || []) {
        if (!visited.has(next)) {
          visited.add(next);
          back = { h: [next, depth + 1], t: back };
        }
      }
      acc = (acc + node * 17 + depth * 31) % 1000003;
    }
    return acc;
  };
};
