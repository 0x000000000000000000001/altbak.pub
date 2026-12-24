# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    words = [f"word_{(i * 73 + 19) % 97}_{i}" for i in range(size)]

    def _run(count: int) -> int:
        xs = words[:count]
        xs.sort()
        acc = 0
        for idx, s in enumerate(xs):
            acc += (1 + (idx % 3)) * (len(s) * 17 + ord(s[5]))
        return acc

    return _run
