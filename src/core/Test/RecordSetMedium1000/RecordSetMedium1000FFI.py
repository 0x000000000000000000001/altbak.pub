# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce
from typing import Callable, NamedTuple


class RecordMedium(NamedTuple):
    a: int
    b: int
    c: int
    d: int
    e: int
    f: int
    g: int
    h: int


def _sum_record(v: RecordMedium) -> int:
    return v.a + v.b + v.c + v.d + v.e + v.f + v.g + v.h


def makeAction(_size: int) -> Callable[[int], int]:
    inp = RecordMedium(1, 2, 3, 4, 5, 6, 7, 8)

    def _run(count: int) -> int:
        result = reduce(lambda r, _: r._replace(h=r.h + 1), range(count), inp)
        return _sum_record(result) + _sum_record(inp)

    return _run
