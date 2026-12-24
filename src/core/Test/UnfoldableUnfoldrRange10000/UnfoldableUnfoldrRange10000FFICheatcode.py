# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(_size: int):
    def _run(count: int) -> int:
        arr = [i + 1 for i in range(count)]
        total = 0
        for i in range(count):
            total += (1 + (i & 1)) * arr[i]
        return total

    return _run
