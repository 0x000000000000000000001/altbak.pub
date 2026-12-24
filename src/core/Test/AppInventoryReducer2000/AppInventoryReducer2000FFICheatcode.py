# Imperative native Python implementation; preparation is outside the timed action.

MOD = 1000003


def makeAction(size: int):
    a_tag = [0] * size
    a_a = [0] * size
    a_b = [0] * size
    a_c = [0] * size
    a_d = [0] * size
    a_s = [""] * size
    for i in range(size):
        if i < 64:
            a_tag[i] = 0
            a_a[i] = i
            a_b[i] = 100 + ((i * 37) % 900)
            a_c[i] = i % 6
            a_d[i] = i & 15
            a_s[i] = f"sku_{i}"
        else:
            sku = (i * 23 + 7) & 63
            m = i % 10
            if m == 0:
                a_tag[i] = 1
                a_a[i] = sku
                a_b[i] = 1 + (i % 12)
            elif m == 1:
                a_tag[i] = 2
                a_a[i] = sku
                a_b[i] = 1 + (i % 7)
            elif m == 2:
                a_tag[i] = 3
                a_a[i] = sku
                a_b[i] = 1 + (i % 5)
            elif m == 3:
                a_tag[i] = 4
                a_a[i] = sku
                a_b[i] = 1 + (i & 3)
            elif m == 4:
                a_tag[i] = 5
                a_a[i] = sku
                a_b[i] = 120 + ((i * 19) % 800)
            elif m == 5:
                a_tag[i] = 6
                a_a[i] = sku
                a_b[i] = (i * 5) & 15
            elif m == 6:
                a_tag[i] = 7
                a_a[i] = sku
                a_s[i] = f"rn_{i % 31}"
            elif m == 7:
                a_tag[i] = 2
                a_a[i] = sku
                a_b[i] = 2
            elif m == 8:
                if i % 40 == 8:
                    a_tag[i] = 8
                    a_a[i] = i % 6
                    a_b[i] = 5
                else:
                    a_tag[i] = 1
                    a_a[i] = sku
                    a_b[i] = 3
            else:
                a_tag[i] = 9
                a_a[i] = i % 97

    def _run(count: int) -> int:
        sku_to_idx: dict[int, int] = {}
        skus: list[int] = []
        qty: list[int] = []
        res: list[int] = []
        price: list[int] = []
        bin_arr: list[int] = []
        cat: list[int] = []
        name: list[str] = []
        item_count = 0
        rev = 0
        aud = 0

        for i in range(count):
            t = a_tag[i]
            if t == 0:
                k = a_a[i]
                idx = sku_to_idx.get(k)
                if idx is None:
                    idx = item_count
                    item_count += 1
                    sku_to_idx[k] = idx
                    skus.append(k)
                    qty.append(10)
                    res.append(0)
                    price.append(a_b[i])
                    cat.append(a_c[i])
                    bin_arr.append(a_d[i])
                    name.append(a_s[i])
                else:
                    qty[idx] = 10
                    res[idx] = 0
                    price[idx] = a_b[i]
                    cat[idx] = a_c[i]
                    bin_arr[idx] = a_d[i]
                    name[idx] = a_s[i]
            elif t == 1:
                idx = sku_to_idx.get(a_a[i])
                if idx is not None:
                    qty[idx] += a_b[i]
            elif t == 2:
                idx = sku_to_idx.get(a_a[i])
                if idx is not None:
                    avail = qty[idx] - res[idx]
                    d = a_b[i]
                    sold = avail if avail < d else d
                    if sold > 0:
                        qty[idx] -= sold
                        rev = (rev + sold * price[idx]) % MOD
            elif t == 3:
                idx = sku_to_idx.get(a_a[i])
                if idx is not None:
                    av = qty[idx] - res[idx]
                    d = a_b[i]
                    res[idx] += d if d < av else av
            elif t == 4:
                idx = sku_to_idx.get(a_a[i])
                if idx is not None:
                    r = res[idx]
                    d = a_b[i]
                    res[idx] -= d if d < r else r
            elif t == 5:
                idx = sku_to_idx.get(a_a[i])
                if idx is not None:
                    price[idx] = a_b[i]
            elif t == 6:
                idx = sku_to_idx.get(a_a[i])
                if idx is not None:
                    bin_arr[idx] = a_b[i]
            elif t == 7:
                idx = sku_to_idx.get(a_a[i])
                if idx is not None:
                    name[idx] = a_s[i]
            elif t == 8:
                target_cat = a_a[i]
                mult = 100 - a_b[i]
                for j in range(item_count):
                    if cat[j] == target_cat:
                        np = (price[j] * mult) // 100
                        price[j] = 10 if np < 10 else np
            else:
                aud = (aud + a_a[i] + item_count) % MOD

        order = list(range(item_count))
        order.sort(key=skus.__getitem__)
        sh = 0
        for idx in order:
            sh = (sh * 7 + qty[idx] * 3 + res[idx] + price[idx] + bin_arr[idx]) % MOD
        return (rev + aud * 13 + sh) % MOD

    return _run
