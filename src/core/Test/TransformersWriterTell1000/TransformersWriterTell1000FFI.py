# FP-style native Python implementation; preparation is outside the timed action.

from dataclasses import dataclass
from typing import Any


@dataclass(frozen=True, slots=True)
class _Tree:
    leaf: bool
    v: int
    l: Any = None
    r: Any = None


@dataclass(frozen=True, slots=True)
class _Cons:
    h: int
    t: Any = None


def _build_tree(d: int, seed: int) -> _Tree:
    if d <= 0:
        return _Tree(True, (seed * 17 + 3) % 997)
    return _Tree(
        False,
        (seed * 31 + d) % 997,
        _build_tree(d - 1, seed * 2 + 1),
        _build_tree(d - 1, seed * 2 + 2),
    )


def _collect(t: _Tree):
    if t.leaf:
        return lambda tail: _Cons(t.v, tail)
    return lambda tail: _Cons(t.v, _collect(t.l)(_collect(t.r)(tail)))


def makeAction(depth: int):
    tree = _build_tree(depth, 5)

    def _run(_count: int) -> int:
        xs = _collect(tree)(None)
        acc = 0
        while xs is not None:
            acc = (acc * 31 + xs.h) % 1000003
            xs = xs.t
        return acc

    return _run
