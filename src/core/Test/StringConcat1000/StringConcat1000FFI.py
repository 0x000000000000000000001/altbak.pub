# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce


def _checksum(text: str) -> int:
    return reduce(lambda total, ch: total + ord(ch), text, 0)


def makeAction(size: int):
    fixture = tuple("ab" for _ in range(size))

    def _run(count: int) -> int:
        selected = fixture if count == len(fixture) else fixture[:count]
        joined = reduce(lambda text, part: text + part, selected, "")
        return _checksum(joined)

    return _run
