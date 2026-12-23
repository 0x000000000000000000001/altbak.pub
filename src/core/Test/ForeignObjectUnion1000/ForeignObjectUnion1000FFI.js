// FP-style native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const half = size >> 1;
  const left = Object.fromEntries(Array.from({ length: size }, (_, i) => ["k" + i, i + 1]));
  const right = Object.fromEntries(Array.from({ length: size }, (_, i) => ["k" + (i + half), i + 10001]));
  return _count => {
    const merged = { ...right, ...left };
    const vals = Object.values(merged);
    return vals.reduce((acc, v) => acc + v, vals.length);
  };
};
