# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce


def _checksum(s: str) -> int:
    return reduce(lambda t, c: t + ord(c), s, 0)


def makeAction(size: int):
    data = tuple(range(1, size + 1))

    def _run(count: int) -> int:
        xs = data if count == len(data) else data[:count]
        return _checksum(reduce(lambda acc, x: acc + str(x) + ",", xs, ""))

    return _run
