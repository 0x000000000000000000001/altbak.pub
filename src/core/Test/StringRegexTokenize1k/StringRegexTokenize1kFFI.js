// FP-style native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const input = "let value42 = (alpha + beta9) * 123 - gamma\n".repeat(size);
  const re = /^([a-zA-Z_][a-zA-Z0-9_]*|[0-9]+|[+*\/=()-]+|[ \t\n]+)/;
  return _count => {
    let rem = input;
    let idx = 0;
    let acc = 0;
    while (rem.length > 0) {
      const m = rem.match(re);
      if (!m || m[0].length === 0) break;
      const len = m[0].length;
      acc += len * (1 + (idx % 3));
      rem = rem.slice(len);
      idx++;
    }
    return acc;
  };
};
