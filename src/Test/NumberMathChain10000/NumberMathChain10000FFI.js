// FP-style native implementation; preparation is outside the timed action.
const step = (i, acc) => {
  const x = i * 0.001 + 1.0;
  return acc + Math.sqrt(Math.abs(Math.sin(x)) + Math.abs(Math.cos(x)) + 1.0);
};
export const makeAction = _size => () => count => {
  let acc = 0.0;
  for (let i = 0; i < count; i++) acc = step(i, acc);
  return Math.floor(acc * 100.0);
};
