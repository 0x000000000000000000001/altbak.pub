# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    _ = size

    def _run(count: int) -> int:
        m = count >> 1
        arr = [0] * m
        for i in range(m):
            arr[i] = (((i + 1) * 2) * 3 + 1) % 1000003
        acc = 0
        for i in range(m):
            acc = (acc + ((arr[i] + arr[m - 1 - i]) % 1000003)) % 1000003
        return acc

    return _run
