// Imperative native JS implementation; preparation is outside the timed action.

export const makeAction = (size) => () => {
  const n0 = size > 0 ? size | 0 : 0;
  const px = new Float64Array(n0);
  const py = new Float64Array(n0);
  for (let i = 0; i < n0; i++) {
    const cl = i % 8;
    px[i] = (cl % 4) * 10.0 + (((i * 37 + 11) % 29) - 14) * 0.25;
    py[i] = (cl >> 2) * 10.0 + (((i * 53 + 7) % 29) - 14) * 0.25;
  }

  return (count) => {
    const lim = count < 0 ? 0 : (count > n0 ? n0 : count | 0);
    const cx = new Float64Array(8);
    const cy = new Float64Array(8);
    for (let c = 0; c < 8; c++) {
      const idx = c * 19;
      cx[c] = idx < lim ? px[idx] : 0.0;
      cy[c] = idx < lim ? py[idx] : 0.0;
    }

    const sx = new Float64Array(8);
    const sy = new Float64Array(8);
    const cnt = new Int32Array(8);

    for (let it = 0; it < 15; it++) {
      sx.fill(0.0);
      sy.fill(0.0);
      cnt.fill(0);
      for (let i = 0; i < lim; i++) {
        const x = px[i];
        const y = py[i];
        let best = 0;
        let bestD = 1.0e18;
        for (let c = 0; c < 8; c++) {
          const dx = x - cx[c];
          const dy = y - cy[c];
          const d = dx * dx + dy * dy;
          if (d < bestD) {
            bestD = d;
            best = c;
          }
        }
        sx[best] += x;
        sy[best] += y;
        cnt[best]++;
      }
      for (let c = 0; c < 8; c++) {
        if (cnt[c] > 0) {
          const inv = 1.0 / cnt[c];
          cx[c] = sx[c] * inv;
          cy[c] = sy[c] * inv;
        }
      }
    }

    let s = 0.0;
    for (let c = 0; c < 8; c++) {
      s = (s + cx[c] * (c + 1)) + cy[c] * 2.0;
    }
    let r = (Math.floor(s * 100.0) + 1000003) % 1000003;
    if (r < 0) r += 1000003;
    return r | 0;
  };
};
