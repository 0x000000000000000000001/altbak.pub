# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    half = size >> 1
    left = {}
    right = {}
    for i in range(size):
        left[f"k{i}"] = i + 1
        right[f"k{i + half}"] = i + 10001

    def _run(_count: int) -> int:
        merged = {}
        for k, v in right.items():
            merged[k] = v
        for k, v in left.items():
            merged[k] = v
        total = 0
        sz = 0
        for v in merged.values():
            total += v
            sz += 1
        return total + sz

    return _run
