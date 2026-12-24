# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    fixture_n = int(size) if size > 0 else 0
    total_edges = fixture_n * 3
    eu = [0] * total_edges
    ev = [0] * total_edges
    ew = [0] * total_edges
    k = 0
    for u in range(fixture_n):
        eu[k] = u
        ev[k] = (u + 1) % fixture_n
        ew[k] = 1 + ((u * 17 + 3) % 997)
        k += 1

        eu[k] = u
        ev[k] = (u * 7 + 13) % fixture_n
        ew[k] = 1 + ((u * 31 + 11) % 997)
        k += 1

        eu[k] = u
        ev[k] = (u * 13 + 29) % fixture_n
        ew[k] = 1 + ((u * 47 + 5) % 997)
        k += 1

    def _run(count: int) -> int:
        n = 0 if count < 0 else (fixture_n if count > fixture_n else int(count))
        if n <= 1:
            return 0
        m = n * 3
        if m <= 0x100000:
            order = [(ew[i] << 20) | i for i in range(m)]
            mask = 0xFFFFF
        else:
            order = [(ew[i] << 32) | i for i in range(m)]
            mask = 0xFFFFFFFF
        order.sort()

        par = list(range(n))
        rnk = bytearray(n)
        total = 0
        taken = 0
        limit = n - 1
        for packed in order:
            if taken >= limit:
                break
            idx = packed & mask
            u = eu[idx]
            v = ev[idx]
            if u >= n or v >= n:
                continue
            ru = u
            while par[ru] != ru:
                par[ru] = par[par[ru]]
                ru = par[ru]
            rv = v
            while par[rv] != rv:
                par[rv] = par[par[rv]]
                rv = par[rv]
            if ru != rv:
                if rnk[ru] < rnk[rv]:
                    par[ru] = rv
                elif rnk[ru] > rnk[rv]:
                    par[rv] = ru
                else:
                    par[rv] = ru
                    rnk[ru] += 1
                total = (total + ew[idx]) % 1000003
                taken += 1
        return (total * 13 + taken) % 1000003

    return _run
