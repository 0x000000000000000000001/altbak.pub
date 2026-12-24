# Imperative native Python implementation; preparation is outside the timed action.

from typing import Callable


def makeAction(size: int) -> Callable[[int], int]:
    inp = [i + 1 for i in range(max(0, size))]

    def _run(count: int) -> int:
        arr = inp[:count]
        for i in range(count):
            arr[i] += 1
        total = 0
        for i in range(count):
            total += (1 + (i & 1)) * arr[i]
        return total

    return _run
