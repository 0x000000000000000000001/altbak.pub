# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    _ = size
    pa_k = [""] * 500
    pa_v = [0] * 500
    pb_k = [""] * 500
    pb_v = [0] * 500
    qs = [""] * 1000
    for i in range(500):
        pa_k[i] = f"key_{(i * 37) % 500}"
        pa_v[i] = i + 1
        pb_k[i] = f"key_{250 + ((i * 41) % 500)}"
        pb_v[i] = i * 2 + 3
    for i in range(1000):
        qs[i] = f"key_{(i * 53) % 800}"

    def _run(_count: int) -> int:
        m: dict[str, int] = {}
        for i in range(500):
            k = pa_k[i]
            m[k] = m.get(k, 0) + pa_v[i]
        for i in range(500):
            k = pb_k[i]
            m[k] = m.get(k, 0) + pb_v[i]
        filtered: dict[str, int] = {}
        fold_sum = 0
        for k, v in m.items():
            if len(k) >= 5 and (v & 1) == 1:
                filtered[k] = v
                fold_sum = (fold_sum + len(k) + v) % 1000003
        hit_sum = 0
        for i in range(1000):
            hit_sum += filtered.get(qs[i], 0)
        return (hit_sum + fold_sum) % 1000003

    return _run
