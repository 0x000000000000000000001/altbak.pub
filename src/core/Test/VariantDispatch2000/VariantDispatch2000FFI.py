# FP-style native Python implementation (open variant handler dispatch & immutable state); preparation is outside the timed action.

from dataclasses import dataclass
from functools import reduce


@dataclass(frozen=True, slots=True)
class _State:
    total: int
    energy: int
    count: int


@dataclass(frozen=True, slots=True)
class _Event:
    tag: str
    a: int = 0
    b: int = 0
    present: bool = False


def _mk_add(amount: int, weight: int) -> _Event:
    return _Event("add", amount, weight)


def _mk_mul(factor: int, offset: int) -> _Event:
    return _Event("mul", factor, offset)


def _mk_clamp(lo: int, hi: int) -> _Event:
    return _Event("clamp", lo, hi)


def _mk_shift(k: int) -> _Event:
    return _Event("shift", k)


def _mk_pair(a: int, b: int) -> _Event:
    return _Event("pair", a, b)


def _mk_maybe_boost(present: bool, v: int) -> _Event:
    return _Event("maybeBoost", v, 0, present)


def _match(handlers: dict, ev: _Event):
    return handlers[ev.tag](ev)


def _apply_clamp(st: _State, e: _Event) -> _State:
    t = st.total
    if t < e.a:
        t = e.a
    elif t > e.b:
        t = e.b
    return _State(t, st.energy, st.count + 1)


def _apply_event(st: _State, ev: _Event) -> _State:
    handlers = {
        "add": lambda e: _State(
            (st.total + e.a * e.b) % 1000003,
            st.energy,
            st.count + 1,
        ),
        "mul": lambda e: _State(
            (st.total * e.a + e.b) % 1000003,
            (st.energy + e.b) % 1009,
            st.count,
        ),
        "clamp": lambda e: _apply_clamp(st, e),
        "shift": lambda e: _State(
            (st.total + e.a * 7 + st.energy) % 1000003,
            (st.energy + e.a) % 1009,
            st.count,
        ),
        "pair": lambda e: _State(
            (st.total + e.a * 3 + e.b * 5) % 1000003,
            (st.energy + e.a + e.b) % 1009,
            st.count + 1,
        ),
        "maybeBoost": lambda e: _State(
            (st.total + e.a * 11) % 1000003,
            (st.energy + e.a) % 1009,
            st.count,
        )
        if e.present
        else _State(st.total, st.energy, st.count + 1),
    }
    return _match(handlers, ev)


_SCORE_HANDLERS = {
    "add": lambda e: (e.a + e.b * 3) % 997,
    "mul": lambda e: (e.a * 13 + e.b) % 997,
    "clamp": lambda e: (e.b - e.a + 7) % 997,
    "shift": lambda e: (e.a * 19 + 5) % 997,
    "pair": lambda e: (e.a * 7 + e.b * 11) % 997,
    "maybeBoost": lambda e: (e.a * 23 + 1) % 997 if e.present else 13,
}


def _score_event(ev: _Event) -> int:
    return _match(_SCORE_HANDLERS, ev)


def _mk_step_event(i: int, seed: int) -> _Event:
    m = i % 6
    if m == 0:
        return _mk_add(((i * 7 + seed) % 97) + 1, (i % 5) + 1)
    if m == 1:
        return _mk_mul((i % 7) + 2, (i * 3 + 11) % 89)
    if m == 2:
        return _mk_clamp(100, 500000)
    if m == 3:
        return _mk_shift((i * 11 + 3) % 43)
    if m == 4:
        return _mk_pair((i * 5 + 2) % 61, (seed + i) % 59)
    if i % 12 == 5:
        return _mk_maybe_boost(False, 0)
    return _mk_maybe_boost(True, (i * 3 + 7) % 37)


def makeAction(_size: int):
    tbl = (
        _mk_add(17, 3),
        _mk_mul(3, 19),
        _mk_shift(11),
        _mk_pair(23, 29),
        _mk_maybe_boost(True, 13),
        _mk_clamp(50, 400000),
        _mk_maybe_boost(False, 0),
        _mk_add(31, 2),
    )
    st0 = _State(42, 7, 0)

    def _run(n: int) -> int:
        def step(pair: tuple[_State, int], i: int) -> tuple[_State, int]:
            st, acc = pair
            ev1 = _mk_step_event(i, st.total)
            ev2 = tbl[i & 7]
            st2 = _apply_event(_apply_event(st, ev1), ev2)
            acc2 = (acc + _score_event(ev1) + _score_event(ev2) * 3) % 1000003
            return (st2, acc2)

        st_end, acc_end = reduce(step, range(n), (st0, 0))
        return (acc_end + st_end.total + st_end.energy * 3 + st_end.count * 7) % 1000003

    return _run
