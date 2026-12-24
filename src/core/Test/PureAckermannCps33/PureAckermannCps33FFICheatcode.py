# Imperative native Python implementation; preparation is outside the timed action.

from typing import Callable


def makeAction(_size: int) -> Callable[[int], int]:
    def _run(count: int) -> int:
        stack = [count]
        n = 3
        while stack:
            m = stack.pop()
            if m == 0:
                n = n + 1
            elif n == 0:
                stack.append(m - 1)
                n = 1
            else:
                stack.append(m - 1)
                stack.append(m)
                n = n - 1
        return n

    return _run
