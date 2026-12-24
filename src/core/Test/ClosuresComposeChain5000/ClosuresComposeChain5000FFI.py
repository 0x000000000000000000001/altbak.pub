# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce
import sys

MOD = 1000003


def _make_stage(cfg: tuple[int, int, int]):
    a, b, c = cfg
    return lambda x: ((x * a + b) ^ c) & 1048575


def _compose(acc, cfg: tuple[int, int, int]):
    f = _make_stage(cfg)
    return lambda x: f(acc(x))


def makeAction(size: int):
    if sys.getrecursionlimit() < size + 500:
        sys.setrecursionlimit(size + 500)
    stages = tuple(
        ((i * 7 + 3) % 19 + 1, (i * 13 + 5) % 97, (i * 29 + 11) % 251)
        for i in range(size)
    )

    def _run(count: int) -> int:
        seq = stages if count == len(stages) else stages[:count]
        pipeline = reduce(_compose, seq, lambda x: x)
        acc = 7
        for k in range(10, 0, -1):
            acc = (acc + pipeline(acc + k)) % MOD
        return acc

    return _run
