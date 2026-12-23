// Imperative native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const ka = new Int32Array(size);
  const ks = new Array(size);
  for (let i = 0; i < size; i++) {
    const a = (i * 19) % 97;
    ka[i] = a;
    ks[i] = a + "\0tag_" + (i % 29);
  }
  return count => {
    const m = new Map();
    for (let i = 0; i < count; i++) {
      const k = ks[i];
      m.set(k, (m.get(k) || 0) + 1);
    }
    const delN = count < 200 ? count : 200;
    for (let i = 0; i < delN; i++) {
      const k = ks[i];
      const v = m.get(k) || 0;
      if (v % 3 === 0) m.delete(k);
    }
    let hitSum = 0;
    for (let i = 0; i < count; i++) hitSum += m.get(ks[i]) || 0;
    let foldSum = 0;
    for (const [k, v] of m) {
      const a = parseInt(k, 10);
      foldSum = (foldSum + a * 7 + v) % 1000003;
    }
    return (hitSum + foldSum) % 1000003;
  };
};
