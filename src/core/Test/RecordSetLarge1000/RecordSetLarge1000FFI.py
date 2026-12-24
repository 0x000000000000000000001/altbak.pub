# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce
from typing import Callable, NamedTuple


class RecordLarge(NamedTuple):
    a: int
    b: int
    c: int
    d: int
    e: int
    f: int
    g: int
    h: int
    i: int
    j: int
    k: int
    l: int
    m: int
    n: int
    o: int
    p: int


def _sum_record(v: RecordLarge) -> int:
    return (
        v.a + v.b + v.c + v.d + v.e + v.f + v.g + v.h
        + v.i + v.j + v.k + v.l + v.m + v.n + v.o + v.p
    )


def makeAction(_size: int) -> Callable[[int], int]:
    inp = RecordLarge(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)

    def _run(count: int) -> int:
        result = reduce(lambda r, _: r._replace(p=r.p + 1), range(count), inp)
        return _sum_record(result) + _sum_record(inp)

    return _run
