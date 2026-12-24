# Imperative native Python implementation; preparation is outside the timed action.

MOD = 1000003


class _ImpParser:
    __slots__ = ("s", "length", "pos", "env_names", "env_vals")

    def __init__(self) -> None:
        self.s = ""
        self.length = 0
        self.pos = 0
        self.env_names: list[str] = []
        self.env_vals: list[int] = []

    def skip_ws(self) -> None:
        s = self.s
        length = self.length
        p = self.pos
        while p < length and s[p] == " ":
            p += 1
        self.pos = p

    def atom(self) -> int:
        self.skip_ws()
        p = self.pos
        length = self.length
        if p >= length:
            return 0
        s = self.s
        c = s[p]
        if c == "(":
            self.pos = p + 1
            v = self.expr()
            self.skip_ws()
            self.pos += 1
            return v
        if "0" <= c <= "9":
            v = 0
            while p < length and "0" <= s[p] <= "9":
                v = v * 10 + (ord(s[p]) - 48)
                p += 1
            self.pos = p
            return v
        start = p
        while p < length and ("a" <= s[p] <= "z" or "0" <= s[p] <= "9"):
            p += 1
        self.pos = p
        nm = s[start:p]
        names = self.env_names
        for i in range(len(names) - 1, -1, -1):
            if names[i] == nm:
                return self.env_vals[i]
        return 0

    def mul(self) -> int:
        lhs = self.atom()
        while True:
            self.skip_ws()
            if self.pos < self.length and self.s[self.pos] == "*":
                self.pos += 1
                lhs = (lhs * self.atom()) % MOD
            else:
                break
        return lhs

    def add(self) -> int:
        lhs = self.mul()
        while True:
            self.skip_ws()
            if self.pos < self.length:
                ch = self.s[self.pos]
                if ch == "+":
                    self.pos += 1
                    lhs = (lhs + self.mul()) % MOD
                    continue
                if ch == "-":
                    self.pos += 1
                    lhs = (lhs - self.mul()) % MOD
                    continue
            break
        return lhs

    def expr(self) -> int:
        self.skip_ws()
        p = self.pos
        s = self.s
        length = self.length
        if s.startswith("let ", p):
            p += 4
            while p < length and s[p] == " ":
                p += 1
            start = p
            while p < length and ("a" <= s[p] <= "z" or "0" <= s[p] <= "9"):
                p += 1
            nm = s[start:p]
            while p < length and s[p] == " ":
                p += 1
            self.pos = p + 1  # '='
            rhs = self.expr()
            self.skip_ws()
            self.pos += 3  # 'in '
            self.env_names.append(nm)
            self.env_vals.append(rhs)
            body = self.expr()
            self.env_names.pop()
            self.env_vals.pop()
            return body
        if s.startswith("if ", p):
            self.pos = p + 3
            cond = self.expr()
            self.skip_ws()
            self.pos += 1  # '?'
            tbr = self.expr()
            self.skip_ws()
            self.pos += 1  # ':'
            fbr = self.expr()
            return tbr if cond > 0 else fbr
        return self.add()


def makeAction(size: int):
    progs = [
        f"let x = {((i * 7 + 3) % 41) + 1} * {((i * 11 + 5) % 29) + 1} + {((i * 13 + 2) % 19) + 1}"
        f" in let y = x - {((i * 11 + 5) % 29) + 1} * 3"
        f" in if y ? (x + y) * {((i * 13 + 2) % 19) + 1} : x * 2 + {((i * 7 + 3) % 41) + 1}"
        for i in range(size)
    ]
    parser = _ImpParser()

    def _run(count: int) -> int:
        total = 0
        for i in range(count):
            src = progs[i]
            parser.s = src
            parser.length = len(src)
            parser.pos = 0
            parser.env_names.clear()
            parser.env_vals.clear()
            total = (total * 31 + parser.expr()) % MOD
        return total

    return _run
