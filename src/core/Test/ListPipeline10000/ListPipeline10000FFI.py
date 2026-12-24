# FP-style native Python implementation (immutable linked list pipeline);
# preparation is outside the timed action.

from functools import reduce


def _rev(xs):
    r = None
    cur = xs
    while cur is not None:
        h, cur = cur
        r = (h, r)
    return r


def _filter_evens(xs):
    ev = None
    cur = xs
    while cur is not None:
        h, cur = cur
        if h % 2 == 0:
            ev = (h, ev)
    return _rev(ev)


def _map_rev(f, xs):
    out = None
    cur = xs
    while cur is not None:
        h, cur = cur
        out = (f(h), out)
    return out


def _zip_fold_sum(a, b) -> int:
    acc = 0
    pa = a
    pb = b
    while pa is not None and pb is not None:
        ha, pa = pa
        hb, pb = pb
        acc = (acc + ((ha + hb) % 1000003)) % 1000003
    return acc


def makeAction(size: int):
    _ = size

    def _run(count: int) -> int:
        xs = reduce(lambda acc, k: (k, acc), range(count, 0, -1), None)
        ev = _filter_evens(xs)
        mp = _map_rev(lambda v: (v * 3 + 1) % 1000003, ev)
        fwd = _rev(mp)
        return _zip_fold_sum(fwd, mp)

    return _run
