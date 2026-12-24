# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    data = list(range(1, size + 1))

    def _run(count: int) -> int:
        a = 0
        for i in range(count):
            if data[i] == 9999:
                a = data[i]
                break
        b = -1
        for i in range(count):
            if data[i] == -1:
                b = data[i]
                break
        return a + b

    return _run
