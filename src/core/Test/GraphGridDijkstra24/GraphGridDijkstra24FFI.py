# FP-style native Python implementation (persistent AVL map and leftist min-heap);
# preparation is outside the timed action.

from functools import reduce

_INF = 1000000000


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


def _map_get(t, k: int) -> int:
    c = t
    while c is not None:
        ck = c[0]
        if k < ck:
            c = c[2]
        elif k > ck:
            c = c[3]
        else:
            return c[1]
    return _INF


def _mk_heap(d: int, u: int, a, b):
    ra = 0 if a is None else a[0]
    rb = 0 if b is None else b[0]
    if ra >= rb:
        return (rb + 1, d, u, a, b)
    return (ra + 1, d, u, b, a)


def _heap_merge(h1, h2):
    if h1 is None:
        return h2
    if h2 is None:
        return h1
    if h1[1] <= h2[1]:
        return _mk_heap(h1[1], h1[2], h1[3], _heap_merge(h1[4], h2))
    return _mk_heap(h2[1], h2[2], h2[3], _heap_merge(h1, h2[4]))


def _heap_push(h, d: int, u: int):
    return _heap_merge((1, d, u, None, None), h)


def makeAction(size: int):
    fixture_size = int(size) if size > 0 else 0
    total0 = fixture_size * fixture_size
    weights = tuple(1 + ((i * 29 + 13) % 19) for i in range(total0))

    def _run(count: int) -> int:
        sz = 0 if count < 0 else (fixture_size if count > fixture_size else int(count))
        if sz == 0:
            return 0
        total = sz * sz
        w0 = weights[0]
        dist = _map_ins(None, 0, w0)
        heap = _heap_push(None, w0, 0)

        while heap is not None:
            d = heap[1]
            u = heap[2]
            heap = _heap_merge(heap[3], heap[4])
            if d > _map_get(dist, u):
                continue
            r = u // sz
            c = u - r * sz
            nbs = []
            if r > 0:
                nbs.append(u - sz)
            if r + 1 < sz:
                nbs.append(u + sz)
            if c > 0:
                nbs.append(u - 1)
            if c + 1 < sz:
                nbs.append(u + 1)

            def _relax(st, v: int):
                dm, hp = st
                nd = d + weights[v]
                if nd < _map_get(dm, v):
                    return (_map_ins(dm, v, nd), _heap_push(hp, nd, v))
                return st

            dist, heap = reduce(_relax, nbs, (dist, heap))

        return reduce(lambda acc, i: (acc * 7 + _map_get(dist, i)) % 1000003, range(total), 0)

    return _run
