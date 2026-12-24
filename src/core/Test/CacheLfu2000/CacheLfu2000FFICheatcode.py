# Imperative native Python implementation; preparation is outside the timed action.

MOD = 1000003


def makeAction(size: int):
    n0 = size if size > 0 else 0
    op_is_put = [1 if i % 3 == 0 else 0 for i in range(n0)]
    op_k = [(i * 29 + 7) % 180 for i in range(n0)]
    op_v = [(i * 13 + 3) % 997 for i in range(n0)]

    def _run(count: int) -> int:
        lim = 0 if count < 0 else (n0 if count > n0 else count)
        item_k = [0] * 128
        item_v = [0] * 128
        item_freq = [0] * 128
        item_tick = [0] * 128
        key_pos: dict[int, int] = {}

        def _sift_down(sz: int, i: int) -> None:
            while True:
                l = (i << 1) + 1
                if l >= sz:
                    break
                s = l
                r = l + 1
                if r < sz and (
                    item_freq[r] < item_freq[l]
                    or (item_freq[r] == item_freq[l] and item_tick[r] < item_tick[l])
                ):
                    s = r
                if item_freq[s] < item_freq[i] or (
                    item_freq[s] == item_freq[i] and item_tick[s] < item_tick[i]
                ):
                    ki = item_k[i]
                    ks = item_k[s]
                    item_k[i], item_k[s] = ks, ki
                    item_v[i], item_v[s] = item_v[s], item_v[i]
                    item_freq[i], item_freq[s] = item_freq[s], item_freq[i]
                    item_tick[i], item_tick[s] = item_tick[s], item_tick[i]
                    key_pos[ks] = i
                    key_pos[ki] = s
                    i = s
                else:
                    break

        def _sift_up(i: int) -> None:
            while i > 0:
                p = (i - 1) >> 1
                if item_freq[i] < item_freq[p] or (
                    item_freq[i] == item_freq[p] and item_tick[i] < item_tick[p]
                ):
                    ki = item_k[i]
                    kp = item_k[p]
                    item_k[i], item_k[p] = kp, ki
                    item_v[i], item_v[p] = item_v[p], item_v[i]
                    item_freq[i], item_freq[p] = item_freq[p], item_freq[i]
                    item_tick[i], item_tick[p] = item_tick[p], item_tick[i]
                    key_pos[kp] = i
                    key_pos[ki] = p
                    i = p
                else:
                    break

        sz = 0
        clk = 0
        acc = 0

        for i in range(lim):
            k = op_k[i]
            found = key_pos.get(k)
            if not op_is_put[i]:
                if found is None:
                    acc = (acc * 5 + 1) % MOD
                    continue
                acc = (acc * 5 + item_v[found]) % MOD
                clk += 1
                item_freq[found] += 1
                item_tick[found] = clk
                _sift_down(sz, found)
            else:
                clk += 1
                v = op_v[i]
                if found is not None:
                    item_v[found] = v
                    item_freq[found] += 1
                    item_tick[found] = clk
                    _sift_down(sz, found)
                elif sz >= 128:
                    del key_pos[item_k[0]]
                    item_k[0] = k
                    item_v[0] = v
                    item_freq[0] = 1
                    item_tick[0] = clk
                    key_pos[k] = 0
                    _sift_down(sz, 0)
                else:
                    idx = sz
                    sz += 1
                    item_k[idx] = k
                    item_v[idx] = v
                    item_freq[idx] = 1
                    item_tick[idx] = clk
                    key_pos[k] = idx
                    _sift_up(idx)
        return acc

    return _run
