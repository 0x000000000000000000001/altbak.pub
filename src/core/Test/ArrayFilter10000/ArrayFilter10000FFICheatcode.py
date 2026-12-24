# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    inp = [i + 1 for i in range(size)]

    def _run(count: int) -> int:
        result: list[int] = []
        for i in range(count):
            v = inp[i]
            if (v & 1) == 0:
                result.append(v)
        total = 0
        for i in range(len(result)):
            total += (1 + (i & 1)) * result[i]
        return total

    return _run
