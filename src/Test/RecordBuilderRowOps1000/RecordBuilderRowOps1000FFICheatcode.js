// Imperative native implementation; preparation is outside the timed action.
export const makeAction = _size => () => {
  const base = { a: 10, b: "alpha", c: 99, d: true };
  return count => {
    let acc = 0;
    for (let i = 0; i < count; i++) {
      const built = { a: base.a + i, b: base.b, count: base.c, extra: i * 3 + 1, tag: "v1" };
      const exp = { a: base.a + i, b: base.b, count: base.c, extra: i * 3 + 1, tag: "v1" };
      const eq = built.a === exp.a && built.b === exp.b && built.count === exp.count && built.extra === exp.extra && built.tag === exp.tag ? 1 : 0;
      acc = (acc + built.a + built.extra + eq) % 1000003;
    }
    return acc;
  };
};
