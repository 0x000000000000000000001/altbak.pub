# Imperative native Python implementation; preparation is outside the timed action.

from typing import Callable


def _sort(a: list[int], lo: int, hi: int) -> None:
    if lo >= hi:
        return
    mid = (lo + hi) >> 1
    pivot = a[mid]
    a[mid] = a[hi]
    a[hi] = pivot
    i = lo
    for j in range(lo, hi):
        vj = a[j]
        if vj <= pivot:
            a[j] = a[i]
            a[i] = vj
            i += 1
    a[hi] = a[i]
    a[i] = pivot
    _sort(a, lo, i - 1)
    _sort(a, i + 1, hi)


def makeAction(size: int) -> Callable[[int], int]:
    n0 = size if size > 0 else 0
    input_data = [0] * n0
    seed = 12345
    for i in range(n0):
        seed = (seed * 11035 + 12345) % 65521
        input_data[i] = seed

    def _run(count: int) -> int:
        work = input_data[:count]
        if count > 1:
            _sort(work, 0, count - 1)
        acc = 0
        for i in range(count):
            acc = (acc * 31 + work[i] + i) % 1000003
        return acc

    return _run
