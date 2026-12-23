// Imperative native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const input = Array.from({ length: size }, (_, i) => i + 1);
  return count => {
    const out = new Array(count);
    let acc = 0;
    for (let i = 0; i < count; i++) {
      acc += input[i];
      out[i] = acc;
    }
    let total = 0;
    for (let i = 0; i < count; i++) total += (1 + (i & 1)) * out[i];
    return total;
  };
};
