# FP-style native Python implementation (persistent AVL map/set and two-list queue);
# preparation is outside the timed action.

from functools import reduce

_ALPHABET = ("a", "b", "c", "d")


def _ht(t) -> int:
    return 0 if t is None else t[4]


def _mk_map(k: str, v: int, l, r):
    hl = 0 if l is None else l[4]
    hr = 0 if r is None else r[4]
    return (k, v, l, r, 1 + (hl if hl > hr else hr))


def _rot_r(n):
    l = n[2]
    return _mk_map(l[0], l[1], l[2], _mk_map(n[0], n[1], l[3], n[3]))


def _rot_l(n):
    r = n[3]
    return _mk_map(r[0], r[1], _mk_map(n[0], n[1], n[2], r[2]), r[3])


def _bal(k: str, v: int, l, r):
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


def _map_ins(t, k: str, v: int):
    if t is None:
        return (k, v, None, None, 1)
    tk = t[0]
    if k < tk:
        return _bal(tk, t[1], _map_ins(t[2], k, v), t[3])
    if k > tk:
        return _bal(tk, t[1], t[2], _map_ins(t[3], k, v))
    return _mk_map(k, v, t[2], t[3])


def _map_member(t, k: str) -> bool:
    c = t
    while c is not None:
        ck = c[0]
        if k < ck:
            c = c[2]
        elif k > ck:
            c = c[3]
        else:
            return True
    return False


def _map_foldl(t, acc: int, f) -> int:
    if t is None:
        return acc
    acc1 = _map_foldl(t[2], acc, f)
    acc2 = f(acc1, t[1])
    return _map_foldl(t[3], acc2, f)


def _neighbors(dict_tree, word: str) -> list[str]:
    out: list[str] = []
    for pos in range(4):
        orig = word[pos]
        pre = word[:pos]
        suf = word[pos + 1 :]
        for ch in _ALPHABET:
            if ch == orig:
                continue
            cand = pre + ch + suf
            if _map_member(dict_tree, cand):
                out.append(cand)
    return out


def makeAction(size: int):
    n0 = int(size) if size > 0 else 0
    vocab = tuple(
        _ALPHABET[(i >> 6) & 3]
        + _ALPHABET[(i >> 4) & 3]
        + _ALPHABET[(i >> 2) & 3]
        + _ALPHABET[i & 3]
        for i in range(n0)
        if ((i * 7 + 3) % 10) < 7 or i == 0 or i == n0 - 1
    )

    def _run(count: int) -> int:
        if count <= 0:
            return 0
        nw = int(count) if count < len(vocab) else len(vocab)
        cur = vocab if nw == len(vocab) else vocab[:nw]
        dict_tree = reduce(lambda m, w: _map_ins(m, w, 1), cur, None)

        front = (("aaaa", 0), None)
        back = None
        dists = _map_ins(None, "aaaa", 0)

        while True:
            if front is None:
                if back is None:
                    break
                while back is not None:
                    h, back = back
                    front = (h, front)
            (w, d), front = front
            next_d = d + 1

            def _visit(st, nb: str):
                dm, bk = st
                if _map_member(dm, nb):
                    return st
                return (_map_ins(dm, nb, next_d), ((nb, next_d), bk))

            dists, back = reduce(_visit, _neighbors(dict_tree, w), (dists, back))

        return _map_foldl(dists, 0, lambda acc, d: (acc * 31 + d + 1) % 1000003)

    return _run
