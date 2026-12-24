# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce


def _traverse_either(arr: tuple[int, ...], limit: int) -> tuple[bool, tuple[int, ...] | str]:
    out = []
    for x in arr:
        if x > limit:
            return (False, "overflow")
        out.append(x * 3 + 1)
    return (True, tuple(out))


def makeAction(size: int):
    xs = tuple(range(1, size + 1))

    def _run(count: int) -> int:
        cur = xs if count == len(xs) else xs[:count]
        ok1, val1 = _traverse_either(cur, 2000)
        s1 = reduce(lambda a, b: (a + b) % 1000003, val1, 0) if ok1 else -1
        ok2, val2 = _traverse_either(cur, 950)
        s2 = len(val2) if ok2 else 77
        return s1 + s2

    return _run
