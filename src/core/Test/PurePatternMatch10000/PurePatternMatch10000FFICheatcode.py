# Imperative native Python implementation; preparation is outside the timed action.

from typing import Callable


def makeAction(size: int) -> Callable[[int], int]:
    n0 = size if size > 0 else 0
    tags = [0] * n0
    a = [0] * n0
    b = [0] * n0
    c = [0] * n0
    for i in range(n0):
        t = i % 6
        tags[i] = t
        if t == 0:
            a[i] = i % 97
        elif t == 1:
            a[i] = i % 53
        elif t == 2:
            a[i] = i % 41
            b[i] = i % 29
        elif t == 3:
            a[i] = i % 83
            b[i] = i % 19
        elif t == 4:
            a[i] = i % 17
            b[i] = (i % 13) + 1
        else:
            a[i] = i % 3
            b[i] = i % 61
            c[i] = i % 37

    def _run(count: int) -> int:
        acc = 0
        for i in range(count):
            t = tags[i]
            if t == 0:
                acc += a[i]
            elif t == 1:
                acc -= a[i]
            elif t == 2:
                acc += a[i] + b[i]
            elif t == 3:
                acc += a[i] - b[i]
            elif t == 4:
                acc += a[i] * b[i]
            else:
                acc += b[i] if a[i] == 0 else c[i]
        return acc

    return _run
