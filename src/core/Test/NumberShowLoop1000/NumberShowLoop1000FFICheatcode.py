# Imperative native Python implementation; preparation is outside the timed action.

from typing import Callable


def makeAction(size: int) -> Callable[[int], int]:
    n0 = size if size > 0 else 0
    nums = [0.0] * n0
    for i in range(n0):
        r = i & 3
        if r == 0:
            nums[i] = (i % 97) + 0.25
        elif r == 1:
            nums[i] = -((i % 53) + 1 + 0.5)
        elif r == 2:
            nums[i] = float((i % 89) + 1)
        else:
            nums[i] = (i % 41) + 0.75

    def _run(count: int) -> int:
        acc = 0
        for i in range(count):
            s = str(nums[i])
            if "." not in s and "e" not in s and "E" not in s:
                s += ".0"
            acc += len(s)
        return acc

    return _run
