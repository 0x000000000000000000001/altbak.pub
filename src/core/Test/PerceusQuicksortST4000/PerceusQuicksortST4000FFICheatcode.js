// Imperative native JS implementation; preparation is outside the timed action.

const sort = (a, lo, hi) => {
  if (lo >= hi) {
    return;
  }
  const mid = (lo + hi) >> 1;
  const pivot = a[mid];
  a[mid] = a[hi];
  a[hi] = pivot;
  let i = lo;
  for (let j = lo; j < hi; j++) {
    const vj = a[j];
    if (vj <= pivot) {
      a[j] = a[i];
      a[i] = vj;
      i++;
    }
  }
  a[hi] = a[i];
  a[i] = pivot;
  sort(a, lo, i - 1);
  sort(a, i + 1, hi);
};

export const makeAction = (size) => () => {
  const input = new Int32Array(size > 0 ? size : 0);
  let seed = 12345;
  for (let i = 0; i < size; i++) {
    seed = (seed * 11035 + 12345) % 65521;
    input[i] = seed;
  }
  return (count) => {
    const work = input.slice(0, count);
    if (count > 1) {
      sort(work, 0, count - 1);
    }
    let acc = 0;
    for (let i = 0; i < count; i++) {
      acc = (acc * 31 + work[i] + i) % 1000003;
    }
    return acc;
  };
};
