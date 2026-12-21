// Imperative native implementation; preparation is outside the timed action.
export const makeAction = _size => () => count => {
  let total = 0;
  for (let r = 10; r > 0; r--) {
    let x = r;
    for (let k = count; k > 0; k--) {
      x = (x + k) % 1000003;
      x = (x * 2 + 1) % 1000003;
      x = (x + k) % 1000003;
    }
    total += x;
  }
  return total;
};
