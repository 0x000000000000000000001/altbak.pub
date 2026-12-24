# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce


class _Ref:
    __slots__ = ("value",)

    def __init__(self, value: int) -> None:
        self.value = value


def _weighted_checksum(values: tuple[int, ...]) -> int:
    return reduce(lambda t, iv: t + (1 + (iv[0] % 2)) * iv[1], enumerate(values), 0)


def makeAction(size: int):
    data = tuple(range(1, size + 1))

    def _run(count: int) -> int:
        xs = data if count == len(data) else data[:count]
        ref = _Ref(0)

        def _step(x: int) -> int:
            ref.value += x
            return ref.value

        prefix = tuple(map(_step, xs))
        return _weighted_checksum(prefix)

    return _run
