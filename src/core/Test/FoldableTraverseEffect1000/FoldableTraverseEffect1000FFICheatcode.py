# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    data = list(range(1, size + 1))

    def _run(count: int) -> int:
        out = [0] * count
        acc = 0
        for i in range(count):
            acc += data[i]
            out[i] = acc
        total = 0
        for i in range(count):
            total += (1 + (i & 1)) * out[i]
        return total

    return _run
