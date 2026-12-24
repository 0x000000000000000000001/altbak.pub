# Imperative native Python implementation (in-place mutable nested records).


class _Inner:
    __slots__ = ("e", "f")

    def __init__(self, e: int, f: int) -> None:
        self.e = e
        self.f = f


class _Mid:
    __slots__ = ("c", "d")

    def __init__(self, c: int, d: _Inner) -> None:
        self.c = c
        self.d = d


class _Outer:
    __slots__ = ("a", "b")

    def __init__(self, a: int, b: _Mid) -> None:
        self.a = a
        self.b = b


def runRecordsFFICheatcode(limit: int) -> int:
    n = int(limit)
    r = _Outer(0, _Mid(0, _Inner(0, 0)))
    while n > 0:
        r.a += 1
        r.b.c += 2
        r.b.d.e += 3
        r.b.d.f += n % 5
        n -= 1
    return r.b.d.f
