// Imperative native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const half = size >> 1;
  const left = Object.create(null);
  const right = Object.create(null);
  for (let i = 0; i < size; i++) {
    left["k" + i] = i + 1;
    right["k" + (i + half)] = i + 10001;
  }
  return _count => {
    const merged = Object.create(null);
    for (const k in right) merged[k] = right[k];
    for (const k in left) merged[k] = left[k];
    let total = 0;
    let sz = 0;
    for (const k in merged) { total += merged[k]; sz++; }
    return total + sz;
  };
};
