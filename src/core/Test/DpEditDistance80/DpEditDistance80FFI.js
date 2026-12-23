// FP-style native JS implementation; preparation is outside the timed action.

export const makeAction = (size) => () => {
  const mkCodes = (seed, len) =>
    Array.from({ length: len }, (_, i) => 97 + ((i * seed + 7) % 13));

  const nextRow = (i, ca, b, prev) => {
    const state = b.reduce(
      (st, cb, idx) => {
        const diag = prev[idx];
        const up = prev[idx + 1];
        const left = st.left;
        let cost;
        if (ca === cb) {
          cost = diag;
        } else {
          let mn = diag < up ? diag : up;
          if (left < mn) {
            mn = left;
          }
          cost = 1 + mn;
        }
        return { left: cost, row: st.row.concat(cost) };
      },
      { left: i, row: [i] }
    );
    return state.row;
  };

  const editDistance = (a, b) => {
    const n = b.length;
    const initRow = Array.from({ length: n + 1 }, (_, i) => i);
    const finalRow = a.reduce(
      (prev, ca, idx) => nextRow(idx + 1, ca, b, prev),
      initRow
    );
    return finalRow[n] ?? 0;
  };

  const len = size > 0 ? size | 0 : 0;
  const a = mkCodes(5, len);
  const b = mkCodes(9, len);
  const c = mkCodes(11, len);

  return (count) => {
    const total = a.length;
    const k = count < 0 ? 0 : (count > total ? total : count | 0);
    const sa = k === total ? a : a.slice(0, k);
    const sb = k === total ? b : b.slice(0, k);
    const sc = k === total ? c : c.slice(0, k);
    const d1 = editDistance(sa, sb);
    const d2 = editDistance(sb, sc);
    const d3 = editDistance(sa, sc);
    return (d1 * 10000 + d2 * 100 + d3) | 0;
  };
};
