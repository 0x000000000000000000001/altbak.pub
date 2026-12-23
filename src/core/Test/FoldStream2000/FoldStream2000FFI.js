// FP-style native JS implementation (composed CPS streams & existential fold); preparation is outside the timed action.

const range = (start, end) => (yieldFn) => {
  for (let i = start; i < end; i++) {
    yieldFn(i);
  }
};

const map = (s, f) => (yieldFn) => {
  s((a) => yieldFn(f(a)));
};

const filter = (s, pred) => (yieldFn) => {
  s((a) => {
    if (pred(a)) yieldFn(a);
  });
};

const mapMaybe = (s, f) => (yieldFn) => {
  s((a) => {
    const b = f(a);
    if (b !== null) yieldFn(b);
  });
};

const mkFold = (step, init, extract) => (s) => {
  let st = init;
  s((a) => {
    st = step(st, a);
  });
  return extract(st);
};

const combined = mkFold(
  (st, a) => {
    const mm = st.mm;
    const nextMm = mm.empty
      ? { empty: false, lo: a, hi: a }
      : { empty: false, lo: a < mm.lo ? a : mm.lo, hi: a > mm.hi ? a : mm.hi };
    return {
      sum: (st.sum + a) % 1000003,
      count: st.count + 1,
      w: {
        idx: st.w.idx + 1,
        acc: (st.w.acc + a * ((st.w.idx % 17) + 1)) % 1000003,
      },
      mm: nextMm,
    };
  },
  {
    sum: 0,
    count: 0,
    w: { idx: 0, acc: 0 },
    mm: { empty: true, lo: 0, hi: 0 },
  },
  (st) => (st.sum + st.count * 17 + st.w.acc * 3 + (st.mm.hi - st.mm.lo)) % 1000003,
);

export const makeAction = (_size) => () => (length) => {
  let acc = 0;
  for (let r = 0; r < 40; r++) {
    const seed = acc;
    const s = mapMaybe(
      filter(
        map(range(0, length), (k) => (k * 13 + seed + 7) % 1009),
        (v) => v % 3 !== 0,
      ),
      (v) => (v % 7 === 0 ? null : (v * 5 + 11) % 10007),
    );
    const res = combined(s);
    acc = (acc + res) % 1000003;
  }
  return acc;
};
