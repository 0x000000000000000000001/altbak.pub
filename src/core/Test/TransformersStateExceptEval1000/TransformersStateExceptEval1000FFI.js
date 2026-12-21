// FP-style native implementation; preparation is outside the timed action.
const stepVm = (st, op) => {
  const kind = op % 5;
  if (kind === 0) return { ok: true, st: { r0: (st.r0 + op * 3 + 7) % 1000003, r1: st.r1, acc: (st.acc + st.r0) % 1000003 } };
  if (kind === 1) return { ok: true, st: { r0: st.r0, r1: (st.r1 + st.r0 + 11) % 1000003, acc: (st.acc + st.r1) % 1000003 } };
  if (kind === 2) return { ok: true, st: { r0: (st.r0 * 3 + st.r1 + 1) % 1000003, r1: st.r1, acc: st.acc } };
  if (kind === 3) {
    const inner = op % 15 === 3 ? { ok: false, err: "trap" } : { ok: true, st: { ...st, acc: (st.acc + op) % 1000003 } };
    return inner.ok ? inner : { ok: true, st: { ...st, acc: (st.acc + 17) % 1000003 } };
  }
  return { ok: true, st: { r0: st.r1, r1: st.r0, acc: (st.acc + st.r0 + st.r1) % 1000003 } };
};
export const makeAction = size => () => {
  const ops = Array.from({ length: size }, (_, i) => (i * 37 + 13) % 997);
  return count => {
    const slice = count === ops.length ? ops : ops.slice(0, count);
    const res = slice.reduce((acc, op) => acc.ok ? stepVm(acc.st, op) : acc, { ok: true, st: { r0: 42, r1: 43, acc: 0 } });
    return res.ok ? (res.st.acc + res.st.r0 * 7 + res.st.r1 * 13) % 1000003 : -1;
  };
};
