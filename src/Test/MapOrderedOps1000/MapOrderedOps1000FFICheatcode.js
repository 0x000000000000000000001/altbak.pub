// Imperative native implementation; preparation is outside the timed action.
const mkKey = i => (i * 7919 + 104729) % 100003;
export const makeAction = size => () => {
  const keys = new Int32Array(size);
  const vals = new Int32Array(size);
  const queries = new Int32Array(size);
  const delCount = size >> 2;
  const deletes = new Int32Array(delCount);
  for (let i = 0; i < size; i++) {
    keys[i] = mkKey(i);
    vals[i] = i + 1;
    queries[i] = i % 2 === 0 ? mkKey(i) : mkKey(i + size);
  }
  for (let i = 0; i < delCount; i++) deletes[i] = mkKey(i * 4);
  return _count => {
    const m = new Map();
    for (let i = 0; i < size; i++) m.set(keys[i], vals[i]);
    let lsum = 0;
    for (let i = 0; i < size; i++) {
      const v = m.get(queries[i]);
      if (v !== undefined) lsum += v;
    }
    for (let i = 0; i < delCount; i++) m.delete(deletes[i]);
    let rsum = 0;
    for (const v of m.values()) rsum += v;
    return lsum + rsum + m.size;
  };
};
