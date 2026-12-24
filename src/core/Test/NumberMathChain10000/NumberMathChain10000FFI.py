# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce
import math
from typing import Callable


def _step(acc: float, i: int) -> float:
    x = i * 0.001 + 1.0
    return acc + math.sqrt(abs(math.sin(x)) + abs(math.cos(x)) + 1.0)


def makeAction(_size: int) -> Callable[[int], int]:
    def _run(count: int) -> int:
        acc = reduce(_step, range(count), 0.0)
        return math.floor(acc * 100.0)

    return _run
