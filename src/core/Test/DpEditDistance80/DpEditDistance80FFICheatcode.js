// Imperative native JS implementation; preparation is outside the timed action.

export const makeAction = (size) => () => {
  const len = size > 0 ? size | 0 : 0;
  const a = new Int32Array(len);
  const b = new Int32Array(len);
  const c = new Int32Array(len);
  for (let i = 0; i < len; i++) {
    a[i] = 97 + ((i * 5 + 7) % 13);
    b[i] = 97 + ((i * 9 + 7) % 13);
    c[i] = 97 + ((i * 11 + 7) % 13);
  }

  const editDist = (x, y, m, buf0, buf1) => {
    let p0 = buf0;
    let p1 = buf1;
    for (let j = 0; j <= m; j++) {
      p0[j] = j;
    }
    for (let i = 1; i <= m; i++) {
      p1[0] = i;
      const ca = x[i - 1];
      let left = i;
      for (let j = 1; j <= m; j++) {
        const diag = p0[j - 1];
        let cost;
        if (ca === y[j - 1]) {
          cost = diag;
        } else {
          const up = p0[j];
          let mn = diag < up ? diag : up;
          if (left < mn) {
            mn = left;
          }
          cost = mn + 1;
        }
        p1[j] = cost;
        left = cost;
      }
      const tmp = p0;
      p0 = p1;
      p1 = tmp;
    }
    return p0[m];
  };

  return (count) => {
    const k = count < 0 ? 0 : (count > len ? len : count | 0);
    const prev = new Int32Array(k + 1);
    const curr = new Int32Array(k + 1);
    const d1 = editDist(a, b, k, prev, curr);
    const d2 = editDist(b, c, k, prev, curr);
    const d3 = editDist(a, c, k, prev, curr);
    return (d1 * 10000 + d2 * 100 + d3) | 0;
  };
};
