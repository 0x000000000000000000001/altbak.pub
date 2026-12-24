# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    _ = size

    def _run(count: int) -> int:
        total = 0
        for r in range(10, 0, -1):
            x = r
            for k in range(count, 0, -1):
                x = (x + k) % 1000003
                x = (x * 2 + 1) % 1000003
                x = (x + k) % 1000003
            total += x
        return total

    return _run
