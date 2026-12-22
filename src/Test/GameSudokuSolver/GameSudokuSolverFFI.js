// FP-style native JS implementation; preparation is outside the timed action.

export const makeAction = (size) => () => {
  const allPuzzles = [
    [
      5, 3, 0, 0, 7, 0, 0, 0, 0,
      6, 0, 0, 1, 9, 5, 0, 0, 0,
      0, 9, 8, 0, 0, 0, 0, 6, 0,
      8, 0, 0, 0, 6, 0, 0, 0, 3,
      4, 0, 0, 8, 0, 3, 0, 0, 1,
      7, 0, 0, 0, 2, 0, 0, 0, 6,
      0, 6, 0, 0, 0, 0, 2, 8, 0,
      0, 0, 0, 4, 1, 9, 0, 0, 5,
      0, 0, 0, 0, 8, 0, 0, 7, 9,
    ],
    [
      0, 0, 0, 2, 6, 0, 7, 0, 1,
      6, 8, 0, 0, 7, 0, 0, 9, 0,
      1, 9, 0, 0, 0, 4, 5, 0, 0,
      8, 2, 0, 1, 0, 0, 0, 4, 0,
      0, 0, 4, 6, 0, 2, 9, 0, 0,
      0, 5, 0, 0, 0, 3, 0, 2, 8,
      0, 0, 9, 3, 0, 0, 0, 7, 4,
      0, 4, 0, 0, 5, 0, 0, 3, 6,
      7, 0, 3, 0, 1, 8, 0, 0, 0,
    ],
    [
      0, 2, 0, 6, 0, 8, 0, 0, 0,
      5, 8, 0, 0, 0, 9, 7, 0, 0,
      0, 0, 0, 0, 4, 0, 0, 0, 0,
      3, 7, 0, 0, 0, 0, 5, 0, 0,
      6, 0, 0, 0, 0, 0, 0, 0, 4,
      0, 0, 8, 0, 0, 0, 0, 1, 3,
      0, 0, 0, 0, 2, 0, 0, 0, 0,
      0, 0, 9, 8, 0, 0, 0, 3, 6,
      0, 0, 0, 3, 0, 6, 0, 9, 0,
    ],
  ];
  const k0 = size < 0 ? 0 : (size > allPuzzles.length ? allPuzzles.length : size | 0);
  const puzzles = allPuzzles.slice(0, k0);
  const cellIndices = Array.from({ length: 81 }, (_, i) => i);

  const place = (st, cell, r, c, b, d, bit) => {
    const board = st.board.slice();
    const rows = st.rows.slice();
    const cols = st.cols.slice();
    const boxes = st.boxes.slice();
    board[cell] = d;
    rows[r] |= bit;
    cols[c] |= bit;
    boxes[b] |= bit;
    return { board, rows, cols, boxes };
  };

  const tryDigit = (d, cell, r, c, b, used, pos, numEmpty, empties, st) => {
    if (d > 9) {
      return null;
    }
    const bit = 1 << d;
    if ((used & bit) !== 0) {
      return tryDigit(d + 1, cell, r, c, b, used, pos, numEmpty, empties, st);
    }
    const solved = backtrack(pos + 1, numEmpty, empties, place(st, cell, r, c, b, d, bit));
    if (solved !== null) {
      return solved;
    }
    return tryDigit(d + 1, cell, r, c, b, used, pos, numEmpty, empties, st);
  };

  const backtrack = (pos, numEmpty, empties, st) => {
    if (pos >= numEmpty) {
      return st.board;
    }
    const cell = empties[pos];
    const r = (cell / 9) | 0;
    const c = cell % 9;
    const b = ((r / 3) | 0) * 3 + ((c / 3) | 0);
    const used = st.rows[r] | st.cols[c] | st.boxes[b];
    return tryDigit(1, cell, r, c, b, used, pos, numEmpty, empties, st);
  };

  const solveSudoku = (puzzle) => {
    const zeros9 = new Array(9).fill(0);
    const initState = { board: puzzle.slice(), rows: zeros9, cols: zeros9, boxes: zeros9 };
    const acc = cellIndices.reduce(
      (cur, idx) => {
        const v = puzzle[idx];
        if (v === 0) {
          return { st: cur.st, empties: cur.empties.concat(idx) };
        }
        const r = (idx / 9) | 0;
        const c = idx % 9;
        const b = ((r / 3) | 0) * 3 + ((c / 3) | 0);
        return {
          st: place(cur.st, idx, r, c, b, v, 1 << v),
          empties: cur.empties,
        };
      },
      { st: initState, empties: [] }
    );
    const solved = backtrack(0, acc.empties.length, acc.empties, acc.st);
    const board = solved !== null ? solved : puzzle;
    return board.reduce((sum, v) => (sum * 11 + v) % 1000003, 0);
  };

  return (count) => {
    const total = puzzles.length;
    const k = count < 0 ? 0 : (count > total ? total : count | 0);
    const slice = k === total ? puzzles : puzzles.slice(0, k);
    return slice.reduce((acc, p) => (acc * 31 + solveSudoku(p)) % 1000003, 0) | 0;
  };
};
