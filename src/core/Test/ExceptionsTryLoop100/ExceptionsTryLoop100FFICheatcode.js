// Imperative native implementation; preparation is outside the timed action.
export const makeAction = _size => () => count => {
  let acc = 0;
  for (let i = 1; i <= count; i++) {
    try { acc = acc + i; } catch (_e) {}
  }
  return acc;
};
