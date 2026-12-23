export const makeAction = size => () => {
  const deltas = Array.from({ length: size }, (_, i) => {
    const k1 = "sym_" + ((i * 11 + 3) % 503);
    const v1 = (i % 17) + 1;
    const k2 = "sym_" + ((i * 7 + 1) % 503);
    const v2 = (i % 13) + 1;
    return k1 === k2 ? [[k2, v2]] : [[k1, v1], [k2, v2]];
  });
  return count => {
    const merged = new Map();
    for (let i = 0; i < count; i++) {
      for (const [k, v] of deltas[i]) merged.set(k, (merged.get(k) || 0) + v);
    }
    let total = 0;
    for (const v of merged.values()) total = (total + v) % 1000000007;
    return total + merged.size;
  };
};
