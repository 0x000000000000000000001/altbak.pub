# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce


def _checksum(text: str) -> int:
    return reduce(lambda total, ch: total + ord(ch), text, 0)


def makeAction(size: int):
    fixture = "HelloWorld_PureScript2026 " * size

    def _run(_count: int) -> int:
        return _checksum(fixture.lower())

    return _run
