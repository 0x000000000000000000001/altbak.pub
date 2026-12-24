# Imperative native Python implementation; preparation is outside the timed action.

from typing import Callable


class _RecordSmall:
    __slots__ = ("a", "b")

    def __init__(self, a: int, b: int) -> None:
        self.a = a
        self.b = b

    def copy(self) -> "_RecordSmall":
        return _RecordSmall(self.a, self.b)

    def total(self) -> int:
        return self.a + self.b


def makeAction(_size: int) -> Callable[[int], int]:
    inp = _RecordSmall(1, 2)

    def _run(count: int) -> int:
        result = inp.copy()
        for _ in range(count):
            result.b += 1
        return result.total() + inp.total()

    return _run
