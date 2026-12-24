# Imperative native Python implementation; preparation is outside the timed action.

from typing import Callable


def _i32(x: int) -> int:
    return ((x + 0x80000000) & 0xFFFFFFFF) - 0x80000000


def makeAction(size: int) -> Callable[[int], int]:
    n0 = _i32(size) if size > 0 else 0
    total = n0 * n0
    src = [(i * 53 + 17) % 256 for i in range(total)]

    def _run(count: int) -> int:
        sz = 0 if count < 0 else (n0 if count > n0 else _i32(count))
        ct = sz * sz
        blur = [0] * ct
        lim = sz - 1
        for y in range(1, lim):
            r0 = (y - 1) * sz
            r1 = y * sz
            r2 = (y + 1) * sz
            for x in range(1, lim):
                blur[r1 + x] = (
                    src[r0 + x - 1]
                    + (src[r0 + x] << 1)
                    + src[r0 + x + 1]
                    + (src[r1 + x - 1] << 1)
                    + (src[r1 + x] << 2)
                    + (src[r1 + x + 1] << 1)
                    + src[r2 + x - 1]
                    + (src[r2 + x] << 1)
                    + src[r2 + x + 1]
                ) >> 4

        acc = 0
        for y in range(1, lim):
            r0 = (y - 1) * sz
            r1 = y * sz
            r2 = (y + 1) * sz
            for x in range(1, lim):
                gx = (
                    blur[r0 + x + 1] + (blur[r1 + x + 1] << 1) + blur[r2 + x + 1]
                ) - (
                    blur[r0 + x - 1] + (blur[r1 + x - 1] << 1) + blur[r2 + x - 1]
                )
                gy = (
                    blur[r2 + x - 1] + (blur[r2 + x] << 1) + blur[r2 + x + 1]
                ) - (
                    blur[r0 + x - 1] + (blur[r0 + x] << 1) + blur[r0 + x + 1]
                )
                if gx < 0:
                    gx = -gx
                if gy < 0:
                    gy = -gy
                acc = (acc * 3 + gx + gy) % 1000003
        return _i32(acc)

    return _run
