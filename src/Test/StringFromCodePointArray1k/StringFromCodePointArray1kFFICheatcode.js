// Imperative native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const sample = "a😀é".repeat(size) + "z";
  const cps = Array.from(sample, c => c.codePointAt(0));
  return _count => {
    const s = String.fromCodePoint(...cps);
    let total = 0;
    for (let i = 0; i < s.length; ) {
      const cp = s.codePointAt(i);
      total += cp;
      i += cp > 0xffff ? 2 : 1;
    }
    return total;
  };
};
