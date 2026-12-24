# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce
import sys

if sys.getrecursionlimit() < 4096:
    sys.setrecursionlimit(4096)


def _defer(fn):
    done = False
    val = 0

    def _thunk():
        nonlocal done, val
        if not done:
            val = fn()
            done = True
        return val

    return _thunk


def _map_lazy(f, lazy):
    return _defer(lambda: f(lazy()))


def _bind_lazy(lazy, f):
    return _defer(lambda: f(lazy())())


def _ap_lazy(lf, lx):
    return _defer(lambda: lf()(lx()))


def _build_chain(k: int, lazy):
    if k == 0:
        return lazy
    mapped = _map_lazy(lambda x, k0=k: (x + k0) % 1000003, lazy)
    bound = _bind_lazy(mapped, lambda x: _defer(lambda x0=x: (x0 * 2 + 1) % 1000003))
    applied = _ap_lazy(
        _map_lazy(lambda a: (lambda b, a0=a: (a0 + b) % 1000003), bound),
        _defer(lambda k0=k: k0),
    )
    return _build_chain(k - 1, applied)


def makeAction(size: int):
    _ = size

    def _run(count: int) -> int:
        return reduce(
            lambda acc, r: acc + _build_chain(count, _defer(lambda r0=r: r0))(),
            range(10, 0, -1),
            0,
        )

    return _run
