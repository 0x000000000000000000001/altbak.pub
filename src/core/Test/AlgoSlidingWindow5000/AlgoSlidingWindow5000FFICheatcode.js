// Imperative native JS implementation; preparation is outside the timed action.

export const makeAction = (size) => () => {
  const n0 = size > 0 ? size | 0 : 0;
  const xs = new Int32Array(n0);
  for (let i = 0; i < n0; i++) {
    xs[i] = 1 + ((i * 73 + 19) % 1000);
  }

  return (count) => {
    const lim = count < 0 ? 0 : (count > n0 ? n0 : count | 0);
    const deq = new Int32Array(lim);
    let hd = 0;
    let tl = 0;
    let s1 = 0;
    for (let i = 0; i < lim; i++) {
      const v = xs[i];
      if (hd < tl && deq[hd] <= i - 64) {
        hd++;
      }
      while (tl > hd && xs[deq[tl - 1]] <= v) {
        tl--;
      }
      deq[tl++] = i;
      if (i >= 63) {
        s1 = (s1 + xs[deq[hd]]) % 1000003;
      }
    }

    const stk = new Int32Array(lim + 1);
    let sp = 0;
    let best = 0;
    for (let i = 0; i <= lim; i++) {
      const h = i < lim ? xs[i] : 0;
      while (sp > 0 && xs[stk[sp - 1]] > h) {
        sp--;
        const th = xs[stk[sp]];
        const width = sp > 0 ? i - stk[sp - 1] - 1 : i;
        const area = th * width;
        if (area > best) best = area;
      }
      stk[sp++] = i;
    }
    return ((s1 + best) % 1000003) | 0;
  };
};
