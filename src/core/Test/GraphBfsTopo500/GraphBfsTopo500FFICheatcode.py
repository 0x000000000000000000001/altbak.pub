# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    n = int(size)
    adj = [0] * (n * 3)
    for u in range(n):
        base = u * 3
        adj[base] = (u * 3 + 1) % n
        adj[base + 1] = (u * 7 + 5) % n
        adj[base + 2] = (u + 13) % n

    def _run(count: int) -> int:
        vis = bytearray(count)
        q_node = [0] * count
        q_depth = [0] * count
        head = 0
        tail = 1
        acc = 0
        vis[0] = 1
        while head < tail:
            node = q_node[head]
            depth = q_depth[head]
            head += 1
            base = node * 3
            nd = depth + 1
            for k in range(3):
                nxt = adj[base + k]
                if not vis[nxt]:
                    vis[nxt] = 1
                    q_node[tail] = nxt
                    q_depth[tail] = nd
                    tail += 1
            acc = (acc + node * 17 + depth * 31) % 1000003
        return acc

    return _run
