# FP-style native Python implementation.

from functools import reduce


def runTCOFFI(limit: int) -> int:
    n = int(limit)
    if n <= 0:
        return 0
    return reduce(lambda acc, k: acc + (k % 3), range(n, 0, -1), 0)
