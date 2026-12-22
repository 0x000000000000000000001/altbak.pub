// FP-style native JS implementation; preparation is outside the timed action.

class FpExpr {
  constructor(tag, val, a, b) {
    this.tag = tag;
    this.val = val;
    this.a = a;
    this.b = b;
  }
}

export const makeAction = (size) => () => {
  const mod = (a) => {
    const r = a % 1000003;
    return r < 0 ? r + 1000003 : r;
  };

  const pownGo = (a, k, acc) => {
    if (k <= 0) {
      return acc;
    }
    return pownGo(a, k - 1, mod(acc * a));
  };

  const addE = (a, b) => {
    if (a.tag === 0 && b.tag === 0) {
      return new FpExpr(0, mod(a.val + b.val), null, null);
    }
    if (a.tag === 0 && a.val === 0) {
      return b;
    }
    if (b.tag === 0 && b.val === 0) {
      return a;
    }
    if (b.tag === 0) {
      return addE(b, a);
    }
    if (a.tag === 0 && b.tag === 2 && b.a.tag === 0) {
      return addE(new FpExpr(0, mod(a.val + b.a.val), null, null), b.b);
    }
    if (b.tag === 2 && b.a.tag === 0) {
      return addE(b.a, addE(a, b.b));
    }
    if (a.tag === 2) {
      return addE(a.a, addE(a.b, b));
    }
    return new FpExpr(2, 0, a, b);
  };

  const mulE = (a, b) => {
    if (a.tag === 0 && b.tag === 0) {
      return new FpExpr(0, mod(a.val * b.val), null, null);
    }
    if ((a.tag === 0 && a.val === 0) || (b.tag === 0 && b.val === 0)) {
      return new FpExpr(0, 0, null, null);
    }
    if (a.tag === 0 && a.val === 1) {
      return b;
    }
    if (b.tag === 0 && b.val === 1) {
      return a;
    }
    if (b.tag === 0) {
      return mulE(b, a);
    }
    if (a.tag === 0 && b.tag === 3 && b.a.tag === 0) {
      return mulE(new FpExpr(0, mod(a.val * b.a.val), null, null), b.b);
    }
    if (b.tag === 3 && b.a.tag === 0) {
      return mulE(b.a, mulE(a, b.b));
    }
    if (a.tag === 3) {
      return mulE(a.a, mulE(a.b, b));
    }
    return new FpExpr(3, 0, a, b);
  };

  const powE = (a, b) => {
    if (a.tag === 0 && b.tag === 0) {
      return new FpExpr(0, pownGo(a.val, b.val, 1), null, null);
    }
    if (b.tag === 0 && b.val === 0) {
      return new FpExpr(0, 1, null, null);
    }
    if (b.tag === 0 && b.val === 1) {
      return a;
    }
    if (a.tag === 0 && a.val === 0) {
      return new FpExpr(0, 0, null, null);
    }
    return new FpExpr(4, 0, a, b);
  };

  const lnE = (f) => {
    if (f.tag === 0 && f.val === 1) {
      return new FpExpr(0, 0, null, null);
    }
    return new FpExpr(5, 0, f, null);
  };

  const deriv = (x, e) => {
    switch (e.tag) {
      case 0:
        return new FpExpr(0, 0, null, null);
      case 1:
        return new FpExpr(0, x === e.val ? 1 : 0, null, null);
      case 2:
        return addE(deriv(x, e.a), deriv(x, e.b));
      case 3:
        return addE(mulE(e.a, deriv(x, e.b)), mulE(e.b, deriv(x, e.a)));
      case 4:
        return mulE(
          powE(e.a, e.b),
          addE(
            mulE(mulE(e.b, deriv(x, e.a)), powE(e.a, new FpExpr(0, -1, null, null))),
            mulE(lnE(e.a), deriv(x, e.b))
          )
        );
      default:
        return mulE(deriv(x, e.a), powE(e.a, new FpExpr(0, -1, null, null)));
    }
  };

  const countNodes = (e) => {
    if (e.tag <= 1) {
      return 1;
    }
    if (e.tag === 5) {
      return 1 + countNodes(e.a);
    }
    return 1 + countNodes(e.a) + countNodes(e.b);
  };

  const nest = (i, e, acc) => {
    if (i <= 0) {
      return acc;
    }
    const eNext = deriv(1, e);
    const c = countNodes(eNext);
    return nest(i - 1, eNext, mod(acc * 31 + c));
  };

  return (count) => {
    const init = new FpExpr(
      4,
      0,
      new FpExpr(1, 1, null, null),
      new FpExpr(1, 1, null, null)
    );
    return nest(count, init, 0);
  };
};
