# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce
from typing import NamedTuple

MOD = 1000003


# Tags: 0=Empty, 1=Eps, 2=Lit, 3=Alt, 4=Seq, 5=Star
class _Regex(NamedTuple):
    tag: int
    ch: str = ""
    a: "_Regex | None" = None
    b: "_Regex | None" = None


_EMPTY = _Regex(0)
_EPS = _Regex(1)


def _eq(x: _Regex, y: _Regex) -> bool:
    if x.tag != y.tag:
        return False
    if x.tag <= 1:
        return True
    if x.tag == 2:
        return x.ch == y.ch
    assert x.a is not None and y.a is not None
    if x.tag == 5:
        return _eq(x.a, y.a)
    assert x.b is not None and y.b is not None
    return _eq(x.a, y.a) and _eq(x.b, y.b)


def _nullable(r: _Regex) -> bool:
    t = r.tag
    if t == 0 or t == 2:
        return False
    if t == 1 or t == 5:
        return True
    assert r.a is not None and r.b is not None
    if t == 3:
        return _nullable(r.a) or _nullable(r.b)
    return _nullable(r.a) and _nullable(r.b)


def _mk_alt(a: _Regex, b: _Regex) -> _Regex:
    if a.tag == 0:
        return b
    if b.tag == 0:
        return a
    if _eq(a, b):
        return a
    return _Regex(3, "", a, b)


def _mk_seq(a: _Regex, b: _Regex) -> _Regex:
    if a.tag == 0 or b.tag == 0:
        return _EMPTY
    if a.tag == 1:
        return b
    if b.tag == 1:
        return a
    return _Regex(4, "", a, b)


def _deriv(c: str, r: _Regex) -> _Regex:
    t = r.tag
    if t <= 1:
        return _EMPTY
    if t == 2:
        return _EPS if r.ch == c else _EMPTY
    if t == 3:
        assert r.a is not None and r.b is not None
        return _mk_alt(_deriv(c, r.a), _deriv(c, r.b))
    if t == 4:
        assert r.a is not None and r.b is not None
        da = _mk_seq(_deriv(c, r.a), r.b)
        if _nullable(r.a):
            return _mk_alt(da, _deriv(c, r.b))
        return da
    assert r.a is not None
    return _mk_seq(_deriv(c, r.a), _Regex(5, "", r.a))


def _matches_go(r: _Regex, s: str, i: int, n: int) -> bool:
    if r.tag == 0:
        return False
    if i >= n:
        return _nullable(r)
    return _matches_go(_deriv(s[i], r), s, i + 1, n)


def makeAction(size: int):
    ab = _Regex(5, "", _Regex(3, "", _Regex(2, "a"), _Regex(2, "b")))
    pat = _Regex(
        4,
        "",
        ab,
        _Regex(
            4,
            "",
            _Regex(2, "a"),
            _Regex(4, "", _Regex(2, "b"), _Regex(4, "", _Regex(2, "b"), ab)),
        ),
    )
    bodies = ("aababbaaba", "bbbaabaaab", "abababbbaa", "aaaaaaaaab", "bababababb")
    samples = tuple(
        (bodies[i % 5] + "ab") if i % 2 == 0 else ("ba" + bodies[i % 5])
        for i in range(size)
    )

    def _run(count: int) -> int:
        seq = samples if count == size else samples[:count]
        return reduce(
            lambda acc, s: (acc * 3 + (1 if _matches_go(pat, s, 0, len(s)) else 0)) % MOD,
            seq,
            0,
        )

    return _run
