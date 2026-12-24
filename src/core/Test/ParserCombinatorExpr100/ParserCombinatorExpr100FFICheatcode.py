# Imperative native Python implementation; preparation is outside the timed action.

from typing import Callable


def makeAction(size: int) -> Callable[[int], int]:
    n0 = size if size > 0 else 0
    exprs = [""] * n0
    for i in range(n0):
        a = (i * 7 + 3) % 40 + 1
        b = (i * 11 + 5) % 30 + 1
        c = (i * 13 + 2) % 15 + 1
        d = (i * 5 + 1) % 12 + 1
        exprs[i] = f"({a}+{b})*{c}-({d}*{c + 1}+{a})+({b}+{d})*3"

    def _run(count: int) -> int:
        s = ""
        n = 0
        pos = 0

        def _atom() -> int:
            nonlocal pos
            if s[pos] == "(":
                pos += 1
                v = _expr()
                pos += 1
                return v
            v = 0
            while pos < n:
                ch = s[pos]
                if "0" <= ch <= "9":
                    v = v * 10 + (ord(ch) - 48)
                    pos += 1
                else:
                    break
            return v

        def _term() -> int:
            nonlocal pos
            v = _atom()
            while pos < n and s[pos] == "*":
                pos += 1
                v *= _atom()
            return v

        def _expr() -> int:
            nonlocal pos
            v = _term()
            while pos < n:
                ch = s[pos]
                if ch == "+":
                    pos += 1
                    v += _term()
                elif ch == "-":
                    pos += 1
                    v -= _term()
                else:
                    break
            return v

        acc = 0
        for i in range(count):
            s = exprs[i]
            n = len(s)
            pos = 0
            acc = (acc + _expr()) % 1000003
        return acc

    return _run
