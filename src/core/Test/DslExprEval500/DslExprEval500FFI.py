# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce
from typing import NamedTuple

MOD = 1000003


class _Expr(NamedTuple):
    tag: int
    num: int = 0
    name: str = ""
    a: "_Expr | None" = None
    b: "_Expr | None" = None
    c: "_Expr | None" = None


class _Env(NamedTuple):
    key: str
    val: int
    left: "_Env | None" = None
    right: "_Env | None" = None


def _env_insert(k: str, v: int, m: _Env | None) -> _Env:
    if m is None:
        return _Env(k, v, None, None)
    if k < m.key:
        return _Env(m.key, m.val, _env_insert(k, v, m.left), m.right)
    if k > m.key:
        return _Env(m.key, m.val, m.left, _env_insert(k, v, m.right))
    return _Env(k, v, m.left, m.right)


def _env_lookup(k: str, m: _Env | None) -> int:
    if m is None:
        return 0
    if k < m.key:
        return _env_lookup(k, m.left)
    if k > m.key:
        return _env_lookup(k, m.right)
    return m.val


def _is_digit(c: str) -> bool:
    return "0" <= c <= "9"


def _is_alpha(c: str) -> bool:
    return "a" <= c <= "z"


def _skip_ws(s: str, i: int, length: int) -> int:
    if i < length and s[i] == " ":
        return _skip_ws(s, i + 1, length)
    return i


def _parse_num(s: str, i: int, length: int, acc: int) -> tuple[int, int]:
    if i < length and _is_digit(s[i]):
        return _parse_num(s, i + 1, length, acc * 10 + (ord(s[i]) - 48))
    return acc, i


def _parse_ident(s: str, start: int, i: int, length: int) -> tuple[str, int]:
    if i < length and (_is_alpha(s[i]) or _is_digit(s[i])):
        return _parse_ident(s, start, i + 1, length)
    return s[start:i], i


def _parse_atom(s: str, i0: int, length: int) -> tuple[_Expr, int]:
    i = _skip_ws(s, i0, length)
    if i < length:
        c = s[i]
        if c == "(":
            e, i1 = _parse_expr(s, i + 1, length)
            i2 = _skip_ws(s, i1, length)
            return e, i2 + 1
        if _is_digit(c):
            n, i1 = _parse_num(s, i, length, 0)
            return _Expr(0, n), i1
        if _is_alpha(c):
            name, i1 = _parse_ident(s, i, i, length)
            return _Expr(1, 0, name), i1
    return _Expr(0, 0), i


def _parse_mul_go(s: str, acc: _Expr, i: int, length: int) -> tuple[_Expr, int]:
    j = _skip_ws(s, i, length)
    if j < length and s[j] == "*":
        rhs, k = _parse_atom(s, j + 1, length)
        return _parse_mul_go(s, _Expr(4, 0, "", acc, rhs), k, length)
    return acc, j


def _parse_mul(s: str, i0: int, length: int) -> tuple[_Expr, int]:
    lhs, i1 = _parse_atom(s, i0, length)
    return _parse_mul_go(s, lhs, i1, length)


def _parse_add_go(s: str, acc: _Expr, i: int, length: int) -> tuple[_Expr, int]:
    j = _skip_ws(s, i, length)
    if j < length:
        if s[j] == "+":
            rhs, k = _parse_mul(s, j + 1, length)
            return _parse_add_go(s, _Expr(2, 0, "", acc, rhs), k, length)
        if s[j] == "-":
            rhs, k = _parse_mul(s, j + 1, length)
            return _parse_add_go(s, _Expr(3, 0, "", acc, rhs), k, length)
    return acc, j


def _parse_add(s: str, i0: int, length: int) -> tuple[_Expr, int]:
    lhs, i1 = _parse_mul(s, i0, length)
    return _parse_add_go(s, lhs, i1, length)


def _parse_expr(s: str, i0: int, length: int) -> tuple[_Expr, int]:
    i = _skip_ws(s, i0, length)
    if i + 4 <= length and s[i : i + 4] == "let ":
        start = _skip_ws(s, i + 4, length)
        name, i1 = _parse_ident(s, start, start, length)
        i_eq = _skip_ws(s, i1, length)
        rhs, i2 = _parse_expr(s, i_eq + 1, length)
        i_in = _skip_ws(s, i2, length)
        body, i3 = _parse_expr(s, i_in + 3, length)
        return _Expr(5, 0, name, rhs, body), i3
    if i + 3 <= length and s[i : i + 3] == "if ":
        cond, i1 = _parse_expr(s, i + 3, length)
        i_q = _skip_ws(s, i1, length)
        t_br, i2 = _parse_expr(s, i_q + 1, length)
        i_c = _skip_ws(s, i2, length)
        f_br, i3 = _parse_expr(s, i_c + 1, length)
        return _Expr(6, 0, "", cond, t_br, f_br), i3
    return _parse_add(s, i, length)


def _eval_expr(env: _Env | None, e: _Expr) -> int:
    tag = e.tag
    if tag == 0:
        return e.num
    if tag == 1:
        return _env_lookup(e.name, env)
    if tag == 2:
        assert e.a is not None and e.b is not None
        return (_eval_expr(env, e.a) + _eval_expr(env, e.b)) % MOD
    if tag == 3:
        assert e.a is not None and e.b is not None
        return (_eval_expr(env, e.a) - _eval_expr(env, e.b)) % MOD
    if tag == 4:
        assert e.a is not None and e.b is not None
        return (_eval_expr(env, e.a) * _eval_expr(env, e.b)) % MOD
    if tag == 5:
        assert e.a is not None and e.b is not None
        v = _eval_expr(env, e.a)
        return _eval_expr(_env_insert(e.name, v, env), e.b)
    assert e.a is not None and e.b is not None and e.c is not None
    return _eval_expr(env, e.b) if _eval_expr(env, e.a) > 0 else _eval_expr(env, e.c)


def makeAction(size: int):
    progs = tuple(
        f"let x = {((i * 7 + 3) % 41) + 1} * {((i * 11 + 5) % 29) + 1} + {((i * 13 + 2) % 19) + 1}"
        f" in let y = x - {((i * 11 + 5) % 29) + 1} * 3"
        f" in if y ? (x + y) * {((i * 13 + 2) % 19) + 1} : x * 2 + {((i * 7 + 3) % 41) + 1}"
        for i in range(size)
    )

    def _run(count: int) -> int:
        seq = progs if count == size else progs[:count]
        return reduce(
            lambda acc, src: (acc * 31 + _eval_expr(None, _parse_expr(src, 0, len(src))[0])) % MOD,
            seq,
            0,
        )

    return _run
