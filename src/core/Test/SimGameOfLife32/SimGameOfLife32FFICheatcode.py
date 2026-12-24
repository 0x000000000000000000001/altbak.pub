# Imperative native Python implementation; preparation is outside the timed action.

from typing import Callable


def _i32(x: int) -> int:
    return ((x + 0x80000000) & 0xFFFFFFFF) - 0x80000000


def makeAction(_size: int) -> Callable[[int], int]:
    init_grid = bytearray(1 if ((i * 17 + 3) % 5) < 2 else 0 for i in range(1024))

    def _run(gens: int) -> int:
        max_g = _i32(gens) if gens > 0 else 0
        cur = bytearray(init_grid)
        nxt = bytearray(1024)
        for _ in range(max_g):
            for y in range(32):
                ym = ((y - 1) & 31) << 5
                y0 = y << 5
                yp = ((y + 1) & 31) << 5
                for x in range(32):
                    xm = (x - 1) & 31
                    xp = (x + 1) & 31
                    nb = (
                        cur[ym + xm]
                        + cur[ym + x]
                        + cur[ym + xp]
                        + cur[y0 + xm]
                        + cur[y0 + xp]
                        + cur[yp + xm]
                        + cur[yp + x]
                        + cur[yp + xp]
                    )
                    idx = y0 + x
                    nxt[idx] = 1 if nb == 3 or (cur[idx] == 1 and nb == 2) else 0
            cur, nxt = nxt, cur
        acc = 0
        for i in range(1024):
            acc = (acc + cur[i] * (i + 1)) % 1000003
        return _i32(acc)

    return _run
