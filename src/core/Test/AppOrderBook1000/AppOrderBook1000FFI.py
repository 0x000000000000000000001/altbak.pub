# FP-style native Python implementation (persistent AVL ordered maps); preparation is outside the timed action.

from functools import reduce
from typing import NamedTuple

MOD = 1000003


class _Order(NamedTuple):
    oid: int
    side: int
    price: int
    qty: int


class _Node(NamedTuple):
    k: int
    v: tuple[_Order, ...]
    l: "_Node | None"
    r: "_Node | None"
    h: int


class _Book(NamedTuple):
    bids: _Node | None
    asks: _Node | None
    volume: int
    turnover: int


def _ht(t: _Node | None) -> int:
    return 0 if t is None else t.h


def _mk(k: int, v: tuple[_Order, ...], l: _Node | None, r: _Node | None) -> _Node:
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


def _bal(k: int, v: tuple[_Order, ...], l: _Node | None, r: _Node | None) -> _Node:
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


def _ins(t: _Node | None, k: int, v: tuple[_Order, ...]) -> _Node:
    if t is None:
        return _mk(k, v, None, None)
    if k < t.k:
        return _bal(t.k, t.v, _ins(t.l, k, v), t.r)
    if k > t.k:
        return _bal(t.k, t.v, t.l, _ins(t.r, k, v))
    return _mk(k, v, t.l, t.r)


def _lookup(t: _Node | None, k: int) -> tuple[_Order, ...] | None:
    c = t
    while c is not None:
        if k < c.k:
            c = c.l
        elif k > c.k:
            c = c.r
        else:
            return c.v
    return None


def _pop_min(t: _Node) -> tuple[int, tuple[_Order, ...], _Node | None]:
    if t.l is None:
        return t.k, t.v, t.r
    mk0, mv0, nl = _pop_min(t.l)
    return mk0, mv0, _bal(t.k, t.v, nl, t.r)


def _del(t: _Node | None, k: int) -> _Node | None:
    if t is None:
        return None
    if k < t.k:
        return _bal(t.k, t.v, _del(t.l, k), t.r)
    if k > t.k:
        return _bal(t.k, t.v, t.l, _del(t.r, k))
    if t.l is None:
        return t.r
    if t.r is None:
        return t.l
    mk0, mv0, nr = _pop_min(t.r)
    return _bal(mk0, mv0, t.l, nr)


def _find_min(t: _Node | None) -> tuple[int, tuple[_Order, ...]] | None:
    if t is None:
        return None
    c = t
    while c.l is not None:
        c = c.l
    return c.k, c.v


def _find_max(t: _Node | None) -> tuple[int, tuple[_Order, ...]] | None:
    if t is None:
        return None
    c = t
    while c.r is not None:
        c = c.r
    return c.k, c.v


def _count_orders(t: _Node | None) -> int:
    if t is None:
        return 0
    return _count_orders(t.l) + len(t.v) + _count_orders(t.r)


def _add_level(price: int, ord_: _Order, m: _Node | None) -> _Node:
    xs = _lookup(m, price)
    if xs is None:
        return _ins(m, price, (ord_,))
    return _ins(m, price, xs + (ord_,))


def _match_level(qty0: int, queue: tuple[_Order, ...]) -> tuple[int, tuple[_Order, ...], int]:
    rem = qty0
    filled = 0
    kept: list[_Order] = []
    for o in queue:
        if rem <= 0:
            kept.append(o)
        elif o.qty <= rem:
            rem -= o.qty
            filled += o.qty
        else:
            filled += rem
            kept.append(_Order(o.oid, o.side, o.price, o.qty - rem))
            rem = 0
    return rem, tuple(kept), filled


def _match_buy(ord_: _Order, bk: _Book) -> _Book:
    if ord_.qty <= 0:
        return bk
    min_ask = _find_min(bk.asks)
    if min_ask is not None and min_ask[0] <= ord_.price:
        ask_price, queue = min_ask
        rem, rest, filled = _match_level(ord_.qty, queue)
        asks2 = _del(bk.asks, ask_price) if not rest else _ins(bk.asks, ask_price, rest)
        bk2 = _Book(
            bk.bids,
            asks2,
            (bk.volume + filled) % MOD,
            (bk.turnover + filled * ask_price) % MOD,
        )
        return _match_buy(_Order(ord_.oid, ord_.side, ord_.price, rem), bk2)
    return _Book(_add_level(ord_.price, ord_, bk.bids), bk.asks, bk.volume, bk.turnover)


def _match_sell(ord_: _Order, bk: _Book) -> _Book:
    if ord_.qty <= 0:
        return bk
    max_bid = _find_max(bk.bids)
    if max_bid is not None and max_bid[0] >= ord_.price:
        bid_price, queue = max_bid
        rem, rest, filled = _match_level(ord_.qty, queue)
        bids2 = _del(bk.bids, bid_price) if not rest else _ins(bk.bids, bid_price, rest)
        bk2 = _Book(
            bids2,
            bk.asks,
            (bk.volume + filled) % MOD,
            (bk.turnover + filled * bid_price) % MOD,
        )
        return _match_sell(_Order(ord_.oid, ord_.side, ord_.price, rem), bk2)
    return _Book(bk.bids, _add_level(ord_.price, ord_, bk.asks), bk.volume, bk.turnover)


def _process_order(bk: _Book, ord_: _Order) -> _Book:
    return _match_buy(ord_, bk) if ord_.side == 0 else _match_sell(ord_, bk)


def makeAction(size: int):
    orders = tuple(
        _Order(
            i,
            0 if i % 2 == 0 else 1,
            95 + ((i * 17 + 3) % 20),
            1 + ((i * 7 + 2) % 15),
        )
        for i in range(size)
    )

    def _run(count: int) -> int:
        seq = orders if count == len(orders) else orders[:count]
        final = reduce(_process_order, seq, _Book(None, None, 0, 0))
        bid_count = _count_orders(final.bids)
        ask_count = _count_orders(final.asks)
        return (final.turnover + final.volume * 7 + bid_count * 13 + ask_count * 19) % MOD

    return _run
