// FP-style native JS implementation; preparation is outside the timed action.

export const makeAction = (size) => () => {
  const indices = Array.from({ length: 1024 }, (_, i) => i);
  const initGrid = indices.map((i) => ((i * 17 + 3) % 5) < 2 ? 1 : 0);

  const stepGrid = (cur) =>
    indices.map((idx) => {
      const y = idx >> 5;
      const x = idx & 31;
      const rowUp = ((y - 1) & 31) << 5;
      const rowMid = y << 5;
      const rowDn = ((y + 1) & 31) << 5;
      const xm = (x - 1) & 31;
      const xp = (x + 1) & 31;
      const nb = cur[rowUp + xm]
        + cur[rowUp + x]
        + cur[rowUp + xp]
        + cur[rowMid + xm]
        + cur[rowMid + xp]
        + cur[rowDn + xm]
        + cur[rowDn + x]
        + cur[rowDn + xp];
      const self = cur[idx];
      return nb === 3 || (self === 1 && nb === 2) ? 1 : 0;
    });

  const sumGrid = (cur) =>
    indices.reduce((acc, i) => (acc + cur[i] * (i + 1)) % 1000003, 0);

  const genLoop = (g, maxG, cur) => {
    if (g >= maxG) {
      return sumGrid(cur);
    }
    return genLoop(g + 1, maxG, stepGrid(cur));
  };

  return (gens) => {
    const maxG = gens > 0 ? gens | 0 : 0;
    return genLoop(0, maxG, initGrid) | 0;
  };
};
