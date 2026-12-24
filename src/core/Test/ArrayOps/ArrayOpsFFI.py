# FP-style native Python implementation.

from functools import reduce


def runArrayOpsFFI(limit: int) -> int:
    step = 1 if limit >= 1 else -1
    arr = tuple(range(1, limit + step, step))
    evens = tuple(filter(lambda x: x % 2 == 0, arr))
    return reduce(lambda acc, x: acc + x, evens, 0)
