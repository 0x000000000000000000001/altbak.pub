# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce


def _checksum(text: str) -> int:
    return reduce(lambda total, ch: total + ord(ch), text, 0)


def makeAction(size: int):
    fixture = ",".join("abc" for _ in range(size))

    def _run(count: int) -> int:
        text = fixture if count == size else (fixture[: count * 4 - 1] if count > 0 else "")
        parts = tuple(text.split(","))
        return reduce(lambda total, part: total + _checksum(part), parts, len(parts))

    return _run
