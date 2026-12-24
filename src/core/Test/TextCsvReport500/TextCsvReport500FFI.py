# FP-style native Python implementation (persistent AVL ordered map); preparation is outside the timed action.

from dataclasses import dataclass
from functools import reduce
from typing import Any


@dataclass(frozen=True, slots=True)
class _Stat:
    count: int
    total_cents: int
    max_cents: int


@dataclass(frozen=True, slots=True)
class _Node:
    k: str
    v: _Stat
    l: Any
    r: Any
    h: int


def _ht(t: _Node | None) -> int:
    return 0 if t is None else t.h


def _mk(k: str, v: _Stat, l: _Node | None, r: _Node | None) -> _Node:
    hl = _ht(l)
    hr = _ht(r)
    return _Node(k, v, l, r, 1 + (hl if hl > hr else hr))


def _rot_r(n: _Node) -> _Node:
    l = n.l
    assert l is not None
    return _mk(l.k, l.v, l.l, _mk(n.k, n.v, l.r, n.r))


def _rot_l(n: _Node) -> _Node:
    r = n.r
    assert r is not None
    return _mk(r.k, r.v, _mk(n.k, n.v, n.l, r.l), r.r)


def _bal(k: str, v: _Stat, l: _Node | None, r: _Node | None) -> _Node:
    d = _ht(l) - _ht(r)
    if d > 1:
        assert l is not None
        if _ht(l.l) >= _ht(l.r):
            return _rot_r(_mk(k, v, l, r))
        return _rot_r(_mk(k, v, _rot_l(l), r))
    if d < -1:
        assert r is not None
        if _ht(r.r) >= _ht(r.l):
            return _rot_l(_mk(k, v, l, r))
        return _rot_l(_mk(k, v, l, _rot_r(r)))
    return _mk(k, v, l, r)


def _ins(t: _Node | None, k: str, v: _Stat) -> _Node:
    if t is None:
        return _mk(k, v, None, None)
    if k < t.k:
        return _bal(t.k, t.v, _ins(t.l, k, v), t.r)
    if k > t.k:
        return _bal(t.k, t.v, t.l, _ins(t.r, k, v))
    return _mk(k, v, t.l, t.r)


def _lookup(t: _Node | None, k: str) -> _Stat | None:
    cur = t
    while cur is not None:
        if k < cur.k:
            cur = cur.l
        elif k > cur.k:
            cur = cur.r
        else:
            return cur.v
    return None


def _fold_in_order(t: _Node | None, acc: int) -> int:
    if t is None:
        return acc
    a1 = _fold_in_order(t.l, acc)
    st = t.v
    a2 = (a1 * 31 + st.count * 7 + st.total_cents + st.max_cents) % 1000003
    return _fold_in_order(t.r, a2)


def _parse_csv_fields(line: str) -> tuple[str, ...]:
    acc: list[str] = []
    cur: list[str] = []
    in_q = False
    n = len(line)
    i = 0
    while i < n:
        c = line[i]
        if c == '"':
            if in_q and i + 1 < n and line[i + 1] == '"':
                cur.append('"')
                i += 2
            else:
                in_q = not in_q
                i += 1
        elif c == "," and not in_q:
            acc.append("".join(cur))
            cur = []
            i += 1
        else:
            cur.append(c)
            i += 1
    acc.append("".join(cur))
    return tuple(acc)


def _parse_int_simple(s: str) -> int:
    acc = 0
    for ch in s:
        d = ord(ch) - 48
        if 0 <= d <= 9:
            acc = acc * 10 + d
        else:
            break
    return acc


def _aggregate_row(m: _Node | None, line: str) -> _Node | None:
    cols = _parse_csv_fields(line)
    cat = cols[1] if len(cols) > 1 else ""
    if cat == "":
        return m
    qty = _parse_int_simple(cols[2] if len(cols) > 2 else "0")
    price = _parse_int_simple(cols[3] if len(cols) > 3 else "0")
    amt = qty * price
    st = _lookup(m, cat)
    if st is None:
        return _ins(m, cat, _Stat(1, amt, amt))
    return _ins(
        m,
        cat,
        _Stat(
            st.count + 1,
            st.total_cents + amt,
            amt if amt > st.max_cents else st.max_cents,
        ),
    )


def makeAction(size: int):
    cats = ("books", "food", "tech", "home", "music", "games", "tools", "sport")
    lines = tuple(
        f"{i},{cats[i % 8]},{1 + ((i * 3) % 9)},{100 + ((i * 47 + 19) % 900)},"
        + (f'"item, {i}"' if i % 5 == 0 else f"item_{i}")
        for i in range(size)
    )
    csv_text = "\n".join(lines)

    def _run(_count: int) -> int:
        agg = reduce(_aggregate_row, csv_text.split("\n"), None)
        return _fold_in_order(agg, 0)

    return _run
