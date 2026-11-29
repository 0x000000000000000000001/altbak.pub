// FP-style native implementation; preparation is outside the timed action.
const ackCps = (m, n, k) => {
  if (m === 0) return k(n + 1);
  if (n === 0) return ackCps(m - 1, 1, k);
  return ackCps(m, n - 1, v => ackCps(m - 1, v, k));
};
export const makeAction = _size => () => count => ackCps(count, 3, x => x);
