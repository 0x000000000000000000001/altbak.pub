// FP-style native implementation; preparation is outside the timed action.
const checksum = s => Array.from(s).reduce((t, c) => t + c.codePointAt(0), 0);
export const makeAction = size => () => {
  const input = Array.from({ length: size }, (_, i) => i + 1);
  return count => {
    const xs = count === input.length ? input : input.slice(0, count);
    return checksum(xs.reduce((acc, x) => acc + String(x) + ",", ""));
  };
};
