# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce


def _weighted_checksum(values: tuple[int, ...]) -> int:
    return reduce(
        lambda t, iv: t + (1 + (iv[0] % 2)) * iv[1],
        enumerate(values),
        0,
    )


def makeAction(size: int):
    inp = tuple(range(1, size + 1))

    def _run(count: int) -> int:
        xs = inp if count == len(inp) else inp[:count]
        out = tuple(x * 2 + 1 for x in xs if x % 3 != 0)
        return _weighted_checksum(out)

    return _run
