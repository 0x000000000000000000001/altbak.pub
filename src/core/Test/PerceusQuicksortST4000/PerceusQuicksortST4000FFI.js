// FP-style native JS implementation; preparation is outside the timed action.

class FpStep {
  constructor(done, next, res) {
    this.done = done;
    this.next = next;
    this.res = res;
  }
}

class FpPartState {
  constructor(i, j) {
    this.i = i;
    this.j = j;
  }
}

class FpFillState {
  constructor(i, seed) {
    this.i = i;
    this.seed = seed;
  }
}

export const makeAction = (size) => () => {
  const tailRec = (f, init) => {
    let s = init;
    while (true) {
      const st = f(s);
      if (st.done) {
        return st.res;
      }
      s = st.next;
    }
  };

  const peekOr = (idx, arr) => (idx >= 0 && idx < arr.length ? arr[idx] : 0);

  const poke = (idx, val, arr) => {
    if (idx >= 0 && idx < arr.length) {
      arr[idx] = val;
    }
  };

  const swapAt = (i, j, arr) => {
    const vi = peekOr(i, arr);
    const vj = peekOr(j, arr);
    poke(i, vj, arr);
    poke(j, vi, arr);
  };

  const partition = (arr, lo, hi) => {
    const mid = (lo + hi) >> 1;
    swapAt(mid, hi, arr);
    const pivot = peekOr(hi, arr);
    return tailRec((st) => {
      if (st.j >= hi) {
        swapAt(st.i, hi, arr);
        return new FpStep(true, null, st.i);
      }
      const vj = peekOr(st.j, arr);
      if (vj <= pivot) {
        swapAt(st.i, st.j, arr);
        return new FpStep(false, new FpPartState(st.i + 1, st.j + 1), 0);
      }
      return new FpStep(false, new FpPartState(st.i, st.j + 1), 0);
    }, new FpPartState(lo, lo));
  };

  const qsort = (arr, lo, hi) => {
    if (lo >= hi) {
      return;
    }
    const p = partition(arr, lo, hi);
    qsort(arr, lo, p - 1);
    qsort(arr, p + 1, hi);
  };

  const checksum = (xs, n) => tailRec((st) => {
    if (st.i >= n) {
      return new FpStep(true, null, st.seed);
    }
    const v = peekOr(st.i, xs);
    return new FpStep(
      false,
      new FpFillState(st.i + 1, (st.seed * 31 + v + st.i) % 1000003),
      0
    );
  }, new FpFillState(0, 0));

  const input = [];
  tailRec((st) => {
    if (st.i >= size) {
      return new FpStep(true, null, 0);
    }
    const next = (st.seed * 11035 + 12345) % 65521;
    input.push(next);
    return new FpStep(false, new FpFillState(st.i + 1, next), 0);
  }, new FpFillState(0, 12345));

  return (count) => {
    const arr = input.slice(0, count);
    if (count > 1) {
      qsort(arr, 0, count - 1);
    }
    return checksum(arr, count);
  };
};
