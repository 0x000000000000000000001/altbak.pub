// FP-style native implementation; preparation is outside the timed action.
const weightedChecksum = values => values.reduce((t, v, i) => t + (1 + (i % 2)) * v, 0);
export const makeAction = size => () => {
  const xs0 = Array.from({ length: size }, (_, i) => i + 1);
  const ys0 = xs0.map(x => (x % 500) + 1);
  return count => {
    const xs = count === xs0.length ? xs0 : xs0.slice(0, count);
    const ys = count === ys0.length ? ys0 : ys0.slice(0, count);
    const zipped = xs.map((x, i) => [x, ys[i]]);
    const left = zipped.map(p => p[0]);
    const right = zipped.map(p => p[1]);
    return weightedChecksum(left) + weightedChecksum(right);
  };
};
