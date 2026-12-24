# FP-style native Python implementation (persistent AVL ordered maps); preparation is outside the timed action.

from functools import reduce
from typing import NamedTuple

MOD = 1000003


class _Prod(NamedTuple):
    prod_id: int
    cat: int
    unit_price: int
    cost: int


class _Sale(NamedTuple):
    prod_id: int
    region: int
    qty: int


class _Group(NamedTuple):
    revenue: int
    profit: int
    units: int


class _Node(NamedTuple):
    k: object
    v: object
    l: "_Node | None"
    r: "_Node | None"
    h: int


def _ht(t: _Node | None) -> int:
    return 0 if t is None else t.h


def _mk(k, v, l: _Node | None, r: _Node | None) -> _Node:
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


def _bal(k, v, l: _Node | None, r: _Node | None) -> _Node:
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


def _ins(t: _Node | None, k, v) -> _Node:
    if t is None:
        return _mk(k, v, None, None)
    if k < t.k:
        return _bal(t.k, t.v, _ins(t.l, k, v), t.r)
    if k > t.k:
        return _bal(t.k, t.v, t.l, _ins(t.r, k, v))
    return _mk(k, v, t.l, t.r)


def _lookup(t: _Node | None, k):
    c = t
    while c is not None:
        if k < c.k:
            c = c.l
        elif k > c.k:
            c = c.r
        else:
            return c.v
    return None


def _values_go(t: _Node | None, dst: list[_Group]) -> None:
    if t is None:
        return
    _values_go(t.l, dst)
    dst.append(t.v)  # type: ignore[arg-type]
    _values_go(t.r, dst)


def makeAction(size: int):
    prods = tuple(
        _Prod(
            i,
            i % 10,
            20 + ((i * 19 + 5) % 180) + 10 + ((i * 13) % 90),
            20 + ((i * 19 + 5) % 180),
        )
        for i in range(100)
    )
    sales = tuple(
        _Sale((i * 37 + 11) % 120, (i * 7 + 3) % 8, 1 + ((i * 5) % 12))
        for i in range(size)
    )

    def _run(count: int) -> int:
        prod_map = reduce(lambda m, p: _ins(m, p.prod_id, p), prods, None)
        seq = sales if count == len(sales) else sales[:count]

        def _add_sale(m: _Node | None, s: _Sale) -> _Node | None:
            p = _lookup(prod_map, s.prod_id)
            if p is None:
                return m
            key = (s.region, p.cat)
            rev = s.qty * p.unit_price
            prof = s.qty * (p.unit_price - p.cost)
            g = _lookup(m, key)
            if g is None:
                return _ins(m, key, _Group(rev, prof, s.qty))
            return _ins(m, key, _Group(g.revenue + rev, g.profit + prof, g.units + s.qty))

        grouped = reduce(_add_sale, seq, None)
        vals: list[_Group] = []
        _values_go(grouped, vals)
        ordered = sorted(vals, key=lambda g: -g.profit)
        return reduce(
            lambda acc, g: (acc * 31 + g.revenue + g.profit * 3 + g.units) % MOD,
            ordered,
            0,
        )

    return _run
