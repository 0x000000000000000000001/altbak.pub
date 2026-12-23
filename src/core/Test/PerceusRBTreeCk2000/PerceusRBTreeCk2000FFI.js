// FP-style native JS implementation; preparation is outside the timed action.

class FpTree {
  constructor(color, left, key, val, right) {
    this.color = color;
    this.left = left;
    this.key = key;
    this.val = val;
    this.right = right;
  }
}

class FpList {
  constructor(head, tail) {
    this.head = head;
    this.tail = tail;
  }
}

export const makeAction = (size) => () => {
  const isRed = (t) => t !== null && t.color === 0;

  const balance1 = (kv, vv, t, x) => {
    if (x === null) {
      return null;
    }
    if (x.left !== null && x.left.color === 0) {
      const ll = x.left;
      return new FpTree(
        0,
        new FpTree(1, ll.left, ll.key, ll.val, ll.right),
        x.key,
        x.val,
        new FpTree(1, x.right, kv, vv, t)
      );
    }
    if (x.right !== null && x.right.color === 0) {
      const lr = x.right;
      return new FpTree(
        0,
        new FpTree(1, x.left, x.key, x.val, lr.left),
        lr.key,
        lr.val,
        new FpTree(1, lr.right, kv, vv, t)
      );
    }
    return new FpTree(
      1,
      new FpTree(0, x.left, x.key, x.val, x.right),
      kv,
      vv,
      t
    );
  };

  const balance2 = (t, kv, vv, x) => {
    if (x === null) {
      return null;
    }
    if (x.left !== null && x.left.color === 0) {
      const rl = x.left;
      return new FpTree(
        0,
        new FpTree(1, t, kv, vv, rl.left),
        rl.key,
        rl.val,
        new FpTree(1, rl.right, x.key, x.val, x.right)
      );
    }
    if (x.right !== null && x.right.color === 0) {
      const rr = x.right;
      return new FpTree(
        0,
        new FpTree(1, t, kv, vv, x.left),
        x.key,
        x.val,
        new FpTree(1, rr.left, rr.key, rr.val, rr.right)
      );
    }
    return new FpTree(
      1,
      t,
      kv,
      vv,
      new FpTree(0, x.left, x.key, x.val, x.right)
    );
  };

  const ins = (t, kx, vx) => {
    if (t === null) {
      return new FpTree(0, null, kx, vx, null);
    }
    if (t.color === 0) {
      if (kx < t.key) {
        return new FpTree(0, ins(t.left, kx, vx), t.key, t.val, t.right);
      }
      if (t.key < kx) {
        return new FpTree(0, t.left, t.key, t.val, ins(t.right, kx, vx));
      }
      return new FpTree(0, t.left, kx, vx, t.right);
    }
    if (kx < t.key) {
      if (isRed(t.left)) {
        return balance1(t.key, t.val, t.right, ins(t.left, kx, vx));
      }
      return new FpTree(1, ins(t.left, kx, vx), t.key, t.val, t.right);
    }
    if (t.key < kx) {
      if (isRed(t.right)) {
        return balance2(t.left, t.key, t.val, ins(t.right, kx, vx));
      }
      return new FpTree(1, t.left, t.key, t.val, ins(t.right, kx, vx));
    }
    return new FpTree(1, t.left, kx, vx, t.right);
  };

  const setBlack = (t) => {
    if (t === null) {
      return null;
    }
    return new FpTree(1, t.left, t.key, t.val, t.right);
  };

  const insert = (t, k, v) => {
    if (isRed(t)) {
      return setBlack(ins(t, k, v));
    }
    return ins(t, k, v);
  };

  const findVal = (t, k) => {
    if (t === null) {
      return 0;
    }
    if (k < t.key) {
      return findVal(t.left, k);
    }
    if (t.key < k) {
      return findVal(t.right, k);
    }
    return t.val;
  };

  const lookupSum = (t, i, stride, acc) => {
    if (i <= 0) {
      return acc;
    }
    const v = findVal(t, (i * stride) % 2000);
    return lookupSum(t, i - 1, stride, (acc + v) % 1000003);
  };

  const buildCheckpoints = (i, n, t, acc) => {
    if (i >= n) {
      return new FpList(t, acc);
    }
    const key = (i * 37 + 13) % n;
    const tNext = insert(t, key, (i * 7 + 1) % 997);
    const accNext = i % 5 === 0 ? new FpList(tNext, acc) : acc;
    return buildCheckpoints(i + 1, n, tNext, accNext);
  };

  const foldl = (f, acc, xs) => {
    if (xs === null) {
      return acc;
    }
    return foldl(f, f(acc, xs.head), xs.tail);
  };

  return (count) => {
    const snapshots = buildCheckpoints(0, count, null, null);
    return foldl(
      (acc, tr) => (acc * 3 + lookupSum(tr, 12, 167, 0)) % 1000003,
      0,
      snapshots
    );
  };
};
