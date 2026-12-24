# FP-style native Python implementation; preparation is outside the timed action.

MOD = 1000003


def _build(n: int, seed: int) -> tuple:
    if n <= 1:
        return (1, seed % 31) if seed % 3 == 0 else (0, seed % 7)
    if n == 2:
        return (2, _build(1, (seed + 1) % 100003))
    r = seed % 4
    if r == 0:
        l = (n - 1) >> 1
        return (
            3,
            _build(l, (seed * 3 + 1) % 100003),
            _build(n - 1 - l, (seed * 5 + 2) % 100003),
        )
    if r == 1:
        l = (n - 1) >> 1
        return (
            4,
            _build(l, (seed * 7 + 3) % 100003),
            _build(n - 1 - l, (seed * 11 + 4) % 100003),
        )
    if r == 2:
        return (2, _build(n - 1, (seed + 13) % 100003))
    a = (n - 1) // 3
    b = (n - 1 - a) >> 1
    return (
        5,
        _build(a, (seed + 1) % 100003),
        _build(b, (seed + 2) % 100003),
        _build(n - 1 - a - b, (seed + 3) % 100003),
    )


def _rewrite(e: tuple) -> tuple:
    t = e[0]
    if t == 0:
        return (0, e[1])
    if t == 1:
        return (1, e[1] + 1)
    if t == 2:
        r = _rewrite(e[1])
        if r[0] == 2:
            return r[1]
        if r[0] == 0:
            return (0, (10007 - r[1]) % 10007)
        return (2, r)
    if t == 3:
        l = _rewrite(e[1])
        r = _rewrite(e[2])
        if l[0] == 0 and r[0] == 0:
            return (0, (l[1] + r[1]) % 10007)
        if r[0] == 0 and r[1] == 0:
            return l
        if l[0] == 0 and l[1] == 0:
            return r
        return (3, l, r)
    if t == 4:
        l = _rewrite(e[1])
        r = _rewrite(e[2])
        if l[0] == 0 and r[0] == 0:
            return (0, (l[1] * r[1]) % 10007)
        if (r[0] == 0 and r[1] == 0) or (l[0] == 0 and l[1] == 0):
            return (0, 0)
        if r[0] == 0 and r[1] == 1:
            return l
        if l[0] == 0 and l[1] == 1:
            return r
        return (4, l, r)
    c = _rewrite(e[1])
    if c[0] == 0:
        return _rewrite(e[3]) if c[1] == 0 else _rewrite(e[2])
    return (5, c, _rewrite(e[2]), _rewrite(e[3]))


def _hash_ast(e: tuple) -> int:
    t = e[0]
    if t == 0:
        return (e[1] * 3 + 1) % MOD
    if t == 1:
        return (e[1] * 5 + 2) % MOD
    if t == 2:
        return (_hash_ast(e[1]) * 7 + 3) % MOD
    if t == 3:
        return (_hash_ast(e[1]) * 11 + _hash_ast(e[2]) * 13 + 5) % MOD
    if t == 4:
        return (_hash_ast(e[1]) * 17 + _hash_ast(e[2]) * 19 + 7) % MOD
    return (_hash_ast(e[1]) * 23 + _hash_ast(e[2]) * 29 + _hash_ast(e[3]) * 31 + 11) % MOD


def makeAction(size: int):
    ast = _build(size, 17)

    def _run(_count: int) -> int:
        return _hash_ast(_rewrite(ast))

    return _run
