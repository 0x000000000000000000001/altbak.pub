// FP-style native implementation; preparation is outside the timed action.
const parseNum = s => {
  const n = Number(s);
  return Number.isFinite(n) && s.trim() !== "" ? n : null;
};
export const makeAction = size => () => {
  const samples = Array.from({ length: size }, (_, i) => {
    switch (i % 4) {
      case 0: return (i % 97) + ".25";
      case 1: return "-" + ((i % 53) + 1) + ".5";
      case 2: return ((i % 9) + 1) + ".5e2";
      default: return "badnum" + i;
    }
  });
  return count => {
    const xs = count === samples.length ? samples : samples.slice(0, count);
    const total = xs.reduce((acc, s) => {
      const v = parseNum(s);
      return acc + (v === null ? -1.0 : v);
    }, 0.0);
    return Math.floor(total * 100.0);
  };
};
