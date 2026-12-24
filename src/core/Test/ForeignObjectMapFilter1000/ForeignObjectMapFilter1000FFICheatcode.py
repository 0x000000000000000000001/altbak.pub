# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    obj = {}
    for i in range(size):
        obj[f"k{i}"] = i + 1

    def _run(_count: int) -> int:
        out = {}
        for k, raw in obj.items():
            v = raw * 3 + 1
            if (v & 1) == 0:
                out[k] = v
        total = 0
        sz = 0
        for v in out.values():
            total += v
            sz += 1
        return total + sz

    return _run
