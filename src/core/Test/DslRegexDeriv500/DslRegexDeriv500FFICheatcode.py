# Imperative native Python implementation; preparation is outside the timed action.

MOD = 1000003


class _ImpArena:
    __slots__ = ("tag", "ch", "a", "b", "length", "cap")

    def __init__(self, init_cap: int) -> None:
        # Tags: 0=Empty, 1=Eps, 2=Lit, 3=Alt, 4=Seq, 5=Star
        cap = init_cap if init_cap > 1024 else 1024
        self.cap = cap
        self.tag = [0] * cap
        self.ch = [0] * cap
        self.a = [0] * cap
        self.b = [0] * cap
        self.length = 0

    def grow(self) -> None:
        ext = [0] * self.cap
        self.tag.extend(ext)
        self.ch.extend(ext)
        self.a.extend(ext)
        self.b.extend(ext)
        self.cap *= 2

    def mk(self, t: int, c: int, a: int, b: int) -> int:
        nid = self.length
        self.length = nid + 1
        if nid >= self.cap:
            self.grow()
        self.tag[nid] = t
        self.ch[nid] = c
        self.a[nid] = a
        self.b[nid] = b
        return nid

    def eq(self, x: int, y: int) -> bool:
        if x == y:
            return True
        tx = self.tag[x]
        if tx != self.tag[y]:
            return False
        if tx <= 1:
            return True
        if tx == 2:
            return self.ch[x] == self.ch[y]
        if tx == 5:
            return self.eq(self.a[x], self.a[y])
        return self.eq(self.a[x], self.a[y]) and self.eq(self.b[x], self.b[y])

    def nullable(self, nid: int) -> bool:
        t = self.tag[nid]
        if t == 0 or t == 2:
            return False
        if t == 1 or t == 5:
            return True
        if t == 3:
            return self.nullable(self.a[nid]) or self.nullable(self.b[nid])
        return self.nullable(self.a[nid]) and self.nullable(self.b[nid])

    def alt(self, a: int, b: int) -> int:
        if self.tag[a] == 0:
            return b
        if self.tag[b] == 0:
            return a
        if self.eq(a, b):
            return a
        return self.mk(3, 0, a, b)

    def seq(self, a: int, b: int) -> int:
        ta = self.tag[a]
        tb = self.tag[b]
        if ta == 0 or tb == 0:
            return 0
        if ta == 1:
            return b
        if tb == 1:
            return a
        return self.mk(4, 0, a, b)

    def deriv(self, c: int, nid: int) -> int:
        t = self.tag[nid]
        if t <= 1:
            return 0
        if t == 2:
            return 1 if self.ch[nid] == c else 0
        if t == 3:
            da = self.deriv(c, self.a[nid])
            db = self.deriv(c, self.b[nid])
            return self.alt(da, db)
        if t == 4:
            ra = self.a[nid]
            rb = self.b[nid]
            da = self.seq(self.deriv(c, ra), rb)
            if self.nullable(ra):
                return self.alt(da, self.deriv(c, rb))
            return da
        return self.seq(self.deriv(c, self.a[nid]), nid)

    def run(self, samples: list[bytes], count: int) -> int:
        acc = 0
        for i in range(count):
            self.length = 0
            self.mk(0, 0, 0, 0)  # 0 = Empty
            self.mk(1, 0, 0, 0)  # 1 = Eps
            la = self.mk(2, 97, 0, 0)  # 'a'
            lb = self.mk(2, 98, 0, 0)  # 'b'
            ab = self.mk(5, 0, self.mk(3, 0, la, lb), 0)
            p4 = self.mk(4, 0, self.mk(2, 98, 0, 0), ab)
            p3 = self.mk(4, 0, self.mk(2, 98, 0, 0), p4)
            p2 = self.mk(4, 0, self.mk(2, 97, 0, 0), p3)
            cur = self.mk(4, 0, ab, p2)
            s = samples[i]
            for c in s:
                if self.tag[cur] == 0:
                    break
                cur = self.deriv(c, cur)
            if self.tag[cur] != 0 and self.nullable(cur):
                acc = (acc * 3 + 1) % MOD
            else:
                acc = (acc * 3) % MOD
        return acc


def makeAction(size: int):
    bodies = (b"aababbaaba", b"bbbaabaaab", b"abababbbaa", b"aaaaaaaaab", b"bababababb")
    samples = [
        (bodies[i % 5] + b"ab") if (i & 1) == 0 else (b"ba" + bodies[i % 5])
        for i in range(size)
    ]
    arena = _ImpArena(2048)

    def _run(count: int) -> int:
        return arena.run(samples, count)

    return _run
