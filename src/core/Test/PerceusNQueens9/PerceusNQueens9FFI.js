// FP-style native JS implementation; preparation is outside the timed action.

class FpIntList {
  constructor(head, tail) {
    this.head = head;
    this.tail = tail;
  }
}

class FpSolList {
  constructor(head, tail) {
    this.head = head;
    this.tail = tail;
  }
}

export const makeAction = (size) => () => {
  const safe = (queen, diag, qs) => {
    if (qs === null) {
      return true;
    }
    const q = qs.head;
    return queen !== q
      && queen !== q + diag
      && queen !== q - diag
      && safe(queen, diag + 1, qs.tail);
  };

  const appendSafe = (k, soln, solns) => {
    if (k <= 0) {
      return solns;
    }
    if (safe(k, 1, soln)) {
      return appendSafe(
        k - 1,
        soln,
        new FpSolList(new FpIntList(k, soln), solns)
      );
    }
    return appendSafe(k - 1, soln, solns);
  };

  const extend = (n, acc, solns) => {
    if (solns === null) {
      return acc;
    }
    return extend(n, appendSafe(n, solns.head, acc), solns.tail);
  };

  const findSolutions = (n, k) => {
    if (k === 0) {
      return new FpSolList(null, null);
    }
    return extend(n, null, findSolutions(n, k - 1));
  };

  const countList = (acc, xs) => {
    if (xs === null) {
      return acc;
    }
    return countList(acc + 1, xs.tail);
  };

  return (count) => countList(0, findSolutions(count, count));
};
