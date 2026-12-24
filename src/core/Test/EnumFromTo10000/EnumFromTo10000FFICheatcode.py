# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    _ = size

    def _run(count: int) -> int:
        arr = [0] * count
        for i in range(count):
            arr[i] = i + 1
        total = 0
        for i in range(count):
            total += (1 + (i & 1)) * arr[i]
        return total

    return _run
