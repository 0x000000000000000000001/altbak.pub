// FP-style native JS implementation; preparation is outside the timed action.

class FpExpr {
  constructor(tag, num = 0, name = '', a = null, b = null, c = null) {
    this.tag = tag;
    this.num = num;
    this.name = name;
    this.a = a;
    this.b = b;
    this.c = c;
  }
}

class FpEnv {
  constructor(key, val, left = null, right = null) {
    this.key = key;
    this.val = val;
    this.left = left;
    this.right = right;
  }
}

export const makeAction = (size) => () => {
  const mod = (a) => {
    const r = a % 1000003;
    return r < 0 ? r + 1000003 : r;
  };

  const envInsert = (k, v, m) => {
    if (m === null) {
      return new FpEnv(k, v, null, null);
    }
    if (k < m.key) {
      return new FpEnv(m.key, m.val, envInsert(k, v, m.left), m.right);
    }
    if (k > m.key) {
      return new FpEnv(m.key, m.val, m.left, envInsert(k, v, m.right));
    }
    return new FpEnv(k, v, m.left, m.right);
  };

  const envLookup = (k, m) => {
    if (m === null) {
      return 0;
    }
    if (k < m.key) {
      return envLookup(k, m.left);
    }
    if (k > m.key) {
      return envLookup(k, m.right);
    }
    return m.val;
  };

  const isDigit = (c) => c >= '0' && c <= '9';

  const isAlpha = (c) => c >= 'a' && c <= 'z';

  const skipWs = (s, i, len) => {
    if (i < len && s[i] === ' ') {
      return skipWs(s, i + 1, len);
    }
    return i;
  };

  const parseNum = (s, i, len, acc) => {
    if (i < len && isDigit(s[i])) {
      return parseNum(s, i + 1, len, acc * 10 + (s.charCodeAt(i) - 48));
    }
    return [acc, i];
  };

  const parseIdent = (s, start, i, len) => {
    if (i < len && (isAlpha(s[i]) || isDigit(s[i]))) {
      return parseIdent(s, start, i + 1, len);
    }
    return [s.slice(start, i), i];
  };

  const parseAtom = (s, i0, len) => {
    const i = skipWs(s, i0, len);
    if (i < len) {
      const c = s[i];
      if (c === '(') {
        const [e, i1] = parseExpr(s, i + 1, len);
        const i2 = skipWs(s, i1, len);
        return [e, i2 + 1];
      }
      if (isDigit(c)) {
        const [n, i1] = parseNum(s, i, len, 0);
        return [new FpExpr(0, n), i1];
      }
      if (isAlpha(c)) {
        const [name, i1] = parseIdent(s, i, i, len);
        return [new FpExpr(1, 0, name), i1];
      }
    }
    return [new FpExpr(0, 0), i];
  };

  const parseMulGo = (s, acc, i, len) => {
    const j = skipWs(s, i, len);
    if (j < len && s[j] === '*') {
      const [rhs, k] = parseAtom(s, j + 1, len);
      return parseMulGo(s, new FpExpr(4, 0, '', acc, rhs), k, len);
    }
    return [acc, j];
  };

  const parseMul = (s, i0, len) => {
    const [lhs, i1] = parseAtom(s, i0, len);
    return parseMulGo(s, lhs, i1, len);
  };

  const parseAddGo = (s, acc, i, len) => {
    const j = skipWs(s, i, len);
    if (j < len) {
      if (s[j] === '+') {
        const [rhs, k] = parseMul(s, j + 1, len);
        return parseAddGo(s, new FpExpr(2, 0, '', acc, rhs), k, len);
      }
      if (s[j] === '-') {
        const [rhs, k] = parseMul(s, j + 1, len);
        return parseAddGo(s, new FpExpr(3, 0, '', acc, rhs), k, len);
      }
    }
    return [acc, j];
  };

  const parseAdd = (s, i0, len) => {
    const [lhs, i1] = parseMul(s, i0, len);
    return parseAddGo(s, lhs, i1, len);
  };

  const parseExpr = (s, i0, len) => {
    const i = skipWs(s, i0, len);
    if (i + 4 <= len && s.slice(i, i + 4) === 'let ') {
      const start = skipWs(s, i + 4, len);
      const [name, i1] = parseIdent(s, start, start, len);
      const iEq = skipWs(s, i1, len);
      const [rhs, i2] = parseExpr(s, iEq + 1, len);
      const iIn = skipWs(s, i2, len);
      const [body, i3] = parseExpr(s, iIn + 3, len);
      return [new FpExpr(5, 0, name, rhs, body), i3];
    }
    if (i + 3 <= len && s.slice(i, i + 3) === 'if ') {
      const [cond, i1] = parseExpr(s, i + 3, len);
      const iQ = skipWs(s, i1, len);
      const [tBr, i2] = parseExpr(s, iQ + 1, len);
      const iC = skipWs(s, i2, len);
      const [fBr, i3] = parseExpr(s, iC + 1, len);
      return [new FpExpr(6, 0, '', cond, tBr, fBr), i3];
    }
    return parseAdd(s, i, len);
  };

  const evalExpr = (env, e) => {
    switch (e.tag) {
      case 0:
        return e.num;
      case 1:
        return envLookup(e.name, env);
      case 2:
        return mod(evalExpr(env, e.a) + evalExpr(env, e.b));
      case 3:
        return mod(evalExpr(env, e.a) - evalExpr(env, e.b) + 1000003);
      case 4:
        return mod(evalExpr(env, e.a) * evalExpr(env, e.b));
      case 5: {
        const v = evalExpr(env, e.a);
        return evalExpr(envInsert(e.name, v, env), e.b);
      }
      default:
        return evalExpr(env, e.a) > 0 ? evalExpr(env, e.b) : evalExpr(env, e.c);
    }
  };

  const progs = Array.from({ length: size }, (_, i) => {
    const a = ((i * 7 + 3) % 41) + 1;
    const b = ((i * 11 + 5) % 29) + 1;
    const c = ((i * 13 + 2) % 19) + 1;
    return `let x = ${a} * ${b} + ${c} in let y = x - ${b} * 3 in if y ? (x + y) * ${c} : x * 2 + ${a}`;
  });

  return (count) => {
    const slice = count === size ? progs : progs.slice(0, count);
    return slice.reduce((acc, src) => {
      const [expr] = parseExpr(src, 0, src.length);
      return mod(acc * 31 + evalExpr(null, expr));
    }, 0);
  };
};
