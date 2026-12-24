# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    data = list(range(1, size + 1))

    def _run(count: int) -> int:
        out = [0] * count
        for i in range(count):
            x = data[i]
            if x <= 0:
                return -1
            out[i] = x + (i % 7)
        total = 0
        for i in range(count):
            total += (1 + (i & 1)) * out[i]
        return total

    return _run
