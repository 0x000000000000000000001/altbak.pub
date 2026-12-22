// Imperative native JS implementation; preparation is outside the timed action.

class ImpSudoku {
  constructor(puzzle) {
    this.bd = new Int32Array(puzzle);
    const rows = new Int32Array(9);
    const cols = new Int32Array(9);
    const boxes = new Int32Array(9);
    const emp = new Int32Array(81);
    let nemp = 0;
    for (let i = 0; i < 81; i++) {
      const v = puzzle[i];
      if (v === 0) {
        emp[nemp++] = i;
      } else {
        const r = (i / 9) | 0;
        const c = i % 9;
        const b = ((r / 3) | 0) * 3 + ((c / 3) | 0);
        const bit = 1 << v;
        rows[r] |= bit;
        cols[c] |= bit;
        boxes[b] |= bit;
      }
    }
    this.rows = rows;
    this.cols = cols;
    this.boxes = boxes;
    this.emp = emp;
    this.nemp = nemp;
  }

  bt(pos) {
    if (pos >= this.nemp) {
      return true;
    }
    const cell = this.emp[pos];
    const r = (cell / 9) | 0;
    const c = cell % 9;
    const b = ((r / 3) | 0) * 3 + ((c / 3) | 0);
    const used = this.rows[r] | this.cols[c] | this.boxes[b];
    for (let d = 1; d <= 9; d++) {
      const bit = 1 << d;
      if ((used & bit) !== 0) {
        continue;
      }
      this.bd[cell] = d;
      this.rows[r] |= bit;
      this.cols[c] |= bit;
      this.boxes[b] |= bit;
      if (this.bt(pos + 1)) {
        return true;
      }
      this.bd[cell] = 0;
      this.rows[r] &= ~bit;
      this.cols[c] &= ~bit;
      this.boxes[b] &= ~bit;
    }
    return false;
  }
}

export const makeAction = (size) => () => {
  const allPuzzles = [
    new Int32Array([
      5, 3, 0, 0, 7, 0, 0, 0, 0,
      6, 0, 0, 1, 9, 5, 0, 0, 0,
      0, 9, 8, 0, 0, 0, 0, 6, 0,
      8, 0, 0, 0, 6, 0, 0, 0, 3,
      4, 0, 0, 8, 0, 3, 0, 0, 1,
      7, 0, 0, 0, 2, 0, 0, 0, 6,
      0, 6, 0, 0, 0, 0, 2, 8, 0,
      0, 0, 0, 4, 1, 9, 0, 0, 5,
      0, 0, 0, 0, 8, 0, 0, 7, 9,
    ]),
    new Int32Array([
      0, 0, 0, 2, 6, 0, 7, 0, 1,
      6, 8, 0, 0, 7, 0, 0, 9, 0,
      1, 9, 0, 0, 0, 4, 5, 0, 0,
      8, 2, 0, 1, 0, 0, 0, 4, 0,
      0, 0, 4, 6, 0, 2, 9, 0, 0,
      0, 5, 0, 0, 0, 3, 0, 2, 8,
      0, 0, 9, 3, 0, 0, 0, 7, 4,
      0, 4, 0, 0, 5, 0, 0, 3, 6,
      7, 0, 3, 0, 1, 8, 0, 0, 0,
    ]),
    new Int32Array([
      0, 2, 0, 6, 0, 8, 0, 0, 0,
      5, 8, 0, 0, 0, 9, 7, 0, 0,
      0, 0, 0, 0, 4, 0, 0, 0, 0,
      3, 7, 0, 0, 0, 0, 5, 0, 0,
      6, 0, 0, 0, 0, 0, 0, 0, 4,
      0, 0, 8, 0, 0, 0, 0, 1, 3,
      0, 0, 0, 0, 2, 0, 0, 0, 0,
      0, 0, 9, 8, 0, 0, 0, 3, 6,
      0, 0, 0, 3, 0, 6, 0, 9, 0,
    ]),
  ];
  const k0 = size < 0 ? 0 : (size > allPuzzles.length ? allPuzzles.length : size | 0);
  const puzzles = allPuzzles.slice(0, k0);

  return (count) => {
    const k = count < 0 ? 0 : (count > k0 ? k0 : count | 0);
    let acc = 0;
    for (let p = 0; p < k; p++) {
      const solver = new ImpSudoku(puzzles[p]);
      solver.bt(0);
      const bd = solver.bd;
      let sc = 0;
      for (let i = 0; i < 81; i++) {
        sc = (sc * 11 + bd[i]) % 1000003;
      }
      acc = (acc * 31 + sc) % 1000003;
    }
    return acc | 0;
  };
};
