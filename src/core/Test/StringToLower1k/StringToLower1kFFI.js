// FP-style native implementation; preparation is outside the timed action.
const checksum = s => Array.from(s).reduce((t, c) => t + c.codePointAt(0), 0);
export const makeAction = size => () => {
  const input = "HelloWorld_PureScript2026 ".repeat(size);
  return _count => checksum(input.toLowerCase());
};
