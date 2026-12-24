# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce
from typing import Callable, NamedTuple


class FpExpr(NamedTuple):
    tag: int
    val: int
    l: "FpExpr | None"
    r: "FpExpr | None"


def _mk_expr(n: int, v: int) -> FpExpr:
    if n == 0:
        return FpExpr(0, 1, None, None) if v == 0 else FpExpr(1, v, None, None)
    v_down = v - 1 if v > 1 else 0
    return FpExpr(2, 0, _mk_expr(n - 1, v + 1), _mk_expr(n - 1, v_down))


def _append_op(op: int, e1: FpExpr, e2: FpExpr) -> FpExpr:
    spine: list[FpExpr] = []
    cur = e1
    while cur.tag == op:
        assert cur.l is not None and cur.r is not None
        spine.append(cur.l)
        cur = cur.r
    return reduce(lambda acc, left: FpExpr(op, 0, left, acc), reversed(spine), FpExpr(op, 0, cur, e2))


def _reassoc(e: FpExpr) -> FpExpr:
    if e.tag == 2 or e.tag == 3:
        assert e.l is not None and e.r is not None
        return _append_op(e.tag, _reassoc(e.l), _reassoc(e.r))
    return e


def _fold_binary(op: int, a: FpExpr, b: FpExpr) -> FpExpr:
    if op == 2:
        if a.tag == 1 and b.tag == 1:
            return FpExpr(1, (a.val + b.val) % 1000003, None, None)
        if a.tag == 1 and b.tag == 2:
            assert b.l is not None and b.r is not None
            if b.r.tag == 1:
                return FpExpr(2, 0, FpExpr(1, (a.val + b.r.val) % 1000003, None, None), b.l)
            if b.l.tag == 1:
                return FpExpr(2, 0, FpExpr(1, (a.val + b.l.val) % 1000003, None, None), b.r)
        return FpExpr(2, 0, a, b)
    if a.tag == 1 and b.tag == 1:
        return FpExpr(1, (a.val * b.val) % 1000003, None, None)
    if a.tag == 1 and b.tag == 3:
        assert b.l is not None and b.r is not None
        if b.r.tag == 1:
            return FpExpr(3, 0, FpExpr(1, (a.val * b.r.val) % 1000003, None, None), b.l)
        if b.l.tag == 1:
            return FpExpr(3, 0, FpExpr(1, (a.val * b.l.val) % 1000003, None, None), b.r)
    return FpExpr(3, 0, a, b)


def _const_folding(root: FpExpr) -> FpExpr:
    # Explicit post-order fold over immutable AST nodes to avoid Python's recursion limit on deep spines.
    frames: list[tuple[FpExpr, int, FpExpr | None]] = [(root, 0, None)]
    last = root
    while frames:
        node, state, left_res = frames.pop()
        t = node.tag
        if t != 2 and t != 3:
            last = node
        elif state == 0:
            assert node.l is not None
            frames.append((node, 1, None))
            frames.append((node.l, 0, None))
        elif state == 1:
            assert node.r is not None
            frames.append((node, 2, last))
            frames.append((node.r, 0, None))
        else:
            assert left_res is not None
            last = _fold_binary(t, left_res, last)
    return last


def _eval_expr(root: FpExpr) -> int:
    frames: list[tuple[FpExpr, int, int]] = [(root, 0, 0)]
    last = 0
    while frames:
        node, state, left_val = frames.pop()
        t = node.tag
        if t == 0:
            last = 0
        elif t == 1:
            last = node.val
        elif state == 0:
            assert node.l is not None
            frames.append((node, 1, 0))
            frames.append((node.l, 0, 0))
        elif state == 1:
            assert node.r is not None
            frames.append((node, 2, last))
            frames.append((node.r, 0, 0))
        else:
            last = (left_val + last) % 1000003 if t == 2 else (left_val * last) % 1000003
    return last


def makeAction(_size: int) -> Callable[[int], int]:
    def _run(count: int) -> int:
        e = _mk_expr(count, 1)
        v1 = _eval_expr(e)
        v2 = _eval_expr(_const_folding(_reassoc(e)))
        return (v1 * 3 + v2) % 1000003

    return _run
