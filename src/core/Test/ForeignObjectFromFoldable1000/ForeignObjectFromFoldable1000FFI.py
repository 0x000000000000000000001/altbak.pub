# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce


def makeAction(size: int):
    pairs = tuple((f"k{i}", i + 1) for i in range(size))

    def _run(count: int) -> int:
        xs = pairs if count == len(pairs) else pairs[:count]
        obj = dict(xs)
        vals = tuple(obj.values())
        return reduce(lambda acc, v: acc + v, vals, len(vals))

    return _run
