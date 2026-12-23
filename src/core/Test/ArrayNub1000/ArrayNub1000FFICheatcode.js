// Imperative native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const input = Array.from({ length: size }, (_, i) => (i * 37 + 13) % 251);
  return count => {
    const seen = new Set();
    const out = [];
    for (let i = 0; i < count; i++) {
      const v = input[i];
      if (!seen.has(v)) { seen.add(v); out.push(v); }
    }
    let total = 0;
    for (let i = 0; i < out.length; i++) total += (1 + (i & 1)) * out[i];
    return total;
  };
};
