# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce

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

_CELL_INDICES = tuple(range(81))
_ZEROS_9 = (0,) * 9


def _place(st, cell: int, r: int, c: int, b: int, d: int, bit: int):
    board, rows, cols, boxes = st
    return (
        board[:cell] + (d,) + board[cell + 1 :],
        rows[:r] + (rows[r] | bit,) + rows[r + 1 :],
        cols[:c] + (cols[c] | bit,) + cols[c + 1 :],
        boxes[:b] + (boxes[b] | bit,) + boxes[b + 1 :],
    )


def _try_digit(d: int, cell: int, r: int, c: int, b: int, used: int, pos: int, num_empty: int, empties: tuple[int, ...], st):
    if d > 9:
        return None
    bit = 1 << d
    if (used & bit) != 0:
        return _try_digit(d + 1, cell, r, c, b, used, pos, num_empty, empties, st)
    solved = _backtrack(pos + 1, num_empty, empties, _place(st, cell, r, c, b, d, bit))
    if solved is not None:
        return solved
    return _try_digit(d + 1, cell, r, c, b, used, pos, num_empty, empties, st)


def _backtrack(pos: int, num_empty: int, empties: tuple[int, ...], st):
    if pos >= num_empty:
        return st[0]
    cell = empties[pos]
    r = cell // 9
    c = cell % 9
    b = (r // 3) * 3 + (c // 3)
    used = st[1][r] | st[2][c] | st[3][b]
    return _try_digit(1, cell, r, c, b, used, pos, num_empty, empties, st)


def _solve_sudoku(puzzle: tuple[int, ...]) -> int:
    init_state = (puzzle, _ZEROS_9, _ZEROS_9, _ZEROS_9)

    def _init_step(cur, idx: int):
        st, empties = cur
        v = puzzle[idx]
        if v == 0:
            return (st, empties + (idx,))
        r = idx // 9
        c = idx % 9
        b = (r // 3) * 3 + (c // 3)
        return (_place(st, idx, r, c, b, v, 1 << v), empties)

    st, empties = reduce(_init_step, _CELL_INDICES, (init_state, ()))
    solved = _backtrack(0, len(empties), empties, st)
    board = solved if solved is not None else puzzle
    return reduce(lambda total, v: (total * 11 + v) % 1000003, board, 0)


def makeAction(size: int):
    k0 = 0 if size < 0 else (len(_ALL_PUZZLES) if size > len(_ALL_PUZZLES) else int(size))
    puzzles = _ALL_PUZZLES[:k0]

    def _run(count: int) -> int:
        total = len(puzzles)
        k = 0 if count < 0 else (total if count > total else int(count))
        cur = puzzles if k == total else puzzles[:k]
        return reduce(lambda acc, p: (acc * 31 + _solve_sudoku(p)) % 1000003, cur, 0)

    return _run
