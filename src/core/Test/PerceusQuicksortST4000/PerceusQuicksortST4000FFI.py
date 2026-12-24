# FP-style native Python implementation; preparation is outside the timed action.

from typing import Any, Callable, NamedTuple, Sequence


class FpStep(NamedTuple):
    done: bool
    next_state: Any
    res: int


class FpPartState(NamedTuple):
    i: int
    j: int


class FpFillState(NamedTuple):
    i: int
    seed: int


def makeAction(size: int) -> Callable[[int], int]:
    def _tail_rec(f: Callable[[Any], FpStep], init: Any) -> int:
        s = init
        while True:
            st = f(s)
            if st.done:
                return st.res
            s = st.next_state

    def _peek_or(idx: int, arr: Sequence[int]) -> int:
        return arr[idx] if 0 <= idx < len(arr) else 0

    def _poke(idx: int, val: int, arr: list[int]) -> None:
        if 0 <= idx < len(arr):
            arr[idx] = val

    def _swap_at(i: int, j: int, arr: list[int]) -> None:
        vi = _peek_or(i, arr)
        vj = _peek_or(j, arr)
        _poke(i, vj, arr)
        _poke(j, vi, arr)

    def _partition(arr: list[int], lo: int, hi: int) -> int:
        mid = (lo + hi) >> 1
        _swap_at(mid, hi, arr)
        pivot = _peek_or(hi, arr)

        def _step(st: FpPartState) -> FpStep:
            if st.j >= hi:
                _swap_at(st.i, hi, arr)
                return FpStep(True, None, st.i)
            vj = _peek_or(st.j, arr)
            if vj <= pivot:
                _swap_at(st.i, st.j, arr)
                return FpStep(False, FpPartState(st.i + 1, st.j + 1), 0)
            return FpStep(False, FpPartState(st.i, st.j + 1), 0)

        return _tail_rec(_step, FpPartState(lo, lo))

    def _qsort(arr: list[int], lo: int, hi: int) -> None:
        if lo >= hi:
            return
        p = _partition(arr, lo, hi)
        _qsort(arr, lo, p - 1)
        _qsort(arr, p + 1, hi)

    def _checksum(xs: Sequence[int], n: int) -> int:
        def _step(st: FpFillState) -> FpStep:
            if st.i >= n:
                return FpStep(True, None, st.seed)
            v = _peek_or(st.i, xs)
            return FpStep(False, FpFillState(st.i + 1, (st.seed * 31 + v + st.i) % 1000003), 0)

        return _tail_rec(_step, FpFillState(0, 0))

    raw_input: list[int] = []

    def _fill_step(st: FpFillState) -> FpStep:
        if st.i >= size:
            return FpStep(True, None, 0)
        nxt = (st.seed * 11035 + 12345) % 65521
        raw_input.append(nxt)
        return FpStep(False, FpFillState(st.i + 1, nxt), 0)

    _tail_rec(_fill_step, FpFillState(0, 12345))
    input_data = tuple(raw_input)

    def _run(count: int) -> int:
        arr = list(input_data[: max(0, count)])
        if count > 1:
            _qsort(arr, 0, count - 1)
        return _checksum(arr, count)

    return _run
