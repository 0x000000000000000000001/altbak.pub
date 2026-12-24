# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce


def _weighted_checksum(values: tuple[int, ...]) -> int:
    return reduce(lambda t, iv: t + (1 + (iv[0] % 2)) * iv[1], enumerate(values), 0)


def _enum_from_to(lo: int, hi: int) -> tuple[int, ...]:
    return tuple(range(lo, hi + 1))


def makeAction(size: int):
    _ = size

    def _run(count: int) -> int:
        return _weighted_checksum(_enum_from_to(1, count))

    return _run
