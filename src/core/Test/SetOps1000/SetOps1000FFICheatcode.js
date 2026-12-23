// Imperative native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const as = new Int32Array(size), bs = new Int32Array(size), qs = new Int32Array(size);
  for (let i = 0; i < size; i++) {
    as[i] = (i * 37 + 11) % 1500;
    bs[i] = 500 + ((i * 43 + 7) % 1500);
    qs[i] = (i * 29) % 2200;
  }
  return count => {
    const sa = new Uint8Array(2200), sb = new Uint8Array(2200);
    for (let i = 0; i < count; i++) { sa[as[i]] = 1; sb[bs[i]] = 1; }
    let suSize = 0, s1 = 0, s2 = 0;
    for (let x = 0; x < 2200; x++) {
      if (sa[x] || sb[x]) suSize++;
      if (sa[x]) {
        if (sb[x]) s1 = (s1 + x) % 1000003;
        else s2 = (s2 + x) % 1000003;
      }
    }
    let hits = 0;
    for (let i = 0; i < count; i++) {
      const x = qs[i];
      if (sa[x] || sb[x]) hits++;
    }
    return (hits * 13 + s1 + s2 + suSize) % 1000003;
  };
};
