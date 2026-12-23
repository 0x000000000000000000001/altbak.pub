// Imperative native JS implementation; preparation is outside the timed action.

export const makeAction = (size) => () => {
  const maxN = size > 0 ? size | 0 : 0;
  const dims = new Int32Array(maxN + 1);
  for (let i = 0; i <= maxN; i++) {
    dims[i] = 5 + ((i * 17 + 11) % 43);
  }

  return (count) => {
    const n = count < 0 ? 0 : (count > maxN ? maxN : count | 0);
    if (n <= 1) {
      return 0;
    }
    const dp = new Int32Array(n * n);
    for (let cl = 2; cl <= n; cl++) {
      const maxI = n - cl;
      for (let i = 0; i <= maxI; i++) {
        const j = i + cl - 1;
        let best = 1000000000;
        const di = dims[i];
        const dj1 = dims[j + 1];
        const rowI = i * n;
        for (let k = i; k < j; k++) {
          const cost = dp[rowI + k] + dp[(k + 1) * n + j] + di * dims[k + 1] * dj1;
          if (cost < best) {
            best = cost;
          }
        }
        dp[rowI + j] = best;
      }
    }
    return (((dp[n - 1] % 1000003) + 1000003) % 1000003) | 0;
  };
};
