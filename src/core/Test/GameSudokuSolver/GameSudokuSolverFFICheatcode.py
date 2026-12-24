# Imperative native Python implementation; preparation is outside the timed action.

_ALL_PUZZLES = (
    (
        5, 3, 0, 0, 7, 0, 0, 0, 0,
        6, 0, 0, 1, 9, 5, 0, 0, 0,
        0, 9, 8, 0, 0, 0, 0, 6, 0,
        8, 0, 0, 0, 6, 0, 0, 0, 3,
        4, 0, 0, 8, 0, 3, 0, 0, 1,
        7, 0, 0, 0, 2, 0, 0, 0, 6,
        0, 6, 0, 0, 0, 0, 2, 8, 0,
        0, 0, 0, 4, 1, 9, 0, 0, 5,
        0, 0, 0, 0, 8, 0, 0, 7, 9,
    ),
    (
        0, 0, 0, 2, 6, 0, 7, 0, 1,
        6, 8, 0, 0, 7, 0, 0, 9, 0,
        1, 9, 0, 0, 0, 4, 5, 0, 0,
        8, 2, 0, 1, 0, 0, 0, 4, 0,
        0, 0, 4, 6, 0, 2, 9, 0, 0,
        0, 5, 0, 0, 0, 3, 0, 2, 8,
        0, 0, 9, 3, 0, 0, 0, 7, 4,
        0, 4, 0, 0, 5, 0, 0, 3, 6,
        7, 0, 3, 0, 1, 8, 0, 0, 0,
    ),
    (
        0, 2, 0, 6, 0, 8, 0, 0, 0,
        5, 8, 0, 0, 0, 9, 7, 0, 0,
        0, 0, 0, 0, 4, 0, 0, 0, 0,
        3, 7, 0, 0, 0, 0, 5, 0, 0,
        6, 0, 0, 0, 0, 0, 0, 0, 4,
        0, 0, 8, 0, 0, 0, 0, 1, 3,
        0, 0, 0, 0, 2, 0, 0, 0, 0,
        0, 0, 9, 8, 0, 0, 0, 3, 6,
        0, 0, 0, 3, 0, 6, 0, 9, 0,
    ),
)


class _ImpSudoku:
    __slots__ = ("bd", "rows", "cols", "boxes", "emp", "nemp")

    def __init__(self, puzzle: tuple[int, ...]) -> None:
        self.bd = list(puzzle)
        rows = [0] * 9
        cols = [0] * 9
        boxes = [0] * 9
        emp = [0] * 81
        nemp = 0
        for i in range(81):
            v = puzzle[i]
            if v == 0:
                emp[nemp] = i
                nemp += 1
            else:
                r = i // 9
                c = i % 9
                b = (r // 3) * 3 + (c // 3)
                bit = 1 << v
                rows[r] |= bit
                cols[c] |= bit
                boxes[b] |= bit
        self.rows = rows
        self.cols = cols
        self.boxes = boxes
        self.emp = emp
        self.nemp = nemp

    def bt(self, pos: int) -> bool:
        if pos >= self.nemp:
            return True
        cell = self.emp[pos]
        r = cell // 9
        c = cell % 9
        b = (r // 3) * 3 + (c // 3)
        rows = self.rows
        cols = self.cols
        boxes = self.boxes
        bd = self.bd
        used = rows[r] | cols[c] | boxes[b]
        for d in range(1, 10):
            bit = 1 << d
            if (used & bit) != 0:
                continue
            bd[cell] = d
            rows[r] |= bit
            cols[c] |= bit
            boxes[b] |= bit
            if self.bt(pos + 1):
                return True
            bd[cell] = 0
            rows[r] &= ~bit
            cols[c] &= ~bit
            boxes[b] &= ~bit
        return False


def makeAction(size: int):
    k0 = 0 if size < 0 else (len(_ALL_PUZZLES) if size > len(_ALL_PUZZLES) else int(size))
    puzzles = _ALL_PUZZLES[:k0]

    def _run(count: int) -> int:
        k = 0 if count < 0 else (k0 if count > k0 else int(count))
        acc = 0
        for p in range(k):
            solver = _ImpSudoku(puzzles[p])
            solver.bt(0)
            bd = solver.bd
            sc = 0
            for i in range(81):
                sc = (sc * 11 + bd[i]) % 1000003
            acc = (acc * 31 + sc) % 1000003
        return acc

    return _run
