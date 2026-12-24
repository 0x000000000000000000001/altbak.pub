# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    obj = {}
    queries = [""] * size
    for i in range(size):
        obj[f"k{i}"] = i + 1
        queries[i] = f"k{i}" if i % 2 == 0 else f"m{i}"

    def _run(count: int) -> int:
        acc = 0
        for i in range(count):
            v = obj.get(queries[i])
            if v is not None:
                acc += v
        return acc

    return _run
