# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    left = [i + 1 for i in range(size)]
    right = [i + 1 for i in range(size)]
    if size > 0:
        right[size - 1] = size + 1

    def _run(count: int) -> int:
        for i in range(count):
            if left[i] != right[i]:
                return 0
        return 1

    return _run
