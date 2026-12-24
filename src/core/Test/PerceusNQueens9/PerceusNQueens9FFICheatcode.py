# Imperative native Python implementation; preparation is outside the timed action.

from typing import Callable


def _solve(n: int, row: int, placed: list[int]) -> int:
    if row == n:
        return 1
    count = 0
    for q in range(1, n + 1):
        ok = True
        for i in range(row):
            d = row - i
            p = placed[i]
            if p == q or p == q + d or p == q - d:
                ok = False
                break
        if ok:
            placed[row] = q
            count += _solve(n, row + 1, placed)
    return count


def makeAction(_size: int) -> Callable[[int], int]:
    def _run(count: int) -> int:
        placed = [0] * (count if count > 0 else 1)
        return _solve(count, 0, placed)

    return _run
