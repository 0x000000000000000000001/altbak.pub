# Imperative native Python implementation; preparation is outside the timed action.

import heapq


def makeAction(size: int):
    fixture_size = int(size) if size > 0 else 0
    total0 = fixture_size * fixture_size
    weights = [1 + ((i * 29 + 13) % 19) for i in range(total0)]

    def _run(count: int) -> int:
        sz = 0 if count < 0 else (fixture_size if count > fixture_size else int(count))
        if sz == 0:
            return 0
        total = sz * sz
        dist = [1000000000] * total
        w0 = weights[0]
        dist[0] = w0
        heap = [(w0, 0)]
        heappop = heapq.heappop
        heappush = heapq.heappush

        while heap:
            d, u = heappop(heap)
            if d > dist[u]:
                continue
            r = u // sz
            c = u - r * sz
            if r > 0:
                v = u - sz
                nd = d + weights[v]
                if nd < dist[v]:
                    dist[v] = nd
                    heappush(heap, (nd, v))
            if r + 1 < sz:
                v = u + sz
                nd = d + weights[v]
                if nd < dist[v]:
                    dist[v] = nd
                    heappush(heap, (nd, v))
            if c > 0:
                v = u - 1
                nd = d + weights[v]
                if nd < dist[v]:
                    dist[v] = nd
                    heappush(heap, (nd, v))
            if c + 1 < sz:
                v = u + 1
                nd = d + weights[v]
                if nd < dist[v]:
                    dist[v] = nd
                    heappush(heap, (nd, v))

        acc = 0
        for i in range(total):
            acc = (acc * 7 + dist[i]) % 1000003
        return acc

    return _run
