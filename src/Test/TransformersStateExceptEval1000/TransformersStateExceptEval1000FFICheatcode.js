// Imperative native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const ops = new Int32Array(size);
  for (let i = 0; i < size; i++) ops[i] = (i * 37 + 13) % 997;
  return count => {
    let r0 = 42, r1 = 43, acc = 0;
    for (let i = 0; i < count; i++) {
      const op = ops[i];
      const kind = op % 5;
      if (kind === 0) {
        const nr0 = (r0 + op * 3 + 7) % 1000003;
        acc = (acc + r0) % 1000003;
        r0 = nr0;
      } else if (kind === 1) {
        const nr1 = (r1 + r0 + 11) % 1000003;
        acc = (acc + r1) % 1000003;
        r1 = nr1;
      } else if (kind === 2) {
        r0 = (r0 * 3 + r1 + 1) % 1000003;
      } else if (kind === 3) {
        acc = (acc + (op % 15 === 3 ? 17 : op)) % 1000003;
      } else {
        const t = r0;
        acc = (acc + r0 + r1) % 1000003;
        r0 = r1;
        r1 = t;
      }
    }
    return (acc + r0 * 7 + r1 * 13) % 1000003;
  };
};
