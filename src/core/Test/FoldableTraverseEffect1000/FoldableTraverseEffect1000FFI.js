// FP-style native implementation; preparation is outside the timed action.
const weightedChecksum = values => values.reduce((t, v, i) => t + (1 + (i % 2)) * v, 0);
export const makeAction = size => () => {
  const input = Array.from({ length: size }, (_, i) => i + 1);
  return count => {
    const xs = count === input.length ? input : input.slice(0, count);
    const ref = { value: 0 };
    const prefix = xs.map(x => { ref.value += x; return ref.value; });
    return weightedChecksum(prefix);
  };
};
