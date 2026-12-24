# Imperative native Python implementation; preparation is outside the timed action.

import math
from typing import Callable


def _i32(x: int) -> int:
    return ((x + 0x80000000) & 0xFFFFFFFF) - 0x80000000


def makeAction(size: int) -> Callable[[int], int]:
    n0 = _i32(size) if size > 0 else 0
    px = [0.0] * n0
    py = [0.0] * n0
    for i in range(n0):
        cl = i % 8
        px[i] = (cl % 4) * 10.0 + (((i * 37 + 11) % 29) - 14) * 0.25
        py[i] = (cl >> 2) * 10.0 + (((i * 53 + 7) % 29) - 14) * 0.25

    def _run(count: int) -> int:
        lim = 0 if count < 0 else (n0 if count > n0 else _i32(count))
        cx = [0.0] * 8
        cy = [0.0] * 8
        for c in range(8):
            idx = c * 19
            if idx < lim:
                cx[c] = px[idx]
                cy[c] = py[idx]

        sx = [0.0] * 8
        sy = [0.0] * 8
        cnt = [0] * 8

        for _ in range(15):
            for c in range(8):
                sx[c] = 0.0
                sy[c] = 0.0
                cnt[c] = 0
            for i in range(lim):
                x = px[i]
                y = py[i]
                best = 0
                best_d = 1.0e18
                for c in range(8):
                    dx = x - cx[c]
                    dy = y - cy[c]
                    d = dx * dx + dy * dy
                    if d < best_d:
                        best_d = d
                        best = c
                sx[best] += x
                sy[best] += y
                cnt[best] += 1
            for c in range(8):
                if cnt[c] > 0:
                    inv = 1.0 / cnt[c]
                    cx[c] = sx[c] * inv
                    cy[c] = sy[c] * inv

        s = 0.0
        for c in range(8):
            s = (s + cx[c] * (c + 1)) + cy[c] * 2.0
        return _i32((math.floor(s * 100.0) + 1000003) % 1000003)

    return _run
