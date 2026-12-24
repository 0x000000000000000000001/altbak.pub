# FP-style native Python implementation (persistent Okasaki Red-Black Tree).

from typing import NamedTuple


class Tree(NamedTuple):
    color: int
    left: "Tree | None"
    value: int
    right: "Tree | None"


def _balance(c: int, a: Tree | None, x: int, b: Tree | None) -> Tree:
    if c == 1:
        if a is not None and a.color == 0:
            if a.left is not None and a.left.color == 0:
                al = a.left
                return Tree(0, Tree(1, al.left, al.value, al.right), a.value, Tree(1, a.right, x, b))
            if a.right is not None and a.right.color == 0:
                ar = a.right
                return Tree(0, Tree(1, a.left, a.value, ar.left), ar.value, Tree(1, ar.right, x, b))
        if b is not None and b.color == 0:
            if b.left is not None and b.left.color == 0:
                bl = b.left
                return Tree(0, Tree(1, a, x, bl.left), bl.value, Tree(1, bl.right, b.value, b.right))
            if b.right is not None and b.right.color == 0:
                br = b.right
                return Tree(0, Tree(1, a, x, b.left), b.value, Tree(1, br.left, br.value, br.right))
    return Tree(c, a, x, b)


def _ins(x: int, t: Tree | None) -> Tree:
    if t is None:
        return Tree(0, None, x, None)
    if x < t.value:
        return _balance(t.color, _ins(x, t.left), t.value, t.right)
    if x > t.value:
        return _balance(t.color, t.left, t.value, _ins(x, t.right))
    return t


def _insert(x: int, t: Tree | None) -> Tree:
    res = _ins(x, t)
    return Tree(1, res.left, res.value, res.right)


def _depth(t: Tree | None) -> int:
    if t is None:
        return 0
    ld = _depth(t.left)
    rd = _depth(t.right)
    return 1 + (ld if ld > rd else rd)


def runRBTreeFFI(limit: int) -> int:
    n = int(limit)
    acc: Tree | None = None
    for i in range(n, 0, -1):
        acc = _insert(i, acc)
    return _depth(acc)
