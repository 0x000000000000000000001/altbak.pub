# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce


def _i32(x: int) -> int:
    return ((x + 0x80000000) & 0xFFFFFFFF) - 0x80000000


def _js_mul(a: int, b: int) -> int:
    return _i32(int(float(a) * float(b)))


def _mix32(h: int, x: int) -> int:
    h1 = _js_mul(h ^ x, 16777619)
    h2 = _i32((h1 << 13) | ((h1 & 0xFFFFFFFF) >> 19))
    t = _i32(_js_mul(h2, 5) + 386429219)
    return _i32(t ^ ((h2 & 0xFFFFFFFF) >> 16))


def makeAction(size: int):
    xs = tuple(_i32(_js_mul(i, -1640531535) ^ _i32(i * 31 + 17)) for i in range(size))

    def _run(count: int) -> int:
        cur = xs if count == len(xs) else xs[:count]
        return reduce(_mix32, cur, -2128831035) & 2147483647

    return _run
