# FP-style native Python implementation (immutable frozenset algebra); preparation is outside the timed action.

from functools import reduce
from typing import Callable


def makeAction(size: int) -> Callable[[int], int]:
    n0 = max(0, size)
    as_vals = tuple((i * 37 + 11) % 1500 for i in range(n0))
    bs_vals = tuple(500 + ((i * 43 + 7) % 1500) for i in range(n0))
    qs_vals = tuple((i * 29) % 2200 for i in range(n0))

    def _run(count: int) -> int:
        a_slice = as_vals if count == len(as_vals) else as_vals[: max(0, count)]
        b_slice = bs_vals if count == len(bs_vals) else bs_vals[: max(0, count)]
        q_slice = qs_vals if count == len(qs_vals) else qs_vals[: max(0, count)]
        sa = frozenset(a_slice)
        sb = frozenset(b_slice)
        su = sa | sb
        si = sa & sb
        sd = sa - sb
        hits = sum(1 for x in q_slice if x in su)
        s1 = reduce(lambda acc, x: (acc + x) % 1000003, si, 0)
        s2 = reduce(lambda acc, x: (acc + x) % 1000003, sd, 0)
        return (hits * 13 + s1 + s2 + len(su)) % 1000003

    return _run
