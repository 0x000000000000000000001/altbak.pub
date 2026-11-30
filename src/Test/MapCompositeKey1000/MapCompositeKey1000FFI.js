// FP-style native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const keys = Array.from({ length: size }, (_, i) => [(i * 19) % 97, "tag_" + (i % 29)]);
  return _count => {
    const m = new Map();
    for (const [a, b] of keys) {
      const k = a + "\0" + b;
      const cur = m.get(k);
      m.set(k, cur ? { a, v: cur.v + 1 } : { a, v: 1 });
    }
    for (let i = 0; i < 200; i++) {
      const k = keys[i][0] + "\0" + keys[i][1];
      const cur = m.get(k);
      if (cur && cur.v % 3 === 0) m.delete(k);
    }
    let hitSum = 0;
    for (const [a, b] of keys) {
      const cur = m.get(a + "\0" + b);
      if (cur) hitSum += cur.v;
    }
    let foldSum = 0;
    for (const entry of m.values()) foldSum = (foldSum + entry.a * 7 + entry.v) % 1000003;
    return (hitSum + foldSum) % 1000003;
  };
};
