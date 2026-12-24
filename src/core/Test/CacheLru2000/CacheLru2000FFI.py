# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce
from typing import NamedTuple

MOD = 1000003


class _KVNode(NamedTuple):
    k: int
    val: int
    tick: int
    h: int
    sz: int
    l: "_KVNode | None"
    r: "_KVNode | None"


class _TKNode(NamedTuple):
    tick: int
    key: int
    h: int
    l: "_TKNode | None"
    r: "_TKNode | None"


class _Op(NamedTuple):
    is_put: bool
    k: int
    v: int


class _State(NamedTuple):
    cap: int
    tick: int
    by_key: _KVNode | None
    by_tick: _TKNode | None
    acc: int


def _kv_h(t: _KVNode | None) -> int:
    return 0 if t is None else t.h


def _kv_sz(t: _KVNode | None) -> int:
    return 0 if t is None else t.sz


def _kv_mk(k: int, val: int, tick: int, l: _KVNode | None, r: _KVNode | None) -> _KVNode:
    hl = _kv_h(l)
    hr = _kv_h(r)
    return _KVNode(k, val, tick, 1 + (hl if hl > hr else hr), _kv_sz(l) + 1 + _kv_sz(r), l, r)


def _kv_rot_r(n: _KVNode) -> _KVNode:
    l = n.l
    assert l is not None
    return _kv_mk(l.k, l.val, l.tick, l.l, _kv_mk(n.k, n.val, n.tick, l.r, n.r))


def _kv_rot_l(n: _KVNode) -> _KVNode:
    r = n.r
    assert r is not None
    return _kv_mk(r.k, r.val, r.tick, _kv_mk(n.k, n.val, n.tick, n.l, r.l), r.r)


def _kv_bal(k: int, val: int, tick: int, l: _KVNode | None, r: _KVNode | None) -> _KVNode:
    d = _kv_h(l) - _kv_h(r)
    if d > 1:
        assert l is not None
        if _kv_h(l.l) >= _kv_h(l.r):
            return _kv_rot_r(_kv_mk(k, val, tick, l, r))
        return _kv_rot_r(_kv_mk(k, val, tick, _kv_rot_l(l), r))
    if d < -1:
        assert r is not None
        if _kv_h(r.r) >= _kv_h(r.l):
            return _kv_rot_l(_kv_mk(k, val, tick, l, r))
        return _kv_rot_l(_kv_mk(k, val, tick, l, _kv_rot_r(r)))
    return _kv_mk(k, val, tick, l, r)


def _kv_lookup(t: _KVNode | None, k: int) -> _KVNode | None:
    c = t
    while c is not None:
        if k < c.k:
            c = c.l
        elif k > c.k:
            c = c.r
        else:
            return c
    return None


def _kv_insert(t: _KVNode | None, k: int, val: int, tick: int) -> _KVNode:
    if t is None:
        return _kv_mk(k, val, tick, None, None)
    if k < t.k:
        return _kv_bal(t.k, t.val, t.tick, _kv_insert(t.l, k, val, tick), t.r)
    if k > t.k:
        return _kv_bal(t.k, t.val, t.tick, t.l, _kv_insert(t.r, k, val, tick))
    return _kv_mk(k, val, tick, t.l, t.r)


def _kv_pop_min(t: _KVNode) -> tuple[int, int, int, _KVNode | None]:
    if t.l is None:
        return t.k, t.val, t.tick, t.r
    mk, mv, mt, nl = _kv_pop_min(t.l)
    return mk, mv, mt, _kv_bal(t.k, t.val, t.tick, nl, t.r)


def _kv_delete(t: _KVNode | None, k: int) -> _KVNode | None:
    if t is None:
        return None
    if k < t.k:
        return _kv_bal(t.k, t.val, t.tick, _kv_delete(t.l, k), t.r)
    if k > t.k:
        return _kv_bal(t.k, t.val, t.tick, t.l, _kv_delete(t.r, k))
    if t.l is None:
        return t.r
    if t.r is None:
        return t.l
    mk, mv, mt, nr = _kv_pop_min(t.r)
    return _kv_bal(mk, mv, mt, t.l, nr)


def _tk_h(t: _TKNode | None) -> int:
    return 0 if t is None else t.h


def _tk_mk(tick: int, key: int, l: _TKNode | None, r: _TKNode | None) -> _TKNode:
    hl = _tk_h(l)
    hr = _tk_h(r)
    return _TKNode(tick, key, 1 + (hl if hl > hr else hr), l, r)


def _tk_rot_r(n: _TKNode) -> _TKNode:
    l = n.l
    assert l is not None
    return _tk_mk(l.tick, l.key, l.l, _tk_mk(n.tick, n.key, l.r, n.r))


