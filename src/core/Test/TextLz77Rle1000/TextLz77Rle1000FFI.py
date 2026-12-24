# FP-style native Python implementation; preparation is outside the timed action.

from dataclasses import dataclass
from functools import reduce


@dataclass(frozen=True, slots=True)
class _Lit:
    b: int


@dataclass(frozen=True, slots=True)
class _Match:
    dist: int
    length: int


def _match_len(data: tuple[int, ...], p1: int, p2: int, n: int) -> int:
    acc = 0
    while acc < 18 and p2 + acc < n and data[p1 + acc] == data[p2 + acc]:
        acc += 1
    return acc


def _compress(data: tuple[int, ...]) -> tuple[_Lit | _Match, ...]:
    n = len(data)
    out: list[_Lit | _Match] = []
    pos = 0
    while pos < n:
        win_start = pos - 64 if pos > 64 else 0
        best_dist = 0
        best_len = 0
        for cur in range(win_start, pos):
            l = _match_len(data, cur, pos, n)
            if l > best_len:
                best_dist = pos - cur
                best_len = l
        if best_len >= 3:
            out.append(_Match(best_dist, best_len))
            pos += best_len
        else:
            out.append(_Lit(data[pos]))
            pos += 1
    return tuple(out)


def _decompress(tokens: tuple[_Lit | _Match, ...]) -> tuple[int, ...]:
    out: list[int] = []
    for tok in tokens:
        if isinstance(tok, _Lit):
            out.append(tok.b)
        else:
            dist = tok.dist
            for _ in range(tok.length):
                out.append(out[-dist])
    return tuple(out)


def _checksum(xs: tuple[int, ...]) -> int:
    return reduce(lambda acc, x: (acc * 31 + x) % 1000003, xs, 0)


def makeAction(size: int):
    fixture = tuple(
        65 + ((i % 32) % 6) if (i % 32) < 16 else 65 + ((i * 7 + (i % 32)) % 12)
        for i in range(size)
    )

    def _run(count: int) -> int:
        selected = fixture if count == len(fixture) else fixture[:count]
        toks = _compress(selected)
        rt = _decompress(toks)
        return (len(toks) * 17 + _checksum(rt)) % 1000003

    return _run
