# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce


def makeAction(size: int):
    half = size >> 1
    left = {f"k{i}": i + 1 for i in range(size)}
    right = {f"k{i + half}": i + 10001 for i in range(size)}

    def _run(_count: int) -> int:
        merged = right | left
        vals = tuple(merged.values())
        return reduce(lambda acc, v: acc + v, vals, len(vals))

    return _run
