# FP-style native Python implementation (immutable nested records & field codecs); preparation is outside the timed action.

from functools import reduce
from typing import Callable, NamedTuple


class Flags(NamedTuple):
    active: bool
    priority: int
    has_bonus: bool
    bonus: int


class Metrics(NamedTuple):
    score: int
    delta: int
    cap: int


class Payload(NamedTuple):
    id: int
    flags: Flags
    metrics: Metrics
    tag: int


def _hash_int(x: int) -> int:
    return (x * 31 + 17) % 1000003


def _hash_bool(b: bool) -> int:
    return 1231 if b else 1237


def _hash_maybe(has: bool, v: int) -> int:
    return (_hash_int(v) * 3 + 11) % 1000003 if has else 7


def _combine(h_tail: int, key_len: int, field_hash: int) -> int:
    h_head = (key_len * 131 + field_hash) % 1000003
    return (h_tail * 37 + h_head) % 1000003


def _hash_flags(f: Flags) -> int:
    h = 17
    h = _combine(h, len("priority"), _hash_int(f.priority))
    h = _combine(h, len("bonus"), _hash_maybe(f.has_bonus, f.bonus))
    h = _combine(h, len("active"), _hash_bool(f.active))
    return h


def _hash_metrics(m: Metrics) -> int:
    h = 17
    h = _combine(h, len("score"), _hash_int(m.score))
    h = _combine(h, len("delta"), _hash_int(m.delta))
    h = _combine(h, len("cap"), _hash_int(m.cap))
    return h


def _hash_payload(p: Payload) -> int:
    h = 17
    h = _combine(h, len("tag"), _hash_int(p.tag))
    h = _combine(h, len("metrics"), _hash_metrics(p.metrics))
    h = _combine(h, len("id"), _hash_int(p.id))
    h = _combine(h, len("flags"), _hash_flags(p.flags))
    return h


def _step_int(d: int, x: int) -> int:
    return (x + d + 3) % 1000003


def _step_bool(d: int, b: bool) -> bool:
    return (not b) if d % 2 == 1 else b


def _step_maybe(d: int, has: bool, v: int) -> tuple[bool, int]:
    if not has:
        return (True, d % 97)
    if (v + d) % 7 == 0:
        return (False, 0)
    return (True, (v + d + 5) % 251)


def _step_payload(d: int, cur: Payload) -> Payload:
    has_b, b_val = _step_maybe(d, cur.flags.has_bonus, cur.flags.bonus)
    return Payload(
        id=_step_int(d, cur.id),
        flags=Flags(
            active=_step_bool(d, cur.flags.active),
            priority=_step_int(d, cur.flags.priority),
            has_bonus=has_b,
            bonus=b_val,
        ),
        metrics=Metrics(
            score=_step_int(d, cur.metrics.score),
            delta=_step_int(d, cur.metrics.delta),
            cap=_step_int(d, cur.metrics.cap),
        ),
        tag=_step_int(d, cur.tag),
    )


def makeAction(_size: int) -> Callable[[int], int]:
    p0 = Payload(
        id=11,
        flags=Flags(active=True, priority=5, has_bonus=True, bonus=19),
        metrics=Metrics(score=42, delta=9, cap=500),
        tag=3,
    )

    def _step(state: tuple[Payload, int], i: int) -> tuple[Payload, int]:
        cur, acc = state
        d = (i * 5 + 1) % 53
        nxt = _step_payload(d, cur)
        same = 1 if cur == nxt else 0
        h = _hash_payload(nxt)
        return (nxt, (acc + h + same) % 1000003)

    def _run(n: int) -> int:
        _, acc = reduce(_step, range(n), (p0, 0))
        return acc

    return _run
