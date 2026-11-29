// FP-style native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const pairs = Array.from({ length: size }, (_, i) => ["k" + i, i + 1]);
  return count => {
    const xs = count === pairs.length ? pairs : pairs.slice(0, count);
    const obj = Object.fromEntries(xs);
    const vals = Object.values(obj);
    return vals.reduce((acc, v) => acc + v, vals.length);
  };
};
