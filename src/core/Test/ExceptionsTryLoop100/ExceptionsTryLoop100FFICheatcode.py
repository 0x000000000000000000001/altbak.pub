# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    _ = size

    def _run(count: int) -> int:
        acc = 0
        for i in range(1, count + 1):
            try:
                acc = acc + i
            except Exception:
                pass
        return acc

    return _run
