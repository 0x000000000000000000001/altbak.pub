# FP-style native Python implementation; preparation is outside the timed action.

from dataclasses import dataclass
from functools import reduce


@dataclass(frozen=True, slots=True)
class _GVal:
    tag: int
    a: int = 0
    b: bool = False
    s: str = ""
    c: int = 0


def _mk_val(i: int) -> _GVal:
    m = i % 6
    if m == 0:
        return _GVal(0)
    if m == 1:
        return _GVal(1, b=(i % 2 == 0))
    if m == 2:
        return _GVal(2, a=i * 7)
    if m == 3:
        return _GVal(3, s=f"str_{i % 31}")
    if m == 4:
        return _GVal(4, a=i, s=f"p_{i % 19}")
    return _GVal(5, a=i, s=f"n_{i % 23}", c=i * 3)


def _cmp_val(x: _GVal, y: _GVal) -> int:
    if x.tag != y.tag:
        return -1 if x.tag < y.tag else 1
    t = x.tag
    if t == 0:
        return 0
    if t == 1:
        return 0 if x.b == y.b else (1 if x.b else -1)
    if t == 2:
        return -1 if x.a < y.a else (1 if x.a > y.a else 0)
    if t == 3:
        return -1 if x.s < y.s else (1 if x.s > y.s else 0)
    if t == 4:
        if x.a != y.a:
            return -1 if x.a < y.a else 1
        return -1 if x.s < y.s else (1 if x.s > y.s else 0)
    if x.a != y.a:
        return -1 if x.a < y.a else 1
    if x.s != y.s:
        return -1 if x.s < y.s else 1
    return -1 if x.c < y.c else (1 if x.c > y.c else 0)


def _show_val(x: _GVal) -> str:
    t = x.tag
    if t == 0:
        return "GNull"
    if t == 1:
        return f"(GBool {'true' if x.b else 'false'})"
    if t == 2:
        return f"(GInt {x.a})"
    if t == 3:
        return f'(GStr "{x.s}")'
    if t == 4:
        return f'(GPair {x.a} "{x.s}")'
    return f'(GNode {x.a} "{x.s}" {x.c})'


def makeAction(size: int):
    xs = tuple(_mk_val(i) for i in range(size))

    def _run(count: int) -> int:
        def step(acc: int, i: int) -> int:
            a = xs[i]
            b = xs[i + 1]
            c = _cmp_val(a, b)
            eq_bit = 1 if c == 0 else 0
            cmp_bit = 2 if c < 0 else (3 if c == 0 else 5)
            show_len = len(_show_val(a)) if i % 4 == 0 else 0
            return (acc + eq_bit + cmp_bit + show_len) % 1000003

        return reduce(step, range(count - 1), 0) if count > 1 else 0

    return _run
