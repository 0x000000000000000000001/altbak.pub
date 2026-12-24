# FP-style native Python implementation (trampolined mutual recursion); preparation is outside the timed action.

from typing import Any, Callable


def _step_a(n: int, acc: int) -> Any:
    return acc if n == 0 else (_step_b, n - 1, (acc + n) % 1000003)


def _step_b(n: int, acc: int) -> Any:
    return acc if n == 0 else (_step_c, n - 1, (acc + n * 2 + 1) % 1000003)


def _step_c(n: int, acc: int) -> Any:
    return acc if n == 0 else (_step_a, n - 1, (acc + (n % 17) + 3) % 1000003)


def _run_mutual(fn: Callable[[int, int], Any], n: int, acc: int) -> int:
    res = fn(n, acc)
    while isinstance(res, tuple):
        next_fn, next_n, next_acc = res
        res = next_fn(next_n, next_acc)
    return res


def _run_rounds(r: int, depth: int, total: int) -> int:
    if r == 0:
        return total
    return _run_rounds(r - 1, depth, total + _run_mutual(_step_a, depth, r))


def makeAction(_size: int) -> Callable[[int], int]:
    def _run(count: int) -> int:
        return _run_rounds(10, count, 0)

    return _run
