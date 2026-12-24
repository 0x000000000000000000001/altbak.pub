# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce
from itertools import groupby


def makeAction(size: int):
    xs_all = tuple(((i + 1) * 73 + 19) % 199 for i in range(size))

    def _run(count: int) -> int:
        xs = xs_all if count == len(xs_all) else xs_all[:count]
        sorted_xs = sorted(xs)
        groups = tuple((k, tuple(g)) for k, g in groupby(sorted_xs))
        return reduce(lambda acc, grp: (acc * 31 + grp[0] * len(grp[1])) % 1000003, groups, 0)

    return _run
