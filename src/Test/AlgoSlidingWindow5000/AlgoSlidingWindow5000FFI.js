// FP-style native JS implementation; preparation is outside the timed action.

export const makeAction = (size) => () => {
  const mod = (a, b) => {
    const r = a % b;
    return r < 0 ? r + b : r;
  };
  const runST = (f) => f();
  const peekOr = (idx, arr) => (idx >= 0 && idx < arr.length ? arr[idx] : 0);
  const poke = (idx, val, arr) => {
    if (idx >= 0 && idx < arr.length) {
      arr[idx] = val;
    }
  };

  const popBack = (xs, hd, tl, v, deq) => {
    if (tl <= hd) return tl;
    const idx = peekOr(tl - 1, deq);
    if (peekOr(idx, xs) <= v) {
      return popBack(xs, hd, tl - 1, v, deq);
    }
    return tl;
  };

  const swStep = (k, n, xs, deq, st) => {
    if (st.i >= n) {
      return { done: true, val: st.acc };
    }
    const v = peekOr(st.i, xs);
    let hd1 = st.hd;
    if (st.hd < st.tl) {
      const front = peekOr(st.hd, deq);
      if (front <= st.i - k) {
        hd1 = st.hd + 1;
      }
    }
    const tl1 = popBack(xs, hd1, st.tl, v, deq);
    poke(tl1, st.i, deq);
    const tl2 = tl1 + 1;
    let acc = st.acc;
    if (st.i >= k - 1) {
      const bestIdx = peekOr(hd1, deq);
      acc = mod(acc + peekOr(bestIdx, xs), 1000003);
    }
    return { done: false, st: { i: st.i + 1, hd: hd1, tl: tl2, acc } };
  };

  const slidingWindowMax = (k, xs) =>
    runST(() => {
      const n = xs.length;
      const deq = new Array(n).fill(0);
      let st = { i: 0, hd: 0, tl: 0, acc: 0 };
      for (;;) {
        const step = swStep(k, n, xs, deq, st);
        if (step.done) return step.val;
        st = step.st;
      }
    });

  const popLoop = (heights, i, h, sp, best, stk) => {
    if (sp <= 0) return { sp, best };
    const topIdx = peekOr(sp - 1, stk);
    const topH = peekOr(topIdx, heights);
    if (topH > h) {
      const sp1 = sp - 1;
      const width = sp1 === 0 ? i : i - peekOr(sp1 - 1, stk) - 1;
      const area = topH * width;
      const nextBest = area > best ? area : best;
      return popLoop(heights, i, h, sp1, nextBest, stk);
    }
    return { sp, best };
  };

  const lrStep = (n, heights, stk, st) => {
    if (st.i > n) {
      return { done: true, val: st.best };
    }
    const h = st.i < n ? peekOr(st.i, heights) : 0;
    const res = popLoop(heights, st.i, h, st.sp, st.best, stk);
    poke(res.sp, st.i, stk);
    return { done: false, st: { i: st.i + 1, sp: res.sp + 1, best: res.best } };
  };

  const largestRect = (heights) =>
    runST(() => {
      const n = heights.length;
      const stk = new Array(n + 1).fill(0);
      let st = { i: 0, sp: 0, best: 0 };
      for (;;) {
        const step = lrStep(n, heights, stk, st);
        if (step.done) return step.val;
        st = step.st;
      }
    });

  const xs = [];
  for (let i = 0; i < size; i++) {
    xs.push(1 + mod(i * 73 + 19, 1000));
  }

  return (count) => {
    const arr = count === xs.length ? xs : xs.slice(0, count);
    const s1 = slidingWindowMax(64, arr);
    const s2 = largestRect(arr);
    return mod(s1 + s2, 1000003) | 0;
  };
};
