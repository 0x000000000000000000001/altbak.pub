// FP-style native implementation; preparation is outside the timed action.
const calc5 = (a, b, c, d, e) => (a * 3 + b * 2 + c - d + e) % 1000003;
const apply5 = (f, a, b, c, d, e) => f(a, b, c, d, e);
export const makeAction = _size => () => count => {
  let acc = 1;
  for (let i = 0; i < count; i++) {
    acc = apply5(calc5, acc, i + 1, i % 17, i % 7, (i % 13) + 1);
  }
  return acc;
};
