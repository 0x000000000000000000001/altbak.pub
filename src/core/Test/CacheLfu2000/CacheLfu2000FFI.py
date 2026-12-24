# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce
from typing import NamedTuple

MOD = 1000003


class _KNode(NamedTuple):
    k: int
    val: int
    freq: int
    tick: int
    h: int
    sz: int
    l: "_KNode | None"
    r: "_KNode | None"


class _RNode(NamedTuple):
    freq: int
    tick: int
    key: int
    h: int
    l: "_RNode | None"
    r: "_RNode | None"


class _Op(NamedTuple):
    is_put: bool
    k: int
    v: int


class _State(NamedTuple):
    cap: int
    tick: int
    by_key: _KNode | None
    by_rank: _RNode | None
    acc: int


def _kn_h(t: _KNode | None) -> int:
    return 0 if t is None else t.h


def _kn_sz(t: _KNode | None) -> int:
    return 0 if t is None else t.sz


def _kn_mk(
    k: int, val: int, freq: int, tick: int, l: _KNode | None, r: _KNode | None
) -> _KNode:
    hl = _kn_h(l)
    hr = _kn_h(r)
    return _KNode(k, val, freq, tick, 1 + (hl if hl > hr else hr), _kn_sz(l) + 1 + _kn_sz(r), l, r)


def _kn_rot_r(n: _KNode) -> _KNode:
    l = n.l
    assert l is not None
    return _kn_mk(l.k, l.val, l.freq, l.tick, l.l, _kn_mk(n.k, n.val, n.freq, n.tick, l.r, n.r))


def _kn_rot_l(n: _KNode) -> _KNode:
    r = n.r
    assert r is not None
    return _kn_mk(r.k, r.val, r.freq, r.tick, _kn_mk(n.k, n.val, n.freq, n.tick, n.l, r.l), r.r)


def _kn_bal(
    k: int, val: int, freq: int, tick: int, l: _KNode | None, r: _KNode | None
) -> _KNode:
    d = _kn_h(l) - _kn_h(r)
    if d > 1:
        assert l is not None
        if _kn_h(l.l) >= _kn_h(l.r):
            return _kn_rot_r(_kn_mk(k, val, freq, tick, l, r))
        return _kn_rot_r(_kn_mk(k, val, freq, tick, _kn_rot_l(l), r))
    if d < -1:
        assert r is not None
        if _kn_h(r.r) >= _kn_h(r.l):
            return _kn_rot_l(_kn_mk(k, val, freq, tick, l, r))
        return _kn_rot_l(_kn_mk(k, val, freq, tick, l, _kn_rot_r(r)))
    return _kn_mk(k, val, freq, tick, l, r)


def _kn_lookup(t: _KNode | None, k: int) -> _KNode | None:
    c = t
    while c is not None:
        if k < c.k:
            c = c.l
        elif k > c.k:
            c = c.r
        else:
            return c
    return None


def _kn_insert(t: _KNode | None, k: int, val: int, freq: int, tick: int) -> _KNode:
    if t is None:
        return _kn_mk(k, val, freq, tick, None, None)
    if k < t.k:
        return _kn_bal(t.k, t.val, t.freq, t.tick, _kn_insert(t.l, k, val, freq, tick), t.r)
    if k > t.k:
        return _kn_bal(t.k, t.val, t.freq, t.tick, t.l, _kn_insert(t.r, k, val, freq, tick))
    return _kn_mk(k, val, freq, tick, t.l, t.r)


def _kn_pop_min(t: _KNode) -> tuple[int, int, int, int, _KNode | None]:
    if t.l is None:
        return t.k, t.val, t.freq, t.tick, t.r
    mk, mv, mf, mt, nl = _kn_pop_min(t.l)
    return mk, mv, mf, mt, _kn_bal(t.k, t.val, t.freq, t.tick, nl, t.r)


def _kn_delete(t: _KNode | None, k: int) -> _KNode | None:
    if t is None:
        return None
    if k < t.k:
        return _kn_bal(t.k, t.val, t.freq, t.tick, _kn_delete(t.l, k), t.r)
    if k > t.k:
        return _kn_bal(t.k, t.val, t.freq, t.tick, t.l, _kn_delete(t.r, k))
    if t.l is None:
        return t.r
    if t.r is None:
        return t.l
    mk, mv, mf, mt, nr = _kn_pop_min(t.r)
    return _kn_bal(mk, mv, mf, mt, t.l, nr)


def _rn_h(t: _RNode | None) -> int:
    return 0 if t is None else t.h


def _rn_mk(freq: int, tick: int, key: int, l: _RNode | None, r: _RNode | None) -> _RNode:
    hl = _rn_h(l)
    hr = _rn_h(r)
    return _RNode(freq, tick, key, 1 + (hl if hl > hr else hr), l, r)


def _rn_rot_r(n: _RNode) -> _RNode:
    l = n.l
    assert l is not None
    return _rn_mk(l.freq, l.tick, l.key, l.l, _rn_mk(n.freq, n.tick, n.key, l.r, n.r))


