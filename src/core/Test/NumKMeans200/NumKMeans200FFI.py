# FP-style native Python implementation; preparation is outside the timed action.

import math
from typing import Callable, NamedTuple, Sequence


class Point(NamedTuple):
    x: float
    y: float


def _i32(x: int) -> int:
    return ((x + 0x80000000) & 0xFFFFFFFF) - 0x80000000


def makeAction(size: int) -> Callable[[int], int]:
    zero_pt = Point(0.0, 0.0)

    def _run_st(f: Callable[[], float]) -> float:
        return f()

    def _at_pt(i: int, arr: Sequence[Point]) -> Point:
        return arr[i] if 0 <= i < len(arr) else zero_pt

    def _peek_num(i: int, arr: Sequence[float]) -> float:
        return arr[i] if 0 <= i < len(arr) else 0.0

    def _poke_num(i: int, v: float, arr: list[float]) -> None:
        if 0 <= i < len(arr):
            arr[i] = v

    def _peek_int(i: int, arr: Sequence[int]) -> int:
        return arr[i] if 0 <= i < len(arr) else 0

    def _poke_int(i: int, v: int, arr: list[int]) -> None:
        if 0 <= i < len(arr):
            arr[i] = v

    def _reset_acc(c: int, k: int, sx: list[float], sy: list[float], cnt: list[int]) -> None:
        if c >= k:
            return
        _poke_num(c, 0.0, sx)
        _poke_num(c, 0.0, sy)
        _poke_int(c, 0, cnt)
        _reset_acc(c + 1, k, sx, sy, cnt)

    def _find_nearest(
        c: int, k: int, px: float, py: float, best_c: int, best_d: float, cx: Sequence[float], cy: Sequence[float]
    ) -> int:
        if c >= k:
            return best_c
        mx = _peek_num(c, cx)
        my = _peek_num(c, cy)
        dx = px - mx
        dy = py - my
        d = dx * dx + dy * dy
        if d < best_d:
            return _find_nearest(c + 1, k, px, py, c, d, cx, cy)
        return _find_nearest(c + 1, k, px, py, best_c, best_d, cx, cy)

    def _assign_all(
        i: int,
        n: int,
        k: int,
        pts: Sequence[Point],
        cx: Sequence[float],
        cy: Sequence[float],
        sx: list[float],
        sy: list[float],
        cnt: list[int],
    ) -> None:
        if i >= n:
            return
        p = _at_pt(i, pts)
        best = _find_nearest(0, k, p.x, p.y, 0, 1.0e18, cx, cy)
        old_x = _peek_num(best, sx)
        old_y = _peek_num(best, sy)
        old_c = _peek_int(best, cnt)
        _poke_num(best, old_x + p.x, sx)
        _poke_num(best, old_y + p.y, sy)
        _poke_int(best, old_c + 1, cnt)
        _assign_all(i + 1, n, k, pts, cx, cy, sx, sy, cnt)

    def _update_centroids(
        c: int, k: int, cx: list[float], cy: list[float], sx: Sequence[float], sy: Sequence[float], cnt: Sequence[int]
    ) -> None:
        if c >= k:
            return
        count = _peek_int(c, cnt)
        if count > 0:
            ax = _peek_num(c, sx)
            ay = _peek_num(c, sy)
            inv = 1.0 / count
            _poke_num(c, ax * inv, cx)
            _poke_num(c, ay * inv, cy)
        _update_centroids(c + 1, k, cx, cy, sx, sy, cnt)

    def _iter_loop(
        it: int,
        max_it: int,
        n: int,
        k: int,
        pts: Sequence[Point],
        cx: list[float],
        cy: list[float],
        sx: list[float],
        sy: list[float],
        cnt: list[int],
    ) -> None:
        if it >= max_it:
            return
        _reset_acc(0, k, sx, sy, cnt)
        _assign_all(0, n, k, pts, cx, cy, sx, sy, cnt)
        _update_centroids(0, k, cx, cy, sx, sy, cnt)
        _iter_loop(it + 1, max_it, n, k, pts, cx, cy, sx, sy, cnt)

    def _sum_centroids(c: int, k: int, acc: float, cx: Sequence[float], cy: Sequence[float]) -> float:
        if c >= k:
            return acc
        mx = _peek_num(c, cx)
        my = _peek_num(c, cy)
        return _sum_centroids(c + 1, k, (acc + mx * (c + 1)) + my * 2.0, cx, cy)

    def _kmeans(k: int, iters: int, pts: Sequence[Point]) -> float:
        def _body() -> float:
            n = len(pts)
            cx = [_at_pt(i * 19, pts).x for i in range(k)]
            cy = [_at_pt(i * 19, pts).y for i in range(k)]
            sx = [0.0] * k
            sy = [0.0] * k
            cnt = [0] * k
            _iter_loop(0, iters, n, k, pts, cx, cy, sx, sy, cnt)
            return _sum_centroids(0, k, 0.0, cx, cy)

        return _run_st(_body)

    n0 = max(0, size)
    pts0 = tuple(
        Point(
            ((i % 8) % 4) * 10.0 + (((i * 37 + 11) % 29) - 14) * 0.25,
            ((i % 8) // 4) * 10.0 + (((i * 53 + 7) % 29) - 14) * 0.25,
        )
        for i in range(n0)
    )

    def _run(count: int) -> int:
        sliced = pts0 if count == len(pts0) else pts0[: max(0, count)]
        s = _kmeans(8, 15, sliced)
        return _i32((math.floor(s * 100.0) + 1000003) % 1000003)

    return _run
