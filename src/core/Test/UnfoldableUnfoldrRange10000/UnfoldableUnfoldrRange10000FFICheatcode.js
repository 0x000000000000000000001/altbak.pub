// Imperative native implementation; preparation is outside the timed action.
export const makeAction = _size => () => count => {
  const arr = new Array(count);
  for (let i = 0; i < count; i++) arr[i] = i + 1;
  let total = 0;
  for (let i = 0; i < count; i++) total += (1 + (i & 1)) * arr[i];
  return total;
};
