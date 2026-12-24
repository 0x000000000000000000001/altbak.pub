# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce


def _mk_pair(seed: int) -> tuple[tuple[int, ...], tuple[int, ...]]:
    txt = tuple(2 + ((i * 3 + seed) % 4) for i in range(100))

    def _pat_code(j: int) -> int:
        if j == 65 or j % 11 == 0:
            return 0
        if j % 7 == 0:
            return 1
        extra = 1 if (seed % 3 == 0 and j == 50) else 0
        return 2 + ((j * 3 + seed + extra) % 4)

    pat = tuple(_pat_code(j) for j in range(66))
    return txt, pat


def _init_stars(pat: tuple[int, ...]) -> tuple[bool, ...]:
    def _step(st: tuple[bool, tuple[bool, ...]], pc: int) -> tuple[bool, tuple[bool, ...]]:
        all_ok = st[0] and pc == 0
        return all_ok, st[1] + (all_ok,)

    return reduce(_step, pat, (True, (True,)))[1]


def _next_row(tc: int, pat: tuple[int, ...], prev: tuple[bool, ...]) -> tuple[bool, ...]:
    def _step(
        st: tuple[bool, tuple[bool, ...]], ipc: tuple[int, int]
    ) -> tuple[bool, tuple[bool, ...]]:
        idx, pc = ipc
        left, row = st
        if pc == 0:
            ok = prev[idx + 1] or left
        elif pc == 1 or pc == tc:
            ok = prev[idx]
        else:
            ok = False
        return ok, row + (ok,)

    return reduce(_step, enumerate(pat), (False, (False,)))[1]


def _wildcard_match(text: tuple[int, ...], pat: tuple[int, ...]) -> bool:
    m = len(pat)
    init_prev = _init_stars(pat)
    final_prev = reduce(lambda prev, tc: _next_row(tc, pat, prev), text, init_prev)
    return final_prev[m] if m < len(final_prev) else False


def makeAction(size: int):
    n = size if size > 0 else 0
    pairs = tuple(_mk_pair(s) for s in range(n))

    def _run(count: int) -> int:
        total = len(pairs)
        k = 0 if count < 0 else (total if count > total else count)
        seq = pairs if k == total else pairs[:k]
        return reduce(
            lambda acc, pair: acc * 2 + (1 if _wildcard_match(pair[0], pair[1]) else 0),
            seq,
            0,
        )

    return _run
