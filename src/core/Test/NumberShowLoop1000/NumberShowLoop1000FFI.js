// FP-style native implementation; preparation is outside the timed action.
const showNum = x => {
  const s = String(x);
  return (s.indexOf(".") === -1 && s.indexOf("e") === -1) ? s + ".0" : s;
};
export const makeAction = size => () => {
  const nums = Array.from({ length: size }, (_, i) => {
    switch (i % 4) {
      case 0: return (i % 97) + 0.25;
      case 1: return -((i % 53) + 1 + 0.5);
      case 2: return (i % 89) + 1;
      default: return (i % 41) + 0.75;
    }
  });
  return count => {
    const xs = count === nums.length ? nums : nums.slice(0, count);
    return xs.reduce((acc, x) => acc + showNum(x).length, 0);
  };
};
