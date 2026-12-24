# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    inp = [(i * 37 + 13) % 251 for i in range(size)]

    def _run(count: int) -> int:
        seen: set[int] = set()
        out: list[int] = []
        for i in range(count):
            v = inp[i]
            if v not in seen:
                seen.add(v)
                out.append(v)
        total = 0
        for i in range(len(out)):
            total += (1 + (i & 1)) * out[i]
        return total

    return _run
