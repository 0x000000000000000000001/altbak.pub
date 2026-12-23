// Imperative native implementation; preparation is outside the timed action.
export const makeAction = _size => () => count => {
  const m = count >> 1;
  const arr = new Int32Array(m);
  for (let i = 0; i < m; i++) arr[i] = (((i + 1) * 2) * 3 + 1) % 1000003;
  let acc = 0;
  for (let i = 0; i < m; i++) acc = (acc + ((arr[i] + arr[m - 1 - i]) % 1000003)) % 1000003;
  return acc;
};
