# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    deltas = []
    for i in range(size):
        k1 = f"sym_{(i * 11 + 3) % 503}"
        v1 = (i % 17) + 1
        k2 = f"sym_{(i * 7 + 1) % 503}"
        v2 = (i % 13) + 1
        deltas.append([(k2, v2)] if k1 == k2 else [(k1, v1), (k2, v2)])

    def _run(count: int) -> int:
        merged: dict[str, int] = {}
        for i in range(count):
            for k, v in deltas[i]:
                merged[k] = merged.get(k, 0) + v
        total = 0
        for v in merged.values():
            total = (total + v) % 1000000007
        return total + len(merged)

    return _run
