# Imperative native Python implementation; preparation is outside the timed action.

MOD = 1000003


def makeAction(size: int):
    xs = [(i * 41 + 7) % 5000 for i in range(size)]

    def _run(count: int) -> int:
        s1 = 0
        yes_idx = 0
        s2 = 0
        span_open = True
        rest_len = 0
        for i in range(count):
            x = xs[i]
            if x % 3 == 0:
                s1 = (s1 + ((x + yes_idx * 2) % MOD)) % MOD
                yes_idx += 1
            elif span_open and x < 4500:
                s2 = (s2 + x) % MOD
            else:
                span_open = False
                rest_len += 1
        return (s1 + s2 + rest_len) % MOD

    return _run
