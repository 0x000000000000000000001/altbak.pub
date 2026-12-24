# Imperative native Python implementation; preparation is outside the timed action.

import math
from typing import Callable


def _i32(x: int) -> int:
    return ((x + 0x80000000) & 0xFFFFFFFF) - 0x80000000


def makeAction(_size: int) -> Callable[[int], int]:
    init_x = [math.sin((i + 1) * 0.7) * 2.5 for i in range(24)]
    init_y = [math.cos((i + 1) * 1.1) * 2.5 for i in range(24)]
    init_z = [math.sin((i + 1) * 1.7) * 1.2 for i in range(24)]
    init_vx = [math.cos((i + 1) * 0.5) * 0.2 for i in range(24)]
    init_vy = [math.sin((i + 1) * 0.9) * 0.2 for i in range(24)]
    init_vz = [math.cos((i + 1) * 1.3) * 0.1 for i in range(24)]
    mass = [0.5 + (i % 5) * 0.25 for i in range(24)]

    def _run(steps: int) -> int:
        bx = init_x.copy()
        by = init_y.copy()
        bz = init_z.copy()
        vx = init_vx.copy()
        vy = init_vy.copy()
        vz = init_vz.copy()
        dt = 0.01

        for _ in range(steps):
            for i in range(24):
                bix = bx[i]
                biy = by[i]
                biz = bz[i]
                bvx = vx[i]
                bvy = vy[i]
                bvz = vz[i]
                bm = mass[i]
                for j in range(i + 1, 24):
                    dx = bix - bx[j]
                    dy = biy - by[j]
                    dz = biz - bz[j]
                    d2 = dx * dx + dy * dy + dz * dz + 0.01
                    inv = 1.0 / math.sqrt(d2)
                    mag = dt * inv * inv * inv
                    mj = mass[j]
                    bvx -= dx * mj * mag
                    bvy -= dy * mj * mag
                    bvz -= dz * mj * mag
                    vx[j] += dx * bm * mag
                    vy[j] += dy * bm * mag
                    vz[j] += dz * bm * mag
                vx[i] = bvx
                vy[i] = bvy
                vz[i] = bvz
            for i in range(24):
                bx[i] += dt * vx[i]
                by[i] += dt * vy[i]
                bz[i] += dt * vz[i]

        e = 0.0
        for i in range(24):
            ke = 0.5 * mass[i] * (vx[i] * vx[i] + vy[i] * vy[i] + vz[i] * vz[i])
            pos = abs(bx[i]) + abs(by[i]) + abs(bz[i])
            e = (e + ke) + pos * 0.01
        return _i32(math.floor(e * 1000.0) % 1000003)

    return _run
