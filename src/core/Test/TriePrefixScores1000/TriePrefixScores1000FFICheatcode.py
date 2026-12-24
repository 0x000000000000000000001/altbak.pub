# Imperative native Python implementation; preparation is outside the timed action.


def _i32(x: int) -> int:
    return ((x + 0x80000000) & 0xFFFFFFFF) - 0x80000000


def makeAction(size: int):
    n0 = size if size > 0 else 0
    word_off = [0] * n0
    word_len = [0] * n0
    total_chars = 0
    for i in range(n0):
        word_off[i] = total_chars
        wlen = 4 + (i % 5)
        word_len[i] = wlen
        total_chars += wlen
    word_data = [0] * total_chars
    for i in range(n0):
        off = word_off[i]
        wlen = word_len[i]
        for j in range(wlen):
            word_data[off + j] = (i * (j + 3) + j * 5 + 1) % 8

    def _run(count: int) -> int:
        lim = 0 if count < 0 else (n0 if count > n0 else count)
        # Node 0 is root and allocated children start at 1, so 0 denotes empty slot.
        max_nodes = lim * 8 + 1
        children = [0] * (max_nodes * 8)
        counts = [0] * max_nodes
        next_node = 1

        for i in range(lim):
            node = 0
            off = word_off[i]
            end = off + word_len[i]
            for p in range(off, end):
                slot = (node << 3) | word_data[p]
                nxt = children[slot]
                if nxt == 0:
                    nxt = next_node
                    next_node += 1
                    children[slot] = nxt
                    counts[nxt] = 1
                else:
                    counts[nxt] += 1
                node = nxt

        acc = 0
        for i in range(lim):
            node = 0
            s = 0
            off = word_off[i]
            end = off + word_len[i]
            for p in range(off, end):
                nxt = children[(node << 3) | word_data[p]]
                if nxt == 0:
                    break
                s += counts[nxt]
                node = nxt
            acc = (acc * 7 + s) % 1000003
        return _i32(acc)

    return _run
