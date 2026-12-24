# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    fixture = [i + 1 for i in range(size)]

    def _run(count: int) -> int:
        rejected = count
        result = [0] * count
        valid = True
        for i in range(count):
            value = fixture[i]
            if value == rejected:
                valid = False
            result[i] = value + 1
        if not valid:
            return -1
        total = 0
        for i in range(count):
            total += (1 + (i & 1)) * result[i]
        return total

    return _run
