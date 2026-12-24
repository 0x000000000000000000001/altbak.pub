# Imperative native Python implementation; preparation is outside the timed action.

from typing import Callable


class _Node:
    __slots__ = ("head", "tail")

    def __init__(self, head: int, tail: "_Node | None") -> None:
        self.head = head
        self.tail = tail


def makeAction(_size: int) -> Callable[[int], int]:
    def _run(count: int) -> int:
        lst: _Node | None = None
        for n in range(count, 0, -1):
            lst = _Node((n % 1000) + 1, lst)
        total = 0
        idx = 0
        cur = lst
        while cur is not None:
            total += (1 + (idx & 1)) * cur.head
            cur = cur.tail
            idx += 1
        return total

    return _run
