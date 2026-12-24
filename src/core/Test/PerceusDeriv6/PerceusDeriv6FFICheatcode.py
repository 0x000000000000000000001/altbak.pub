# Imperative native Python implementation; preparation is outside the timed action.

from typing import Callable


class _ImpArena:
    __slots__ = ("cap", "tag", "val", "a", "b", "length")

    def __init__(self, init_cap: int) -> None:
        cap = init_cap if init_cap > 1024 else 1024
        self.cap = cap
        self.tag = [0] * cap
        self.val = [0] * cap
        self.a = [0] * cap
        self.b = [0] * cap
        self.length = 0

    def _grow(self) -> None:
        extra = [0] * self.cap
        self.tag.extend(extra)
        self.val.extend(extra)
        self.a.extend(extra)
        self.b.extend(extra)
        self.cap *= 2

    def mk(self, t: int, v: int, a: int, b: int) -> int:
        node_id = self.length
        self.length = node_id + 1
        if node_id >= self.cap:
            self._grow()
        self.tag[node_id] = t
        self.val[node_id] = v
        self.a[node_id] = a
        self.b[node_id] = b
        return node_id

    @staticmethod
    def pown(a: int, n: int) -> int:
        acc = 1
        k = n
        while k > 0:
            acc = (acc * a) % 1000003
            k -= 1
        return acc

    def add(self, a: int, b: int) -> int:
        ta = self.tag[a]
        tb = self.tag[b]
        if ta == 0 and tb == 0:
            return self.mk(0, (self.val[a] + self.val[b]) % 1000003, 0, 0)
        if ta == 0 and self.val[a] == 0:
            return b
        if tb == 0 and self.val[b] == 0:
            return a
        if tb == 0:
            return self.add(b, a)
        if ta == 0 and tb == 2:
            ba = self.a[b]
            if self.tag[ba] == 0:
                c = self.mk(0, (self.val[a] + self.val[ba]) % 1000003, 0, 0)
                return self.add(c, self.b[b])
        if tb == 2 and self.tag[self.a[b]] == 0:
            return self.add(self.a[b], self.add(a, self.b[b]))
        if ta == 2:
            return self.add(self.a[a], self.add(self.b[a], b))
        return self.mk(2, 0, a, b)

    def mul(self, a: int, b: int) -> int:
        ta = self.tag[a]
        tb = self.tag[b]
        if ta == 0 and tb == 0:
            return self.mk(0, (self.val[a] * self.val[b]) % 1000003, 0, 0)
        if (ta == 0 and self.val[a] == 0) or (tb == 0 and self.val[b] == 0):
            return self.mk(0, 0, 0, 0)
        if ta == 0 and self.val[a] == 1:
            return b
        if tb == 0 and self.val[b] == 1:
            return a
        if tb == 0:
            return self.mul(b, a)
        if ta == 0 and tb == 3:
            ba = self.a[b]
            if self.tag[ba] == 0:
                c = self.mk(0, (self.val[a] * self.val[ba]) % 1000003, 0, 0)
                return self.mul(c, self.b[b])
        if tb == 3 and self.tag[self.a[b]] == 0:
            return self.mul(self.a[b], self.mul(a, self.b[b]))
        if ta == 3:
            return self.mul(self.a[a], self.mul(self.b[a], b))
        return self.mk(3, 0, a, b)

    def pow(self, a: int, b: int) -> int:
        ta = self.tag[a]
        tb = self.tag[b]
        if ta == 0 and tb == 0:
            return self.mk(0, self.pown(self.val[a], self.val[b]), 0, 0)
        if tb == 0 and self.val[b] == 0:
            return self.mk(0, 1, 0, 0)
        if tb == 0 and self.val[b] == 1:
            return a
        if ta == 0 and self.val[a] == 0:
            return self.mk(0, 0, 0, 0)
        return self.mk(4, 0, a, b)

    def ln(self, a: int) -> int:
        if self.tag[a] == 0 and self.val[a] == 1:
            return self.mk(0, 0, 0, 0)
        return self.mk(5, 0, a, 0)

    def deriv(self, x: int, node_id: int) -> int:
        t = self.tag[node_id]
        if t == 0:
            return self.mk(0, 0, 0, 0)
        if t == 1:
            return self.mk(0, 1 if self.val[node_id] == x else 0, 0, 0)
        ea = self.a[node_id]
        eb = self.b[node_id]
        if t == 2:
            return self.add(self.deriv(x, ea), self.deriv(x, eb))
        if t == 3:
            db = self.deriv(x, eb)
            da = self.deriv(x, ea)
            return self.add(self.mul(ea, db), self.mul(eb, da))
        if t == 4:
            p1 = self.pow(ea, eb)
            da = self.deriv(x, ea)
            neg1 = self.mk(0, -1, 0, 0)
            t1 = self.mul(self.mul(eb, da), self.pow(ea, neg1))
            db = self.deriv(x, eb)
            t2 = self.mul(self.ln(ea), db)
            return self.mul(p1, self.add(t1, t2))
        da = self.deriv(x, ea)
        neg1 = self.mk(0, -1, 0, 0)
        return self.mul(da, self.pow(ea, neg1))

    def count_nodes(self, node_id: int) -> int:
        t = self.tag[node_id]
        if t <= 1:
            return 1
        if t == 5:
            return 1 + self.count_nodes(self.a[node_id])
        return 1 + self.count_nodes(self.a[node_id]) + self.count_nodes(self.b[node_id])

    def run(self, n: int) -> int:
        self.length = 0
        v1 = self.mk(1, 1, 0, 0)
        v2 = self.mk(1, 1, 0, 0)
        e = self.mk(4, 0, v1, v2)
        acc = 0
        for _ in range(n):
            e = self.deriv(1, e)
            acc = (acc * 31 + self.count_nodes(e)) % 1000003
        return acc


def makeAction(_size: int) -> Callable[[int], int]:
    arena = _ImpArena(8192)

    def _run(count: int) -> int:
        return arena.run(count)

    return _run
