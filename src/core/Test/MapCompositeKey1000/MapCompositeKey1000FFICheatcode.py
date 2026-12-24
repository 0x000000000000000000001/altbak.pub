# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    keys = [((i * 19) % 97, f"tag_{i % 29}") for i in range(size)]

    def _run(count: int) -> int:
        m: dict[tuple[int, str], int] = {}
        for i in range(count):
            k = keys[i]
            m[k] = m.get(k, 0) + 1
        del_n = count if count < 200 else 200
        for i in range(del_n):
            k = keys[i]
            v = m.get(k, 0)
            if v > 0 and v % 3 == 0:
                del m[k]
        hit_sum = 0
        for i in range(count):
            hit_sum += m.get(keys[i], 0)
        fold_sum = 0
        for k, v in m.items():
            fold_sum = (fold_sum + k[0] * 7 + v) % 1000003
        return (hit_sum + fold_sum) % 1000003

    return _run
