# FP-style native Python implementation (persistent AVL ordered maps); preparation is outside the timed action.

from dataclasses import dataclass
from functools import reduce
from typing import Any


@dataclass(frozen=True, slots=True)
class _Node:
    k: str
    v: Any
    l: Any
    r: Any
    h: int


@dataclass(frozen=True, slots=True)
class _JVal:
    tag: int
    b: bool = False
    n: int = 0
    s: str = ""
    xs: tuple[Any, ...] = ()
    m: _Node | None = None


@dataclass(frozen=True, slots=True)
class _Patch:
    tag: int
    k: str
    v: _JVal | None = None
    ps: tuple[Any, ...] = ()


def _ht(t: _Node | None) -> int:
    return 0 if t is None else t.h


def _mk(k: str, v: _JVal, l: _Node | None, r: _Node | None) -> _Node:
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


def _bal(k: str, v: _JVal, l: _Node | None, r: _Node | None) -> _Node:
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


def _ins(t: _Node | None, k: str, v: _JVal) -> _Node:
    if t is None:
        return _mk(k, v, None, None)
    if k < t.k:
        return _bal(t.k, t.v, _ins(t.l, k, v), t.r)
    if k > t.k:
        return _bal(t.k, t.v, t.l, _ins(t.r, k, v))
    return _mk(k, v, t.l, t.r)


def _lookup(t: _Node | None, k: str) -> _JVal | None:
    cur = t
    while cur is not None:
        if k < cur.k:
            cur = cur.l
        elif k > cur.k:
            cur = cur.r
        else:
            return cur.v
    return None


def _to_list_go(t: _Node | None, dst: list[tuple[str, _JVal]]) -> None:
    if t is None:
        return
    _to_list_go(t.l, dst)
    dst.append((t.k, t.v))
    _to_list_go(t.r, dst)


def _to_tuple(t: _Node | None) -> tuple[tuple[str, _JVal], ...]:
    dst: list[tuple[str, _JVal]] = []
    _to_list_go(t, dst)
    return tuple(dst)


def _eq_jval(a: _JVal, b: _JVal) -> bool:
    if a.tag != b.tag:
        return False
    tag = a.tag
    if tag == 0:
        return True
    if tag == 1:
        return a.b == b.b
    if tag == 2:
        return a.n == b.n
    if tag == 3:
        return a.s == b.s
    if tag == 4:
        if len(a.xs) != len(b.xs):
            return False
        return all(_eq_jval(x, y) for x, y in zip(a.xs, b.xs))
    sa = _to_tuple(a.m)
    sb = _to_tuple(b.m)
    if len(sa) != len(sb):
        return False
    return all(ka == kb and _eq_jval(va, vb) for (ka, va), (kb, vb) in zip(sa, sb))


def _diff_obj(a: _Node | None, b: _Node | None) -> tuple[_Patch, ...]:
    def step_a(acc: tuple[_Patch, ...], kv: tuple[str, _JVal]) -> tuple[_Patch, ...]:
        k, va = kv
        vb = _lookup(b, k)
        if vb is None:
            return acc + (_Patch(1, k),)
        if _eq_jval(va, vb):
            return acc
        if va.tag == 5 and vb.tag == 5:
            sub = _diff_obj(va.m, vb.m)
            return acc + (_Patch(3, k, ps=sub),) if sub else acc
        return acc + (_Patch(2, k, v=vb),)

    on_a = reduce(step_a, _to_tuple(a), ())
    return reduce(
        lambda acc, kv: acc + (_Patch(0, kv[0], v=kv[1]),)
        if _lookup(a, kv[0]) is None
        else acc,
        _to_tuple(b),
        on_a,
    )


def _score_patch(p: _Patch) -> int:
    tag = p.tag
    if tag == 0:
        return 3
    if tag == 1:
        return 5
    if tag == 2:
        v = p.v
        assert v is not None
        if v.tag == 2:
            return 7 + (v.n % 19)
        if v.tag == 1:
            return 11 if v.b else 13
        return 17
    return reduce(lambda a, sp: (a * 3 + _score_patch(sp)) % 1000003, p.ps, 1)


def _mk_node(variant: int, i: int) -> _Node:
    ver = 2 if (variant == 1 and i % 4 == 0) else 1
    tag = "new" if (variant == 1 and i % 6 == 0) else "old"
    meta: _Node | None = None
    meta = _ins(meta, "ver", _JVal(2, n=ver))
    meta = _ins(meta, "tag", _JVal(3, s=tag))

    score_add = 7 if i % 5 == 0 else 0
    flag_add = 1 if i % 9 == 0 else 0
    base: _Node | None = None
    base = _ins(base, "id", _JVal(2, n=i))
    base = _ins(base, "score", _JVal(2, n=(i * 13 + variant * score_add) % 500))
    base = _ins(base, "flag", _JVal(1, b=((i + variant * flag_add) % 2 == 0)))
    base = _ins(base, "meta", _JVal(5, m=meta))
    if variant == 0 and i % 11 == 0:
        return _ins(base, "legacy", _JVal(0))
    if variant == 1 and i % 13 == 0:
        return _ins(base, "extra", _JVal(2, n=i + 1))
    return base


def makeAction(size: int):
    lefts = tuple(_mk_node(0, i) for i in range(size))
    rights = tuple(_mk_node(1, i) for i in range(size))

    def _run(count: int) -> int:
        pairs = zip(lefts[:count], rights[:count])
        return reduce(
            lambda total, pair: reduce(
                lambda acc, p: (acc * 7 + _score_patch(p)) % 1000003,
                _diff_obj(pair[0], pair[1]),
                total,
            ),
            pairs,
            0,
        )

    return _run
