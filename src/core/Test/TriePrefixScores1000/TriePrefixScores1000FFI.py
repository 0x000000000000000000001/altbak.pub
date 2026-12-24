# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce


def _i32(x: int) -> int:
    return ((x + 0x80000000) & 0xFFFFFFFF) - 0x80000000


def _peek_or(idx: int, arr: list[int]) -> int:
    return arr[idx] if 0 <= idx < len(arr) else 0


def _poke(idx: int, val: int, arr: list[int]) -> None:
    if 0 <= idx < len(arr):
        arr[idx] = val


def _insert_word(
    pos: int,
    wlen: int,
    word: tuple[int, ...],
    node: int,
    next_node: int,
    children: list[int],
    counts: list[int],
) -> int:
    if pos >= wlen:
        return next_node
    ch = word[pos] if 0 <= pos < wlen else 0
    slot = node * 8 + ch
    nxt = _peek_or(slot, children)
    if nxt == -1:
        allocated = next_node
        _poke(slot, allocated, children)
        _poke(allocated, 1, counts)
        return _insert_word(pos + 1, wlen, word, allocated, next_node + 1, children, counts)
    c = _peek_or(nxt, counts)
    _poke(nxt, c + 1, counts)
    return _insert_word(pos + 1, wlen, word, nxt, next_node, children, counts)


def _score_word(
    pos: int,
    wlen: int,
    word: tuple[int, ...],
    node: int,
    acc: int,
    children: list[int],
    counts: list[int],
) -> int:
    if pos >= wlen:
        return acc
    ch = word[pos] if 0 <= pos < wlen else 0
    nxt = _peek_or(node * 8 + ch, children)
    if nxt == -1:
        return acc
    c = _peek_or(nxt, counts)
    return _score_word(pos + 1, wlen, word, nxt, acc + c, children, counts)


def _run_st(f):
    return f()


def _trie_scores(words: tuple[tuple[int, ...], ...]) -> int:
    def compute() -> int:
        max_nodes = 6000
        children = [-1] * (max_nodes * 8)
        counts = [0] * max_nodes
        reduce(
            lambda next_node, w: _insert_word(0, len(w), w, 0, next_node, children, counts),
            words,
            1,
        )
        return reduce(
            lambda acc, w: (acc * 7 + _score_word(0, len(w), w, 0, 0, children, counts)) % 1000003,
            words,
            0,
        )

    return _run_st(compute)


def makeAction(size: int):
    words = tuple(
        tuple((i * (j + 3) + j * 5 + 1) % 8 for j in range(4 + (i % 5)))
        for i in range(size)
    )

    def _run(count: int) -> int:
        selected = words if count == len(words) else words[:count]
        return _i32(_trie_scores(selected))

    return _run
