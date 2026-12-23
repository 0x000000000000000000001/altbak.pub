// Imperative native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const xs = new Int32Array(size);
  for (let i = 0; i < size; i++) xs[i] = (((i * -1640531535) | 0) ^ ((i * 31 + 17) | 0)) | 0;
  return count => {
    let h = -2128831035;
    for (let i = 0; i < count; i++) {
      const h1 = ((h ^ xs[i]) * 16777619) | 0;
      const h2 = (h1 << 13) | (h1 >>> 19);
      h = (((h2 * 5 + 386429219) | 0) ^ (h2 >>> 16)) | 0;
    }
    return h & 2147483647;
  };
};
