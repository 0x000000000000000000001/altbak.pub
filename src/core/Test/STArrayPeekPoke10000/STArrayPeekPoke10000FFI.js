// FP-style native implementation; preparation is outside the timed action.
const weightedChecksum = values => values.reduce((t, v, i) => t + (1 + (i % 2)) * v, 0);
export const makeAction = size => () => {
  const input = Array.from({ length: size }, (_, i) => i + 1);
  return count => {
    const arr = input.slice(0, count);
    const peek = i => () => (i >= 0 && i < arr.length ? arr[i] : null);
    const poke = (i, v) => () => { if (i >= 0 && i < arr.length) arr[i] = v; };
    for (let i = 0; i < count; i++) {
      const v = peek(i)();
      if (v !== null) poke(i, v + 1)();
    }
    return weightedChecksum(arr);
  };
};
