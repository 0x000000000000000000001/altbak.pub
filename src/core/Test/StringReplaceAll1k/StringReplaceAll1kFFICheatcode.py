# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    fixture = "abc_foo_12" * size

    def _run(_count: int) -> int:
        out = fixture.replace("foo", "barbaz")
        total = 0
        for ch in out:
            total += ord(ch)
        return total

    return _run
