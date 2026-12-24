# FP-style native Python implementation (persistent AVL memo map); preparation is outside the timed action.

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


def _lookup(t: _Node | None, k: int) -> int | None:
    c = t
    while c is not None:
        if k < c.k:
            c = c.l
        elif k > c.k:
            c = c.r
        else:
            return c.v
    return None


def _eval_cell(sheet: tuple[tuple, ...], idx: int, memo: _Node | None) -> tuple[int, _Node | None]:
    cached = _lookup(memo, idx)
    if cached is not None:
        return cached, memo
    if idx < 0 or idx >= len(sheet):
        return 0, memo
    v, memo1 = _eval_formula(sheet, sheet[idx], memo)
    return v, _ins(memo1, idx, v)


def _eval_formula(sheet: tuple[tuple, ...], f: tuple, memo: _Node | None) -> tuple[int, _Node | None]:
    tag = f[0]
    if tag == 0:
        return f[1], memo
    if tag == 1:
        return _eval_cell(sheet, f[1], memo)
    if tag == 2:
        va, m1 = _eval_formula(sheet, f[1], memo)
        vb, m2 = _eval_formula(sheet, f[2], m1)
        return (va + vb) % MOD, m2
    if tag == 3:
        va, m1 = _eval_formula(sheet, f[1], memo)
        vb, m2 = _eval_formula(sheet, f[2], m1)
        return (va * vb) % MOD, m2
    if tag == 4:
        acc = 0
        m = memo
        for i in range(f[1], f[2] + 1):
            v, m = _eval_cell(sheet, i, m)
            acc = (acc + v) % MOD
        return acc, m
    vc, m1 = _eval_formula(sheet, f[1], memo)
    if (vc % 2) == 0:
        return _eval_formula(sheet, f[2], m1)
    return _eval_formula(sheet, f[3], m1)


def _build_cell(i: int) -> tuple:
    if i < 20:
        return (0, 3 + ((i * 11 + 5) % 47))
    m = i % 5
    if m == 0:
        return (2, (1, i - 1), (3, (1, i - 7), (0, 3)))
    if m == 1:
        return (4, i - 8 if i > 8 else 0, i - 1)
    if m == 2:
        return (5, (1, i - 3), (2, (1, i - 2), (0, 11)), (3, (1, i - 5), (0, 2)))
    if m == 3:
        return (3, (1, (i * 3) % i), (2, (1, i - 1), (0, 1)))
    return (2, (4, i - 5 if i > 5 else 0, i - 1), (1, i - 9))


def makeAction(size: int):
    sheet = tuple(_build_cell(i) for i in range(size))

    def _run(count: int) -> int:
        seq = sheet if count == len(sheet) else sheet[:count]
        memo: _Node | None = None
        acc = 0
        for i in range(len(seq)):
            v, memo = _eval_cell(seq, i, memo)
            acc = (acc * 7 + v) % MOD
        return acc

    return _run
