# FP-style native Python implementation; preparation is outside the timed action.

from dataclasses import dataclass
from functools import reduce


@dataclass(frozen=True, slots=True)
class _VmState:
    r0: int
    r1: int
    acc: int


@dataclass(frozen=True, slots=True)
class _Result:
    ok: bool
    st: _VmState | None = None
    err: str = ""


def _step_vm(st: _VmState, op: int) -> _Result:
    kind = op % 5
    if kind == 0:
        return _Result(
            True,
            _VmState(
                (st.r0 + op * 3 + 7) % 1000003,
                st.r1,
                (st.acc + st.r0) % 1000003,
            ),
        )
    if kind == 1:
        return _Result(
            True,
            _VmState(
                st.r0,
                (st.r1 + st.r0 + 11) % 1000003,
                (st.acc + st.r1) % 1000003,
            ),
        )
    if kind == 2:
        return _Result(
            True,
            _VmState(
                (st.r0 * 3 + st.r1 + 1) % 1000003,
                st.r1,
                st.acc,
            ),
        )
    if kind == 3:
        inner = (
            _Result(False, err="trap")
            if op % 15 == 3
            else _Result(True, _VmState(st.r0, st.r1, (st.acc + op) % 1000003))
        )
        if inner.ok:
            return inner
        return _Result(True, _VmState(st.r0, st.r1, (st.acc + 17) % 1000003))
    return _Result(
        True,
        _VmState(st.r1, st.r0, (st.acc + st.r0 + st.r1) % 1000003),
    )


def makeAction(size: int):
    ops = tuple((i * 37 + 13) % 997 for i in range(size))

    def _run(count: int) -> int:
        selected = ops if count == len(ops) else ops[:count]
        init = _Result(True, _VmState(42, 43, 0))
        res = reduce(
            lambda acc, op: _step_vm(acc.st, op) if (acc.ok and acc.st is not None) else acc,
            selected,
            init,
        )
        if not res.ok or res.st is None:
            return -1
        return (res.st.acc + res.st.r0 * 7 + res.st.r1 * 13) % 1000003

    return _run
