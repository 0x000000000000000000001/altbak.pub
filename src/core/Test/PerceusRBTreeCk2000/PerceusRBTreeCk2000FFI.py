# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce
from typing import Callable, NamedTuple


class FpTree(NamedTuple):
    color: int
    left: "FpTree | None"
    key: int
    val: int
    right: "FpTree | None"


class FpList(NamedTuple):
    head: FpTree | None
    tail: "FpList | None"


def _is_red(t: FpTree | None) -> bool:
    return t is not None and t.color == 0


def _balance1(kv: int, vv: int, t: FpTree | None, x: FpTree | None) -> FpTree | None:
    if x is None:
        return None
    if x.left is not None and x.left.color == 0:
        ll = x.left
        return FpTree(
            0,
            FpTree(1, ll.left, ll.key, ll.val, ll.right),
            x.key,
            x.val,
            FpTree(1, x.right, kv, vv, t),
        )
    if x.right is not None and x.right.color == 0:
        lr = x.right
        return FpTree(
            0,
            FpTree(1, x.left, x.key, x.val, lr.left),
            lr.key,
            lr.val,
            FpTree(1, lr.right, kv, vv, t),
        )
    return FpTree(1, FpTree(0, x.left, x.key, x.val, x.right), kv, vv, t)


def _balance2(t: FpTree | None, kv: int, vv: int, x: FpTree | None) -> FpTree | None:
    if x is None:
        return None
    if x.left is not None and x.left.color == 0:
        rl = x.left
        return FpTree(
            0,
            FpTree(1, t, kv, vv, rl.left),
            rl.key,
            rl.val,
            FpTree(1, rl.right, x.key, x.val, x.right),
        )
    if x.right is not None and x.right.color == 0:
        rr = x.right
        return FpTree(
            0,
            FpTree(1, t, kv, vv, x.left),
            x.key,
            x.val,
            FpTree(1, rr.left, rr.key, rr.val, rr.right),
        )
    return FpTree(1, t, kv, vv, FpTree(0, x.left, x.key, x.val, x.right))


def _ins(t: FpTree | None, kx: int, vx: int) -> FpTree:
    if t is None:
        return FpTree(0, None, kx, vx, None)
    if t.color == 0:
        if kx < t.key:
            return FpTree(0, _ins(t.left, kx, vx), t.key, t.val, t.right)
        if t.key < kx:
            return FpTree(0, t.left, t.key, t.val, _ins(t.right, kx, vx))
        return FpTree(0, t.left, kx, vx, t.right)
    if kx < t.key:
        if _is_red(t.left):
            res = _balance1(t.key, t.val, t.right, _ins(t.left, kx, vx))
            assert res is not None
            return res
        return FpTree(1, _ins(t.left, kx, vx), t.key, t.val, t.right)
    if t.key < kx:
        if _is_red(t.right):
            res = _balance2(t.left, t.key, t.val, _ins(t.right, kx, vx))
            assert res is not None
            return res
        return FpTree(1, t.left, t.key, t.val, _ins(t.right, kx, vx))
    return FpTree(1, t.left, kx, vx, t.right)


def _set_black(t: FpTree | None) -> FpTree | None:
    if t is None:
        return None
    return FpTree(1, t.left, t.key, t.val, t.right)


def _insert(t: FpTree | None, k: int, v: int) -> FpTree | None:
    if _is_red(t):
        return _set_black(_ins(t, k, v))
    return _ins(t, k, v)


def _find_val(t: FpTree | None, k: int) -> int:
    if t is None:
        return 0
    if k < t.key:
        return _find_val(t.left, k)
    if t.key < k:
        return _find_val(t.right, k)
    return t.val


def _lookup_sum(t: FpTree | None, i: int, stride: int, acc: int) -> int:
    if i <= 0:
        return acc
    v = _find_val(t, (i * stride) % 2000)
    return _lookup_sum(t, i - 1, stride, (acc + v) % 1000003)


def _build_checkpoints(n: int) -> FpList:
    def _step(state: tuple[FpTree | None, FpList | None], i: int) -> tuple[FpTree | None, FpList | None]:
        t, acc = state
        key = (i * 37 + 13) % n
        t_next = _insert(t, key, (i * 7 + 1) % 997)
        acc_next = FpList(t_next, acc) if i % 5 == 0 else acc
        return (t_next, acc_next)

    t_final, acc_final = reduce(_step, range(n), (None, None))
    return FpList(t_final, acc_final)


def _foldl(f: Callable[[int, FpTree | None], int], acc: int, xs: FpList | None) -> int:
    cur = xs
    res = acc
    while cur is not None:
        res = f(res, cur.head)
        cur = cur.tail
    return res


def makeAction(_size: int) -> Callable[[int], int]:
    def _run(count: int) -> int:
        snapshots = _build_checkpoints(count)
        return _foldl(lambda acc, tr: (acc * 3 + _lookup_sum(tr, 12, 167, 0)) % 1000003, 0, snapshots)

    return _run
