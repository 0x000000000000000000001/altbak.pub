// FP-style native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const input = Array.from({ length: size }, (_, i) => i + 1);
  return count => {
    const xs = count === input.length ? input : input.slice(0, count);
    const a = xs.find(x => x === 9999);
    const b = xs.find(x => x === -1);
    return (a === undefined ? 0 : a) + (b === undefined ? -1 : b);
  };
};
