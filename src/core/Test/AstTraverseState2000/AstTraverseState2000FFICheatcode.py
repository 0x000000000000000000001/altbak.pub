# Imperative native Python implementation; preparation is outside the timed action.

MOD = 1000003


def _build(n: int, seed: int) -> list:
    if n <= 1:
        return [0, seed % 19] if seed % 2 == 0 else [1, seed % 31]
    m = seed % 3
    if m == 0:
        k = n - 1
        a = k // 3
        b = (k - a) // 2
        c = k - a - b
        return [
            2,
            _build(a, (seed * 3 + 1) % MOD),
            [_build(b, (seed * 5 + 2) % MOD), _build(c, (seed * 7 + 3) % MOD)],
        ]
    if m == 1:
        left_n = (n - 1) // 2
        right_n = n - 1 - left_n
        return [
            3,
            seed % 97,
            _build(left_n, (seed * 11 + 5) % MOD),
            _build(right_n, (seed * 13 + 7) % MOD),
        ]
    k = n - 1
    a = k // 3
    b = (k - a) // 2
    c = k - a - b
    return [
        4,
        [[_build(a, (seed * 17 + 1) % MOD), _build(b, (seed * 19 + 2) % MOD)]],
        _build(c, (seed * 23 + 3) % MOD),
    ]


def _hash_node(node: list) -> int:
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
        st = 1

        def _rw(node: list) -> list:
            nonlocal st
            tag = node[0]
            if tag <= 1:
                return [tag, node[1]]
            if tag == 2:
                a = _rw(node[1])
                args = [_rw(ch) for ch in node[2]]
                return [2, a, args]
            if tag == 3:
                a = _rw(node[2])
                b = _rw(node[3])
                v = node[1] + st
                st += 1
                return [3, v, a, b]
            pairs = [[_rw(c), _rw(b)] for c, b in node[1]]
            return [4, pairs, _rw(node[2])]

        return _hash_node(_rw(tree))

    return _run
