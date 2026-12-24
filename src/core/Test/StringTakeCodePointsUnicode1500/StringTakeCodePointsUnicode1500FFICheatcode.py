# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    unit = "a😀é"
    unit_len = len(unit)
    fixture = unit * size

    def _run(count: int) -> int:
        text = fixture if count == size else fixture[: count * unit_len]
        take = count + (count // 2)
        result = text[:take]
        total = 0
        for ch in result:
            total += ord(ch)
        return total

    return _run
