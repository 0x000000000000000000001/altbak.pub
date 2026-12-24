# Imperative native Python implementation; preparation is outside the timed action.

from typing import Callable


class _RecordMedium:
    __slots__ = ("a", "b", "c", "d", "e", "f", "g", "h")

    def __init__(self, a: int, b: int, c: int, d: int, e: int, f: int, g: int, h: int) -> None:
        self.a = a
        self.b = b
        self.c = c
        self.d = d
        self.e = e
        self.f = f
        self.g = g
        self.h = h

    def copy(self) -> "_RecordMedium":
        return _RecordMedium(self.a, self.b, self.c, self.d, self.e, self.f, self.g, self.h)

    def total(self) -> int:
        return self.a + self.b + self.c + self.d + self.e + self.f + self.g + self.h


def makeAction(_size: int) -> Callable[[int], int]:
    inp = _RecordMedium(1, 2, 3, 4, 5, 6, 7, 8)

    def _run(count: int) -> int:
        result = inp.copy()
        for _ in range(count):
            result.h += 1
        return result.total() + inp.total()

    return _run
