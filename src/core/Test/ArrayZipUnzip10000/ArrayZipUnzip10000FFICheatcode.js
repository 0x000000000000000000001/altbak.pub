// Imperative native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const xs = Array.from({ length: size }, (_, i) => i + 1);
  const ys = Array.from({ length: size }, (_, i) => ((i + 1) % 500) + 1);
  return count => {
    const zipped = new Array(count);
    for (let i = 0; i < count; i++) zipped[i] = [xs[i], ys[i]];
    const left = new Array(count);
    const right = new Array(count);
    for (let i = 0; i < count; i++) {
      left[i] = zipped[i][0];
      right[i] = zipped[i][1];
    }
    let total = 0;
    for (let i = 0; i < count; i++) total += (1 + (i & 1)) * (left[i] + right[i]);
    return total;
  };
};
