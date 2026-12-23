// Imperative native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const pairs = Array.from({ length: size }, (_, i) => ["k" + i, i + 1]);
  return count => {
    const obj = Object.create(null);
    for (let i = 0; i < count; i++) obj[pairs[i][0]] = pairs[i][1];
    let total = 0;
    let sz = 0;
    for (const k in obj) { total += obj[k]; sz++; }
    return total + sz;
  };
};
