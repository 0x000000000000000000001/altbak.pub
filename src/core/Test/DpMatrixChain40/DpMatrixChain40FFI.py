# FP-style native Python implementation (persistent AVL DP table); preparation is outside the timed action.

from functools import reduce
from typing import NamedTuple

MOD = 1000003


class _Node(NamedTuple):
    k: int
    v: int
    l: "_Node | None"
    r: "_Node | None"
    h: int


def _ht(t: _Node | None) -> int:
    return 0 if t is None else t.h


def _mk(k: int, v: int, l: _Node | None, r: _Node | None) -> _Node:
    hl = _ht(l)
    hr = _ht(r)
    return _Node(k, v, l, r, 1 + (hl if hl > hr else hr))


def _rot_r(n: _Node) -> _Node:
    l = n.l
    assert l is not None
    return _mk(l.k, l.v, l.l, _mk(n.k, n.v, l.r, n.r))


def _rot_l(n: _Node) -> _Node:
    r = n.r
    assert r is not None
    return _mk(r.k, r.v, _mk(n.k, n.v, n.l, r.l), r.r)


def _bal(k: int, v: int, l: _Node | None, r: _Node | None) -> _Node:
    d = _ht(l) - _ht(r)
    if d > 1:
        assert l is not None
        if _ht(l.l) >= _ht(l.r):
            return _rot_r(_mk(k, v, l, r))
        return _rot_r(_mk(k, v, _rot_l(l), r))
    if d < -1:
        assert r is not None
        if _ht(r.r) >= _ht(r.l):
            return _rot_l(_mk(k, v, l, r))
        return _rot_l(_mk(k, v, l, _rot_r(r)))
    return _mk(k, v, l, r)


def _ins(t: _Node | None, k: int, v: int) -> _Node:
    if t is None:
        return _mk(k, v, None, None)
    if k < t.k:
        return _bal(t.k, t.v, _ins(t.l, k, v), t.r)
    if k > t.k:
        return _bal(t.k, t.v, t.l, _ins(t.r, k, v))
    return _mk(k, v, t.l, t.r)


def _lookup(t: _Node | None, k: int) -> int:
    c = t
    while c is not None:
        if k < c.k:
            c = c.l
        elif k > c.k:
            c = c.r
        else:
            return c.v
    return 0


def makeAction(size: int):
    max_n = size if size > 0 else 0
    dims = tuple(5 + ((i * 17 + 11) % 43) for i in range(max_n + 1))

    def _run(count: int) -> int:
        n = 0 if count < 0 else (max_n if count > max_n else count)
        if n <= 1:
            return 0

        def _for_len(dp_len: _Node | None, chain_len: int) -> _Node | None:
            def _for_i(dp_i: _Node | None, i: int) -> _Node:
                j = i + chain_len - 1
                di = dims[i]
                dj1 = dims[j + 1]

                def _for_k(acc: int, k: int) -> int:
                    left_cost = 0 if i == k else _lookup(dp_i, i * n + k)
                    right_cost = 0 if k + 1 == j else _lookup(dp_i, (k + 1) * n + j)
                    cost = left_cost + right_cost + di * dims[k + 1] * dj1
                    return cost if cost < acc else acc

                best = reduce(_for_k, range(i, j), 1000000000)
                return _ins(dp_i, i * n + j, best)

            return reduce(_for_i, range(0, n - chain_len + 1), dp_len)

        dp = reduce(_for_len, range(2, n + 1), None)
        return _lookup(dp, n - 1) % MOD

    return _run
