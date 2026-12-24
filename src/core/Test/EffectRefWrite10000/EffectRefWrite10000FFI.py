# FP-style native Python implementation; preparation is outside the timed action.


class _Ref:
    __slots__ = ("value",)

    def __init__(self, value: int) -> None:
        self.value = value


def _new_ref(value: int) -> _Ref:
    return _Ref(value)


def _read_ref(ref: _Ref) -> int:
    return ref.value


def _write_ref(value: int, ref: _Ref) -> None:
    ref.value = value


def makeAction(size: int):
    _ = size

    def _run(count: int) -> int:
        ref = _new_ref(0)
        for i in range(1, count + 1):
            _write_ref(i, ref)
        return _read_ref(ref)

    return _run
