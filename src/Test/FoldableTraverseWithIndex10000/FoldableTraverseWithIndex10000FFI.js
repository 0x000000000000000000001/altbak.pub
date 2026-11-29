// FP-style native implementation; preparation is outside the timed action.
const weightedChecksum = values => values.reduce((t, v, i) => t + (1 + (i % 2)) * v, 0);
const traverseWithIndexMaybe = (f, xs) => {
  const out = [];
  for (let i = 0; i < xs.length; i++) {
    const v = f(i, xs[i]);
    if (v === null) return null;
    out.push(v);
  }
  return out;
};
export const makeAction = size => () => {
  const input = Array.from({ length: size }, (_, i) => i + 1);
  return count => {
    const xs = count === input.length ? input : input.slice(0, count);
    const res = traverseWithIndexMaybe((i, x) => x > 0 ? x + (i % 7) : null, xs);
    return res === null ? -1 : weightedChecksum(res);
  };
};
