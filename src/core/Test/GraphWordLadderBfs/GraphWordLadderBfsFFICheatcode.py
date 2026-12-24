# Imperative native Python implementation; preparation is outside the timed action.

_ALPHABET = ("a", "b", "c", "d")


def makeAction(size: int):
    n0 = int(size) if size > 0 else 0
    words = [
        _ALPHABET[(i >> 6) & 3]
        + _ALPHABET[(i >> 4) & 3]
        + _ALPHABET[(i >> 2) & 3]
        + _ALPHABET[i & 3]
        for i in range(n0)
        if ((i * 7 + 3) % 10) < 7 or i == 0 or i == n0 - 1
    ]
    total_words = len(words)

    def _run(count: int) -> int:
        if count <= 0:
            return 0
        nw = int(count) if count < total_words else total_words
        if nw == 0:
            return 0

        word_to_idx: dict[str, int] = {}
        for i in range(nw):
            word_to_idx[words[i]] = i
        dist = [-1] * nw
        q = [0] * nw
        qh = 0
        qt = 0

        start = word_to_idx.get("aaaa")
        if start is not None:
            dist[start] = 0
            q[qt] = start
            qt += 1

        while qh < qt:
            u = q[qh]
            qh += 1
            w = words[u]
            next_d = dist[u] + 1
            for pos in range(4):
                orig = w[pos]
                pre = w[:pos]
                suf = w[pos + 1 :]
                for ch in _ALPHABET:
                    if ch == orig:
                        continue
                    v = word_to_idx.get(pre + ch + suf)
                    if v is not None and dist[v] < 0:
                        dist[v] = next_d
                        q[qt] = v
                        qt += 1

        total = 0
        for i in range(nw):
            d = dist[i]
            if d >= 0:
                total = (total * 31 + d + 1) % 1000003
        return total

    return _run
