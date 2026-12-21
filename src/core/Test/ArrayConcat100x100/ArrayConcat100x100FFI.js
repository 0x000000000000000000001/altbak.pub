// FP-style native implementation; preparation is outside the timed action.
const weightedChecksum = values => values.reduce((t, v, i) => t + (1 + (i % 2)) * v, 0);
export const makeAction = size => () => {
  const chunks = Array.from({ length: size }, (_, i) =>
    Array.from({ length: 100 }, (_, j) => i * 100 + j + 1));
  return count => {
    const xs = count === chunks.length ? chunks : chunks.slice(0, count);
    return weightedChecksum(xs.flat());
  };
};
