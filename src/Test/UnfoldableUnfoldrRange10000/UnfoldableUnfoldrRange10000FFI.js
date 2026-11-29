// FP-style native implementation; preparation is outside the timed action.
const weightedChecksum = values => values.reduce((t, v, i) => t + (1 + (i % 2)) * v, 0);
const unfoldr = (f, seed) => {
  const out = [];
  let s = seed;
  while (true) {
    const step = f(s);
    if (step === null) return out;
    out.push(step[0]);
    s = step[1];
  }
};
export const makeAction = _size => () => count => {
  const arr = unfoldr(i => i > count ? null : [i, i + 1], 1);
  return weightedChecksum(arr);
};
