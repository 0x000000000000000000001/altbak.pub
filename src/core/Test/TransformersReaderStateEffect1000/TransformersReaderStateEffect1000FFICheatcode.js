// Imperative native implementation; preparation is outside the timed action.
export const makeAction = _size => () => count => {
  let st = 1, ref = 7;
  const mul = 1103515245, bias = 12345, mask = 1048575;
  for (let i = 0; i < count; i++) {
    st = (Math.imul(st, mul) + bias + i) & mask;
    if ((i & 3) === 0) ref = (ref + st) & mask;
  }
  return (st + ref) & mask;
};
