// Imperative native JS implementation; preparation is outside the timed action.

const solve = (n, row, placed) => {
  if (row === n) {
    return 1;
  }
  let count = 0;
  for (let q = 1; q <= n; q++) {
    let ok = true;
    for (let i = 0; i < row; i++) {
      const d = row - i;
      const p = placed[i];
      if (p === q || p === q + d || p === q - d) {
        ok = false;
        break;
      }
    }
    if (ok) {
      placed[row] = q;
      count += solve(n, row + 1, placed);
    }
  }
  return count;
};

export const makeAction = (size) => () => {
  return (count) => {
    const placed = new Int32Array(count > 0 ? count : 1);
    return solve(count, 0, placed);
  };
};
