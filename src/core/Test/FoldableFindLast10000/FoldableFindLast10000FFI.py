# FP-style native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    data = tuple(range(1, size + 1))

    def _run(count: int) -> int:
        xs = data if count == len(data) else data[:count]
        a = next((x for x in xs if x == 9999), None)
        b = next((x for x in xs if x == -1), None)
        return (0 if a is None else a) + (-1 if b is None else b)

    return _run
