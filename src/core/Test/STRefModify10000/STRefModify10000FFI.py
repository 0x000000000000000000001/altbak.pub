# FP-style native Python implementation; preparation is outside the timed action.

from typing import Callable


class _Ref:
    __slots__ = ("value",)

    def __init__(self, value: int) -> None:
        self.value = value


def _modify_ref(callback: Callable[[int], int], ref: _Ref) -> None:
    ref.value = callback(ref.value)


def makeAction(_size: int) -> Callable[[int], int]:
    def _run(count: int) -> int:
        ref = _Ref(0)
        for _ in range(count):
            _modify_ref(lambda value: value + 1, ref)
        return ref.value

    return _run
