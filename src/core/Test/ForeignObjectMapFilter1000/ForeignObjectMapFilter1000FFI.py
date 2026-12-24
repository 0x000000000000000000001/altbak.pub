# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce


def makeAction(size: int):
    obj = {f"k{i}": i + 1 for i in range(size)}

    def _run(_count: int) -> int:
        mapped = {k: v * 3 + 1 for k, v in obj.items()}
        filtered = {k: v for k, v in mapped.items() if v % 2 == 0}
        vals = tuple(filtered.values())
        return reduce(lambda acc, v: acc + v, vals, len(vals))

    return _run
