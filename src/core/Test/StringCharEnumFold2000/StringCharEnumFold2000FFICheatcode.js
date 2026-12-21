// Imperative native implementation; preparation is outside the timed action.
export const makeAction = reps => () => {
  const big = "Hello_World_0123_éàü_PureScript_".repeat(reps);
  return _count => {
    const n = big.length;
    const codes = new Uint16Array(n);
    for (let i = 0; i < n; i++) {
      const c = big.charCodeAt(i);
      codes[i] = (c >= 97 && c <= 122) ? c - 32 : (c >= 65 && c <= 90) ? c + 32 : (c >= 224 && c <= 246) ? c - 32 : c;
    }
    let hash = 0;
    for (let i = 0; i < n; i++) hash = (hash * 31 + codes[i]) % 1000003;
    return (hash + n) % 1000003;
  };
};
