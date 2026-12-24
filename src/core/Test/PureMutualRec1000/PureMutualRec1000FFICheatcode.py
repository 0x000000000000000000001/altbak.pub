# Imperative native Python implementation; preparation is outside the timed action.

from typing import Callable


def makeAction(_size: int) -> Callable[[int], int]:
    def _run(count: int) -> int:
        total = 0
        for r in range(10, 0, -1):
            acc = r
            state = 0
            for n in range(count, 0, -1):
                if state == 0:
                    acc = (acc + n) % 1000003
                    state = 1
                elif state == 1:
                    acc = (acc + n * 2 + 1) % 1000003
                    state = 2
                else:
                    acc = (acc + (n % 17) + 3) % 1000003
                    state = 0
            total += acc
        return total

    return _run
