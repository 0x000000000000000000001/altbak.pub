# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce


def _weighted_checksum(values: list[int]) -> int:
    return reduce(
        lambda t, iv: t + (1 + (iv[0] % 2)) * iv[1],
        enumerate(values),
        0,
    )


def makeAction(_size: int):
    def _run(count: int) -> int:
        arr: list[int] = []

        def _push(v: int):
            def _step() -> None:
                arr.append(v)

            return _step

        for i in range(1, count + 1):
            _push(i)()
        return _weighted_checksum(arr)

    return _run
