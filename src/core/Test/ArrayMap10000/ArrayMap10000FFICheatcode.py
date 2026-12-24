# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    inp = [i + 1 for i in range(size)]

    def _run(count: int) -> int:
        result = [0] * count
        for i in range(count):
            result[i] = inp[i] + 1
        total = 0
        for i in range(count):
            total += (1 + (i & 1)) * result[i]
        return total

    return _run
