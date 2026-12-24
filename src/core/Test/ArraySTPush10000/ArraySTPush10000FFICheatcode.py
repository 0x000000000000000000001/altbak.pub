# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(_size: int):
    def _run(count: int) -> int:
        arr: list[int] = []
        for i in range(1, count + 1):
            arr.append(i)
        total = 0
        for i in range(len(arr)):
            total += (1 + (i & 1)) * arr[i]
        return total

    return _run
