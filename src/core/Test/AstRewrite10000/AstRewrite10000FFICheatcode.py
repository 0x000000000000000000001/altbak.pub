# Imperative native Python implementation; preparation is outside the timed action.

MOD = 1000003


def _build(n: int, seed: int, nodes: list[tuple[int, int, int, int]]) -> int:
    nid = len(nodes)
    nodes.append((0, 0, -1, -1))
    if n <= 1:
        nodes[nid] = (1, seed % 31, -1, -1) if seed % 3 == 0 else (0, seed % 7, -1, -1)
        return nid
    if n == 2:
        nodes[nid] = (2, _build(1, (seed + 1) % 100003, nodes), -1, -1)
        return nid
    r = seed % 4
    if r == 0:
        l = (n - 1) >> 1
        nodes[nid] = (
            3,
            _build(l, (seed * 3 + 1) % 100003, nodes),
            _build(n - 1 - l, (seed * 5 + 2) % 100003, nodes),
            -1,
        )
    elif r == 1:
        l = (n - 1) >> 1
        nodes[nid] = (
            4,
            _build(l, (seed * 7 + 3) % 100003, nodes),
            _build(n - 1 - l, (seed * 11 + 4) % 100003, nodes),
            -1,
        )
    elif r == 2:
        nodes[nid] = (2, _build(n - 1, (seed + 13) % 100003, nodes), -1, -1)
    else:
        a = (n - 1) // 3
        b = (n - 1 - a) >> 1
        nodes[nid] = (
            5,
            _build(a, (seed + 1) % 100003, nodes),
            _build(b, (seed + 2) % 100003, nodes),
            _build(n - 1 - a - b, (seed + 3) % 100003, nodes),
        )
    return nid


def makeAction(size: int):
    src: list[tuple[int, int, int, int]] = []
    root = _build(size, 17, src)

    def _run(_count: int) -> int:
        out: list[tuple[int, int, int, int]] = []

        def _rw(nid: int) -> int:
            t, a, b, c = src[nid]
            if t == 0:
                idx = len(out)
                out.append((0, a, -1, -1))
                return idx
            if t == 1:
                idx = len(out)
                out.append((1, a + 1, -1, -1))
                return idx
            if t == 2:
                r = _rw(a)
                rt, ra, _, _ = out[r]
                if rt == 2:
                    return ra
                if rt == 0:
                    idx = len(out)
                    out.append((0, (10007 - ra) % 10007, -1, -1))
                    return idx
                idx = len(out)
                out.append((2, r, -1, -1))
                return idx
            if t == 3:
                l = _rw(a)
                r = _rw(b)
                lt, la, _, _ = out[l]
                rt, ra, _, _ = out[r]
                if lt == 0 and rt == 0:
                    idx = len(out)
                    out.append((0, (la + ra) % 10007, -1, -1))
                    return idx
                if rt == 0 and ra == 0:
                    return l
                if lt == 0 and la == 0:
                    return r
                idx = len(out)
                out.append((3, l, r, -1))
                return idx
            if t == 4:
                l = _rw(a)
                r = _rw(b)
                lt, la, _, _ = out[l]
                rt, ra, _, _ = out[r]
                if lt == 0 and rt == 0:
                    idx = len(out)
                    out.append((0, (la * ra) % 10007, -1, -1))
                    return idx
                if (rt == 0 and ra == 0) or (lt == 0 and la == 0):
                    idx = len(out)
                    out.append((0, 0, -1, -1))
                    return idx
                if rt == 0 and ra == 1:
                    return l
                if lt == 0 and la == 1:
                    return r
                idx = len(out)
                out.append((4, l, r, -1))
                return idx
            cond = _rw(a)
            ct, ca, _, _ = out[cond]
            if ct == 0:
                return _rw(c) if ca == 0 else _rw(b)
            nb = _rw(b)
            nc = _rw(c)
            idx = len(out)
            out.append((5, cond, nb, nc))
            return idx

        def _h(nid: int) -> int:
            t, a, b, c = out[nid]
            if t == 0:
                return (a * 3 + 1) % MOD
            if t == 1:
                return (a * 5 + 2) % MOD
            if t == 2:
                return (_h(a) * 7 + 3) % MOD
            if t == 3:
                return (_h(a) * 11 + _h(b) * 13 + 5) % MOD
            if t == 4:
                return (_h(a) * 17 + _h(b) * 19 + 7) % MOD
            return (_h(a) * 23 + _h(b) * 29 + _h(c) * 31 + 11) % MOD

        return _h(_rw(root))

    return _run
