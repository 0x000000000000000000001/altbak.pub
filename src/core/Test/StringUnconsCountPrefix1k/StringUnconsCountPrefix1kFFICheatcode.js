// Imperative native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const input = "alpha123 + beta_45 = gamma9; ".repeat(size);
  return _count => {
    let pos = 0;
    let idx = 0;
    let acc = 0;
    const n = input.length;
    while (pos < n) {
      const code = input.charCodeAt(pos++);
      if ((code >= 97 && code <= 122) || (code >= 65 && code <= 90) || (code >= 48 && code <= 57) || code === 95) {
        const start = pos;
        while (pos < n) {
          const c = input.charCodeAt(pos);
          if ((c >= 97 && c <= 122) || (c >= 65 && c <= 90) || (c >= 48 && c <= 57) || c === 95) pos++;
          else break;
        }
        acc += (1 + (pos - start)) * (1 + (idx % 3)) + code;
      } else {
        acc += code;
      }
      idx++;
    }
    return acc;
  };
};
