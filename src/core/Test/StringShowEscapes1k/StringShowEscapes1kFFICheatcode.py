# Imperative native Python implementation; preparation is outside the timed action.

import json


def makeAction(size: int):
    fixture = 'line"a\\b\tc\n123456789' * size

    def _run(_count: int) -> int:
        out = json.dumps(fixture)
        total = 0
        for ch in out:
            total += ord(ch)
        return total

    return _run
