# Imperative native Python implementation; preparation is outside the timed action.

from collections import OrderedDict

MOD = 1000003


def makeAction(size: int):
    n0 = size if size > 0 else 0
    op_is_put = [1 if i % 3 == 0 else 0 for i in range(n0)]
    op_k = [(i * 37 + 13) % 192 for i in range(n0)]
    op_v = [(i * 11 + 5) % 997 for i in range(n0)]

    def _run(count: int) -> int:
        lim = 0 if count < 0 else (n0 if count > n0 else count)
        cache: OrderedDict[int, int] = OrderedDict()
        acc = 0
        for i in range(lim):
            k = op_k[i]
            if not op_is_put[i]:
                val = cache.get(k)
                if val is None:
                    acc = (acc * 3 + 1) % MOD
                else:
                    acc = (acc * 3 + val) % MOD
                    cache.move_to_end(k)
            else:
                v = op_v[i]
                if k in cache:
                    cache[k] = v
                    cache.move_to_end(k)
                else:
                    if len(cache) >= 128:
                        cache.popitem(last=False)
                    cache[k] = v
        return acc

    return _run
