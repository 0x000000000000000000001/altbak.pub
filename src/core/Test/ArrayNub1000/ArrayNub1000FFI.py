# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce


def _weighted_checksum(values: tuple[int, ...]) -> int:
    return reduce(
        lambda t, iv: t + (1 + (iv[0] % 2)) * iv[1],
        enumerate(values),
        0,
    )


def _nub(xs: tuple[int, ...]) -> tuple[int, ...]:
    indexed = sorted(enumerate(xs), key=lambda p: (p[1], p[0]))
    dedup = tuple(
        pair for i, pair in enumerate(indexed) if i == 0 or pair[1] != indexed[i - 1][1]
    )
    return tuple(p[1] for p in sorted(dedup, key=lambda p: p[0]))


def makeAction(size: int):
    inp = tuple((i * 37 + 13) % 251 for i in range(size))

    def _run(count: int) -> int:
        xs = inp if count == len(inp) else inp[:count]
        return _weighted_checksum(_nub(xs))

    return _run
