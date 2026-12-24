# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce


def _try_effect(fn) -> tuple[bool, int | Exception]:
    try:
        return (True, fn())
    except Exception as e:
        return (False, e)


def _step(acc: int, i: int) -> int:
    ok, val = _try_effect(lambda: acc + i)
    return val if ok else acc


def makeAction(size: int):
    _ = size

    def _run(count: int) -> int:
        return reduce(_step, range(1, count + 1), 0)

    return _run
