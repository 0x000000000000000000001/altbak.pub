// Imperative native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const input = "let value42 = (alpha + beta9) * 123 - gamma\n".repeat(size);
  const re = /([a-zA-Z_][a-zA-Z0-9_]*|[0-9]+|[+*\/=()-]+|[ \t\n]+)/y;
  return _count => {
    re.lastIndex = 0;
    let idx = 0;
    let acc = 0;
    while (re.lastIndex < input.length) {
      const m = re.exec(input);
      if (!m || m[0].length === 0) break;
      acc += m[0].length * (1 + (idx % 3));
      idx++;
    }
    return acc;
  };
};
