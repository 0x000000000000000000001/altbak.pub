# Imperative native Python implementation; preparation is outside the timed action.

from typing import Callable


def makeAction(size: int) -> Callable[[int], int]:
    n0 = max(0, size)
    as_vals = [(i * 37 + 11) % 1500 for i in range(n0)]
    bs_vals = [500 + ((i * 43 + 7) % 1500) for i in range(n0)]
    qs_vals = [(i * 29) % 2200 for i in range(n0)]

    def _run(count: int) -> int:
        sa = bytearray(2200)
        sb = bytearray(2200)
        for i in range(count):
            sa[as_vals[i]] = 1
            sb[bs_vals[i]] = 1
        su_size = 0
        s1 = 0
        s2 = 0
        for x in range(2200):
            in_a = sa[x]
            in_b = sb[x]
            if in_a or in_b:
                su_size += 1
            if in_a:
                if in_b:
                    s1 = (s1 + x) % 1000003
                else:
                    s2 = (s2 + x) % 1000003
        hits = 0
        for i in range(count):
            x = qs_vals[i]
            if sa[x] or sb[x]:
                hits += 1
        return (hits * 13 + s1 + s2 + su_size) % 1000003

    return _run
