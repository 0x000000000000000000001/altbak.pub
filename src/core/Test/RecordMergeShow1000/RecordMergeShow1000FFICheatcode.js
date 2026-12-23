// Imperative native implementation; preparation is outside the timed action.
export const makeAction = _size => () => {
  const l = { a: 1, b: "hello", c: true };
  const r = { d: 42, e: "world", f: 7 };
  return count => {
    let acc = 0;
    for (let i = 0; i < count; i++) {
      const m = { a: l.a + i, b: l.b, c: l.c, d: r.d, e: r.e, f: r.f + i };
      const s = `{ a: ${m.a}, b: "${m.b}", c: ${m.c}, d: ${m.d}, e: "${m.e}", f: ${m.f} }`;
      acc += s.length;
    }
    return acc;
  };
};
