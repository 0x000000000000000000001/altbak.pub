# FP-style native Python implementation; preparation is outside the timed action.

from dataclasses import dataclass
from functools import reduce
import math


@dataclass(frozen=True, slots=True)
class _Pair:
    x: int
    y: int


def _poly_step(ge, add, mul, zero, one, to_int, thr, xs) -> int:
    reduced = reduce(
        lambda acc, x: add(acc, x) if ge(x, thr) else add(mul(acc, one), x),
        xs,
        zero,
    )
    return to_int(reduced) % 1000003


def makeAction(size: int):
    ints = tuple((i * 13 + 5) % 97 for i in range(size))
    nums = tuple(
        (1.5 if i % 2 == 0 else 0.5) + (2.0 if i % 5 == 0 else 0.25)
        for i in range(size)
    )
    pairs = tuple(_Pair(i % 53, (i * 7) % 41) for i in range(size))

    def _run(count: int) -> int:
        i_slice = ints if count == len(ints) else ints[:count]
        n_slice = nums if count == len(nums) else nums[:count]
        p_slice = pairs if count == len(pairs) else pairs[:count]

        ge_num = lambda a, b: a >= b
        add_num = lambda a, b: a + b
        mul_num = lambda a, b: a * b

        s1 = _poly_step(ge_num, add_num, mul_num, 0, 1, lambda x: x, 40, i_slice)
        s2 = _poly_step(ge_num, add_num, mul_num, 0.0, 1.0, math.floor, 1.0, n_slice)
        s3 = _poly_step(ge_num, add_num, mul_num, 0, 1, lambda x: x, 40, i_slice)
        s4 = _poly_step(
            lambda a, b: a.x > b.x if a.x != b.x else a.y >= b.y,
            lambda a, b: _Pair((a.x + b.x) % 1000003, (a.y + b.y) % 1000003),
            lambda a, b: _Pair((a.x * b.x) % 1000003, (a.y * b.y) % 1000003),
            _Pair(0, 0),
            _Pair(1, 1),
            lambda p: p.x + p.y,
            _Pair(20, 10),
            p_slice,
        )
        return (s1 + s2 + s3 + s4) % 1000003

    return _run
