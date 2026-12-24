# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce
from typing import Callable, NamedTuple


class Expr(NamedTuple):
    tag: int
    v: int
    l: "Expr | None"
    r: "Expr | None"


class ParseResult(NamedTuple):
    ok: bool
    i: int
    v: Expr | int | None


def _eval_expr(e: Expr) -> int:
    if e.tag == 0:
        return e.v
    assert e.l is not None and e.r is not None
    if e.tag == 1:
        return _eval_expr(e.l) + _eval_expr(e.r)
    if e.tag == 2:
        return _eval_expr(e.l) - _eval_expr(e.r)
    return _eval_expr(e.l) * _eval_expr(e.r)


def _parse_nat(s: str, i: int) -> ParseResult:
    j = i
    v = 0
    n = len(s)
    while j < n:
        c = ord(s[j]) - 48
        if c < 0 or c > 9:
            break
        v = v * 10 + c
        j += 1
    return ParseResult(True, j, v) if j > i else ParseResult(False, i, None)


def _parse_atom(s: str, i: int) -> ParseResult:
    if i < len(s) and s[i] == "(":
        r = _parse_expr(s, i + 1)
        if r.ok and r.i < len(s) and s[r.i] == ")":
            return ParseResult(True, r.i + 1, r.v)
        return ParseResult(False, i, None)
    n = _parse_nat(s, i)
    if n.ok and isinstance(n.v, int):
        return ParseResult(True, n.i, Expr(0, n.v, None, None))
    return ParseResult(False, i, None)


def _parse_term(s: str, i: int) -> ParseResult:
    r = _parse_atom(s, i)
    if not r.ok:
        return r
    while r.i < len(s) and s[r.i] == "*":
        rhs = _parse_atom(s, r.i + 1)
        if not rhs.ok:
            break
        assert isinstance(r.v, Expr) and isinstance(rhs.v, Expr)
        r = ParseResult(True, rhs.i, Expr(3, 0, r.v, rhs.v))
    return r


def _parse_expr(s: str, i: int) -> ParseResult:
    r = _parse_term(s, i)
    if not r.ok:
        return r
    while r.i < len(s):
        ch = s[r.i]
        if ch != "+" and ch != "-":
            break
        rhs = _parse_term(s, r.i + 1)
        if not rhs.ok:
            break
        assert isinstance(r.v, Expr) and isinstance(rhs.v, Expr)
        r = ParseResult(True, rhs.i, Expr(1 if ch == "+" else 2, 0, r.v, rhs.v))
    return r


def _mk_expr_str(i: int) -> str:
    a = (i * 7 + 3) % 40 + 1
    b = (i * 11 + 5) % 30 + 1
    c = (i * 13 + 2) % 15 + 1
    d = (i * 5 + 1) % 12 + 1
    return f"({a}+{b})*{c}-({d}*{c + 1}+{a})+({b}+{d})*3"


def makeAction(size: int) -> Callable[[int], int]:
    exprs = tuple(_mk_expr_str(i) for i in range(max(0, size)))

    def _step(acc: int, s: str) -> int:
        r = _parse_expr(s, 0)
        if r.ok and isinstance(r.v, Expr):
            return (acc + _eval_expr(r.v)) % 1000003
        return acc - 1

    def _run(count: int) -> int:
        xs = exprs if count == len(exprs) else exprs[: max(0, count)]
        return reduce(_step, xs, 0)

    return _run
