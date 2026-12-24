# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    unit = "a😀é"
    unit_len = len(unit)
    fixture = unit * size

    def _run(count: int) -> int:
        text = fixture if count == size else fixture[: count * unit_len]
        return len(text.encode("utf-16-le")) >> 1

    return _run
