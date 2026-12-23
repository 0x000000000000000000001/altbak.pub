// FP-style native implementation; preparation is outside the timed action.
const defer = fn => {
  let done = false, val = 0;
  return () => { if (!done) { val = fn(); done = true; } return val; };
};
const mapLazy = (f, l) => defer(() => f(l()));
const bindLazy = (l, f) => defer(() => f(l())());
const apLazy = (lf, lx) => defer(() => lf()(lx()));
const buildChain = (k, l) => {
  if (k === 0) return l;
  const mapped = mapLazy(x => (x + k) % 1000003, l);
  const bound = bindLazy(mapped, x => defer(() => (x * 2 + 1) % 1000003));
  const applied = apLazy(mapLazy(a => b => (a + b) % 1000003, bound), defer(() => k));
  return buildChain(k - 1, applied);
};
export const makeAction = _size => () => count => {
  let acc = 0;
  for (let r = 10; r > 0; r--) {
    const r0 = r;
    acc += buildChain(count, defer(() => r0))();
  }
  return acc;
};
