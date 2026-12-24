# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce


class _Ref:
    __slots__ = ("v",)

    def __init__(self, v: int) -> None:
        self.v = v


def _fold_either_nonneg(xs: tuple[int, ...]) -> int:
    acc = 0
    for x in xs:
        if x < 0:
            return -1
        acc = (acc + x * 5) % 1000003
    return acc


def makeAction(size: int):
    xs_all = tuple((i * 23 + 7) % 997 for i in range(size))

    def _run(count: int) -> int:
        xs = xs_all if count == len(xs_all) else xs_all[:count]
        ref = _Ref(0)
        for i in range(count):
            ref.v = (ref.v + i * 3) % 1000003
        for x in xs:
            ref.v = (ref.v + x) % 1000003
        e_res = _fold_either_nonneg(xs)
        r17 = ref.v % 17
        eff_res = reduce(lambda acc, x: (acc + x + r17) % 1000003, xs, 0)
        return (e_res + eff_res + ref.v) % 1000003

    return _run
