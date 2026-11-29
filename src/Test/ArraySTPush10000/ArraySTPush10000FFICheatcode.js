// Imperative native implementation; preparation is outside the timed action.
export const makeAction = _size => () => count => {
  const arr = [];
  for (let i = 1; i <= count; i++) arr.push(i);
  let total = 0;
  for (let i = 0; i < arr.length; i++) total += (1 + (i & 1)) * arr[i];
  return total;
};
