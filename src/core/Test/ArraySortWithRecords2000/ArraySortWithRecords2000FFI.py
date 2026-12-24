# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce
from typing import NamedTuple

MOD = 1000003


class _Item(NamedTuple):
    rid: int
    score: int
    tag: str


def makeAction(size: int):
    items = tuple(_Item(i, (i * 97 + 31) % 503, f"item_{i % 17}") for i in range(size))

    def _run(count: int) -> int:
        xs = items if count == len(items) else items[:count]
        ordered = sorted(xs, key=lambda r: r.score)
        return reduce(
            lambda acc, ir: (acc + (ir[0] + 1) * (ir[1].score + 1) + ir[1].rid) % MOD,
            enumerate(ordered),
            0,
        )

    return _run
