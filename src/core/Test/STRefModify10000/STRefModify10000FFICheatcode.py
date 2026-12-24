# Imperative native Python implementation; preparation is outside the timed action.

from typing import Callable


class _Ref:
    __slots__ = ("value",)

    def __init__(self, value: int) -> None:
        self.value = value


def makeAction(_size: int) -> Callable[[int], int]:
    def _run(count: int) -> int:
        ref = _Ref(0)
        for _ in range(count):
            ref.value += 1
        return ref.value

    return _run
