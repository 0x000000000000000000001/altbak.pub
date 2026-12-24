# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce
from typing import Callable


def _i32(x: int) -> int:
    return ((x + 0x80000000) & 0xFFFFFFFF) - 0x80000000


def makeAction(_size: int) -> Callable[[int], int]:
    indices = tuple(range(1024))
    init_grid = tuple(1 if ((i * 17 + 3) % 5) < 2 else 0 for i in indices)

    def _next_cell(cur: tuple[int, ...], idx: int) -> int:
        y = idx >> 5
        x = idx & 31
        row_up = ((y - 1) & 31) << 5
        row_mid = y << 5
        row_dn = ((y + 1) & 31) << 5
        xm = (x - 1) & 31
        xp = (x + 1) & 31
        nb = (
            cur[row_up + xm]
            + cur[row_up + x]
            + cur[row_up + xp]
            + cur[row_mid + xm]
            + cur[row_mid + xp]
            + cur[row_dn + xm]
            + cur[row_dn + x]
            + cur[row_dn + xp]
        )
        return 1 if nb == 3 or (cur[idx] == 1 and nb == 2) else 0

    def _step_grid(cur: tuple[int, ...]) -> tuple[int, ...]:
        return tuple(_next_cell(cur, idx) for idx in indices)

    def _sum_grid(cur: tuple[int, ...]) -> int:
        return reduce(lambda acc, i: (acc + cur[i] * (i + 1)) % 1000003, indices, 0)

    def _gen_loop(g: int, max_g: int, cur: tuple[int, ...]) -> int:
        if g >= max_g:
            return _sum_grid(cur)
        return _gen_loop(g + 1, max_g, _step_grid(cur))

    def _run(gens: int) -> int:
        max_g = _i32(gens) if gens > 0 else 0
        return _i32(_gen_loop(0, max_g, init_grid))

    return _run
