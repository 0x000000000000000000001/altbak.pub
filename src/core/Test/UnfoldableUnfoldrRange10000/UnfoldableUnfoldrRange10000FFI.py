# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce


def _weighted_checksum(values: tuple[int, ...]) -> int:
    return reduce(
        lambda total, item: total + (1 + (item[0] % 2)) * item[1],
        enumerate(values),
        0,
    )


def _unfoldr(f, seed: int) -> tuple[int, ...]:
    out: list[int] = []
    s = seed
    while True:
        step = f(s)
        if step is None:
            return tuple(out)
        out.append(step[0])
        s = step[1]


def makeAction(_size: int):
    def _run(count: int) -> int:
        arr = _unfoldr(lambda i: None if i > count else (i, i + 1), 1)
        return _weighted_checksum(arr)

    return _run
