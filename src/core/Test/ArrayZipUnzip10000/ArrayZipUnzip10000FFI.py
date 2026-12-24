# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce


def _weighted_checksum(values: tuple[int, ...]) -> int:
    return reduce(
        lambda t, iv: t + (1 + (iv[0] % 2)) * iv[1],
        enumerate(values),
        0,
    )


def makeAction(size: int):
    xs0 = tuple(range(1, size + 1))
    ys0 = tuple((x % 500) + 1 for x in xs0)

    def _run(count: int) -> int:
        xs = xs0 if count == len(xs0) else xs0[:count]
        ys = ys0 if count == len(ys0) else ys0[:count]
        zipped = tuple(zip(xs, ys))
        left = tuple(p[0] for p in zipped)
        right = tuple(p[1] for p in zipped)
        return _weighted_checksum(left) + _weighted_checksum(right)

    return _run
