// FP-style native implementation; preparation is outside the timed action.
const traverseEither = (arr, limit) => {
  const out = [];
  for (const x of arr) {
    if (x > limit) return { ok: false, err: "overflow" };
    out.push(x * 3 + 1);
  }
  return { ok: true, val: out };
};
export const makeAction = size => () => {
  const xs = Array.from({ length: size }, (_, i) => i + 1);
  return _count => {
    const r1 = traverseEither(xs, 2000);
    const s1 = r1.ok ? r1.val.reduce((a, b) => (a + b) % 1000003, 0) : -1;
    const r2 = traverseEither(xs, 950);
    const s2 = r2.ok ? r2.val.length : 77;
    return s1 + s2;
  };
};
