// Imperative native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const xs = new Int32Array(size);
  for (let i = 0; i < size; i++) xs[i] = i + 1;
  return count => {
    const out1 = new Int32Array(count);
    let ok1 = true;
    for (let i = 0; i < count; i++) {
      if (xs[i] > 2000) { ok1 = false; break; }
      out1[i] = xs[i] * 3 + 1;
    }
    let s1 = -1;
    if (ok1) {
      s1 = 0;
      for (let i = 0; i < count; i++) s1 = (s1 + out1[i]) % 1000003;
    }
    let ok2 = true;
    for (let i = 0; i < count; i++) {
      if (xs[i] > 950) { ok2 = false; break; }
    }
    return s1 + (ok2 ? count : 77);
  };
};
