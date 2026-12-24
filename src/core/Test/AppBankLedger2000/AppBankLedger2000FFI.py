# FP-style native Python implementation (persistent AVL ordered map); preparation is outside the timed action.

from functools import reduce
from typing import NamedTuple

MOD = 1000003


class _Node(NamedTuple):
    k: str
    v: int
    l: "_Node | None"
    r: "_Node | None"
    h: int


class _Tx(NamedTuple):
    tag: int
    src: str
    dst: str
    amt: int


class _State(NamedTuple):
    balances: _Node | None
    rejected: int
    fees: int


def _ht(t: _Node | None) -> int:
    return 0 if t is None else t.h


def _mk(k: str, v: int, l: _Node | None, r: _Node | None) -> _Node:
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


def _bal(k: str, v: int, l: _Node | None, r: _Node | None) -> _Node:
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


def _ins(t: _Node | None, k: str, v: int) -> _Node:
    if t is None:
        return _mk(k, v, None, None)
    if k < t.k:
        return _bal(t.k, t.v, _ins(t.l, k, v), t.r)
    if k > t.k:
        return _bal(t.k, t.v, t.l, _ins(t.r, k, v))
    return _mk(k, v, t.l, t.r)


def _lookup(t: _Node | None, k: str) -> int:
    c = t
    while c is not None:
        if k < c.k:
            c = c.l
        elif k > c.k:
            c = c.r
        else:
            return c.v
    return 0


def _fold_balances(t: _Node | None, acc: int) -> int:
    if t is None:
        return acc
    a1 = _fold_balances(t.l, acc)
    a2 = (a1 * 3 + t.v) % MOD
    return _fold_balances(t.r, a2)


def _apply_tx(st: _State, tx: _Tx) -> _State:
    if tx.tag == 0:
        cur = _lookup(st.balances, tx.src)
        return _State(_ins(st.balances, tx.src, cur + tx.amt), st.rejected, st.fees)
    if tx.tag == 1:
        cur = _lookup(st.balances, tx.src)
        if cur < tx.amt:
            return _State(st.balances, st.rejected + 1, st.fees)
        return _State(_ins(st.balances, tx.src, cur - tx.amt), st.rejected, st.fees)
    fee = tx.amt // 50
    if fee < 1:
        fee = 1
    cur_src = _lookup(st.balances, tx.src)
    if tx.src == tx.dst or cur_src < tx.amt + fee:
        return _State(st.balances, st.rejected + 1, st.fees)
    cur_dst = _lookup(st.balances, tx.dst)
    b1 = _ins(st.balances, tx.src, cur_src - tx.amt - fee)
    b2 = _ins(b1, tx.dst, cur_dst + tx.amt)
    return _State(b2, st.rejected, (st.fees + fee) % MOD)


def _build_tx(i: int, accts: tuple[str, ...]) -> _Tx:
    if i < 64:
        return _Tx(0, accts[i], "", 500 + ((i * 37) % 500))
    m = i % 5
    if m == 0:
        return _Tx(0, accts[(i * 7) % 64], "", 50 + ((i * 13) % 200))
    if m == 1:
        return _Tx(1, accts[(i * 11) % 64], "", 30 + ((i * 17) % 300))
    return _Tx(
        2,
        accts[(i * 13 + 3) % 64],
        accts[(i * 29 + 7) % 64],
        20 + ((i * 19) % 180),
    )


def makeAction(size: int):
    accts = tuple(f"acct_{i}" for i in range(64))
    txs = tuple(_build_tx(i, accts) for i in range(size))

    def _run(count: int) -> int:
        seq = txs if count == len(txs) else txs[:count]
        final = reduce(_apply_tx, seq, _State(None, 0, 0))
        bal_sum = _fold_balances(final.balances, 0)
        return (bal_sum + final.fees * 7 + final.rejected * 19) % MOD

    return _run
