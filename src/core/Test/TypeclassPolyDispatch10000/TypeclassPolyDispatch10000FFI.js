// FP-style native implementation; preparation is outside the timed action.
const polyStep = (ge, add, mul, zero, one, toInt, thr, xs) =>
  toInt(xs.reduce((acc, x) => ge(x, thr) ? add(acc, x) : add(mul(acc, one), x), zero)) % 1000003;
export const makeAction = size => () => {
  const ints = Array.from({ length: size }, (_, i) => (i * 13 + 5) % 97);
  const nums = Array.from({ length: size }, (_, i) => (i % 2 === 0 ? 1.5 : 0.5) + (i % 5 === 0 ? 2.0 : 0.25));
  const pairs = Array.from({ length: size }, (_, i) => ({ x: i % 53, y: (i * 7) % 41 }));
  return _count => {
    const s1 = polyStep((a, b) => a >= b, (a, b) => a + b, (a, b) => a * b, 0, 1, x => x, 40, ints);
    const s2 = polyStep((a, b) => a >= b, (a, b) => a + b, (a, b) => a * b, 0, 1, x => Math.floor(x), 1.0, nums);
    const s3 = polyStep((a, b) => a >= b, (a, b) => a + b, (a, b) => a * b, 0, 1, x => x, 40, ints);
    const s4 = polyStep(
      (a, b) => a.x !== b.x ? a.x > b.x : a.y >= b.y,
      (a, b) => ({ x: (a.x + b.x) % 1000003, y: (a.y + b.y) % 1000003 }),
      (a, b) => ({ x: (a.x * b.x) % 1000003, y: (a.y * b.y) % 1000003 }),
      { x: 0, y: 0 }, { x: 1, y: 1 }, p => p.x + p.y, { x: 20, y: 10 }, pairs
    );
    return (s1 + s2 + s3 + s4) % 1000003;
  };
};
