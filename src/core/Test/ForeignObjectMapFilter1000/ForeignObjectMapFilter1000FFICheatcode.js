// Imperative native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const obj = Object.create(null);
  for (let i = 0; i < size; i++) obj["k" + i] = i + 1;
  return _count => {
    const out = Object.create(null);
    for (const k in obj) {
      const v = obj[k] * 3 + 1;
      if ((v & 1) === 0) out[k] = v;
    }
    let total = 0;
    let sz = 0;
    for (const k in out) { total += out[k]; sz++; }
    return total + sz;
  };
};
