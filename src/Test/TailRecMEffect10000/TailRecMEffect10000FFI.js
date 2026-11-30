// FP-style native implementation; preparation is outside the timed action.
export const makeAction = _size => () => count => {
  const ref = { v: 1 };
  const step = i => {
    if (i >= count) return { done: true, val: ref.v };
    ref.v = (ref.v * 3 + i + 7) % 1000003;
    return { done: false, next: i + 1 };
  };
  let cur = 0;
  for (;;) {
    const r = step(cur);
    if (r.done) return r.val;
    cur = r.next;
  }
};
