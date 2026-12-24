# FP-style native Python implementation; preparation is outside the timed action.

from typing import Callable, NamedTuple


class FpIntList(NamedTuple):
    head: int
    tail: "FpIntList | None"


class FpSolList(NamedTuple):
    head: FpIntList | None
    tail: "FpSolList | None"


def _safe(queen: int, diag: int, qs: FpIntList | None) -> bool:
    if qs is None:
        return True
    q = qs.head
    return queen != q and queen != q + diag and queen != q - diag and _safe(queen, diag + 1, qs.tail)


def _append_safe(k: int, soln: FpIntList | None, solns: FpSolList | None) -> FpSolList | None:
    if k <= 0:
        return solns
    if _safe(k, 1, soln):
        return _append_safe(k - 1, soln, FpSolList(FpIntList(k, soln), solns))
    return _append_safe(k - 1, soln, solns)


def _extend(n: int, acc: FpSolList | None, solns: FpSolList | None) -> FpSolList | None:
    # Tail-call loop over immutable FpSolList to avoid Python's recursion limit on large solution sets.
    cur = solns
    res = acc
    while cur is not None:
        res = _append_safe(n, cur.head, res)
        cur = cur.tail
    return res


def _find_solutions(n: int, k: int) -> FpSolList | None:
    if k == 0:
        return FpSolList(None, None)
    return _extend(n, None, _find_solutions(n, k - 1))


def _count_list(xs: FpSolList | None) -> int:
    acc = 0
    cur = xs
    while cur is not None:
        acc += 1
        cur = cur.tail
    return acc


def makeAction(_size: int) -> Callable[[int], int]:
    def _run(count: int) -> int:
        return _count_list(_find_solutions(count, count))

    return _run
