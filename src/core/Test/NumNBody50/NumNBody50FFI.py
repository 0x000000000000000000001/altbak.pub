# FP-style native Python implementation; preparation is outside the timed action.

import math
from typing import Callable, NamedTuple, Sequence


class Body(NamedTuple):
    x: float
    y: float
    z: float
    vx: float
    vy: float
    vz: float
    mass: float


def _i32(x: int) -> int:
    return ((x + 0x80000000) & 0xFFFFFFFF) - 0x80000000


def makeAction(_size: int) -> Callable[[int], int]:
    default_body = Body(0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 1.0)

    def _run_st(f: Callable[[], float]) -> float:
        return f()

    def _peek_body(i: int, arr: Sequence[Body]) -> Body:
        return arr[i] if 0 <= i < len(arr) else default_body

    def _poke_body(i: int, b: Body, arr: list[Body]) -> None:
        if 0 <= i < len(arr):
            arr[i] = b

    def _pair_inner(dt: float, j: int, n: int, bi: Body, bodies: list[Body]) -> Body:
        if j >= n:
            return bi
        bj = _peek_body(j, bodies)
        dx = bi.x - bj.x
        dy = bi.y - bj.y
        dz = bi.z - bj.z
        d2 = dx * dx + dy * dy + dz * dz + 0.01
        inv_dist = 1.0 / math.sqrt(d2)
        mag = dt * inv_dist * inv_dist * inv_dist
        bi2 = Body(
            bi.x,
            bi.y,
            bi.z,
            bi.vx - dx * bj.mass * mag,
            bi.vy - dy * bj.mass * mag,
            bi.vz - dz * bj.mass * mag,
            bi.mass,
        )
        bj2 = Body(
            bj.x,
            bj.y,
            bj.z,
            bj.vx + dx * bi.mass * mag,
            bj.vy + dy * bi.mass * mag,
            bj.vz + dz * bi.mass * mag,
            bj.mass,
        )
        _poke_body(j, bj2, bodies)
        return _pair_inner(dt, j + 1, n, bi2, bodies)

    def _pair_outer(dt: float, i: int, n: int, bodies: list[Body]) -> None:
        if i >= n:
            return
        bi = _peek_body(i, bodies)
        bi2 = _pair_inner(dt, i + 1, n, bi, bodies)
        _poke_body(i, bi2, bodies)
        _pair_outer(dt, i + 1, n, bodies)

    def _advance(dt: float, i: int, n: int, bodies: list[Body]) -> None:
        if i >= n:
            return
        b = _peek_body(i, bodies)
        b2 = Body(
            b.x + dt * b.vx,
            b.y + dt * b.vy,
            b.z + dt * b.vz,
            b.vx,
            b.vy,
            b.vz,
            b.mass,
        )
        _poke_body(i, b2, bodies)
        _advance(dt, i + 1, n, bodies)

    def _step_loop(dt: float, s: int, max_s: int, n: int, bodies: list[Body]) -> None:
        if s >= max_s:
            return
        _pair_outer(dt, 0, n, bodies)
        _advance(dt, 0, n, bodies)
        _step_loop(dt, s + 1, max_s, n, bodies)

    def _energy(i: int, n: int, acc: float, bodies: Sequence[Body]) -> float:
        if i >= n:
            return acc
        b = _peek_body(i, bodies)
        ke = 0.5 * b.mass * (b.vx * b.vx + b.vy * b.vy + b.vz * b.vz)
        pos = abs(b.x) + abs(b.y) + abs(b.z)
        return _energy(i + 1, n, (acc + ke) + pos * 0.01, bodies)

    def _step_nbody(dt: float, steps: int, initial: Sequence[Body]) -> float:
        def _body() -> float:
            n = len(initial)
            bodies = list(initial)
            _step_loop(dt, 0, steps, n, bodies)
            return _energy(0, n, 0.0, bodies)

        return _run_st(_body)

    bodies0 = tuple(
        Body(
            math.sin((i + 1) * 0.7) * 2.5,
            math.cos((i + 1) * 1.1) * 2.5,
            math.sin((i + 1) * 1.7) * 1.2,
            math.cos((i + 1) * 0.5) * 0.2,
            math.sin((i + 1) * 0.9) * 0.2,
            math.cos((i + 1) * 1.3) * 0.1,
            0.5 + (i % 5) * 0.25,
        )
        for i in range(24)
    )

    def _run(steps: int) -> int:
        e = _step_nbody(0.01, steps, bodies0)
        return _i32(math.floor(e * 1000.0) % 1000003)

    return _run
