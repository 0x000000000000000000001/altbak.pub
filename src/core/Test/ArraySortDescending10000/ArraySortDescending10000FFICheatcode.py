# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    inp = [size - i for i in range(size)]

    def _run(count: int) -> int:
        result = inp[:count]
        result.sort()
        total = 0
        for i in range(len(result)):
            total += (1 + (i & 1)) * result[i]
        return total

    return _run
