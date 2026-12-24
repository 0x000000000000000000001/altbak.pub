# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce
import json


def _checksum(text: str) -> int:
    return reduce(lambda total, ch: total + ord(ch), text, 0)


def _show_str(text: str) -> str:
    return json.dumps(text)


def makeAction(size: int):
    fixture = 'line"a\\b\tc\n123456789' * size

    def _run(_count: int) -> int:
        return _checksum(_show_str(fixture))

    return _run
