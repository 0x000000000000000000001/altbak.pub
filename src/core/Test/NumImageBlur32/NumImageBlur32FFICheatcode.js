// Imperative native JS implementation; preparation is outside the timed action.

export const makeAction = (size) => () => {
  const n0 = size > 0 ? size | 0 : 0;
  const total = n0 * n0;
  const src = new Int32Array(total);
  for (let i = 0; i < total; i++) {
    src[i] = (i * 53 + 17) % 256;
  }

  return (count) => {
    const sz = count < 0 ? 0 : (count > n0 ? n0 : count | 0);
    const ct = sz * sz;
    const blur = new Int32Array(ct);
    const lim = sz - 1;
    for (let y = 1; y < lim; y++) {
      const r0 = (y - 1) * sz;
      const r1 = y * sz;
      const r2 = (y + 1) * sz;
      for (let x = 1; x < lim; x++) {
        blur[r1 + x] = (
          src[r0 + x - 1] + (src[r0 + x] << 1) + src[r0 + x + 1] +
          (src[r1 + x - 1] << 1) + (src[r1 + x] << 2) + (src[r1 + x + 1] << 1) +
          src[r2 + x - 1] + (src[r2 + x] << 1) + src[r2 + x + 1]
        ) >> 4;
      }
    }

    let acc = 0;
    for (let y = 1; y < lim; y++) {
      const r0 = (y - 1) * sz;
      const r1 = y * sz;
      const r2 = (y + 1) * sz;
      for (let x = 1; x < lim; x++) {
        let gx = (blur[r0 + x + 1] + (blur[r1 + x + 1] << 1) + blur[r2 + x + 1]) -
          (blur[r0 + x - 1] + (blur[r1 + x - 1] << 1) + blur[r2 + x - 1]);
        let gy = (blur[r2 + x - 1] + (blur[r2 + x] << 1) + blur[r2 + x + 1]) -
          (blur[r0 + x - 1] + (blur[r0 + x] << 1) + blur[r0 + x + 1]);
        if (gx < 0) gx = -gx;
        if (gy < 0) gy = -gy;
        acc = (acc * 3 + gx + gy) % 1000003;
      }
    }
    return acc | 0;
  };
};
