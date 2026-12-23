// Imperative native JS implementation; preparation is outside the timed action.

export const makeAction = (_size) => () => {
  return (count) => {
    const words = new Uint32Array(512);
    for (let i = 0; i < count; i++) {
      const k = i << 1;
      const p1 = ((Math.imul(k, 26543) + 17) ^ (k >>> 4)) & 16383;
      const p2 = ((Math.imul(k, 15973) + 97) ^ (k >>> 6)) & 16383;
      const p3 = ((Math.imul(k, 31337) + 53) ^ (k >>> 3)) & 16383;
      words[p1 >>> 5] |= 1 << (p1 & 31);
      words[p2 >>> 5] |= 1 << (p2 & 31);
      words[p3 >>> 5] |= 1 << (p3 & 31);
    }
    let hits = 0;
    const limit = count << 1;
    for (let i = 0; i < limit; i++) {
      const p1 = ((Math.imul(i, 26543) + 17) ^ (i >>> 4)) & 16383;
      if ((words[p1 >>> 5] & (1 << (p1 & 31))) === 0) continue;
      const p2 = ((Math.imul(i, 15973) + 97) ^ (i >>> 6)) & 16383;
      if ((words[p2 >>> 5] & (1 << (p2 & 31))) === 0) continue;
      const p3 = ((Math.imul(i, 31337) + 53) ^ (i >>> 3)) & 16383;
      if ((words[p3 >>> 5] & (1 << (p3 & 31))) !== 0) {
        hits++;
      }
    }
    return hits | 0;
  };
};
