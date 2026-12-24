# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    chunks = [[i * 100 + j + 1 for j in range(100)] for i in range(size)]

    def _run(count: int) -> int:
        flat: list[int] = []
        for i in range(count):
            flat.extend(chunks[i])
        total = 0
        for i in range(len(flat)):
            total += (1 + (i & 1)) * flat[i]
        return total

    return _run
