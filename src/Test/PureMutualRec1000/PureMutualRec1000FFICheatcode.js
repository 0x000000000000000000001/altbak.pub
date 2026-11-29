// Imperative native implementation; preparation is outside the timed action.
export const makeAction = _size => () => count => {
  let total = 0;
  for (let r = 10; r > 0; r--) {
    let acc = r;
    let state = 0;
    for (let n = count; n > 0; n--) {
      if (state === 0) { acc = (acc + n) % 1000003; state = 1; }
      else if (state === 1) { acc = (acc + n * 2 + 1) % 1000003; state = 2; }
      else { acc = (acc + (n % 17) + 3) % 1000003; state = 0; }
    }
    total += acc;
  }
  return total;
};
