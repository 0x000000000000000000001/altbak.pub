# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce


def _weighted_checksum(values: tuple[int, ...]) -> int:
    return reduce(lambda t, iv: t + (1 + (iv[0] % 2)) * iv[1], enumerate(values), 0)


def _traverse_with_index_maybe(f, xs: tuple[int, ...]) -> tuple[int, ...] | None:
    out = []
    for i, x in enumerate(xs):
        v = f(i, x)
        if v is None:
            return None
        out.append(v)
    return tuple(out)


def makeAction(size: int):
    data = tuple(range(1, size + 1))

    def _run(count: int) -> int:
        xs = data if count == len(data) else data[:count]
        res = _traverse_with_index_maybe(lambda i, x: x + (i % 7) if x > 0 else None, xs)
        return -1 if res is None else _weighted_checksum(res)

    return _run
