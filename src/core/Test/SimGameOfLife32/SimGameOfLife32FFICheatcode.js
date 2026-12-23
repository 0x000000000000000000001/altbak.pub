// Imperative native JS implementation; preparation is outside the timed action.

export const makeAction = (size) => () => {
  const initGrid = new Uint8Array(1024);
  for (let i = 0; i < 1024; i++) {
    initGrid[i] = ((i * 17 + 3) % 5) < 2 ? 1 : 0;
  }

  return (gens) => {
    const maxG = gens > 0 ? gens | 0 : 0;
    let cur = new Uint8Array(initGrid);
    let nxt = new Uint8Array(1024);
    for (let g = 0; g < maxG; g++) {
      for (let y = 0; y < 32; y++) {
        const ym = ((y - 1) & 31) << 5;
        const y0 = y << 5;
        const yp = ((y + 1) & 31) << 5;
        for (let x = 0; x < 32; x++) {
          const xm = (x - 1) & 31;
          const xp = (x + 1) & 31;
          const nb = cur[ym + xm] + cur[ym + x] + cur[ym + xp]
            + cur[y0 + xm] + cur[y0 + xp]
            + cur[yp + xm] + cur[yp + x] + cur[yp + xp];
          const idx = y0 + x;
          nxt[idx] = nb === 3 || (cur[idx] === 1 && nb === 2) ? 1 : 0;
        }
      }
      const tmp = cur;
      cur = nxt;
      nxt = tmp;
    }
    let acc = 0;
    for (let i = 0; i < 1024; i++) {
      acc = (acc + cur[i] * (i + 1)) % 1000003;
    }
    return acc | 0;
  };
};
