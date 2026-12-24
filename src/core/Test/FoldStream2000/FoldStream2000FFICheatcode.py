# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    _ = size

    def _run(length: int) -> int:
        acc = 0
        for _ in range(40):
            total_sum = 0
            cnt = 0
            w_idx = 0
            w_acc = 0
            empty = True
            lo = 0
            hi = 0
            for k in range(length):
                v = (k * 13 + acc + 7) % 1009
                if v % 3 == 0 or v % 7 == 0:
                    continue
                a = (v * 5 + 11) % 10007
                total_sum = (total_sum + a) % 1000003
                cnt += 1
                w_acc = (w_acc + a * ((w_idx % 17) + 1)) % 1000003
                w_idx += 1
                if empty:
                    empty = False
                    lo = a
                    hi = a
                else:
                    if a < lo:
                        lo = a
                    if a > hi:
                        hi = a
            res = (total_sum + cnt * 17 + w_acc * 3 + (hi - lo)) % 1000003
            acc = (acc + res) % 1000003
        return acc

    return _run
