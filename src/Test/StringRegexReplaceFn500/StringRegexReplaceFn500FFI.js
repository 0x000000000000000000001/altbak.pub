// FP-style native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const inputs = Array.from({ length: size }, (_, i) => `user_${i} sent msg_${(i * 17) % 99} with code_${(i * 31) % 500}`);
  const rx = /([a-z]+)_([0-9]+)/g;
  return _count => inputs.reduce((acc, s) => (acc + s.replace(rx, (_m, k, v) => `[${k}:${v}]`).length) % 1000003, 0);
};
