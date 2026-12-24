# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce


def _from_code_points(cps: tuple[int, ...]) -> str:
    return "".join(map(chr, cps))


def _checksum(text: str) -> int:
    return reduce(lambda total, ch: total + ord(ch), text, 0)


def makeAction(size: int):
    sample = "a😀é" * size + "z"
    cps = tuple(ord(ch) for ch in sample)

    def _run(_count: int) -> int:
        return _checksum(_from_code_points(cps))

    return _run
