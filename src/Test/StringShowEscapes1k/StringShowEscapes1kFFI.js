// FP-style native implementation; preparation is outside the timed action.
const checksum = s => Array.from(s).reduce((t, c) => t + c.codePointAt(0), 0);
const showStr = s => JSON.stringify(s);
export const makeAction = size => () => {
  const input = 'line"a\\b\tc\n123456789'.repeat(size);
  return _count => checksum(showStr(input));
};
