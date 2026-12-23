// Imperative native JS implementation; preparation is outside the timed action.

class ImpParser {
  constructor() {
    this.s = '';
    this.len = 0;
    this.pos = 0;
    this.envNames = [];
    this.envVals = [];
    this.nenv = 0;
  }

  skipWs() {
    const s = this.s;
    const len = this.len;
    let p = this.pos;
    while (p < len && s.charCodeAt(p) === 32) {
      p++;
    }
    this.pos = p;
  }

  atom() {
    this.skipWs();
    let p = this.pos;
    const len = this.len;
    if (p >= len) {
      return 0;
    }
    const s = this.s;
    const c = s.charCodeAt(p);
    if (c === 40) { // '('
      this.pos = p + 1;
      const v = this.expr();
      this.skipWs();
      this.pos++;
      return v;
    }
    if (c >= 48 && c <= 57) {
      let v = 0;
      while (p < len) {
        const d = s.charCodeAt(p) - 48;
        if (d < 0 || d > 9) {
          break;
        }
        v = v * 10 + d;
        p++;
      }
      this.pos = p;
      return v;
    }
    const start = p;
    while (p < len) {
      const ch = s.charCodeAt(p);
      if ((ch >= 97 && ch <= 122) || (ch >= 48 && ch <= 57)) {
        p++;
      } else {
        break;
      }
    }
    this.pos = p;
    const nm = s.slice(start, p);
    for (let i = this.nenv - 1; i >= 0; i--) {
      if (this.envNames[i] === nm) {
        return this.envVals[i];
      }
    }
    return 0;
  }

  mul() {
    let lhs = this.atom();
    while (true) {
      this.skipWs();
      if (this.pos < this.len && this.s.charCodeAt(this.pos) === 42) { // '*'
        this.pos++;
        lhs = (lhs * this.atom()) % 1000003;
      } else {
        break;
      }
    }
    return lhs;
  }

  add() {
    let lhs = this.mul();
    while (true) {
      this.skipWs();
      if (this.pos < this.len) {
        const ch = this.s.charCodeAt(this.pos);
        if (ch === 43) { // '+'
          this.pos++;
          lhs = (lhs + this.mul()) % 1000003;
          continue;
        }
        if (ch === 45) { // '-'
          this.pos++;
          const r = (lhs - this.mul() + 1000003) % 1000003;
          lhs = r < 0 ? r + 1000003 : r;
          continue;
        }
      }
      break;
    }
    return lhs;
  }

  expr() {
    this.skipWs();
    let p = this.pos;
    const s = this.s;
    const len = this.len;
    if (
      p + 4 <= len
      && s.charCodeAt(p) === 108
      && s.charCodeAt(p + 1) === 101
      && s.charCodeAt(p + 2) === 116
      && s.charCodeAt(p + 3) === 32
    ) {
      p += 4;
      while (p < len && s.charCodeAt(p) === 32) {
        p++;
      }
      const start = p;
      while (p < len) {
        const ch = s.charCodeAt(p);
        if ((ch >= 97 && ch <= 122) || (ch >= 48 && ch <= 57)) {
          p++;
        } else {
          break;
        }
      }
      const nm = s.slice(start, p);
      while (p < len && s.charCodeAt(p) === 32) {
        p++;
      }
      this.pos = p + 1; // '='
      const rhs = this.expr();
      this.skipWs();
      this.pos += 3; // "in "
      const saved = this.nenv;
      this.envNames[saved] = nm;
      this.envVals[saved] = rhs;
      this.nenv = saved + 1;
      const body = this.expr();
      this.nenv = saved;
      return body;
    }
    if (
      p + 3 <= len
      && s.charCodeAt(p) === 105
      && s.charCodeAt(p + 1) === 102
      && s.charCodeAt(p + 2) === 32
    ) {
      this.pos = p + 3;
      const cond = this.expr();
      this.skipWs();
      this.pos++; // '?'
      const tbr = this.expr();
      this.skipWs();
      this.pos++; // ':'
      const fbr = this.expr();
      return cond > 0 ? tbr : fbr;
    }
    return this.add();
  }
}

export const makeAction = (size) => () => {
  const progs = new Array(size);
  for (let i = 0; i < size; i++) {
    const a = ((i * 7 + 3) % 41) + 1;
    const b = ((i * 11 + 5) % 29) + 1;
    const c = ((i * 13 + 2) % 19) + 1;
    progs[i] = `let x = ${a} * ${b} + ${c} in let y = x - ${b} * 3 in if y ? (x + y) * ${c} : x * 2 + ${a}`;
  }
  const parser = new ImpParser();
  return (count) => {
    let total = 0;
    for (let i = 0; i < count; i++) {
      const src = progs[i];
      parser.s = src;
      parser.len = src.length;
      parser.pos = 0;
      parser.nenv = 0;
      total = (total * 31 + parser.expr()) % 1000003;
    }
    return total;
  };
};
