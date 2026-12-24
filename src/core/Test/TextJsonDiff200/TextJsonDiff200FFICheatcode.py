# Imperative native Python implementation; preparation is outside the timed action.


def _make_obj(variant: int, i: int):
    tag_str = "new" if (variant == 1 and i % 6 == 0) else "old"
    ver = 2 if (variant == 1 and i % 4 == 0) else 1
    meta_keys = ("tag", "ver")
    meta_vals = ((3, tag_str), (2, ver))

    keys: list[str] = []
    vals: list[tuple] = []
    if variant == 1 and i % 13 == 0:
        keys.append("extra")
        vals.append((2, i + 1))
    flag_add = 1 if i % 9 == 0 else 0
    keys.append("flag")
    vals.append((1, 1 if ((i + variant * flag_add) & 1) == 0 else 0))
    keys.append("id")
    vals.append((2, i))
    if variant == 0 and i % 11 == 0:
        keys.append("legacy")
        vals.append((0, 0))
    keys.append("meta")
    vals.append((4, (meta_keys, meta_vals)))
    score_add = 7 if i % 5 == 0 else 0
    keys.append("score")
    vals.append((2, (i * 13 + variant * score_add) % 500))
    return (tuple(keys), tuple(vals))


def _jval_eq(a, b) -> bool:
    t = a[0]
    if t != b[0]:
        return False
    if t == 0:
        return True
    if t <= 3:
        return a[1] == b[1]
    ak, av = a[1]
    bk, bv = b[1]
    n = len(ak)
    if n != len(bk):
        return False
    for i in range(n):
        if ak[i] != bk[i] or not _jval_eq(av[i], bv[i]):
            return False
    return True


def _lookup_idx(keys: tuple[str, ...], n: int, key: str) -> int:
    lo = 0
    hi = n - 1
    while lo <= hi:
        mid = (lo + hi) >> 1
        mk = keys[mid]
        if mk == key:
            return mid
        if mk < key:
            lo = mid + 1
        else:
            hi = mid - 1
    return -1


def makeAction(size: int):
    lefts = [_make_obj(0, i) for i in range(size)]
    rights = [_make_obj(1, i) for i in range(size)]

    def _run(count: int) -> int:
        p_tag: list[int] = []
        p_vtag: list[int] = []
        p_viv: list[int] = []
        p_sub: list[int] = []
        p_nsub: list[int] = []

        def diff_obj(a_obj, b_obj) -> tuple[int, int]:
            ak, av = a_obj
            bk, bv = b_obj
            an = len(ak)
            bn = len(bk)

            t_tag: list[int] = []
            t_vtag: list[int] = []
            t_viv: list[int] = []
            t_sub: list[int] = []
            t_nsub: list[int] = []

            for i in range(an):
                k = ak[i]
                bi = _lookup_idx(bk, bn, k)
                if bi < 0:
                    t_tag.append(1)
                    t_vtag.append(0)
                    t_viv.append(0)
                    t_sub.append(0)
                    t_nsub.append(0)
                else:
                    va = av[i]
                    vb = bv[bi]
                    if not _jval_eq(va, vb):
                        if va[0] == 4 and vb[0] == 4:
                            sub_start, sub_n = diff_obj(va[1], vb[1])
                            if sub_n > 0:
                                t_tag.append(3)
                                t_vtag.append(0)
                                t_viv.append(0)
                                t_sub.append(sub_start)
                                t_nsub.append(sub_n)
                        else:
                            vt = vb[0]
                            t_tag.append(2)
                            t_vtag.append(vt)
                            t_viv.append(vb[1] if (vt == 1 or vt == 2) else 0)
                            t_sub.append(0)
                            t_nsub.append(0)

            for i in range(bn):
                if _lookup_idx(ak, an, bk[i]) < 0:
                    t_tag.append(0)
                    t_vtag.append(0)
                    t_viv.append(0)
                    t_sub.append(0)
                    t_nsub.append(0)

            start = len(p_tag)
            nt = len(t_tag)
            p_tag.extend(t_tag)
            p_vtag.extend(t_vtag)
            p_viv.extend(t_viv)
            p_sub.extend(t_sub)
            p_nsub.extend(t_nsub)
            return (start, nt)

        def score_patch(idx: int) -> int:
            t = p_tag[idx]
            if t == 0:
                return 3
            if t == 1:
                return 5
            if t == 2:
                vt = p_vtag[idx]
                if vt == 2:
                    return 7 + (p_viv[idx] % 19)
                if vt == 1:
                    return 11 if p_viv[idx] != 0 else 13
                return 17
            acc = 1
            sub = p_sub[idx]
            end = sub + p_nsub[idx]
            for j in range(sub, end):
                acc = (acc * 3 + score_patch(j)) % 1000003
            return acc

        total = 0
        for i in range(count):
            p_tag.clear()
            p_vtag.clear()
            p_viv.clear()
            p_sub.clear()
            p_nsub.clear()
            start, nt = diff_obj(lefts[i], rights[i])
            for k in range(start, start + nt):
                total = (total * 7 + score_patch(k)) % 1000003
        return total

    return _run
