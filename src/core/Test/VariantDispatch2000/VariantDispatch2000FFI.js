// FP-style native JS implementation (open variant handler dispatch & immutable state); preparation is outside the timed action.

const mkAdd = (amount, weight) => ({ tag: 'add', amount, weight });
const mkMul = (factor, offset) => ({ tag: 'mul', factor, offset });
const mkClamp = (lo, hi) => ({ tag: 'clamp', lo, hi });
const mkShift = (k) => ({ tag: 'shift', k });
const mkPair = (a, b) => ({ tag: 'pair', a, b });
const mkMaybeBoost = (present, v) => ({ tag: 'maybeBoost', present, v });

const match = (handlers, ev) => handlers[ev.tag](ev);

const applyEvent = (st, ev) =>
  match(
    {
      add: (e) => ({
        total: (st.total + e.amount * e.weight) % 1000003,
        energy: st.energy,
        count: st.count + 1,
      }),
      mul: (e) => ({
        total: (st.total * e.factor + e.offset) % 1000003,
        energy: (st.energy + e.offset) % 1009,
        count: st.count,
      }),
      clamp: (e) => {
        let t = st.total;
        if (t < e.lo) t = e.lo;
        else if (t > e.hi) t = e.hi;
        return {
          total: t,
          energy: st.energy,
          count: st.count + 1,
        };
      },
      shift: (e) => ({
        total: (st.total + e.k * 7 + st.energy) % 1000003,
        energy: (st.energy + e.k) % 1009,
        count: st.count,
      }),
      pair: (e) => ({
        total: (st.total + e.a * 3 + e.b * 5) % 1000003,
        energy: (st.energy + e.a + e.b) % 1009,
        count: st.count + 1,
      }),
      maybeBoost: (e) =>
        e.present
          ? {
              total: (st.total + e.v * 11) % 1000003,
              energy: (st.energy + e.v) % 1009,
              count: st.count,
            }
          : {
              total: st.total,
              energy: st.energy,
              count: st.count + 1,
            },
    },
    ev,
  );

const scoreHandlers = {
  add: (e) => (e.amount + e.weight * 3) % 997,
  mul: (e) => (e.factor * 13 + e.offset) % 997,
  clamp: (e) => (e.hi - e.lo + 7) % 997,
  shift: (e) => (e.k * 19 + 5) % 997,
  pair: (e) => (e.a * 7 + e.b * 11) % 997,
  maybeBoost: (e) => (e.present ? (e.v * 23 + 1) % 997 : 13),
};

const scoreEvent = (ev) => match(scoreHandlers, ev);

const mkStepEvent = (i, seed) => {
  switch (i % 6) {
    case 0:
      return mkAdd(((i * 7 + seed) % 97) + 1, (i % 5) + 1);
    case 1:
      return mkMul((i % 7) + 2, (i * 3 + 11) % 89);
    case 2:
      return mkClamp(100, 500000);
    case 3:
      return mkShift((i * 11 + 3) % 43);
    case 4:
      return mkPair((i * 5 + 2) % 61, (seed + i) % 59);
    default:
      if (i % 12 === 5) return mkMaybeBoost(false, 0);
      return mkMaybeBoost(true, (i * 3 + 7) % 37);
  }
};

export const makeAction = (_size) => () => {
  const tbl = [
    mkAdd(17, 3),
    mkMul(3, 19),
    mkShift(11),
    mkPair(23, 29),
    mkMaybeBoost(true, 13),
    mkClamp(50, 400000),
    mkMaybeBoost(false, 0),
    mkAdd(31, 2),
  ];
  const st0 = { total: 42, energy: 7, count: 0 };

  return (n) => {
    let st = st0;
    let acc = 0;
    for (let i = 0; i < n; i++) {
      const ev1 = mkStepEvent(i, st.total);
      const ev2 = tbl[i & 7];
      st = applyEvent(applyEvent(st, ev1), ev2);
      acc = (acc + scoreEvent(ev1) + scoreEvent(ev2) * 3) % 1000003;
    }
    return (acc + st.total + st.energy * 3 + st.count * 7) % 1000003;
  };
};
