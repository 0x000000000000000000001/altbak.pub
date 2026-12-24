# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    fixture = ["ab"] * size

    def _run(count: int) -> int:
        selected = fixture if count == len(fixture) else fixture[:count]
        result = "".join(selected)
        total = 0
        for ch in result:
            total += ord(ch)
        return total

    return _run
