# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce
from typing import Callable, NamedTuple


class RecordSmall(NamedTuple):
    a: int
    b: int


def _sum_record(v: RecordSmall) -> int:
    return v.a + v.b


def makeAction(_size: int) -> Callable[[int], int]:
    inp = RecordSmall(1, 2)

    def _run(count: int) -> int:
        result = reduce(lambda r, _: r._replace(b=r.b + 1), range(count), inp)
        return _sum_record(result) + _sum_record(inp)

    return _run
