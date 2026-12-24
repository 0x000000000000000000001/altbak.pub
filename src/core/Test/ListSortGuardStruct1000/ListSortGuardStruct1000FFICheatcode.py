# Imperative native Python implementation; preparation is outside the timed action.


class _Item:
    __slots__ = ("id", "name", "weight", "tag", "deps")

    def __init__(self, idx: int, name: str, weight: int, tag: int, deps: list[int]) -> None:
        self.id = idx
        self.name = name
        self.weight = weight
        self.tag = tag
        self.deps = deps


def makeAction(size: int):
    items = []
    for i in range(size):
        if i == 0:
            deps = []
        elif i == 1:
            deps = [0]
        elif i < 5:
            deps = [i - 1, i - 2]
        else:
            deps = [i - 1, i - 2, (i * 7) % i, (i * 13 + 1) % i]
        items.append(_Item(i, f"mod_{i}", (i * 17 + 3) % 97, i % 7, deps))

    def _run(count: int) -> int:
        visited = bytearray(count)
        stk: list[int | _Item] = list(range(count - 1, -1, -1))
        acc = 0
        while stk:
            top = stk.pop()
            if not isinstance(top, int):
                acc = (acc * 31 + top.id * 7 + top.weight + top.tag) % 1000003
            elif 0 <= top < count and not visited[top]:
                visited[top] = 1
                it = items[top]
                stk.append(it)
                deps = it.deps
                for j in range(len(deps) - 1, -1, -1):
                    stk.append(deps[j])
        return acc

    return _run
