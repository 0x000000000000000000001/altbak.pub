# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce


def _weighted_checksum(values: tuple[int, ...]) -> int:
    return reduce(
        lambda total, iv: total + (1 + (iv[0] % 2)) * iv[1],
        enumerate(values),
        0,
    )


def makeAction(size: int):
    inp = tuple(range(1, size + 1))

    def _run(count: int) -> int:
        xs = inp if count == len(inp) else inp[:count]
        return _weighted_checksum(tuple(filter(lambda v: v % 2 == 0, xs)))

    return _run
