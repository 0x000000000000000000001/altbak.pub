# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce
import math
from typing import Callable, Sequence


def _i32(x: int) -> int:
    return ((x + 0x80000000) & 0xFFFFFFFF) - 0x80000000


def makeAction(size: int) -> Callable[[int], int]:
    def _run_st(f: Callable[[], float]) -> float:
        return f()

    def _peek_num(idx: int, arr: Sequence[float]) -> float:
        return arr[idx] if 0 <= idx < len(arr) else 0.0

    def _poke_num(idx: int, val: float, arr: list[float]) -> None:
        if 0 <= idx < len(arr):
            arr[idx] = val

    def _j_loop(
        j: int, n: int, row_i: int, row_k: int, aik: float, b: Sequence[float], c: list[float]
    ) -> None:
        if j >= n:
            return
        old = _peek_num(row_i + j, c)
        _poke_num(row_i + j, old + aik * _peek_num(row_k + j, b), c)
        _j_loop(j + 1, n, row_i, row_k, aik, b, c)

    def _k_loop(
        i: int, k: int, n: int, row_i: int, a: Sequence[float], b: Sequence[float], c: list[float]
    ) -> None:
        if k >= n:
            return
        aik = _peek_num(row_i + k, a)
        _j_loop(0, n, row_i, k * n, aik, b, c)
        _k_loop(i, k + 1, n, row_i, a, b, c)

    def _i_loop(i: int, n: int, a: Sequence[float], b: Sequence[float], c: list[float]) -> None:
        if i >= n:
            return
        _k_loop(i, 0, n, i * n, a, b, c)
        _i_loop(i + 1, n, a, b, c)

    def _mat_mul(n: int, a: Sequence[float], b: Sequence[float]) -> float:
        def _body() -> float:
            c = [0.0] * (n * n)
            _i_loop(0, n, a, b, c)
            return reduce(lambda acc, v: acc + v, c, 0.0)

        return _run_st(_body)

    n0 = max(0, size)
    total = n0 * n0
    a0 = tuple(((i * 13 + 5) % 23) * 0.25 for i in range(total))
    b0 = tuple(((i * 19 + 7) % 29) * 0.25 for i in range(total))

    def _run(count: int) -> int:
        ct = count * count
        sa = a0 if ct == len(a0) else a0[: max(0, ct)]
        sb = b0 if ct == len(b0) else b0[: max(0, ct)]
        s = _mat_mul(count, sa, sb)
        return _i32(math.floor(s * 10.0) % 1000003)

    return _run
