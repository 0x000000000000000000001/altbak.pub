// Imperative native implementation; preparation is outside the timed action.
export const makeAction = _size => () => count => {
  let v = 1;
  for (let i = 0; i < count; i++) v = (v * 3 + i + 7) % 1000003;
  return v;
};
