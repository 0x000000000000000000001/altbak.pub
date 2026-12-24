# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    pairs = [(f"k{i}", i + 1) for i in range(size)]

    def _run(count: int) -> int:
        obj = {}
        for i in range(count):
            k, v = pairs[i]
            obj[k] = v
        total = 0
        sz = 0
        for v in obj.values():
            total += v
            sz += 1
        return total + sz

    return _run
