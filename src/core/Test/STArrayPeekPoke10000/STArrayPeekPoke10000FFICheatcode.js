// Imperative native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const input = Array.from({ length: size }, (_, i) => i + 1);
  return count => {
    const arr = input.slice(0, count);
    for (let i = 0; i < count; i++) arr[i] = arr[i] + 1;
    let total = 0;
    for (let i = 0; i < count; i++) total += (1 + (i & 1)) * arr[i];
    return total;
  };
};
