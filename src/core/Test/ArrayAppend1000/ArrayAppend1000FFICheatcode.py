# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    left = [i + 1 for i in range(size)]
    right = [size + i + 1 for i in range(size)]

    def _run(count: int) -> int:
        result = [0] * (2 * count)
        for i in range(count):
            result[i] = left[i]
            result[count + i] = right[i]
        total = 0
        for i in range(len(result)):
            total += (1 + (i & 1)) * result[i]
        return total

    return _run
