# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce


def _weighted_checksum(values: tuple[int, ...]) -> int:
    return reduce(
        lambda t, iv: t + (1 + (iv[0] % 2)) * iv[1],
        enumerate(values),
        0,
    )


def makeAction(size: int):
    chunks = tuple(
        tuple(i * 100 + j + 1 for j in range(100))
        for i in range(size)
    )

    def _run(count: int) -> int:
        xs = chunks if count == len(chunks) else chunks[:count]
        flat = tuple(v for ch in xs for v in ch)
        return _weighted_checksum(flat)

    return _run
