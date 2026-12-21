// Imperative native implementation; preparation is outside the timed action.
export const makeAction = _size => () => count => {
  const stack = [count];
  let n = 3;
  while (stack.length > 0) {
    const m = stack.pop();
    if (m === 0) n = n + 1;
    else if (n === 0) { stack.push(m - 1); n = 1; }
    else { stack.push(m - 1, m); n = n - 1; }
  }
  return n;
};
