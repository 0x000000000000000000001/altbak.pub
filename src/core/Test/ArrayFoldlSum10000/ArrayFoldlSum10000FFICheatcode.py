# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    inp = [i + 1 for i in range(size)]

    def _run(count: int) -> int:
        total = 0
        for i in range(count):
            total += inp[i]
        return total

    return _run
