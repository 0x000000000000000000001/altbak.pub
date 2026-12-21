// FP-style native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const obj = Object.fromEntries(Array.from({ length: size }, (_, i) => ["k" + i, i + 1]));
  const queries = Array.from({ length: size }, (_, i) => (i % 2 === 0 ? "k" : "m") + i);
  return count => {
    const qs = count === queries.length ? queries : queries.slice(0, count);
    return qs.reduce((acc, k) => acc + (Object.hasOwn(obj, k) ? obj[k] : 0), 0);
  };
};
