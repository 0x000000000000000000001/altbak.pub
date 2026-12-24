# Imperative native Python implementation; preparation is outside the timed action.

from operator import itemgetter

MOD = 1000003


def makeAction(size: int):
    items = [(i, (i * 97 + 31) % 503, f"item_{i % 17}") for i in range(size)]
    get_score = itemgetter(1)

    def _run(count: int) -> int:
        out = items[:count]
        out.sort(key=get_score)
        acc = 0
        for i in range(count):
            rec = out[i]
            acc = (acc + (i + 1) * (rec[1] + 1) + rec[0]) % MOD
        return acc

    return _run
