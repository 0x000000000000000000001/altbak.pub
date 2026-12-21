// FP-style native implementation; preparation is outside the timed action.
export const makeAction = _size => () => {
  const pa = Array.from({ length: 500 }, (_, i) => ["key_" + ((i * 37) % 500), i + 1]);
  const pb = Array.from({ length: 500 }, (_, i) => ["key_" + (250 + ((i * 41) % 500)), i * 2 + 3]);
  const qs = Array.from({ length: 1000 }, (_, i) => "key_" + ((i * 53) % 800));
  return _count => {
    const ma = new Map();
    for (const [k, v] of pa) ma.set(k, (ma.get(k) || 0) + v);
    const mb = new Map();
    for (const [k, v] of pb) mb.set(k, (mb.get(k) || 0) + v);
    const merged = new Map(ma);
    for (const [k, v] of mb) merged.set(k, (merged.get(k) || 0) + v);
    const filtered = new Map();
    for (const [k, v] of merged) if (k.length >= 5 && v % 2 === 1) filtered.set(k, v);
    const hitSum = qs.reduce((acc, k) => acc + (filtered.get(k) || 0), 0);
    let foldSum = 0;
    for (const [k, v] of filtered) foldSum = (foldSum + k.length + v) % 1000003;
    return (hitSum + foldSum) % 1000003;
  };
};
