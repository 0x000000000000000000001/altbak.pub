// FP-style native implementation; preparation is outside the timed action.
const parseStrictInt = s => {
  if (!/^-?\d+$/.test(s)) return null;
  const v = Number(s);
  return (v | 0) === v ? v : null;
};
export const makeAction = size => () => {
  const samples = Array.from({ length: size }, (_, i) => {
    switch (i % 4) {
      case 0: return String(i * 13 + 7);
      case 1: return String(-(i * 7 + 3));
      case 2: return "notanint" + i;
      default: return String(i * 5 + 11);
    }
  });
  return count => {
    const xs = count === samples.length ? samples : samples.slice(0, count);
    return xs.reduce((acc, s) => {
      const v = parseStrictInt(s);
      return acc + (v === null ? -1 : v);
    }, 0);
  };
};
