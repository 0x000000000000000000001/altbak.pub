# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(_size: int):
    def _run(count: int) -> int:
        v = 1
        for i in range(count):
            v = (v * 3 + i + 7) % 1000003
        return v

    return _run
