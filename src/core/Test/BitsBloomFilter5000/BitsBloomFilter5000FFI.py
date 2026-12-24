# FP-style native Python implementation; preparation is outside the timed action.


def _h1(x: int) -> int:
    return ((x * 26543 + 17) ^ ((x & 0xFFFFFFFF) >> 4)) & 16383


def _h2(x: int) -> int:
    return ((x * 15973 + 97) ^ ((x & 0xFFFFFFFF) >> 6)) & 16383


def _h3(x: int) -> int:
    return ((x * 31337 + 53) ^ ((x & 0xFFFFFFFF) >> 3)) & 16383


def _set_bit(pos: int, words: list[int]) -> None:
    w_idx = pos >> 4
    mask = 1 << (pos & 15)
    words[w_idx] |= mask


def _get_bit(pos: int, words: list[int]) -> bool:
    w_idx = pos >> 4
    mask = 1 << (pos & 15)
    return (words[w_idx] & mask) != 0


def _query_step(limit: int, words: list[int], st: tuple[int, int]):
    i, hits = st
    if i >= limit:
        return True, hits
    b1 = _get_bit(_h1(i), words)
    b2 = _get_bit(_h2(i), words) if b1 else False
    b3 = _get_bit(_h3(i), words) if b2 else False
    return False, (i + 1, hits + 1 if b3 else hits)


def _run_bloom(n: int) -> int:
    words = [0] * 1024
    for i in range(n):
        key = i * 2
        _set_bit(_h1(key), words)
        _set_bit(_h2(key), words)
        _set_bit(_h3(key), words)
    limit = n * 2
    st = (0, 0)
    while True:
        done, res = _query_step(limit, words, st)
        if done:
            return res
        st = res


def makeAction(_size: int):
    def _run(count: int) -> int:
        return _run_bloom(count)

    return _run
