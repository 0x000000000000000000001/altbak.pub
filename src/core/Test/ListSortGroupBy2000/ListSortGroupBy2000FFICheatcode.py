# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    xs = [((i + 1) * 73 + 19) % 199 for i in range(size)]

    def _run(count: int) -> int:
        buf = xs[:count]
        buf.sort()
        acc = 0
        i = 0
        while i < count:
            v = buf[i]
            j = i + 1
            while j < count and buf[j] == v:
                j += 1
            acc = (acc * 31 + v * (j - i)) % 1000003
            i = j
        return acc

    return _run
