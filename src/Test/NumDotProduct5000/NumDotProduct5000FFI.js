// FP-style native JS implementation; preparation is outside the timed action.

export const makeAction = (size) => () => {
  const mod = (a, b) => {
    const r = a % b;
    return r < 0 ? r + b : r;
  };
  const at = (xs, i) => (i >= 0 && i < xs.length ? xs[i] : 0.0);
  const dotStep = (acc, a, b) => ({
    dot: acc.dot + a * b,
    sx: acc.sx + a * a,
    sy: acc.sy + b * b,
  });
  const dotAndNorm = (xs, ys) => {
    const n = xs.length;
    let acc = { dot: 0.0, sx: 0.0, sy: 0.0 };
    for (let i = 0; i < n; i++) {
      acc = dotStep(acc, at(xs, i), at(ys, i));
    }
    return acc.dot / (Math.sqrt(acc.sx) * Math.sqrt(acc.sy) + 1.0) + acc.dot * 0.001;
  };
  const taxStep = (rate, acc, a) => (acc + a * rate) + 0.25;
  const taxedSum = (rate, xs) => {
    const n = xs.length;
    let acc = 0.0;
    for (let i = 0; i < n; i++) {
      acc = taxStep(rate, acc, at(xs, i));
    }
    return acc;
  };

  const xs = [];
  const ys = [];
  for (let i = 0; i < size; i++) {
    xs.push(mod(i * 17 + 3, 97) * 0.125 + 0.5);
    ys.push(mod(i * 31 + 7, 89) * 0.125 + 0.25);
  }

  return (count) => {
    const a = count === xs.length ? xs : xs.slice(0, count);
    const b = count === ys.length ? ys : ys.slice(0, count);
    const r1 = dotAndNorm(a, b);
    const r2 = dotAndNorm(b, a);
    const r3 = taxedSum(1.07, a) + taxedSum(1.13, b);
    const v = Math.floor((r1 + r2 + r3 * 0.01) * 100.0);
    return mod(v, 1000003) | 0;
  };
};
