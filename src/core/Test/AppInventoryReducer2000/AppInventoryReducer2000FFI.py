# FP-style native Python implementation (persistent AVL ordered map); preparation is outside the timed action.

from functools import reduce
from typing import NamedTuple

MOD = 1000003


class _Item(NamedTuple):
    sku: int
    name: str
    qty: int
    reserved: int
    price_cents: int
    bin_id: int
    category: int


class _Node(NamedTuple):
    k: int
    v: _Item
    l: "_Node | None"
    r: "_Node | None"
    h: int
    sz: int


class _State(NamedTuple):
    items: _Node | None
    revenue: int
    audits: int


def _ht(t: _Node | None) -> int:
    return 0 if t is None else t.h


def _sz(t: _Node | None) -> int:
    return 0 if t is None else t.sz


def _mk(k: int, v: _Item, l: _Node | None, r: _Node | None) -> _Node:
    hl = _ht(l)
    hr = _ht(r)
    return _Node(k, v, l, r, 1 + (hl if hl > hr else hr), 1 + _sz(l) + _sz(r))


def _rot_r(n: _Node) -> _Node:
    l = n.l
    assert l is not None
    return _mk(l.k, l.v, l.l, _mk(n.k, n.v, l.r, n.r))


def _rot_l(n: _Node) -> _Node:
    r = n.r
    assert r is not None
    return _mk(r.k, r.v, _mk(n.k, n.v, n.l, r.l), r.r)


def _bal(k: int, v: _Item, l: _Node | None, r: _Node | None) -> _Node:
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


def _ins(t: _Node | None, k: int, v: _Item) -> _Node:
    if t is None:
        return _mk(k, v, None, None)
    if k < t.k:
        return _bal(t.k, t.v, _ins(t.l, k, v), t.r)
    if k > t.k:
        return _bal(t.k, t.v, t.l, _ins(t.r, k, v))
    return _mk(k, v, t.l, t.r)


def _lookup(t: _Node | None, k: int) -> _Item | None:
    c = t
    while c is not None:
        if k < c.k:
            c = c.l
        elif k > c.k:
            c = c.r
        else:
            return c.v
    return None


def _map_tree(t: _Node | None, fn) -> _Node | None:
    if t is None:
        return None
    return _Node(t.k, fn(t.v), _map_tree(t.l, fn), _map_tree(t.r, fn), t.h, t.sz)


def _fold_stock_hash(t: _Node | None, acc: int) -> int:
    if t is None:
        return acc
    a1 = _fold_stock_hash(t.l, acc)
    it = t.v
    a2 = (a1 * 7 + it.qty * 3 + it.reserved + it.price_cents + it.bin_id) % MOD
    return _fold_stock_hash(t.r, a2)


def _reduce_act(st: _State, act: tuple) -> _State:
    tag = act[0]
    if tag == 0:
        _, sku, name, price_cents, bin_id, category = act
        item = _Item(sku, name, 10, 0, price_cents, bin_id, category)
        return _State(_ins(st.items, sku, item), st.revenue, st.audits)
    if tag == 1:
        _, sku, delta = act
        it = _lookup(st.items, sku)
        if it is None:
            return st
        return _State(_ins(st.items, sku, it._replace(qty=it.qty + delta)), st.revenue, st.audits)
    if tag == 2:
        _, sku, delta = act
        it = _lookup(st.items, sku)
        if it is None:
            return st
        avail = it.qty - it.reserved
        sold = avail if avail < delta else delta
        if sold <= 0:
            return st
        return _State(
            _ins(st.items, sku, it._replace(qty=it.qty - sold)),
            (st.revenue + sold * it.price_cents) % MOD,
            st.audits,
        )
    if tag == 3:
        _, sku, delta = act
        it = _lookup(st.items, sku)
        if it is None:
            return st
        avail = it.qty - it.reserved
        take_amt = avail if avail < delta else delta
        return _State(
            _ins(st.items, sku, it._replace(reserved=it.reserved + take_amt)),
            st.revenue,
            st.audits,
        )
    if tag == 4:
        _, sku, delta = act
        it = _lookup(st.items, sku)
        if it is None:
            return st
        rel = it.reserved if it.reserved < delta else delta
        return _State(
            _ins(st.items, sku, it._replace(reserved=it.reserved - rel)),
            st.revenue,
            st.audits,
        )
    if tag == 5:
        _, sku, new_price = act
        it = _lookup(st.items, sku)
        if it is None:
            return st
        return _State(_ins(st.items, sku, it._replace(price_cents=new_price)), st.revenue, st.audits)
    if tag == 6:
        _, sku, new_bin = act
        it = _lookup(st.items, sku)
        if it is None:
            return st
        return _State(_ins(st.items, sku, it._replace(bin_id=new_bin)), st.revenue, st.audits)
    if tag == 7:
        _, sku, new_name = act
        it = _lookup(st.items, sku)
        if it is None:
            return st
        return _State(_ins(st.items, sku, it._replace(name=new_name)), st.revenue, st.audits)
    if tag == 8:
        _, cat, pct = act
        mult = 100 - pct

        def _discount(it: _Item) -> _Item:
            if it.category != cat:
                return it
            np = (it.price_cents * mult) // 100
            return it._replace(price_cents=10 if np < 10 else np)

        return _State(_map_tree(st.items, _discount), st.revenue, st.audits)
    return _State(st.items, st.revenue, (st.audits + act[1] + _sz(st.items)) % MOD)


def _build_act(i: int) -> tuple:
    if i < 64:
        return (0, i, f"sku_{i}", 100 + ((i * 37) % 900), i % 16, i % 6)
    sku = (i * 23 + 7) % 64
    m = i % 10
    if m == 0:
        return (1, sku, 1 + (i % 12))
    if m == 1:
        return (2, sku, 1 + (i % 7))
    if m == 2:
        return (3, sku, 1 + (i % 5))
    if m == 3:
        return (4, sku, 1 + (i % 4))
    if m == 4:
        return (5, sku, 120 + ((i * 19) % 800))
    if m == 5:
        return (6, sku, (i * 5) % 16)
    if m == 6:
        return (7, sku, f"rn_{i % 31}")
    if m == 7:
        return (2, sku, 2)
    if m == 8:
        if i % 40 == 8:
            return (8, i % 6, 5)
        return (1, sku, 3)
    return (9, i % 97)


def makeAction(size: int):
    acts = tuple(_build_act(i) for i in range(size))

    def _run(count: int) -> int:
        seq = acts if count == len(acts) else acts[:count]
        final = reduce(_reduce_act, seq, _State(None, 0, 0))
        stock_hash = _fold_stock_hash(final.items, 0)
        return (final.revenue + final.audits * 13 + stock_hash) % MOD

    return _run
