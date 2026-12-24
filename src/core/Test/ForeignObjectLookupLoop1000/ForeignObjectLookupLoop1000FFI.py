# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce


def makeAction(size: int):
    obj = {f"k{i}": i + 1 for i in range(size)}
    queries = tuple(("k" if i % 2 == 0 else "m") + str(i) for i in range(size))

    def _run(count: int) -> int:
        qs = queries if count == len(queries) else queries[:count]
        return reduce(lambda acc, k: acc + obj.get(k, 0), qs, 0)

    return _run
