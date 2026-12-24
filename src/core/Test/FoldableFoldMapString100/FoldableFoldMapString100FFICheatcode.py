# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    data = list(range(1, size + 1))

    def _run(count: int) -> int:
        parts = []
        for i in range(count):
            parts.append(f"{data[i]},")
        out = "".join(parts)
        total = 0
        for ch in out:
            total += ord(ch)
        return total

    return _run
