# FP-style native Python implementation (persistent AVL ordered map);
# preparation is outside the timed action.

from functools import reduce


def _mk_key(i: int) -> int:
    return (i * 7919 + 104729) % 100003


def _ht(t) -> int:
    return 0 if t is None else t[4]


def _mk(k: int, v: int, l, r):
    hl = 0 if l is None else l[4]
    hr = 0 if r is None else r[4]
    return (k, v, l, r, 1 + (hl if hl > hr else hr))


def _rot_r(n):
    l = n[2]
    return _mk(l[0], l[1], l[2], _mk(n[0], n[1], l[3], n[3]))


def _rot_l(n):
    r = n[3]
    return _mk(r[0], r[1], _mk(n[0], n[1], n[2], r[2]), r[3])


def _bal(k: int, v: int, l, r):
    d = _ht(l) - _ht(r)
    if d > 1:
        if _ht(l[2]) >= _ht(l[3]):
            return _rot_r(_mk(k, v, l, r))
        return _rot_r(_mk(k, v, _rot_l(l), r))
    if d < -1:
        if _ht(r[3]) >= _ht(r[2]):
            return _rot_l(_mk(k, v, l, r))
        return _rot_l(_mk(k, v, l, _rot_r(r)))
    return _mk(k, v, l, r)


def _ins(t, k: int, v: int):
    if t is None:
        return (k, v, None, None, 1)
    tk = t[0]
    if k < tk:
        return _bal(tk, t[1], _ins(t[2], k, v), t[3])
    if k > tk:
        return _bal(tk, t[1], t[2], _ins(t[3], k, v))
    return _mk(k, v, t[2], t[3])


def _lookup(t, k: int) -> int:
    c = t
    while c is not None:
        ck = c[0]
        if k < ck:
            c = c[2]
        elif k > ck:
            c = c[3]
        else:
            return c[1]
    return 0


def _pop_min(t):
    if t[2] is None:
        return (t[0], t[1], t[3])
    mk0, mv0, nl = _pop_min(t[2])
    return (mk0, mv0, _bal(t[0], t[1], nl, t[3]))


def _del(t, k: int):
    if t is None:
        return None
    tk = t[0]
    if k < tk:
        return _bal(tk, t[1], _del(t[2], k), t[3])
    if k > tk:
        return _bal(tk, t[1], t[2], _del(t[3], k))
    if t[2] is None:
        return t[3]
    if t[3] is None:
        return t[2]
    mk0, mv0, nr = _pop_min(t[3])
    return _bal(mk0, mv0, t[2], nr)


def _sum_size(t) -> tuple[int, int]:
    if t is None:
        return (0, 0)
    ls, lc = _sum_size(t[2])
    rs, rc = _sum_size(t[3])
    return (ls + t[1] + rs, lc + 1 + rc)


def makeAction(size: int):
    pairs = tuple((_mk_key(i), i + 1) for i in range(size))
    queries = tuple(_mk_key(i) if i % 2 == 0 else _mk_key(i + size) for i in range(size))
    deletes = tuple(_mk_key(i * 4) for i in range(size >> 2))

    def _run(_count: int) -> int:
        m0 = reduce(lambda m, kv: _ins(m, kv[0], kv[1]), pairs, None)
        lsum = reduce(lambda acc, k: acc + _lookup(m0, k), queries, 0)
        m1 = reduce(_del, deletes, m0)
        rsum, sz = _sum_size(m1)
        return lsum + rsum + sz

    return _run
