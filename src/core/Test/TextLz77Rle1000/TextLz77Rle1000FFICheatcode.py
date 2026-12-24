# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    fixture = [
        65 + ((i & 31) % 6) if (i & 31) < 16 else 65 + ((i * 7 + (i & 31)) % 12)
        for i in range(size)
    ]

    def _run(count: int) -> int:
        t_is_match = [0] * count
        t_a = [0] * count
        t_b = [0] * count
        t_len = 0

        pos = 0
        while pos < count:
            start = pos - 64 if pos > 64 else 0
            best_dist = 0
            best_len = 0
            first = fixture[pos]
            max_l = count - pos
            if max_l > 18:
                max_l = 18
            for cur in range(start, pos):
                if fixture[cur] != first:
                    continue
                l = 1
                while l < max_l and fixture[cur + l] == fixture[pos + l]:
                    l += 1
                if l > best_len:
                    best_len = l
                    best_dist = pos - cur
            if best_len >= 3:
                t_is_match[t_len] = 1
                t_a[t_len] = best_dist
                t_b[t_len] = best_len
                t_len += 1
                pos += best_len
            else:
                t_is_match[t_len] = 0
                t_a[t_len] = first
                t_b[t_len] = 0
                t_len += 1
                pos += 1

        out = [0] * count
        out_len = 0
        for i in range(t_len):
            if t_is_match[i] == 0:
                out[out_len] = t_a[i]
                out_len += 1
            else:
                dist = t_a[i]
                ln = t_b[i]
                for _ in range(ln):
                    out[out_len] = out[out_len - dist]
                    out_len += 1

        ck = 0
        for i in range(out_len):
            ck = (ck * 31 + out[i]) % 1000003
        return (t_len * 17 + ck) % 1000003

    return _run
