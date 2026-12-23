// FP-style native JS implementation; preparation is outside the timed action.

class FpExpr {
  constructor(tag, val, l, r) {
    this.tag = tag;
    this.val = val;
    this.l = l;
    this.r = r;
  }
}

export const makeAction = (size) => () => {
  const mkExpr = (n, v) => {
    if (n === 0) {
      return v === 0
        ? new FpExpr(0, 1, null, null)
        : new FpExpr(1, v, null, null);
    }
    const vDown = v > 1 ? v - 1 : 0;
    return new FpExpr(2, 0, mkExpr(n - 1, v + 1), mkExpr(n - 1, vDown));
  };

  const appendAdd = (e1, e2) => {
    if (e1.tag === 2) {
      return new FpExpr(2, 0, e1.l, appendAdd(e1.r, e2));
    }
    return new FpExpr(2, 0, e1, e2);
  };

  const appendMul = (e1, e2) => {
    if (e1.tag === 3) {
      return new FpExpr(3, 0, e1.l, appendMul(e1.r, e2));
    }
    return new FpExpr(3, 0, e1, e2);
  };

  const reassoc = (e) => {
    if (e.tag === 2) {
      return appendAdd(reassoc(e.l), reassoc(e.r));
    }
    if (e.tag === 3) {
      return appendMul(reassoc(e.l), reassoc(e.r));
    }
    return e;
  };

  const constFolding = (e) => {
    if (e.tag === 2) {
      const a = constFolding(e.l);
      const b = constFolding(e.r);
      if (a.tag === 1 && b.tag === 1) {
        return new FpExpr(1, (a.val + b.val) % 1000003, null, null);
      }
      if (a.tag === 1 && b.tag === 2 && b.r.tag === 1) {
        return new FpExpr(2, 0, new FpExpr(1, (a.val + b.r.val) % 1000003, null, null), b.l);
      }
      if (a.tag === 1 && b.tag === 2 && b.l.tag === 1) {
        return new FpExpr(2, 0, new FpExpr(1, (a.val + b.l.val) % 1000003, null, null), b.r);
      }
      return new FpExpr(2, 0, a, b);
    }
    if (e.tag === 3) {
      const a = constFolding(e.l);
      const b = constFolding(e.r);
      if (a.tag === 1 && b.tag === 1) {
        return new FpExpr(1, (a.val * b.val) % 1000003, null, null);
      }
      if (a.tag === 1 && b.tag === 3 && b.r.tag === 1) {
        return new FpExpr(3, 0, new FpExpr(1, (a.val * b.r.val) % 1000003, null, null), b.l);
      }
      if (a.tag === 1 && b.tag === 3 && b.l.tag === 1) {
        return new FpExpr(3, 0, new FpExpr(1, (a.val * b.l.val) % 1000003, null, null), b.r);
      }
      return new FpExpr(3, 0, a, b);
    }
    return e;
  };

  const evalExpr = (e) => {
    if (e.tag === 0) {
      return 0;
    }
    if (e.tag === 1) {
      return e.val;
    }
    if (e.tag === 2) {
      return (evalExpr(e.l) + evalExpr(e.r)) % 1000003;
    }
    return (evalExpr(e.l) * evalExpr(e.r)) % 1000003;
  };

  return (count) => {
    const e = mkExpr(count, 1);
    const v1 = evalExpr(e);
    const v2 = evalExpr(constFolding(reassoc(e)));
    return (v1 * 3 + v2) % 1000003;
  };
};
