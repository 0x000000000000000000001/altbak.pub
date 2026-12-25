# Imperative native Python implementation; preparation is outside the timed action.

import math
from typing import Callable

_STEP_WEIGHTS = (0.125, 0.25, 0.375, 0.5, 0.625, 0.75, 0.875, 1.0)
_TAG_OFFSETS = (3, 7, 11, 13, 17, 19, 23, 29)


def makeAction(seed: int) -> Callable[[int], int]:
    seed_val = ((seed + 0x80000000) & 0xFFFFFFFF) - 0x80000000
    sw = _STEP_WEIGHTS
    to = _TAG_OFFSETS
    flr = math.floor

    def _run(rounds: int) -> int:
        c_act = [False] * 24
        c_eng = [0.0] * 24
        c_tag = [0] * 24
        p_w = [0.0] * 24
        p_x = [0.0] * 24
        p_y = [0.0] * 24
        p_z = [0.0] * 24

        for i in range(24):
            c_act[i] = ((i + seed_val) & 1) == 0
            e = sw[(i * 5 + seed_val) & 7] + (1.0 if ((i + seed_val) & 2) == 0 else -0.5)
            while e >= 16.0:
                e -= 32.0
            while e < -16.0:
                e += 32.0
            c_eng[i] = e
            c_tag[i] = (i * 13 + seed_val * 7) & 255

            w0 = sw[(i + seed_val) & 7]
            w1 = sw[(i * 3 + seed_val) & 7]
            v = w0 + 0.5
            if v >= 16.0:
                v -= 32.0
            p_w[i] = v
            v = w1 - 0.75
            if v < -16.0:
                v += 32.0
            p_x[i] = v
            p_y[i] = w0 - w1
            p_z[i] = w0 + w1 - 0.25

        n_act = [False] * 24
        n_eng = [0.0] * 24
        n_tag = [0] * 24
        np_w = [0.0] * 24
        np_x = [0.0] * 24
        np_y = [0.0] * 24
        np_z = [0.0] * 24

        for rnd in range(rounds):
            for i in range(24):
                pi = i - 1 if i > 0 else 23
                ni = i + 1 if i < 23 else 0
                w = sw[(i + rnd) & 7]
                off = to[(i * 3 + rnd) & 7]
                act_i = c_act[i]
                if act_i:
                    e = c_eng[i] + w + c_eng[pi] - c_eng[ni]
                else:
                    e = c_eng[i] + c_eng[ni] - c_eng[pi] - w
                while e >= 16.0:
                    e -= 32.0
                while e < -16.0:
                    e += 32.0
                t = (c_tag[i] ^ (c_tag[pi] + c_tag[ni] + off)) & 1023
                n_eng[i] = e
                n_tag[i] = t
                n_act[i] = (t & 1) == 0 or (act_i != c_act[ni])

            c_act, n_act = n_act, c_act
            c_eng, n_eng = n_eng, c_eng
            c_tag, n_tag = n_tag, c_tag

            pivot = (rnd * 7) % 24
            c_act[pivot] = not c_act[pivot]
            pe = c_eng[pivot] + 0.375
            while pe >= 16.0:
                pe -= 32.0
            while pe < -16.0:
                pe += 32.0
            c_eng[pivot] = pe
            c_tag[pivot] = (((c_tag[pivot] ^ (rnd * 17)) + 0x80000000) & 0xFFFFFFFF) - 0x80000000

            for i in range(24):
                nb = i + 5
                if nb >= 24:
                    nb -= 24
                ce = c_eng[i]
                bias = 0.25 if c_act[i] else -0.125
                s = sw[(c_tag[i] + rnd) & 7]
                vw = p_w[i] + ce - p_z[nb] + bias
                while vw >= 16.0:
                    vw -= 32.0
                while vw < -16.0:
                    vw += 32.0
                vx = p_x[i] + p_w[nb] - p_y[i] + s
                while vx >= 16.0:
                    vx -= 32.0
                while vx < -16.0:
                    vx += 32.0
                vy = p_y[i] + p_x[nb] - p_z[i] - bias
                while vy >= 16.0:
                    vy -= 32.0
                while vy < -16.0:
                    vy += 32.0
                vz = p_z[i] + p_y[nb] - p_w[i] + ce
                while vz >= 16.0:
                    vz -= 32.0
                while vz < -16.0:
                    vz += 32.0
                np_w[i] = vw
                np_x[i] = vx
                np_y[i] = vy
                np_z[i] = vz

            p_w, np_w = np_w, p_w
            p_x, np_x = np_x, p_x
            p_y, np_y = np_y, p_y
            p_z, np_z = np_z, p_z

            vw = p_w[pivot] + 0.5
            while vw >= 16.0:
                vw -= 32.0
            p_w[pivot] = vw
            vx = p_x[pivot] - 0.25
            while vx < -16.0:
                vx += 32.0
            p_x[pivot] = vx
            vy = p_y[pivot] + 0.125
            while vy >= 16.0:
                vy -= 32.0
            p_y[pivot] = vy
            vz = p_z[pivot] - 0.375
            while vz < -16.0:
                vz += 32.0
            p_z[pivot] = vz

        acc = 0
        for i in range(24):
            e8 = flr(c_eng[i] * 8.0)
            b = 1 if c_act[i] else 0
            tag = c_tag[i]
            lhs = ((acc * 31 + tag * 17 + e8 * 7 + b + 0x80000000) & 0xFFFFFFFF) - 0x80000000
            rhs = ((tag * 131 + e8 + 0x80000000) & 0xFFFFFFFF) - 0x80000000
            acc = (((lhs ^ rhs) + 0x80000000) & 0xFFFFFFFF) - 0x80000000

        for i in range(24):
            q = (
                (
                    flr(p_w[i] * 8.0) * 3
                    + flr(p_x[i] * 8.0) * 5
                    + flr(p_y[i] * 8.0) * 7
                    + flr(p_z[i] * 8.0) * 11
                    + 0x80000000
                )
                & 0xFFFFFFFF
            ) - 0x80000000
            lhs = ((acc * 37 + q + 0x80000000) & 0xFFFFFFFF) - 0x80000000
            rhs = ((q * 19 + 1 + 0x80000000) & 0xFFFFFFFF) - 0x80000000
            acc = (((lhs ^ rhs) + 0x80000000) & 0xFFFFFFFF) - 0x80000000

        return acc

    return _run
