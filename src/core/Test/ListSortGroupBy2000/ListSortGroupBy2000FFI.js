// FP-style native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const xs = Array.from({ length: size }, (_, i) => ((i + 1) * 73 + 19) % 199);
  return _count => {
    const sorted = xs.slice().sort((a, b) => a - b);
    const groups = [];
    for (const v of sorted) {
      const last = groups[groups.length - 1];
      if (last && last[0] === v) last.push(v);
      else groups.push([v]);
    }
    return groups.reduce((acc, g) => (acc * 31 + g[0] * g.length) % 1000003, 0);
  };
};
