# Imperative native Python implementation; preparation is outside the timed action.

import math
from typing import Callable


def makeAction(_size: int) -> Callable[[int], int]:
    def _run(count: int) -> int:
        sin = math.sin
        cos = math.cos
        sqrt = math.sqrt
        fabs = math.fabs
        acc = 0.0
        for i in range(count):
            x = i * 0.001 + 1.0
            acc += sqrt(fabs(sin(x)) + fabs(cos(x)) + 1.0)
        return math.floor(acc * 100.0)

    return _run
