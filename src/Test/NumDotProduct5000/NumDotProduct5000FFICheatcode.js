// Imperative native JS implementation; preparation is outside the timed action.

export const makeAction = (size) => () => {
  const n0 = size > 0 ? size | 0 : 0;
  const xs = new Float64Array(n0);
  const ys = new Float64Array(n0);
  for (let i = 0; i < n0; i++) {
    xs[i] = ((i * 17 + 3) % 97) * 0.125 + 0.5;
    ys[i] = ((i * 31 + 7) % 89) * 0.125 + 0.25;
  }

  return (count) => {
    const lim = count < 0 ? 0 : (count > n0 ? n0 : count | 0);
    let dot1 = 0.0;
    let sx1 = 0.0;
    let sy1 = 0.0;
    for (let i = 0; i < lim; i++) {
      const av = xs[i];
      const bv = ys[i];
      dot1 += av * bv;
      sx1 += av * av;
      sy1 += bv * bv;
    }
    const r1 = dot1 / (Math.sqrt(sx1) * Math.sqrt(sy1) + 1.0) + dot1 * 0.001;

    let dot2 = 0.0;
    let sx2 = 0.0;
    let sy2 = 0.0;
    for (let i = 0; i < lim; i++) {
      const av = ys[i];
      const bv = xs[i];
      dot2 += av * bv;
      sx2 += av * av;
      sy2 += bv * bv;
    }
    const r2 = dot2 / (Math.sqrt(sx2) * Math.sqrt(sy2) + 1.0) + dot2 * 0.001;

    let t1 = 0.0;
    for (let i = 0; i < lim; i++) {
      t1 = (t1 + xs[i] * 1.07) + 0.25;
    }
    let t2 = 0.0;
    for (let i = 0; i < lim; i++) {
      t2 = (t2 + ys[i] * 1.13) + 0.25;
    }
    const r3 = t1 + t2;
    const v = Math.floor((r1 + r2 + r3 * 0.01) * 100.0);
    let r = v % 1000003;
    if (r < 0) r += 1000003;
    return r | 0;
  };
};
