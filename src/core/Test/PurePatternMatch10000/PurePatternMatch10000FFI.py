# FP-style native Python implementation (immutable ADT + structural pattern matching); preparation is outside the timed action.

from functools import reduce
from typing import Callable, NamedTuple


class Lit(NamedTuple):
    a: int


class Neg(NamedTuple):
    a: int


class Add(NamedTuple):
    a: int
    b: int


class Sub(NamedTuple):
    a: int
    b: int


class Mul(NamedTuple):
    a: int
    b: int


class Select(NamedTuple):
    a: int
    b: int
    c: int


Op = Lit | Neg | Add | Sub | Mul | Select


def _mk_op(i: int) -> Op:
    t = i % 6
    if t == 0:
        return Lit(i % 97)
    if t == 1:
        return Neg(i % 53)
    if t == 2:
        return Add(i % 41, i % 29)
    if t == 3:
        return Sub(i % 83, i % 19)
    if t == 4:
        return Mul(i % 17, (i % 13) + 1)
    return Select(i % 3, i % 61, i % 37)


def _eval_op(op: Op) -> int:
    match op:
        case Lit(a):
            return a
        case Neg(a):
            return -a
        case Add(a, b):
            return a + b
        case Sub(a, b):
            return a - b
        case Mul(a, b):
            return a * b
        case Select(a, b, c):
            return b if a == 0 else c


def makeAction(size: int) -> Callable[[int], int]:
    ops = tuple(_mk_op(i) for i in range(max(0, size)))

    def _run(count: int) -> int:
        xs = ops if count == len(ops) else ops[: max(0, count)]
        return reduce(lambda acc, op: acc + _eval_op(op), xs, 0)

    return _run
