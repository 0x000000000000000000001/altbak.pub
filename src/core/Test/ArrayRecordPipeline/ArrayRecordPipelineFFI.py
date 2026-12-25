# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce
import math
from typing import Callable, NamedTuple

_STEP_WEIGHTS = (0.125, 0.25, 0.375, 0.5, 0.625, 0.75, 0.875, 1.0)
_TAG_OFFSETS = (3, 7, 11, 13, 17, 19, 23, 29)
_INDICES = tuple(range(24))


class _Cell(NamedTuple):
    active: bool
    energy: float
    tag: int


class _Particle(NamedTuple):
    w: float
    x: float
    y: float
    z: float


def _i32(x: int) -> int:
    return ((x + 0x80000000) & 0xFFFFFFFF) - 0x80000000


def _wrap16(v: float) -> float:
    while v >= 16.0:
        v -= 32.0
    while v < -16.0:
        v += 32.0
    return v


def _init_cells(seed: int) -> tuple[_Cell, ...]:
    return tuple(
        _Cell(
            active=((i + seed) & 1) == 0,
            energy=_wrap16(
                _STEP_WEIGHTS[(i * 5 + seed) & 7]
                + (1.0 if ((i + seed) & 2) == 0 else -0.5)
            ),
            tag=(i * 13 + seed * 7) & 255,
        )
        for i in _INDICES
    )


def _init_particles(seed: int) -> tuple[_Particle, ...]:
    def _mk(i: int) -> _Particle:
        w0 = _STEP_WEIGHTS[(i + seed) & 7]
        w1 = _STEP_WEIGHTS[(i * 3 + seed) & 7]
        return _Particle(
            w=_wrap16(w0 + 0.5),
            x=_wrap16(w1 - 0.75),
            y=_wrap16(w0 - w1),
            z=_wrap16(w0 + w1 - 0.25),
        )

    return tuple(_mk(i) for i in _INDICES)


def _step_cells(rnd: int, cells: tuple[_Cell, ...]) -> tuple[_Cell, ...]:
    def _upd(i: int) -> _Cell:
        c = cells[i]
        prev_c = cells[(i + 23) % 24]
        next_c = cells[(i + 1) % 24]
        w = _STEP_WEIGHTS[(i + rnd) & 7]
        off = _TAG_OFFSETS[(i * 3 + rnd) & 7]
        delta = (
            w + prev_c.energy - next_c.energy
            if c.active
            else next_c.energy - prev_c.energy - w
        )
        e_next = _wrap16(c.energy + delta)
        t_next = (c.tag ^ (prev_c.tag + next_c.tag + off)) & 1023
        act_next = (t_next & 1) == 0 or (c.active != next_c.active)
        return _Cell(act_next, e_next, t_next)

    return tuple(_upd(i) for i in _INDICES)


def _step_particles(
    rnd: int, cells: tuple[_Cell, ...], parts: tuple[_Particle, ...]
) -> tuple[_Particle, ...]:
    def _upd(i: int) -> _Particle:
        p = parts[i]
        c = cells[i]
        nbr = parts[(i + 5) % 24]
        bias = 0.25 if c.active else -0.125
        s = _STEP_WEIGHTS[(c.tag + rnd) & 7]
        return _Particle(
            w=_wrap16(p.w + c.energy - nbr.z + bias),
            x=_wrap16(p.x + nbr.w - p.y + s),
            y=_wrap16(p.y + nbr.x - p.z - bias),
            z=_wrap16(p.z + nbr.y - p.w + c.energy),
        )

    return tuple(_upd(i) for i in _INDICES)


def _run_round(
    state: tuple[tuple[_Cell, ...], tuple[_Particle, ...]], rnd: int
) -> tuple[tuple[_Cell, ...], tuple[_Particle, ...]]:
    cells, parts = state
    c1 = _step_cells(rnd, cells)
    pivot = (rnd * 7) % 24
    pc = c1[pivot]
    c2 = (
        c1[:pivot]
        + (_Cell(not pc.active, _wrap16(pc.energy + 0.375), _i32(pc.tag ^ _i32(rnd * 17))),)
        + c1[pivot + 1 :]
    )
    p1 = _step_particles(rnd, c2, parts)
    pp = p1[pivot]
    p2 = (
        p1[:pivot]
        + (
            _Particle(
                _wrap16(pp.w + 0.5),
                _wrap16(pp.x - 0.25),
                _wrap16(pp.y + 0.125),
                _wrap16(pp.z - 0.375),
            ),
        )
        + p1[pivot + 1 :]
    )
    return (c2, p2)


def _checksum(cells: tuple[_Cell, ...], parts: tuple[_Particle, ...]) -> int:
    def _fold_cell(acc: int, c: _Cell) -> int:
        e8 = math.floor(c.energy * 8.0)
        b = 1 if c.active else 0
        lhs = _i32(_i32(_i32(_i32(acc * 31) + _i32(c.tag * 17)) + _i32(e8 * 7)) + b)
        rhs = _i32(_i32(c.tag * 131) + e8)
        return _i32(lhs ^ rhs)

    def _fold_part(acc: int, p: _Particle) -> int:
        q = _i32(
            _i32(
                _i32(
                    _i32(math.floor(p.w * 8.0) * 3)
                    + _i32(math.floor(p.x * 8.0) * 5)
                )
                + _i32(math.floor(p.y * 8.0) * 7)
            )
            + _i32(math.floor(p.z * 8.0) * 11)
        )
        lhs = _i32(_i32(acc * 37) + q)
        rhs = _i32(_i32(q * 19) + 1)
        return _i32(lhs ^ rhs)

    c_hash = reduce(_fold_cell, cells, 0)
    return reduce(_fold_part, parts, c_hash)


def makeAction(seed: int) -> Callable[[int], int]:
    seed_val = _i32(seed)

    def _run(rounds: int) -> int:
        cells0 = _init_cells(seed_val)
        parts0 = _init_particles(seed_val)
        cells, parts = reduce(_run_round, range(rounds), (cells0, parts0))
        return _checksum(cells, parts)

    return _run
