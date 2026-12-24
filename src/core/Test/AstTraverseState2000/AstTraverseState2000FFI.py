# FP-style native Python implementation; preparation is outside the timed action.

MOD = 1000003


def _build(n: int, seed: int) -> tuple:
    if n <= 1:
        return (0, seed % 19) if seed % 2 == 0 else (1, seed % 31)
    m = seed % 3
    if m == 0:
        k = n - 1
        a = k // 3
        b = (k - a) // 2
        c = k - a - b
        return (
            2,
            _build(a, (seed * 3 + 1) % MOD),
            (_build(b, (seed * 5 + 2) % MOD), _build(c, (seed * 7 + 3) % MOD)),
        )
    if m == 1:
        left_n = (n - 1) // 2
        right_n = n - 1 - left_n
        return (
            3,
            seed % 97,
            _build(left_n, (seed * 11 + 5) % MOD),
            _build(right_n, (seed * 13 + 7) % MOD),
        )
    k = n - 1
    a = k // 3
    b = (k - a) // 2
    c = k - a - b
    return (
        4,
        ((_build(a, (seed * 17 + 1) % MOD), _build(b, (seed * 19 + 2) % MOD)),),
        _build(c, (seed * 23 + 3) % MOD),
    )


def _rewrite(node: tuple, st: int) -> tuple[tuple, int]:
    tag = node[0]
    if tag <= 1:
        return (tag, node[1]), st
    if tag == 2:
        fn, s = _rewrite(node[1], st)
        args: list[tuple] = []
        for ch in node[2]:
            rch, s = _rewrite(ch, s)
            args.append(rch)
        return (2, fn, tuple(args)), s
    if tag == 3:
        rhs, s1 = _rewrite(node[2], st)
        body, s2 = _rewrite(node[3], s1)
        return (3, node[1] + s2, rhs, body), s2 + 1
    s = st
    pairs: list[tuple[tuple, tuple]] = []
    for c, b in node[1]:
        rc, s = _rewrite(c, s)
        rb, s = _rewrite(b, s)
        pairs.append((rc, rb))
    rf, s = _rewrite(node[2], s)
    return (4, tuple(pairs), rf), s


def _hash_node(node: tuple) -> int:
    tag = node[0]
    if tag == 0:
        return (node[1] * 3 + 1) % MOD
    if tag == 1:
        return (node[1] * 5 + 2) % MOD
    if tag == 2:
        acc = _hash_node(node[1]) * 7 + 3
        for ch in node[2]:
            acc = (acc * 31 + _hash_node(ch)) % MOD
        return acc
    if tag == 3:
        return (node[1] * 11 + _hash_node(node[2]) * 13 + _hash_node(node[3]) * 17 + 5) % MOD
    acc = _hash_node(node[2]) + 7
    for c, b in node[1]:
        acc = (acc * 29 + _hash_node(c) * 19 + _hash_node(b) * 23) % MOD
    return acc


def makeAction(size: int):
    tree = _build(size, 17)

    def _run(_count: int) -> int:
        rewritten, _ = _rewrite(tree, 1)
        return _hash_node(rewritten)

    return _run
