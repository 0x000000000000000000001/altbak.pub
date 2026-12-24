# Imperative native Python implementation; preparation is outside the timed action.

import math
from typing import Callable


def _i32(x: int) -> int:
    return ((x + 0x80000000) & 0xFFFFFFFF) - 0x80000000


def makeAction(size: int) -> Callable[[int], int]:
    n0 = _i32(size) if size > 0 else 0
    xs = [((i * 17 + 3) % 97) * 0.125 + 0.5 for i in range(n0)]
    ys = [((i * 31 + 7) % 89) * 0.125 + 0.25 for i in range(n0)]

    def _run(count: int) -> int:
        lim = 0 if count < 0 else (n0 if count > n0 else _i32(count))
        dot1 = 0.0
        sx1 = 0.0
        sy1 = 0.0
        for i in range(lim):
            av = xs[i]
            bv = ys[i]
            dot1 += av * bv
            sx1 += av * av
            sy1 += bv * bv
        r1 = dot1 / (math.sqrt(sx1) * math.sqrt(sy1) + 1.0) + dot1 * 0.001

        dot2 = 0.0
        sx2 = 0.0
        sy2 = 0.0
        for i in range(lim):
            av = ys[i]
            bv = xs[i]
            dot2 += av * bv
            sx2 += av * av
            sy2 += bv * bv
        r2 = dot2 / (math.sqrt(sx2) * math.sqrt(sy2) + 1.0) + dot2 * 0.001

        t1 = 0.0
        for i in range(lim):
            t1 = (t1 + xs[i] * 1.07) + 0.25
        t2 = 0.0
        for i in range(lim):
            t2 = (t2 + ys[i] * 1.13) + 0.25
        r3 = t1 + t2
        v = math.floor((r1 + r2 + r3 * 0.01) * 100.0)
        return _i32(v % 1000003)

    return _run
