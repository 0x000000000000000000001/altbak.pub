# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce


def _mk_codes(seed: int, length: int) -> tuple[int, ...]:
    return tuple(97 + ((i * seed + 7) % 13) for i in range(length))


def _next_row(i: int, ca: int, b: tuple[int, ...], prev: tuple[int, ...]) -> tuple[int, ...]:
    def _step(st: tuple[int, tuple[int, ...]], icb: tuple[int, int]) -> tuple[int, tuple[int, ...]]:
        idx, cb = icb
        left, row = st
        diag = prev[idx]
        if ca == cb:
            cost = diag
        else:
            up = prev[idx + 1]
            mn = diag if diag < up else up
            if left < mn:
                mn = left
            cost = 1 + mn
        return cost, row + (cost,)

    _, final_row = reduce(_step, enumerate(b), (i, (i,)))
    return final_row


def _edit_distance(a: tuple[int, ...], b: tuple[int, ...]) -> int:
    n = len(b)
    init_row = tuple(range(n + 1))
    final_row = reduce(
        lambda prev, ica: _next_row(ica[0] + 1, ica[1], b, prev),
        enumerate(a),
        init_row,
    )
    return final_row[n] if n < len(final_row) else 0


def makeAction(size: int):
    length = size if size > 0 else 0
    a = _mk_codes(5, length)
    b = _mk_codes(9, length)
    c = _mk_codes(11, length)

    def _run(count: int) -> int:
        total = len(a)
        k = 0 if count < 0 else (total if count > total else count)
        sa = a if k == total else a[:k]
        sb = b if k == total else b[:k]
        sc = c if k == total else c[:k]
        d1 = _edit_distance(sa, sb)
        d2 = _edit_distance(sb, sc)
        d3 = _edit_distance(sa, sc)
        return d1 * 10000 + d2 * 100 + d3

    return _run
