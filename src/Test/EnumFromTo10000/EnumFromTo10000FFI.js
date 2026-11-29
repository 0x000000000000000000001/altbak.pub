// FP-style native implementation; preparation is outside the timed action.
const weightedChecksum = values => values.reduce((t, v, i) => t + (1 + (i % 2)) * v, 0);
const enumFromTo = (lo, hi) => {
  const out = [];
  for (let x = lo; x <= hi; x++) out.push(x);
  return out;
};
export const makeAction = _size => () => count => weightedChecksum(enumFromTo(1, count));
