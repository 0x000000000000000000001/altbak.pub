# FP-style native Python implementation; preparation is outside the timed action.

from typing import Callable, NamedTuple


class FpExpr(NamedTuple):
    tag: int
    val: int
    a: "FpExpr | None"
    b: "FpExpr | None"


def _pown_go(a: int, k: int, acc: int) -> int:
    while k > 0:
        acc = (acc * a) % 1000003
        k -= 1
    return acc


def _add_e(a: FpExpr, b: FpExpr) -> FpExpr:
    if a.tag == 0 and b.tag == 0:
        return FpExpr(0, (a.val + b.val) % 1000003, None, None)
    if a.tag == 0 and a.val == 0:
        return b
    if b.tag == 0 and b.val == 0:
        return a
    if b.tag == 0:
        return _add_e(b, a)
    if a.tag == 0 and b.tag == 2 and b.a is not None and b.a.tag == 0 and b.b is not None:
        return _add_e(FpExpr(0, (a.val + b.a.val) % 1000003, None, None), b.b)
    if b.tag == 2 and b.a is not None and b.a.tag == 0 and b.b is not None:
        return _add_e(b.a, _add_e(a, b.b))
    if a.tag == 2 and a.a is not None and a.b is not None:
        return _add_e(a.a, _add_e(a.b, b))
    return FpExpr(2, 0, a, b)


def _mul_e(a: FpExpr, b: FpExpr) -> FpExpr:
    if a.tag == 0 and b.tag == 0:
        return FpExpr(0, (a.val * b.val) % 1000003, None, None)
    if (a.tag == 0 and a.val == 0) or (b.tag == 0 and b.val == 0):
        return FpExpr(0, 0, None, None)
    if a.tag == 0 and a.val == 1:
        return b
    if b.tag == 0 and b.val == 1:
        return a
    if b.tag == 0:
        return _mul_e(b, a)
    if a.tag == 0 and b.tag == 3 and b.a is not None and b.a.tag == 0 and b.b is not None:
        return _mul_e(FpExpr(0, (a.val * b.a.val) % 1000003, None, None), b.b)
    if b.tag == 3 and b.a is not None and b.a.tag == 0 and b.b is not None:
        return _mul_e(b.a, _mul_e(a, b.b))
    if a.tag == 3 and a.a is not None and a.b is not None:
        return _mul_e(a.a, _mul_e(a.b, b))
    return FpExpr(3, 0, a, b)


def _pow_e(a: FpExpr, b: FpExpr) -> FpExpr:
    if a.tag == 0 and b.tag == 0:
        return FpExpr(0, _pown_go(a.val, b.val, 1), None, None)
    if b.tag == 0 and b.val == 0:
        return FpExpr(0, 1, None, None)
    if b.tag == 0 and b.val == 1:
        return a
    if a.tag == 0 and a.val == 0:
        return FpExpr(0, 0, None, None)
    return FpExpr(4, 0, a, b)


def _ln_e(f: FpExpr) -> FpExpr:
    if f.tag == 0 and f.val == 1:
        return FpExpr(0, 0, None, None)
    return FpExpr(5, 0, f, None)


def _deriv(x: int, e: FpExpr) -> FpExpr:
    t = e.tag
    if t == 0:
        return FpExpr(0, 0, None, None)
    if t == 1:
        return FpExpr(0, 1 if x == e.val else 0, None, None)
    if t == 2:
        assert e.a is not None and e.b is not None
        return _add_e(_deriv(x, e.a), _deriv(x, e.b))
    if t == 3:
        assert e.a is not None and e.b is not None
        return _add_e(_mul_e(e.a, _deriv(x, e.b)), _mul_e(e.b, _deriv(x, e.a)))
    if t == 4:
        assert e.a is not None and e.b is not None
        return _mul_e(
            _pow_e(e.a, e.b),
            _add_e(
                _mul_e(_mul_e(e.b, _deriv(x, e.a)), _pow_e(e.a, FpExpr(0, -1, None, None))),
                _mul_e(_ln_e(e.a), _deriv(x, e.b)),
            ),
        )
    assert e.a is not None
    return _mul_e(_deriv(x, e.a), _pow_e(e.a, FpExpr(0, -1, None, None)))


def _count_nodes(e: FpExpr) -> int:
    if e.tag <= 1:
        return 1
    if e.tag == 5:
        assert e.a is not None
        return 1 + _count_nodes(e.a)
    assert e.a is not None and e.b is not None
    return 1 + _count_nodes(e.a) + _count_nodes(e.b)


def _nest(i: int, e: FpExpr, acc: int) -> int:
    if i <= 0:
        return acc
    e_next = _deriv(1, e)
    c = _count_nodes(e_next)
    return _nest(i - 1, e_next, (acc * 31 + c) % 1000003)


def makeAction(_size: int) -> Callable[[int], int]:
    def _run(count: int) -> int:
        init = FpExpr(4, 0, FpExpr(1, 1, None, None), FpExpr(1, 1, None, None))
        return _nest(count, init, 0)

    return _run
