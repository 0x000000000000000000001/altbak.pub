// Imperative native implementation; preparation is outside the timed action.
export const makeAction = _size => () => count => {
  let a = 1, b = 2;
  for (let i = 0; i < count; i++) {
    if (a < 0) return -1;
    const na = (a + b + i) % 1000003;
    const nb = (b * 3 + a + 1) % 1000003;
    a = na;
    b = nb;
  }
  return (a * 7 + b * 13) % 1000003;
};
