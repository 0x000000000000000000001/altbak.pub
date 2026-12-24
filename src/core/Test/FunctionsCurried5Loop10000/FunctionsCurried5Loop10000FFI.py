# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce


def _calc5(a: int):
    return lambda b: lambda c: lambda d: lambda e: (a * 3 + b * 2 + c - d + e) % 1000003


def makeAction(size: int):
    _ = size

    def _run(count: int) -> int:
        return reduce(
            lambda acc, i: _calc5(acc)(i + 1)(i % 17)(i % 7)((i % 13) + 1),
            range(count),
            1,
        )

    return _run
