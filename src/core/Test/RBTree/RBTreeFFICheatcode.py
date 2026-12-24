# Imperative native Python implementation (in-place mutable Red-Black Tree nodes).


class _RBNode:
    __slots__ = ("color", "left", "value", "right")

    def __init__(self, color: int, left: "_RBNode | None", value: int, right: "_RBNode | None") -> None:
        self.color = color
        self.left = left
        self.value = value
        self.right = right


def _balance(node: _RBNode) -> _RBNode:
    if node.color == 1:
        a = node.left
        b = node.right
        if a is not None and a.color == 0:
            al = a.left
            if al is not None and al.color == 0:
                al.color = 1
                node.left = a.right
                a.right = node
                return a
            ar = a.right
            if ar is not None and ar.color == 0:
                a.color = 1
                a.right = ar.left
                node.left = ar.right
                ar.left = a
                ar.right = node
                return ar
        if b is not None and b.color == 0:
            bl = b.left
            if bl is not None and bl.color == 0:
                b.color = 1
                node.right = bl.left
                b.left = bl.right
                bl.left = node
                bl.right = b
                return bl
            br = b.right
            if br is not None and br.color == 0:
                br.color = 1
                node.right = b.left
                b.left = node
                return b
    return node


def _ins(x: int, t: _RBNode | None) -> _RBNode:
    if t is None:
        return _RBNode(0, None, x, None)
    if x < t.value:
        t.left = _ins(x, t.left)
        return _balance(t)
    if x > t.value:
        t.right = _ins(x, t.right)
        return _balance(t)
    return t


def _depth(t: _RBNode | None) -> int:
    if t is None:
        return 0
    ld = _depth(t.left)
    rd = _depth(t.right)
    return 1 + (ld if ld > rd else rd)


def runRBTreeFFICheatcode(limit: int) -> int:
    n = int(limit)
    root: _RBNode | None = None
    for i in range(n, 0, -1):
        root = _ins(i, root)
        root.color = 1
    return _depth(root)
