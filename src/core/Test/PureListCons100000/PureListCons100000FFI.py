# FP-style native Python implementation; preparation is outside the timed action.

from typing import Callable, NamedTuple


class Cons(NamedTuple):
    head: int
    tail: "Cons | None"


def _build_list(count: int) -> Cons | None:
    acc: Cons | None = None
    for n in range(count, 0, -1):
        acc = Cons((n % 1000) + 1, acc)
    return acc


def _fold_list(
    f: Callable[[int], Callable[[int], Callable[[int], int]]],
    init: int,
    lst: Cons | None,
) -> int:
    acc = init
    cur = lst
    idx = 0
    while cur is not None:
        acc = f(idx)(acc)(cur.head)
        cur = cur.tail
        idx += 1
    return acc


def makeAction(_size: int) -> Callable[[int], int]:
    def _run(count: int) -> int:
        lst = _build_list(count)
        return _fold_list(lambda idx: lambda total: lambda x: total + (1 + (idx % 2)) * x, 0, lst)

    return _run
