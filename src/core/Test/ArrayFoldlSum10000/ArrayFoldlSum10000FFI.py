# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce


def makeAction(size: int):
    inp = tuple(range(1, size + 1))

    def _run(count: int) -> int:
        xs = inp if count == len(inp) else inp[:count]
        return reduce(lambda total, value: total + value, xs, 0)

    return _run
