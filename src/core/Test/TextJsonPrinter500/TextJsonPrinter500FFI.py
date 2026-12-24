# FP-style native Python implementation; preparation is outside the timed action.

from dataclasses import dataclass
from functools import reduce
from typing import Any


@dataclass(frozen=True, slots=True)
class _JVal:
    tag: int
    b: bool = False
    n: int = 0
    s: str = ""
    xs: tuple[Any, ...] = ()
    kvs: tuple[tuple[str, Any], ...] = ()


def _escape_char(c: str) -> str:
    if c == '"':
        return '\\"'
    if c == "\\":
        return "\\\\"
    if c == "\n":
        return "\\n"
    return c


def _escape_str(s: str) -> str:
    return '"' + "".join(map(_escape_char, s)) + '"'


def _print_json(j: _JVal) -> str:
    tag = j.tag
    if tag == 0:
        return "null"
    if tag == 1:
        return "true" if j.b else "false"
    if tag == 2:
        return str(j.n)
    if tag == 3:
        return _escape_str(j.s)
    if tag == 4:
        return "[" + ",".join(map(_print_json, j.xs)) + "]"
    return "{" + ",".join(f"{_escape_str(k)}:{_print_json(v)}" for k, v in j.kvs) + "}"


def _mk_item(i: int) -> _JVal:
    name = f'item_{i}\\"ok' if i % 7 == 0 else f"item_{i}"
    third = _JVal(0) if i % 4 == 0 else _JVal(3, s="std")
    return _JVal(
        5,
        kvs=(
            ("id", _JVal(2, n=i)),
            ("name", _JVal(3, s=name)),
            ("active", _JVal(1, b=(i % 2 == 0))),
            (
                "tags",
                _JVal(
                    4,
                    xs=(
                        _JVal(2, n=i % 5),
                        _JVal(2, n=(i * 3) % 11),
                        third,
                    ),
                ),
            ),
        ),
    )


def _hash_str(s: str) -> int:
    return reduce(lambda acc, ch: (acc * 31 + ord(ch)) % 1000003, s, 0)


def makeAction(size: int):
    items = tuple(_mk_item(i) for i in range(size))
    doc = _JVal(4, xs=items)

    def _run(count: int) -> int:
        d = doc if count == len(items) else _JVal(4, xs=items[:count])
        out = _print_json(d)
        return (len(out) * 17 + _hash_str(out)) % 1000003

    return _run
