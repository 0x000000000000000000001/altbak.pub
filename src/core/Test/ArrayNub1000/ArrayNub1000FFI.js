// FP-style native implementation; preparation is outside the timed action.
const weightedChecksum = values => values.reduce((t, v, i) => t + (1 + (i % 2)) * v, 0);
const nub = xs => {
  const indexed = xs.map((v, i) => [i, v]).sort((a, b) => a[1] - b[1] || a[0] - b[0]);
  const dedup = [];
  for (let i = 0; i < indexed.length; i++) {
    if (i === 0 || indexed[i][1] !== indexed[i - 1][1]) dedup.push(indexed[i]);
  }
  return dedup.sort((a, b) => a[0] - b[0]).map(p => p[1]);
};
export const makeAction = size => () => {
  const input = Array.from({ length: size }, (_, i) => (i * 37 + 13) % 251);
  return count => {
    const xs = count === input.length ? input : input.slice(0, count);
    return weightedChecksum(nub(xs));
  };
};
