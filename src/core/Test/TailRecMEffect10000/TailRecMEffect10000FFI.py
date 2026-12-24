# FP-style native Python implementation; preparation is outside the timed action.

from dataclasses import dataclass


@dataclass(slots=True)
class _Ref:
    v: int


@dataclass(frozen=True, slots=True)
class _Loop:
    next_i: int


@dataclass(frozen=True, slots=True)
class _Done:
    val: int


def makeAction(_size: int):
    def _run(count: int) -> int:
        ref = _Ref(1)

        def step(i: int) -> _Loop | _Done:
            if i >= count:
                return _Done(ref.v)
            ref.v = (ref.v * 3 + i + 7) % 1000003
            return _Loop(i + 1)

        cur = 0
        while True:
            res = step(cur)
            if isinstance(res, _Done):
                return res.val
            cur = res.next_i

    return _run
