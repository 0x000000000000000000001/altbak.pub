# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce
from typing import Callable, Sequence


def _weighted_checksum(values: Sequence[int]) -> int:
    return reduce(lambda t, iv: t + (1 + (iv[0] % 2)) * iv[1], enumerate(values), 0)


def makeAction(size: int) -> Callable[[int], int]:
    inp = tuple(i + 1 for i in range(max(0, size)))

    def _run(count: int) -> int:
        arr = list(inp[: max(0, count)])

        def _peek(i: int) -> Callable[[], int | None]:
            return lambda: arr[i] if 0 <= i < len(arr) else None

        def _poke(i: int, v: int) -> Callable[[], None]:
            def _do() -> None:
                if 0 <= i < len(arr):
                    arr[i] = v

            return _do

        for i in range(count):
            v = _peek(i)()
            if v is not None:
                _poke(i, v + 1)()
        return _weighted_checksum(arr)

    return _run
