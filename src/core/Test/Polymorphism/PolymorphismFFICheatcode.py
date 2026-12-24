# Imperative native Python implementation (class method dispatch).


class _Monoidish:
    __slots__ = ()

    def mempty_(self) -> int:
        return 1

    def mappend_(self, x: int, y: int) -> int:
        return x + y


def runPolymorphismFFICheatcode(limit: int) -> int:
    n = int(limit)
    acc = 0
    m = _Monoidish()
    while n > 0:
        acc = m.mappend_(acc, m.mempty_())
        n -= 1
    return acc
