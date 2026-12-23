// FP-style native implementation; preparation is outside the timed action.
const weightedChecksum = values => values.reduce((t, v, i) => t + (1 + (i % 2)) * v, 0);
export const makeAction = _size => () => count => {
  const arr = [];
  const push = v => () => { arr.push(v); };
  for (let i = 1; i <= count; i++) push(i)();
  return weightedChecksum(arr);
};
