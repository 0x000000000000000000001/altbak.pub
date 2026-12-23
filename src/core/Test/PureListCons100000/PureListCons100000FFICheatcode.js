// Imperative native implementation; preparation is outside the timed action.
export const makeAction = _size => () => count => {
  let list = null;
  for (let n = count; n > 0; n--) {
    list = { head: (n % 1000) + 1, tail: list };
  }
  let total = 0;
  let idx = 0;
  for (let cur = list; cur !== null; cur = cur.tail) {
    total += (1 + (idx & 1)) * cur.head;
    idx++;
  }
  return total;
};
