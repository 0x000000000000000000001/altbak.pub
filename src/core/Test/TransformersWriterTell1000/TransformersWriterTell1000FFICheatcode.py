# Imperative native Python implementation; preparation is outside the timed action.

from dataclasses import dataclass
from typing import Any


@dataclass(frozen=True, slots=True)
class _Tree:
    leaf: bool
    v: int
    l: Any = None
    r: Any = None


def _build_tree(d: int, seed: int) -> _Tree:
    if d <= 0:
        return _Tree(True, (seed * 17 + 3) % 997)
    return _Tree(
        False,
        (seed * 31 + d) % 997,
        _build_tree(d - 1, seed * 2 + 1),
        _build_tree(d - 1, seed * 2 + 2),
    )


def makeAction(depth: int):
    tree = _build_tree(depth, 5)

    def _run(_count: int) -> int:
        out: list[int] = []
        stack = [tree]
        while stack:
            node = stack.pop()
            out.append(node.v)
            if not node.leaf:
                stack.append(node.r)
                stack.append(node.l)
        acc = 0
        for v in out:
            acc = (acc * 31 + v) % 1000003
        return acc

    return _run
