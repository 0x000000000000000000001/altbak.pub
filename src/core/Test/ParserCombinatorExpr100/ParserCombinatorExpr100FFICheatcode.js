// Imperative native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const exprs = new Array(size);
  for (let i = 0; i < size; i++) {
    const a = (i * 7 + 3) % 40 + 1, b = (i * 11 + 5) % 30 + 1, c = (i * 13 + 2) % 15 + 1, d = (i * 5 + 1) % 12 + 1;
    exprs[i] = `(${a}+${b})*${c}-(${d}*${c + 1}+${a})+(${b}+${d})*3`;
  }
  return count => {
    let s = "", pos = 0;
    const atom = () => {
      if (s.charCodeAt(pos) === 40) { pos++; const v = expr(); pos++; return v; }
      let v = 0;
      while (pos < s.length) {
        const d = s.charCodeAt(pos) - 48;
        if (d < 0 || d > 9) break;
        v = v * 10 + d;
        pos++;
      }
      return v;
    };
    const term = () => {
      let v = atom();
      while (pos < s.length && s.charCodeAt(pos) === 42) { pos++; v *= atom(); }
      return v;
    };
    const expr = () => {
      let v = term();
      while (pos < s.length) {
        const ch = s.charCodeAt(pos);
        if (ch === 43) { pos++; v += term(); }
        else if (ch === 45) { pos++; v -= term(); }
        else break;
      }
      return v;
    };
    let acc = 0;
    for (let i = 0; i < count; i++) {
      s = exprs[i]; pos = 0;
      acc = ((acc + expr() + 1000003) % 1000003 + 1000003) % 1000003;
    }
    return acc;
  };
};
