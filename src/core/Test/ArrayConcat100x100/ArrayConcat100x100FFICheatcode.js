// Imperative native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const chunks = Array.from({ length: size }, (_, i) =>
    Array.from({ length: 100 }, (_, j) => i * 100 + j + 1));
  return count => {
    let totalLen = 0;
    for (let i = 0; i < count; i++) totalLen += chunks[i].length;
    const flat = new Array(totalLen);
    let pos = 0;
    for (let i = 0; i < count; i++) {
      const ch = chunks[i];
      for (let j = 0; j < ch.length; j++) flat[pos++] = ch[j];
    }
    let total = 0;
    for (let i = 0; i < flat.length; i++) total += (1 + (i & 1)) * flat[i];
    return total;
  };
};
