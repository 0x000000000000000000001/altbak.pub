# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce
import re


def _tokenize_lengths(text: str, rx: re.Pattern[str]) -> tuple[int, ...]:
    rem = text
    lengths: list[int] = []
    while rem:
        m = rx.match(rem)
        if m is None:
            break
        token_len = m.end()
        if token_len == 0:
            break
        lengths.append(token_len)
        rem = rem[token_len:]
    return tuple(lengths)


def makeAction(size: int):
    fixture = "let value42 = (alpha + beta9) * 123 - gamma\n" * size
    rx = re.compile(r"\A([a-zA-Z_][a-zA-Z0-9_]*|[0-9]+|[+*/=()-]+|[ \t\n]+)")

    def _run(_count: int) -> int:
        lengths = _tokenize_lengths(fixture, rx)
        return reduce(
            lambda acc, item: acc + item[1] * (1 + (item[0] % 3)),
            enumerate(lengths),
            0,
        )

    return _run
