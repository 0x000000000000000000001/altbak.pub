# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce


def _calc5(a: int, b: int, c: int, d: int, e: int) -> int:
    return (a * 3 + b * 2 + c - d + e) % 1000003


def _apply5(f, a: int, b: int, c: int, d: int, e: int) -> int:
    return f(a, b, c, d, e)


def makeAction(size: int):
    _ = size

    def _run(count: int) -> int:
        return reduce(
            lambda acc, i: _apply5(_calc5, acc, i + 1, i % 17, i % 7, (i % 13) + 1),
            range(count),
            1,
        )

    return _run
