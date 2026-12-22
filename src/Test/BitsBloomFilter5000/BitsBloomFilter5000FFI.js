// FP-style native JS implementation; preparation is outside the timed action.

export const makeAction = (_size) => () => {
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
  const h1 = (x) => {
    const v = ((Math.imul(x, 26543) + 17) | 0) ^ (x >>> 4);
    return mod(v | 0, 16384);
  };
  const h2 = (x) => {
    const v = ((Math.imul(x, 15973) + 97) | 0) ^ (x >>> 6);
    return mod(v | 0, 16384);
  };
  const h3 = (x) => {
    const v = ((Math.imul(x, 31337) + 53) | 0) ^ (x >>> 3);
    return mod(v | 0, 16384);
  };
  const setBit = (pos, words) => {
    const wIdx = pos >>> 4;
    const mask = 1 << (pos & 15);
    const cur = peekOr(wIdx, words);
    poke(wIdx, cur | mask, words);
  };
  const getBit = (pos, words) => {
    const wIdx = pos >>> 4;
    const mask = 1 << (pos & 15);
    const cur = peekOr(wIdx, words);
    return (cur & mask) !== 0;
  };
  const queryStep = (limit, words, st) => {
    if (st.i >= limit) {
      return { done: true, val: st.hits };
    }
    const b1 = getBit(h1(st.i), words);
    const b2 = b1 ? getBit(h2(st.i), words) : false;
    const b3 = b2 ? getBit(h3(st.i), words) : false;
    const hits = b3 ? st.hits + 1 : st.hits;
    return { done: false, st: { i: st.i + 1, hits } };
  };
  const runBloom = (n) =>
    runST(() => {
      const words = new Array(1024).fill(0);
      for (let i = 0; i < n; i++) {
        const key = i * 2;
        setBit(h1(key), words);
        setBit(h2(key), words);
        setBit(h3(key), words);
      }
      const limit = n * 2;
      let st = { i: 0, hits: 0 };
      for (;;) {
        const step = queryStep(limit, words, st);
        if (step.done) return step.val;
        st = step.st;
      }
    });

  return (count) => runBloom(count) | 0;
};
