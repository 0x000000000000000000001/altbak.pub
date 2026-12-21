// Imperative native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const input = Array.from({ length: size }, (_, i) => i + 1);
  return count => {
    const out = new Array(count);
    for (let i = 0; i < count; i++) {
      const x = input[i];
      if (x <= 0) return -1;
      out[i] = x + (i % 7);
    }
    let total = 0;
    for (let i = 0; i < count; i++) total += (1 + (i & 1)) * out[i];
    return total;
  };
};
