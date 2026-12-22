// FP-style native JS implementation; preparation is outside the timed action.

class FpRegex {
  constructor(tag, ch = '', a = null, b = null) {
    this.tag = tag;
    this.ch = ch;
    this.a = a;
    this.b = b;
  }
}

export const makeAction = (size) => () => {
  // Tags: 0=Empty, 1=Eps, 2=Lit, 3=Alt, 4=Seq, 5=Star
  const eq = (x, y) => {
    if (x.tag !== y.tag) {
      return false;
    }
    if (x.tag <= 1) {
      return true;
    }
    if (x.tag === 2) {
      return x.ch === y.ch;
    }
    if (x.tag === 5) {
      return eq(x.a, y.a);
    }
    return eq(x.a, y.a) && eq(x.b, y.b);
  };

  const nullable = (r) => {
    switch (r.tag) {
      case 0:
      case 2:
        return false;
      case 1:
      case 5:
        return true;
      case 3:
        return nullable(r.a) || nullable(r.b);
      default:
        return nullable(r.a) && nullable(r.b);
    }
  };

  const mkAlt = (a, b) => {
    if (a.tag === 0) {
      return b;
    }
    if (b.tag === 0) {
      return a;
    }
    if (eq(a, b)) {
      return a;
    }
    return new FpRegex(3, '', a, b);
  };

  const mkSeq = (a, b) => {
    if (a.tag === 0 || b.tag === 0) {
      return new FpRegex(0);
    }
    if (a.tag === 1) {
      return b;
    }
    if (b.tag === 1) {
      return a;
    }
    return new FpRegex(4, '', a, b);
  };

  const deriv = (c, r) => {
    switch (r.tag) {
      case 0:
      case 1:
        return new FpRegex(0);
      case 2:
        return r.ch === c ? new FpRegex(1) : new FpRegex(0);
      case 3:
        return mkAlt(deriv(c, r.a), deriv(c, r.b));
      case 4: {
        const da = mkSeq(deriv(c, r.a), r.b);
        if (nullable(r.a)) {
          return mkAlt(da, deriv(c, r.b));
        }
        return da;
      }
      default:
        return mkSeq(deriv(c, r.a), new FpRegex(5, '', r.a));
    }
  };

  const matchesGo = (r, s, i, n) => {
    if (r.tag === 0) {
      return false;
    }
    if (i >= n) {
      return nullable(r);
    }
    return matchesGo(deriv(s[i], r), s, i + 1, n);
  };

  const ab = new FpRegex(
    5,
    '',
    new FpRegex(3, '', new FpRegex(2, 'a'), new FpRegex(2, 'b'))
  );
  const pat = new FpRegex(
    4,
    '',
    ab,
    new FpRegex(
      4,
      '',
      new FpRegex(2, 'a'),
      new FpRegex(
        4,
        '',
        new FpRegex(2, 'b'),
        new FpRegex(4, '', new FpRegex(2, 'b'), ab)
      )
    )
  );

  const bodies = ['aababbaaba', 'bbbaabaaab', 'abababbbaa', 'aaaaaaaaab', 'bababababb'];
  const samples = Array.from({ length: size }, (_, i) => {
    const body = bodies[i % 5];
    return i % 2 === 0 ? body + 'ab' : 'ba' + body;
  });

  return (count) => {
    const slice = count === size ? samples : samples.slice(0, count);
    return slice.reduce((acc, s) => {
      const ok = matchesGo(pat, s, 0, s.length);
      return (acc * 3 + (ok ? 1 : 0)) % 1000003;
    }, 0);
  };
};