def _rn_rot_l(n: _RNode) -> _RNode:
    r = n.r
    assert r is not None
    return _rn_mk(r.freq, r.tick, r.key, _rn_mk(n.freq, n.tick, n.key, n.l, r.l), r.r)


def _rn_bal(freq: int, tick: int, key: int, l: _RNode | None, r: _RNode | None) -> _RNode:
    d = _rn_h(l) - _rn_h(r)
    if d > 1:
        assert l is not None
        if _rn_h(l.l) >= _rn_h(l.r):
            return _rn_rot_r(_rn_mk(freq, tick, key, l, r))
        return _rn_rot_r(_rn_mk(freq, tick, key, _rn_rot_l(l), r))
    if d < -1:
        assert r is not None
        if _rn_h(r.r) >= _rn_h(r.l):
            return _rn_rot_l(_rn_mk(freq, tick, key, l, r))
        return _rn_rot_l(_rn_mk(freq, tick, key, l, _rn_rot_r(r)))
    return _rn_mk(freq, tick, key, l, r)


def _rn_insert(t: _RNode | None, freq: int, tick: int, key: int) -> _RNode:
    if t is None:
        return _rn_mk(freq, tick, key, None, None)
    if (freq, tick) < (t.freq, t.tick):
        return _rn_bal(t.freq, t.tick, t.key, _rn_insert(t.l, freq, tick, key), t.r)
    if (freq, tick) > (t.freq, t.tick):
        return _rn_bal(t.freq, t.tick, t.key, t.l, _rn_insert(t.r, freq, tick, key))
    return _rn_mk(freq, tick, key, t.l, t.r)


def _rn_find_min(t: _RNode | None) -> _RNode | None:
    if t is None:
        return None
    c = t
    while c.l is not None:
        c = c.l
    return c


def _rn_pop_min(t: _RNode) -> tuple[int, int, int, _RNode | None]:
    if t.l is None:
        return t.freq, t.tick, t.key, t.r
    mf, mt, mk, nl = _rn_pop_min(t.l)
    return mf, mt, mk, _rn_bal(t.freq, t.tick, t.key, nl, t.r)


def _rn_delete(t: _RNode | None, freq: int, tick: int) -> _RNode | None:
    if t is None:
        return None
    if (freq, tick) < (t.freq, t.tick):
        return _rn_bal(t.freq, t.tick, t.key, _rn_delete(t.l, freq, tick), t.r)
    if (freq, tick) > (t.freq, t.tick):
        return _rn_bal(t.freq, t.tick, t.key, t.l, _rn_delete(t.r, freq, tick))
    if t.l is None:
        return t.r
    if t.r is None:
        return t.l
    mf, mt, mk, nr = _rn_pop_min(t.r)
    return _rn_bal(mf, mt, mk, t.l, nr)


def _lfu_get(k: int, st: _State) -> _State:
    e = _kn_lookup(st.by_key, k)
    if e is None:
        return _State(st.cap, st.tick, st.by_key, st.by_rank, (st.acc * 5 + 1) % MOD)
    t = st.tick + 1
    f = e.freq + 1
    by_rank = _rn_insert(_rn_delete(st.by_rank, e.freq, e.tick), f, t, k)
    by_key = _kn_insert(st.by_key, k, e.val, f, t)
    return _State(st.cap, t, by_key, by_rank, (st.acc * 5 + e.val) % MOD)


def _lfu_put(k: int, val: int, st: _State) -> _State:
    t = st.tick + 1
    e = _kn_lookup(st.by_key, k)
    if e is not None:
        f = e.freq + 1
        by_rank = _rn_insert(_rn_delete(st.by_rank, e.freq, e.tick), f, t, k)
        by_key = _kn_insert(st.by_key, k, val, f, t)
        return _State(st.cap, t, by_key, by_rank, st.acc)
    by_key1 = st.by_key
    by_rank1 = st.by_rank
    if _kn_sz(st.by_key) >= st.cap:
        min_node = _rn_find_min(st.by_rank)
        if min_node is not None:
            by_key1 = _kn_delete(st.by_key, min_node.key)
            by_rank1 = _rn_delete(st.by_rank, min_node.freq, min_node.tick)
    return _State(
        st.cap,
        t,
        _kn_insert(by_key1, k, val, 1, t),
        _rn_insert(by_rank1, 1, t, k),
        st.acc,
    )


def _step_op(st: _State, op: _Op) -> _State:
    return _lfu_put(op.k, op.v, st) if op.is_put else _lfu_get(op.k, st)


def makeAction(size: int):
    ops = tuple(
        _Op(True, (i * 29 + 7) % 180, (i * 13 + 3) % 997)
        if i % 3 == 0
        else _Op(False, (i * 29 + 7) % 180, 0)
        for i in range(size)
    )

    def _run(count: int) -> int:
        seq = ops if count == len(ops) else ops[:count]
        final = reduce(_step_op, seq, _State(128, 0, None, None, 0))
        return final.acc

    return _run
