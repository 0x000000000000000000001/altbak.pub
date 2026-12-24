# FP-style native Python implementation (persistent AVL frequency map,
# leftist min-heap, and immutable Huffman tree); preparation is outside the timed action.

from functools import reduce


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


def _map_inc(t, k: int):
    if t is None:
        return (k, 1, None, None, 1)
    tk = t[0]
    if k < tk:
        return _bal(tk, t[1], _map_inc(t[2], k), t[3])
    if k > tk:
        return _bal(tk, t[1], t[2], _map_inc(t[3], k))
    return _mk_map(k, t[1] + 1, t[2], t[3])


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
    return 0


def _mk_heap(val, a, b):
    ra = 0 if a is None else a[0]
    rb = 0 if b is None else b[0]
    if ra >= rb:
        return (rb + 1, val, a, b)
    return (ra + 1, val, b, a)


def _heap_merge(h1, h2):
    if h1 is None:
        return h2
    if h2 is None:
        return h1
    if h1[1][1] <= h2[1][1]:
        return _mk_heap(h1[1], h1[2], _heap_merge(h1[3], h2))
    return _mk_heap(h2[1], h2[2], _heap_merge(h1, h2[3]))


def _heap_push(h, val):
    return _heap_merge((1, val, None, None), h)


def _build_tree(heap):
    if heap is None:
        return (True, 0, 0, None, None)
    a = heap[1]
    h1 = _heap_merge(heap[2], heap[3])
    if h1 is None:
        return a
    b = h1[1]
    h2 = _heap_merge(h1[2], h1[3])
    combined = (False, a[1] + b[1], 0, a, b)
    return _build_tree(_heap_push(h2, combined))


def _weighted_depth_sum(depth: int, t) -> int:
    if t[0]:
        return (t[1] * depth + t[2]) % 1000003
    return (_weighted_depth_sum(depth + 1, t[3]) + _weighted_depth_sum(depth + 1, t[4])) % 1000003


def makeAction(size: int):
    n0 = int(size) if size > 0 else 0
    syms = tuple((i * 37 + 11) % 256 for i in range(n0))
    sym_range = tuple(range(256))

    def _run(count: int) -> int:
        total = len(syms)
        k = 0 if count < 0 else (total if count > total else int(count))
        cur = syms if k == total else syms[:k]
        freqs = reduce(_map_inc, cur, None)

        def _push_sym(hp, sym: int):
            w = _map_get(freqs, sym)
            if w > 0:
                return _heap_push(hp, (True, w, sym, None, None))
            return hp

        init_heap = reduce(_push_sym, sym_range, None)
        tree = _build_tree(init_heap)
        bits = _weighted_depth_sum(0, tree)
        return reduce(lambda acc, sym: (acc * 3 + _map_get(freqs, sym)) % 1000003, sym_range, bits)

    return _run
