// Imperative native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const obj = Object.create(null);
  const queries = new Array(size);
  for (let i = 0; i < size; i++) {
    obj["k" + i] = i + 1;
    queries[i] = (i % 2 === 0 ? "k" : "m") + i;
  }
  return count => {
    let acc = 0;
    for (let i = 0; i < count; i++) {
      const v = obj[queries[i]];
      if (v !== undefined) acc += v;
    }
    return acc;
  };
};