def _tk_rot_l(n: _TKNode) -> _TKNode:
    r = n.r
    assert r is not None
    return _tk_mk(r.tick, r.key, _tk_mk(n.tick, n.key, n.l, r.l), r.r)


def _tk_bal(tick: int, key: int, l: _TKNode | None, r: _TKNode | None) -> _TKNode:
    d = _tk_h(l) - _tk_h(r)
    if d > 1:
        assert l is not None
        if _tk_h(l.l) >= _tk_h(l.r):
            return _tk_rot_r(_tk_mk(tick, key, l, r))
        return _tk_rot_r(_tk_mk(tick, key, _tk_rot_l(l), r))
    if d < -1:
        assert r is not None
        if _tk_h(r.r) >= _tk_h(r.l):
            return _tk_rot_l(_tk_mk(tick, key, l, r))
        return _tk_rot_l(_tk_mk(tick, key, l, _tk_rot_r(r)))
    return _tk_mk(tick, key, l, r)


def _tk_insert(t: _TKNode | None, tick: int, key: int) -> _TKNode:
    if t is None:
        return _tk_mk(tick, key, None, None)
    if tick < t.tick:
        return _tk_bal(t.tick, t.key, _tk_insert(t.l, tick, key), t.r)
    if tick > t.tick:
        return _tk_bal(t.tick, t.key, t.l, _tk_insert(t.r, tick, key))
    return _tk_mk(tick, key, t.l, t.r)


def _tk_find_min(t: _TKNode | None) -> _TKNode | None:
    if t is None:
        return None
    c = t
    while c.l is not None:
        c = c.l
    return c


def _tk_pop_min(t: _TKNode) -> tuple[int, int, _TKNode | None]:
    if t.l is None:
        return t.tick, t.key, t.r
    mt, mk, nl = _tk_pop_min(t.l)
    return mt, mk, _tk_bal(t.tick, t.key, nl, t.r)


def _tk_delete(t: _TKNode | None, tick: int) -> _TKNode | None:
    if t is None:
        return None
    if tick < t.tick:
        return _tk_bal(t.tick, t.key, _tk_delete(t.l, tick), t.r)
    if tick > t.tick:
        return _tk_bal(t.tick, t.key, t.l, _tk_delete(t.r, tick))
    if t.l is None:
        return t.r
    if t.r is None:
        return t.l
    mt, mk, nr = _tk_pop_min(t.r)
    return _tk_bal(mt, mk, t.l, nr)


def _lru_get(k: int, st: _State) -> _State:
    found = _kv_lookup(st.by_key, k)
    if found is None:
        return _State(st.cap, st.tick, st.by_key, st.by_tick, (st.acc * 3 + 1) % MOD)
    t = st.tick + 1
    by_tick = _tk_insert(_tk_delete(st.by_tick, found.tick), t, k)
    by_key = _kv_insert(st.by_key, k, found.val, t)
    return _State(st.cap, t, by_key, by_tick, (st.acc * 3 + found.val) % MOD)


def _lru_put(k: int, val: int, st: _State) -> _State:
    t = st.tick + 1
    found = _kv_lookup(st.by_key, k)
    if found is not None:
        by_tick = _tk_insert(_tk_delete(st.by_tick, found.tick), t, k)
        by_key = _kv_insert(st.by_key, k, val, t)
        return _State(st.cap, t, by_key, by_tick, st.acc)
    by_key1 = st.by_key
    by_tick1 = st.by_tick
    if _kv_sz(st.by_key) >= st.cap:
        oldest = _tk_find_min(st.by_tick)
        if oldest is not None:
            by_key1 = _kv_delete(st.by_key, oldest.key)
            by_tick1 = _tk_delete(st.by_tick, oldest.tick)
    return _State(
        st.cap,
        t,
        _kv_insert(by_key1, k, val, t),
        _tk_insert(by_tick1, t, k),
        st.acc,
    )


def _step_op(st: _State, op: _Op) -> _State:
    return _lru_put(op.k, op.v, st) if op.is_put else _lru_get(op.k, st)


def makeAction(size: int):
    ops = tuple(
        _Op(True, (i * 37 + 13) % 192, (i * 11 + 5) % 997)
        if i % 3 == 0
        else _Op(False, (i * 37 + 13) % 192, 0)
        for i in range(size)
    )

    def _run(count: int) -> int:
        seq = ops if count == len(ops) else ops[:count]
        final = reduce(_step_op, seq, _State(128, 0, None, None, 0))
        return final.acc

    return _run
