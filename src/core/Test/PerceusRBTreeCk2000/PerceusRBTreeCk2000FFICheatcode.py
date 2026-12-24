# Imperative native Python implementation; preparation is outside the timed action.

from typing import Callable


class _ImpArena:
    __slots__ = ("cap", "color", "left", "key", "val", "right", "length", "snaps")

    def __init__(self, init_cap: int) -> None:
        cap = init_cap if init_cap > 16 else 16
        self.cap = cap
        self.color = [0] * cap
        self.left = [0] * cap
        self.key = [0] * cap
        self.val = [0] * cap
        self.right = [0] * cap
        self.color[0] = 1
        self.length = 1
        self.snaps = [0] * 1024

    def _grow(self) -> None:
        extra = [0] * self.cap
        self.color.extend(extra)
        self.left.extend(extra)
        self.key.extend(extra)
        self.val.extend(extra)
        self.right.extend(extra)
        self.cap *= 2

    def alloc(self, c: int, l: int, k: int, v: int, r: int) -> int:
        node_id = self.length
        self.length = node_id + 1
        if node_id >= self.cap:
            self._grow()
        self.color[node_id] = c
        self.left[node_id] = l
        self.key[node_id] = k
        self.val[node_id] = v
        self.right[node_id] = r
        return node_id

    def balance1(self, kv: int, vv: int, t: int, x: int) -> int:
        if x == 0:
            return 0
        xl = self.left[x]
        xr = self.right[x]
        xk = self.key[x]
        xv = self.val[x]
        if xl != 0 and self.color[xl] == 0:
            l_new = self.alloc(1, self.left[xl], self.key[xl], self.val[xl], self.right[xl])
            r_new = self.alloc(1, xr, kv, vv, t)
            return self.alloc(0, l_new, xk, xv, r_new)
        if xr != 0 and self.color[xr] == 0:
            l_new = self.alloc(1, xl, xk, xv, self.left[xr])
            r_new = self.alloc(1, self.right[xr], kv, vv, t)
            return self.alloc(0, l_new, self.key[xr], self.val[xr], r_new)
        l_new = self.alloc(0, xl, xk, xv, xr)
        return self.alloc(1, l_new, kv, vv, t)

    def balance2(self, t: int, kv: int, vv: int, x: int) -> int:
        if x == 0:
            return 0
        xl = self.left[x]
        xr = self.right[x]
        xk = self.key[x]
        xv = self.val[x]
        if xl != 0 and self.color[xl] == 0:
            l_new = self.alloc(1, t, kv, vv, self.left[xl])
            r_new = self.alloc(1, self.right[xl], xk, xv, xr)
            return self.alloc(0, l_new, self.key[xl], self.val[xl], r_new)
        if xr != 0 and self.color[xr] == 0:
            l_new = self.alloc(1, t, kv, vv, xl)
            r_new = self.alloc(1, self.left[xr], self.key[xr], self.val[xr], self.right[xr])
            return self.alloc(0, l_new, xk, xv, r_new)
        r_new = self.alloc(0, xl, xk, xv, xr)
        return self.alloc(1, t, kv, vv, r_new)

    def ins(self, t: int, kx: int, vx: int) -> int:
        if t == 0:
            return self.alloc(0, 0, kx, vx, 0)
        tc = self.color[t]
        tl = self.left[t]
        tk = self.key[t]
        tv = self.val[t]
        tr = self.right[t]
        if tc == 0:
            if kx < tk:
                return self.alloc(0, self.ins(tl, kx, vx), tk, tv, tr)
            if tk < kx:
                return self.alloc(0, tl, tk, tv, self.ins(tr, kx, vx))
            return self.alloc(0, tl, kx, vx, tr)
        if kx < tk:
            if tl != 0 and self.color[tl] == 0:
                return self.balance1(tk, tv, tr, self.ins(tl, kx, vx))
            return self.alloc(1, self.ins(tl, kx, vx), tk, tv, tr)
        if tk < kx:
            if tr != 0 and self.color[tr] == 0:
                return self.balance2(tl, tk, tv, self.ins(tr, kx, vx))
            return self.alloc(1, tl, tk, tv, self.ins(tr, kx, vx))
        return self.alloc(1, tl, kx, vx, tr)

    def insert(self, t: int, k: int, v: int) -> int:
        was_red = t != 0 and self.color[t] == 0
        res = self.ins(t, k, v)
        if was_red and res != 0:
            return self.alloc(1, self.left[res], self.key[res], self.val[res], self.right[res])
        return res

    def run(self, count: int) -> int:
        self.length = 1
        need_snaps = (count // 5) + 4
        if len(self.snaps) < need_snaps:
            self.snaps = [0] * need_snaps
        snaps = self.snaps
        n_snaps = 0
        t = 0
        for i in range(count):
            key = (i * 37 + 13) % count
            val = (i * 7 + 1) % 997
            t = self.insert(t, key, val)
            if i % 5 == 0:
                snaps[n_snaps] = t
                n_snaps += 1
        snaps[n_snaps] = t
        n_snaps += 1
        keys = self.key
        vals = self.val
        lefts = self.left
        rights = self.right
        total = 0
        for s in range(n_snaps - 1, -1, -1):
            tr = snaps[s]
            acc = 0
            for i in range(12, 0, -1):
                k = (i * 167) % 2000
                cur = tr
                found = 0
                while cur != 0:
                    ck = keys[cur]
                    if k < ck:
                        cur = lefts[cur]
                    elif ck < k:
                        cur = rights[cur]
                    else:
                        found = vals[cur]
                        break
                acc = (acc + found) % 1000003
            total = (total * 3 + acc) % 1000003
        return total


def makeAction(size: int) -> Callable[[int], int]:
    arena = _ImpArena(max(1, size) * 32)

    def _run(count: int) -> int:
        return arena.run(count)

    return _run
