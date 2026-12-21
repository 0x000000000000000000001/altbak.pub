// FP-style native implementation; preparation is outside the timed action.
export const makeAction = _size => () => {
  const base = { a: 10, b: "alpha", c: 99, d: true };
  return count => {
    let acc = 0;
    for (let i = 0; i < count; i++) {
      const r = Object.assign({}, base, { tag: "v1" });
      delete r.d;
      r.count = r.c; delete r.c;
      r.a = r.a + i;
      r.extra = i * 3 + 1;
      const exp = { a: base.a + i, b: base.b, count: base.c, extra: i * 3 + 1, tag: "v1" };
      const eq = r.a === exp.a && r.b === exp.b && r.count === exp.count && r.extra === exp.extra && r.tag === exp.tag ? 1 : 0;
      acc = (acc + r.a + r.extra + eq) % 1000003;
    }
    return acc;
  };
};
