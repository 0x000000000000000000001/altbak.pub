# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce
import math
from typing import Callable, NamedTuple


class DotAcc(NamedTuple):
    dot: float
    sx: float
    sy: float


def _i32(x: int) -> int:
    return ((x + 0x80000000) & 0xFFFFFFFF) - 0x80000000


def makeAction(size: int) -> Callable[[int], int]:
    def _dot_step(acc: DotAcc, pair: tuple[float, float]) -> DotAcc:
        a, b = pair
        return DotAcc(acc.dot + a * b, acc.sx + a * a, acc.sy + b * b)

    def _dot_and_norm(xs: tuple[float, ...], ys: tuple[float, ...]) -> float:
        acc = reduce(_dot_step, zip(xs, ys), DotAcc(0.0, 0.0, 0.0))
        return acc.dot / (math.sqrt(acc.sx) * math.sqrt(acc.sy) + 1.0) + acc.dot * 0.001

    def _taxed_sum(rate: float, xs: tuple[float, ...]) -> float:
        return reduce(lambda acc, a: (acc + a * rate) + 0.25, xs, 0.0)

    n0 = size if size > 0 else 0
    xs0 = tuple(((i * 17 + 3) % 97) * 0.125 + 0.5 for i in range(n0))
    ys0 = tuple(((i * 31 + 7) % 89) * 0.125 + 0.25 for i in range(n0))

    def _run(count: int) -> int:
        a = xs0 if count == len(xs0) else xs0[: max(0, count)]
        b = ys0 if count == len(ys0) else ys0[: max(0, count)]
        r1 = _dot_and_norm(a, b)
        r2 = _dot_and_norm(b, a)
        r3 = _taxed_sum(1.07, a) + _taxed_sum(1.13, b)
        v = math.floor((r1 + r2 + r3 * 0.01) * 100.0)
        return _i32(v % 1000003)

    return _run
