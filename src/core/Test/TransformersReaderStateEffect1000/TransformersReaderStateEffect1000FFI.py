# FP-style native Python implementation; preparation is outside the timed action.

from dataclasses import dataclass
from functools import reduce


@dataclass(slots=True)
class _Ref:
    v: int


@dataclass(frozen=True, slots=True)
class _Env:
    mul: int
    bias: int
    mask: int
    ref: _Ref


def _step_app(env: _Env, s: int, i: int) -> int:
    cur = ((s * env.mul) + env.bias + i) & env.mask
    if i % 4 == 0:
        env.ref.v = (env.ref.v + cur) & env.mask
    return cur


def makeAction(_size: int):
    def _run(count: int) -> int:
        ref = _Ref(7)
        env = _Env(1103515245, 12345, 1048575, ref)
        st = reduce(lambda s, i: _step_app(env, s, i), range(count), 1)
        return (st + ref.v) & env.mask

    return _run
