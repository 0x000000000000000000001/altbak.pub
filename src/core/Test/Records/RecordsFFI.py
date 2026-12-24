# FP-style native Python implementation (immutable nested records).

from functools import reduce
from typing import NamedTuple


class Inner(NamedTuple):
    e: int
    f: int


class Mid(NamedTuple):
    c: int
    d: Inner


class Outer(NamedTuple):
    a: int
    b: Mid


def _step(r: Outer, n: int) -> Outer:
    return Outer(
        r.a + 1,
        Mid(
            r.b.c + 2,
            Inner(r.b.d.e + 3, r.b.d.f + (n % 5)),
        ),
    )


def runRecordsFFI(limit: int) -> int:
    n = int(limit)
    init = Outer(0, Mid(0, Inner(0, 0)))
    final = reduce(_step, range(n, 0, -1), init)
    return final.b.d.f
