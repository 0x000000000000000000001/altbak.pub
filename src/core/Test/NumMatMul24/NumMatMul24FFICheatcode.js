// Imperative native JS implementation; preparation is outside the timed action.

export const makeAction = (size) => () => {
  const n0 = size > 0 ? size | 0 : 0;
  const total = n0 * n0;
  const a = new Float64Array(total);
  const b = new Float64Array(total);
  for (let i = 0; i < total; i++) {
    a[i] = ((i * 13 + 5) % 23) * 0.25;
    b[i] = ((i * 19 + 7) % 29) * 0.25;
  }

  return (count) => {
    const n = count < 0 ? 0 : (count > n0 ? n0 : count | 0);
    const cRow = new Float64Array(n);
    let s = 0.0;
    for (let i = 0; i < n; i++) {
      cRow.fill(0.0);
      const rowI = i * n;
      for (let k = 0; k < n; k++) {
        const aik = a[rowI + k];
        const rowK = k * n;
        for (let j = 0; j < n; j++) {
          cRow[j] += aik * b[rowK + j];
        }
      }
      for (let j = 0; j < n; j++) {
        s += cRow[j];
      }
    }
    let r = Math.floor(s * 10.0) % 1000003;
    if (r < 0) r += 1000003;
    return r | 0;
  };
};
