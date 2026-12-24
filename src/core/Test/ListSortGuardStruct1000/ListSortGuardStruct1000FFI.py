# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce
from typing import NamedTuple


class _Item(NamedTuple):
    id: int
    name: str
    weight: int
    tag: int
    deps: tuple[int, ...]


def _make_deps(i: int) -> tuple[int, ...]:
    if i == 0:
        return ()
    if i == 1:
        return (0,)
    if i < 5:
        return (i - 1, i - 2)
    return (i - 1, i - 2, (i * 7) % i, (i * 13 + 1) % i)


def makeAction(size: int):
    items = tuple(
        _Item(
            id=i,
            name=f"mod_{i}",
            weight=(i * 17 + 3) % 97,
            tag=i % 7,
            deps=_make_deps(i),
        )
        for i in range(size)
    )

    def _run(count: int) -> int:
        visited = bytearray(count)
        stk: list[int | _Item] = list(range(count - 1, -1, -1))
        sorted_items: list[_Item] = []
        while stk:
            top = stk.pop()
            if not isinstance(top, int):
                sorted_items.append(top)
            elif 0 <= top < count and not visited[top]:
                visited[top] = 1
                it = items[top]
                stk.append(it)
                for dep in reversed(it.deps):
                    stk.append(dep)
        return reduce(
            lambda acc, it: (acc * 31 + it.id * 7 + it.weight + it.tag) % 1000003,
            sorted_items,
            0,
        )

    return _run
