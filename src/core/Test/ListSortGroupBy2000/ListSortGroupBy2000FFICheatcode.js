// Imperative native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const xs = new Int32Array(size);
  for (let i = 0; i < size; i++) xs[i] = ((i + 1) * 73 + 19) % 199;
  return count => {
    const buf = xs.slice(0, count);
    buf.sort();
    let acc = 0, i = 0;
    while (i < count) {
      const v = buf[i];
      let j = i + 1;
      while (j < count && buf[j] === v) j++;
      acc = (acc * 31 + v * (j - i)) % 1000003;
      i = j;
    }
    return acc;
  };
};
