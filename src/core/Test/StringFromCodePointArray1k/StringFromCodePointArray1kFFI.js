// FP-style native implementation; preparation is outside the timed action.
const checksum = s => Array.from(s).reduce((t, c) => t + c.codePointAt(0), 0);
export const makeAction = size => () => {
  const sample = "a😀é".repeat(size) + "z";
  const cps = Array.from(sample, c => c.codePointAt(0));
  return _count => checksum(String.fromCodePoint(...cps));
};
