# FP-style native Python implementation.

from functools import reduce
import sys

if sys.getrecursionlimit() < 4096:
    sys.setrecursionlimit(4096)


def _force(lazy):
    return lazy()


def _defer(fn):
    return fn


def _build_thunks(depth: int, acc):
    return reduce(lambda cur, _: _defer(lambda prev=cur: _force(prev) + 1), range(depth), acc)


def runLazyEvaluationFFI(limit: int) -> int:
    n = int(limit)
    return reduce(lambda acc, _: acc + _force(_build_thunks(1000, _defer(lambda: 0))), range(n), 0)
