// FP-style native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const obj = Object.fromEntries(Array.from({ length: size }, (_, i) => ["k" + i, i + 1]));
  return _count => {
    const mapped = Object.fromEntries(Object.entries(obj).map(([k, v]) => [k, v * 3 + 1]));
    const filtered = Object.fromEntries(Object.entries(mapped).filter(([, v]) => v % 2 === 0));
    const vals = Object.values(filtered);
    return vals.reduce((acc, v) => acc + v, vals.length);
  };
};
