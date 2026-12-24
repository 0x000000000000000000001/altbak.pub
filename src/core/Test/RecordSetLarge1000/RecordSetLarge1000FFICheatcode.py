# Imperative native Python implementation; preparation is outside the timed action.

from typing import Callable


class _RecordLarge:
    __slots__ = ("a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l", "m", "n", "o", "p")

    def __init__(
        self,
        a: int, b: int, c: int, d: int, e: int, f: int, g: int, h: int,
        i: int, j: int, k: int, l: int, m: int, n: int, o: int, p: int,
    ) -> None:
        self.a = a
        self.b = b
        self.c = c
        self.d = d
        self.e = e
        self.f = f
        self.g = g
        self.h = h
        self.i = i
        self.j = j
        self.k = k
        self.l = l
        self.m = m
        self.n = n
        self.o = o
        self.p = p

    def copy(self) -> "_RecordLarge":
        return _RecordLarge(
            self.a, self.b, self.c, self.d, self.e, self.f, self.g, self.h,
            self.i, self.j, self.k, self.l, self.m, self.n, self.o, self.p,
        )

    def total(self) -> int:
        return (
            self.a + self.b + self.c + self.d + self.e + self.f + self.g + self.h
            + self.i + self.j + self.k + self.l + self.m + self.n + self.o + self.p
        )


def makeAction(_size: int) -> Callable[[int], int]:
    inp = _RecordLarge(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)

    def _run(count: int) -> int:
        result = inp.copy()
        for _ in range(count):
            result.p += 1
        return result.total() + inp.total()

    return _run
