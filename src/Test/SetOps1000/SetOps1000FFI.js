// FP-style native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const as = Array.from({ length: size }, (_, i) => (i * 37 + 11) % 1500);
  const bs = Array.from({ length: size }, (_, i) => 500 + ((i * 43 + 7) % 1500));
  const qs = Array.from({ length: size }, (_, i) => (i * 29) % 2200);
  return _count => {
    const sa = new Set(as);
    const sb = new Set(bs);
    const su = new Set(sa);
    for (const x of sb) su.add(x);
    const si = new Set();
    const sd = new Set();
    for (const x of sa) {
      if (sb.has(x)) si.add(x);
      else sd.add(x);
    }
    let hits = 0;
    for (const x of qs) if (su.has(x)) hits++;
    let s1 = 0, s2 = 0;
    for (const x of si) s1 = (s1 + x) % 1000003;
    for (const x of sd) s2 = (s2 + x) % 1000003;
    return (hits * 13 + s1 + s2 + su.size) % 1000003;
  };
};
