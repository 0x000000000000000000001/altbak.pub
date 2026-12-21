// FP-style native implementation; preparation is outside the timed action.
const showRec = r =>
  "{ a: " + r.a + ", b: " + JSON.stringify(r.b) + ", c: " + r.c +
  ", d: " + r.d + ", e: " + JSON.stringify(r.e) + ", f: " + r.f + " }";
export const makeAction = _size => () => {
  const l = { a: 1, b: "hello", c: true };
  const r = { d: 42, e: "world", f: 7 };
  return count => {
    let acc = 0;
    for (let i = 0; i < count; i++) {
      const merged = { ...l, a: l.a + i, ...r, f: r.f + i };
      acc += showRec(merged).length;
    }
    return acc;
  };
};
