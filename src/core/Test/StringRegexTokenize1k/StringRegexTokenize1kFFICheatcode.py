# Imperative native Python implementation; preparation is outside the timed action.

import re


def makeAction(size: int):
    fixture = "let value42 = (alpha + beta9) * 123 - gamma\n" * size
    rx = re.compile(r"[a-zA-Z_][a-zA-Z0-9_]*|[0-9]+|[+*/=()-]+|[ \t\n]+")

    def _run(_count: int) -> int:
        pos = 0
        n = len(fixture)
        idx = 0
        acc = 0
        while pos < n:
            m = rx.match(fixture, pos)
            if m is None:
                break
            end = m.end()
            token_len = end - pos
            if token_len == 0:
                break
            acc += token_len * (1 + (idx % 3))
            pos = end
            idx += 1
        return acc

    return _run
