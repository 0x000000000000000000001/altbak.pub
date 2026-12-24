# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    inp = [i + 1 for i in range(size)]

    def _run(count: int) -> int:
        out: list[int] = []
        for i in range(count):
            x = inp[i]
            if x % 3 != 0:
                out.append(x * 2 + 1)
        total = 0
        for i in range(len(out)):
            total += (1 + (i & 1)) * out[i]
        return total

    return _run
