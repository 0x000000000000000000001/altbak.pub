# FP-style native Python implementation; preparation is outside the timed action.

from dataclasses import dataclass
from functools import reduce


@dataclass(frozen=True, slots=True)
class _Inline:
    tag: int
    s: str


@dataclass(frozen=True, slots=True)
class _Block:
    tag: int
    xs: tuple[_Inline, ...]
    lvl: int = 0


def _find_char(s: str, ch: str, i: int, n: int) -> int:
    while i < n:
        if s[i] == ch:
            return i
        i += 1
    return n


def _parse_inlines(s: str) -> tuple[_Inline, ...]:
    n = len(s)
    acc: list[_Inline] = []
    buf: list[str] = []
    i = 0
    while i < n:
        c = s[i]
        if c == "`":
            end = _find_char(s, "`", i + 1, n)
            if buf:
                acc.append(_Inline(0, "".join(buf)))
                buf = []
            acc.append(_Inline(1, s[i + 1 : end]))
            i = end + 1
        elif c == "*" and i + 1 < n and s[i + 1] == "*":
            end = _find_char(s, "*", i + 2, n)
            if buf:
                acc.append(_Inline(0, "".join(buf)))
                buf = []
            acc.append(_Inline(2, s[i + 2 : end]))
            i = end + 2
        else:
            buf.append(c)
            i += 1
    if buf:
        acc.append(_Inline(0, "".join(buf)))
    return tuple(acc)


def _parse_line(line: str) -> _Block:
    ln = len(line)
    if ln >= 3 and line.startswith("###"):
        return _Block(0, _parse_inlines(line[4:] if ln > 4 else ""), lvl=3)
    if ln >= 2 and line.startswith("##"):
        return _Block(0, _parse_inlines(line[3:] if ln > 3 else ""), lvl=2)
    if ln >= 1 and line[0] == "#":
        return _Block(0, _parse_inlines(line[2:] if ln > 2 else ""), lvl=1)
    if ln >= 2 and line.startswith("- "):
        return _Block(1, _parse_inlines(line[2:]))
    return _Block(2, _parse_inlines(line))


def _render_inline(node: _Inline) -> str:
    if node.tag == 0:
        return node.s
    if node.tag == 1:
        return f"<code>{node.s}</code>"
    return f"<strong>{node.s}</strong>"


def _render_block(block: _Block) -> str:
    inner = "".join(map(_render_inline, block.xs))
    if block.tag == 0:
        tag = f"h{block.lvl}"
        return f"<{tag}>{inner}</{tag}>"
    if block.tag == 1:
        return f"<li>{inner}</li>"
    return f"<p>{inner}</p>"


def _hash_str(s: str) -> int:
    return reduce(lambda acc, ch: (acc * 31 + ord(ch)) % 1000003, s, 0)


def _mk_line(i: int) -> str:
    m = i % 5
    if m == 0:
        return f"# Section {i} with `code_{i}`"
    if m == 1:
        return f"## Sub **bold{i}** item"
    if m == 2:
        return f"- bullet `k{i}` and **val{i}**"
    if m == 3:
        return f"### Note {i}"
    return f"Plain text line {i} with `inline` and **emphasis** end."


def makeAction(size: int):
    doc = "\n".join(_mk_line(i) for i in range(size))

    def _run(_count: int) -> int:
        html = "\n".join(_render_block(_parse_line(line)) for line in doc.split("\n"))
        return (len(html) * 13 + _hash_str(html)) % 1000003

    return _run
