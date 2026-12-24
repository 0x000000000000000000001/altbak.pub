# FP-style native Python implementation (trampolined CPS); preparation is outside the timed action.

from typing import Any, Callable


def _ack_cps(m: int, n: int, k: Callable[[int], Any]) -> Any:
    if m == 0:
        return lambda: k(n + 1)
    if n == 0:
        return lambda: _ack_cps(m - 1, 1, k)
    return lambda: _ack_cps(m, n - 1, lambda v: _ack_cps(m - 1, v, k))


def _trampoline(step: Any) -> int:
    while callable(step):
        step = step()
    return step


def makeAction(_size: int) -> Callable[[int], int]:
    def _run(count: int) -> int:
        return _trampoline(_ack_cps(count, 3, lambda x: x))

    return _run
