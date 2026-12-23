// FP-style native implementation; preparation is outside the timed action.
const mix32 = (h, x) => {
  const h1 = ((h ^ x) * 16777619) | 0;
  const h2 = (h1 << 13) | (h1 >>> 19);
  return (((h2 * 5 + 386429219) | 0) ^ (h2 >>> 16)) | 0;
};
export const makeAction = size => () => {
  const xs = Array.from({ length: size }, (_, i) => (((i * -1640531535) | 0) ^ ((i * 31 + 17) | 0)) | 0);
  return _count => xs.reduce(mix32, -2128831035) & 2147483647;
};
