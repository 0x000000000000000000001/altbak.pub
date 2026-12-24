# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    xs = [i + 1 for i in range(size)]
    ys = [((i + 1) % 500) + 1 for i in range(size)]

    def _run(count: int) -> int:
        zipped = [(xs[i], ys[i]) for i in range(count)]
        left = [0] * count
        right = [0] * count
        for i in range(count):
            p = zipped[i]
            left[i] = p[0]
            right[i] = p[1]
        total = 0
        for i in range(count):
            total += (1 + (i & 1)) * (left[i] + right[i])
        return total

    return _run
