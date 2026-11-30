// Imperative native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const sa = new Int32Array(size), sb = new Int32Array(size), sc = new Int32Array(size);
  for (let i = 0; i < size; i++) {
    sa[i] = (i * 7 + 3) % 19 + 1;
    sb[i] = (i * 13 + 5) % 97;
    sc[i] = (i * 29 + 11) % 251;
  }
  return count => {
    let acc = 7;
    for (let k = 10; k > 0; k--) {
      let x = acc + k;
      for (let i = 0; i < count; i++) x = ((x * sa[i] + sb[i]) ^ sc[i]) & 1048575;
      acc = (acc + x) % 1000003;
    }
    return acc;
  };
};
