// FP-style native implementation; preparation is outside the timed action.
const stepApp = (env, s, i) => {
  const cur = (Math.imul(s, env.mul) + env.bias + i) & env.mask;
  if (i % 4 === 0) env.ref.v = (env.ref.v + cur) & env.mask;
  return cur;
};
export const makeAction = _size => () => count => {
  const ref = { v: 7 };
  const env = { mul: 1103515245, bias: 12345, mask: 1048575, ref };
  let st = 1;
  for (let i = 0; i < count; i++) st = stepApp(env, st, i);
  return (st + ref.v) & env.mask;
};
