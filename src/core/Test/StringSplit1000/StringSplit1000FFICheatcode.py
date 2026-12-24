# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    fixture = ",".join(["abc"] * size)

    def _run(count: int) -> int:
        text = fixture if count == size else (fixture[: count * 4 - 1] if count > 0 else "")
        parts = text.split(",")
        total = len(parts)
        for part in parts:
            for ch in part:
                total += ord(ch)
        return total

    return _run
