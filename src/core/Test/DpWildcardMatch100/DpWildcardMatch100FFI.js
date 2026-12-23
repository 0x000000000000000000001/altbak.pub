// FP-style native JS implementation; preparation is outside the timed action.

export const makeAction = (size) => () => {
  const mkPair = (seed) => {
    const txt = Array.from({ length: 100 }, (_, i) => 2 + ((i * 3 + seed) % 4));
    const pat = Array.from({ length: 66 }, (_, j) => {
      if (j === 65 || j % 11 === 0) {
        return 0;
      }
      if (j % 7 === 0) {
        return 1;
      }
      const extra = seed % 3 === 0 && j === 50 ? 1 : 0;
      return 2 + ((j * 3 + seed + extra) % 4);
    });
    return { txt, pat };
  };

  const initStars = (pat) => {
    const st = pat.reduce(
      (acc, pc) => {
        const all = acc.all && pc === 0;
        return { all, row: acc.row.concat(all) };
      },
      { all: true, row: [true] }
    );
    return st.row;
  };

  const nextRow = (tc, pat, prev) => {
    const st = pat.reduce(
      (acc, pc, idx) => {
        let ok;
        if (pc === 0) {
          ok = prev[idx + 1] || acc.left;
        } else if (pc === 1 || pc === tc) {
          ok = prev[idx];
        } else {
          ok = false;
        }
        return { left: ok, row: acc.row.concat(ok) };
      },
      { left: false, row: [false] }
    );
    return st.row;
  };

  const wildcardMatch = (text, pat) => {
    const m = pat.length;
    const initPrev = initStars(pat);
    const finalPrev = text.reduce((prev, tc) => nextRow(tc, pat, prev), initPrev);
    return finalPrev[m] ?? false;
  };

  const n = size > 0 ? size | 0 : 0;
  const pairs = Array.from({ length: n }, (_, s) => mkPair(s));

  return (count) => {
    const total = pairs.length;
    const k = count < 0 ? 0 : (count > total ? total : count | 0);
    const slice = k === total ? pairs : pairs.slice(0, k);
    return slice.reduce((acc, pair) => {
      const bit = wildcardMatch(pair.txt, pair.pat) ? 1 : 0;
      return (acc * 2 + bit) | 0;
    }, 0) | 0;
  };
};
