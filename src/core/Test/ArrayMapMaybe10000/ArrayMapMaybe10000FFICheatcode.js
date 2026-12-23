// Imperative native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const input = Array.from({ length: size }, (_, i) => i + 1);
  return count => {
    const out = [];
    for (let i = 0; i < count; i++) {
      const x = input[i];
      if (x % 3 !== 0) out.push(x * 2 + 1);
    }
    let total = 0;
    for (let i = 0; i < out.length; i++) total += (1 + (i & 1)) * out[i];
    return total;
  };
};
