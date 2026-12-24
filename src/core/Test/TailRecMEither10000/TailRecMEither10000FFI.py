# FP-style native Python implementation; preparation is outside the timed action.

from dataclasses import dataclass


@dataclass(frozen=True, slots=True)
class _State:
    i: int
    a: int
    b: int


@dataclass(frozen=True, slots=True)
class _Err:
    pass


@dataclass(frozen=True, slots=True)
class _Done:
    val: int


@dataclass(frozen=True, slots=True)
class _Loop:
    next_st: _State


_ERR = _Err()


def _step(n: int, st: _State) -> _Err | _Done | _Loop:
    if st.i >= n:
        return _Done((st.a * 7 + st.b * 13) % 1000003)
    if st.a < 0:
        return _ERR
    return _Loop(
        _State(
            st.i + 1,
            (st.a + st.b + st.i) % 1000003,
            (st.b * 3 + st.a + 1) % 1000003,
        )
    )


def makeAction(_size: int):
    def _run(count: int) -> int:
        st = _State(0, 1, 2)
        while True:
            res = _step(count, st)
            if isinstance(res, _Err):
                return -1
            if isinstance(res, _Done):
                return res.val
            st = res.next_st

    return _run
