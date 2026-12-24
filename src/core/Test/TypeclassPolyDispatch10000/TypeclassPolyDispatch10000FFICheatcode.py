# Imperative native Python implementation; preparation is outside the timed action.

import math


def makeAction(size: int):
    ints = [(i * 13 + 5) % 97 for i in range(size)]
    nums = [
        (1.5 if i % 2 == 0 else 0.5) + (2.0 if i % 5 == 0 else 0.25)
        for i in range(size)
    ]
    px = [i % 53 for i in range(size)]
    py = [(i * 7) % 41 for i in range(size)]

    def _run(count: int) -> int:
        s1 = 0
        s2 = 0.0
        s3 = 0
        sx = 0
        sy = 0
        for i in range(count):
            v = ints[i]
            s1 += v
            s2 += nums[i]
            s3 += v
            sx = (sx + px[i]) % 1000003
            sy = (sy + py[i]) % 1000003
        return (
            (s1 % 1000003)
            + (math.floor(s2) % 1000003)
            + (s3 % 1000003)
            + ((sx + sy) % 1000003)
        ) % 1000003

    return _run
