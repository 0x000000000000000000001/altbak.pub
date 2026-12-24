# FP-style native Python implementation; preparation is outside the timed action.

from typing import Callable


class _Ref:
    __slots__ = ("value",)

    def __init__(self, value: int) -> None:
        self.value = value


def _write_ref(value: int, ref: _Ref) -> None:
    ref.value = value


def makeAction(_size: int) -> Callable[[int], int]:
    def _run(count: int) -> int:
        ref = _Ref(0)
        for i in range(1, count + 1):
            _write_ref(i, ref)
        return ref.value

    return _run
