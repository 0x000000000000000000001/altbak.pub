// FP-style native implementation; preparation is outside the timed action.
const isIdent = code => (code >= 97 && code <= 122) || (code >= 65 && code <= 90) || (code >= 48 && code <= 57) || code === 95;
const countPrefix = s => {
  let i = 0;
  while (i < s.length && isIdent(s.charCodeAt(i))) i++;
  return i;
};
export const makeAction = size => () => {
  const input = "alpha123 + beta_45 = gamma9; ".repeat(size);
  return _count => {
    let rem = input;
    let idx = 0;
    let acc = 0;
    while (rem.length > 0) {
      const code = rem.charCodeAt(0);
      const tail = rem.slice(1);
      if (isIdent(code)) {
        const restLen = countPrefix(tail);
        acc += (1 + restLen) * (1 + (idx % 3)) + code;
        rem = tail.slice(restLen);
      } else {
        acc += code;
        rem = tail;
      }
      idx++;
    }
    return acc;
  };
};
