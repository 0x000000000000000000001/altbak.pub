# FP-style native Python implementation (merge sort and persistent AVL union-find);
# preparation is outside the timed action.

from functools import reduce
from typing import NamedTuple


class _Edge(NamedTuple):
    u: int
    v: int
    w: int


def _ht(t) -> int:
    return 0 if t is None else t[4]


def _mk_map(k: int, v: int, l, r):
    hl = 0 if l is None else l[4]
    hr = 0 if r is None else r[4]
    return (k, v, l, r, 1 + (hl if hl > hr else hr))


def _rot_r(n):
    l = n[2]
    return _mk_map(l[0], l[1], l[2], _mk_map(n[0], n[1], l[3], n[3]))


def _rot_l(n):
    r = n[3]
    return _mk_map(r[0], r[1], _mk_map(n[0], n[1], n[2], r[2]), r[3])


def _bal(k: int, v: int, l, r):
    d = _ht(l) - _ht(r)
    if d > 1:
        if _ht(l[2]) >= _ht(l[3]):
            return _rot_r(_mk_map(k, v, l, r))
        return _rot_r(_mk_map(k, v, _rot_l(l), r))
    if d < -1:
        if _ht(r[3]) >= _ht(r[2]):
            return _rot_l(_mk_map(k, v, l, r))
        return _rot_l(_mk_map(k, v, l, _rot_r(r)))
    return _mk_map(k, v, l, r)


def _map_ins(t, k: int, v: int):
    if t is None:
        return (k, v, None, None, 1)
    tk = t[0]
    if k < tk:
        return _bal(tk, t[1], _map_ins(t[2], k, v), t[3])
    if k > tk:
        return _bal(tk, t[1], t[2], _map_ins(t[3], k, v))
    return _mk_map(k, v, t[2], t[3])


def _map_get_or(t, k: int, default: int) -> int:
    c = t
    while c is not None:
        ck = c[0]
        if k < ck:
            c = c[2]
        elif k > ck:
            c = c[3]
        else:
            return c[1]
    return default


def _merge_sort(xs: tuple[_Edge, ...]) -> tuple[_Edge, ...]:
    n = len(xs)
    if n <= 1:
        return xs
    mid = n >> 1
    left = _merge_sort(xs[:mid])
    right = _merge_sort(xs[mid:])
    out: list[_Edge] = []
    i = 0
    j = 0
    nl = len(left)
    nr = len(right)
    while i < nl and j < nr:
        if left[i].w <= right[j].w:
            out.append(left[i])
            i += 1
        else:
            out.append(right[j])
            j += 1
    if i < nl:
        out.extend(left[i:])
    if j < nr:
        out.extend(right[j:])
    return tuple(out)


def _find_root(x: int, parent):
    p = _map_get_or(parent, x, x)
    if p == x:
        return (x, parent)
    root, parent1 = _find_root(p, parent)
    parent2 = parent1 if root == p else _map_ins(parent1, x, root)
    return (root, parent2)


def makeAction(size: int):
    fixture_n = int(size) if size > 0 else 0
    edge_list: list[_Edge] = []
    for u in range(fixture_n):
        edge_list.append(_Edge(u, (u + 1) % fixture_n, 1 + ((u * 17 + 3) % 997)))
        edge_list.append(_Edge(u, (u * 7 + 13) % fixture_n, 1 + ((u * 31 + 11) % 997)))
        edge_list.append(_Edge(u, (u * 13 + 29) % fixture_n, 1 + ((u * 47 + 5) % 997)))
    edges = tuple(edge_list)

    def _run(count: int) -> int:
        n = 0 if count < 0 else (fixture_n if count > fixture_n else int(count))
        if n <= 1:
            return 0
        m = n * 3
        cur = edges if m == len(edges) else edges[:m]
        sorted_edges = _merge_sort(cur)
        limit = n - 1

        def _step(st, e: _Edge):
            parent, rank, taken, total = st
            if taken >= limit or e.u >= n or e.v >= n:
                return st
            ru, p1 = _find_root(e.u, parent)
            rv, p2 = _find_root(e.v, p1)
            if ru == rv:
                return (p2, rank, taken, total)
            rku = _map_get_or(rank, ru, 0)
            rkv = _map_get_or(rank, rv, 0)
            if rku < rkv:
                p3 = _map_ins(p2, ru, rv)
                r3 = rank
            elif rku > rkv:
                p3 = _map_ins(p2, rv, ru)
                r3 = rank
            else:
                p3 = _map_ins(p2, rv, ru)
                r3 = _map_ins(rank, ru, rku + 1)
            return (p3, r3, taken + 1, (total + e.w) % 1000003)

        _, _, taken, total = reduce(_step, sorted_edges, (None, None, 0, 0))
        return (total * 13 + taken) % 1000003

    return _run
