# FP-style native Python implementation (immutable linked-list Sieve of Eratosthenes).

from typing import Callable, NamedTuple


class Cons(NamedTuple):
    head: int
    tail: "Cons | None"


def _range_list(start: int, end: int) -> Cons | None:
    acc: Cons | None = None
    curr = end
    while curr >= start:
        acc = Cons(curr, acc)
        curr -= 1
    return acc


def _rev_list(lst: Cons | None) -> Cons | None:
    acc: Cons | None = None
    cur = lst
    while cur is not None:
        acc = Cons(cur.head, acc)
        cur = cur.tail
    return acc


def _filter_list(pred: Callable[[int], bool], lst: Cons | None) -> Cons | None:
    acc: Cons | None = None
    cur = lst
    while cur is not None:
        if pred(cur.head):
            acc = Cons(cur.head, acc)
        cur = cur.tail
    return _rev_list(acc)


def _sieve(lst: Cons | None) -> Cons | None:
    if lst is None:
        return None
    p = lst.head
    return Cons(p, _sieve(_filter_list(lambda x: x % p != 0, lst.tail)))


def _sum_list(lst: Cons | None) -> int:
    acc = 0
    cur = lst
    while cur is not None:
        acc += cur.head
        cur = cur.tail
    return acc


def runPrimesFFI(limit: int) -> int:
    return _sum_list(_sieve(_range_list(2, int(limit))))
