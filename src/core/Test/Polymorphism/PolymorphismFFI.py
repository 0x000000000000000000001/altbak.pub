# FP-style native Python implementation (typeclass dictionary passing).

from typing import Callable, NamedTuple


class MonoidishDict(NamedTuple):
    mempty_: int
    mappend_: Callable[[int], Callable[[int], int]]


_INT_MONOIDISH = MonoidishDict(
    mempty_=1,
    mappend_=lambda x: lambda y: x + y,
)


def _poly_loop(dictionary: MonoidishDict, n: int, acc: int) -> int:
    mempty = dictionary.mempty_
    mappend = dictionary.mappend_
    while n != 0:
        acc = mappend(acc)(mempty)
        n -= 1
    return acc


def runPolymorphismFFI(limit: int) -> int:
    return _poly_loop(_INT_MONOIDISH, int(limit), 0)
