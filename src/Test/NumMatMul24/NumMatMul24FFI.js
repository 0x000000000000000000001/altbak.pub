// FP-style native JS implementation; preparation is outside the timed action.

export const makeAction = (size) => () => {
  const mod = (a, b) => {
    const r = a % b;
    return r < 0 ? r + b : r;
  };
  const runST = (f) => f();
  const peekNum = (idx, arr) => (idx >= 0 && idx < arr.length ? arr[idx] : 0.0);
  const pokeNum = (idx, val, arr) => {
    if (idx >= 0 && idx < arr.length) arr[idx] = val;
  };

  const jLoop = (j, n, rowI, rowK, aik, b, c) => {
    if (j >= n) return;
    const old = peekNum(rowI + j, c);
    pokeNum(rowI + j, old + aik * peekNum(rowK + j, b), c);
    jLoop(j + 1, n, rowI, rowK, aik, b, c);
  };

  const kLoop = (i, k, n, rowI, a, b, c) => {
    if (k >= n) return;
    const aik = peekNum(rowI + k, a);
    jLoop(0, n, rowI, k * n, aik, b, c);
    kLoop(i, k + 1, n, rowI, a, b, c);
  };

  const iLoop = (i, n, a, b, c) => {
    if (i >= n) return;
    kLoop(i, 0, n, i * n, a, b, c);
    iLoop(i + 1, n, a, b, c);
  };

  const sumMat = (total, c) => {
    let acc = 0.0;
    for (let idx = 0; idx < total; idx++) {
      acc += peekNum(idx, c);
    }
    return acc;
  };

  const matMul = (n, a, b) =>
    runST(() => {
      const c = new Array(n * n).fill(0.0);
      iLoop(0, n, a, b, c);
      return sumMat(n * n, c);
    });

  const total = size * size;
  const a = [];
  const b = [];
  for (let i = 0; i < total; i++) {
    a.push(mod(i * 13 + 5, 23) * 0.25);
    b.push(mod(i * 19 + 7, 29) * 0.25);
  }

  return (count) => {
    const ct = count * count;
    const sa = ct === a.length ? a : a.slice(0, ct);
    const sb = ct === b.length ? b : b.slice(0, ct);
    const s = matMul(count, sa, sb);
    return mod(Math.floor(s * 10.0), 1000003) | 0;
  };
};
