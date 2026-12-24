# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    fixture = "HelloWorld_PureScript2026 " * size

    def _run(_count: int) -> int:
        out = fixture.lower()
        total = 0
        for ch in out:
            total += ord(ch)
        return total

    return _run
