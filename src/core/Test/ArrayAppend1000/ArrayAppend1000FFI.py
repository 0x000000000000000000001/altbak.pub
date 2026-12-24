# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce


def _weighted_checksum(values: tuple[int, ...]) -> int:
    return reduce(
        lambda total, iv: total + (1 + (iv[0] % 2)) * iv[1],
        enumerate(values),
        0,
    )


def makeAction(size: int):
    left = tuple(range(1, size + 1))
    right = tuple(range(size + 1, 2 * size + 1))

    def _run(count: int) -> int:
        l_slice = left if count == len(left) else left[:count]
        r_slice = right if count == len(right) else right[:count]
        return _weighted_checksum(l_slice + r_slice)

    return _run
