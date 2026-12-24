# Imperative native Python implementation; preparation is outside the timed action.

import heapq


def makeAction(size: int):
    n0 = int(size) if size > 0 else 0
    syms = [(i * 37 + 11) % 256 for i in range(n0)]

    def _run(count: int) -> int:
        k = 0 if count < 0 else (n0 if count > n0 else int(count))
        freqs = [0] * 256
        for i in range(k):
            freqs[syms[i]] += 1

        nw = [0] * 512
        nsym = [0] * 512
        nl = [-1] * 512
        nr = [-1] * 512
        heap: list[tuple[int, int]] = []
        np = 0
        for i in range(256):
            w = freqs[i]
            if w > 0:
                nw[np] = w
                nsym[np] = i
                heap.append((w, np))
                np += 1
        heapq.heapify(heap)
        heappop = heapq.heappop
        heappush = heapq.heappush

        bits = 0
        if heap:
            while len(heap) > 1:
                wa, a = heappop(heap)
                wb, b = heappop(heap)
                w = wa + wb
                nw[np] = w
                nsym[np] = -1
                nl[np] = a
                nr[np] = b
                heappush(heap, (w, np))
                np += 1

            stk_n = [heap[0][1]]
            stk_d = [0]
            while stk_n:
                node = stk_n.pop()
                depth = stk_d.pop()
                left = nl[node]
                if left < 0:
                    bits = (bits + nw[node] * depth + nsym[node]) % 1000003
                else:
                    nd = depth + 1
                    stk_n.append(nr[node])
                    stk_d.append(nd)
                    stk_n.append(left)
                    stk_d.append(nd)

        acc = bits
        for i in range(256):
            acc = (acc * 3 + freqs[i]) % 1000003
        return acc

    return _run
