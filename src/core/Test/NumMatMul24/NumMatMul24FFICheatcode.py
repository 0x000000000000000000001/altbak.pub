# Imperative native Python implementation; preparation is outside the timed action.

import math
from typing import Callable


def _i32(x: int) -> int:
    return ((x + 0x80000000) & 0xFFFFFFFF) - 0x80000000


def makeAction(size: int) -> Callable[[int], int]:
    n0 = _i32(size) if size > 0 else 0
    total = n0 * n0
    a = [((i * 13 + 5) % 23) * 0.25 for i in range(total)]
    b = [((i * 19 + 7) % 29) * 0.25 for i in range(total)]

    def _run(count: int) -> int:
        n = 0 if count < 0 else (n0 if count > n0 else _i32(count))
        c_row = [0.0] * n
        s = 0.0
        for i in range(n):
            for j in range(n):
                c_row[j] = 0.0
            row_i = i * n
            for k in range(n):
                aik = a[row_i + k]
                row_k = k * n
                for j in range(n):
                    c_row[j] += aik * b[row_k + j]
            for j in range(n):
                s += c_row[j]
        return _i32(math.floor(s * 10.0) % 1000003)

    return _run
