# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce


def _checksum(text: str) -> int:
    return reduce(lambda total, ch: total + ord(ch), text, 0)


def makeAction(size: int):
    fixture = "abc_foo_12" * size

    def _run(_count: int) -> int:
        return _checksum(fixture.replace("foo", "barbaz"))

    return _run
