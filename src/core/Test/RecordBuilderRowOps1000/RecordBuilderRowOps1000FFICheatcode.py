# Imperative native Python implementation; preparation is outside the timed action.

from typing import Callable


def makeAction(_size: int) -> Callable[[int], int]:
    base_a = 10
    base_b = "alpha"
    base_c = 99

    def _run(count: int) -> int:
        acc = 0
        for i in range(count):
            built = {"a": base_a + i, "b": base_b, "count": base_c, "extra": i * 3 + 1, "tag": "v1"}
            exp = {"a": base_a + i, "b": base_b, "count": base_c, "extra": i * 3 + 1, "tag": "v1"}
            eq = (
                1
                if (
                    built["a"] == exp["a"]
                    and built["b"] == exp["b"]
                    and built["count"] == exp["count"]
                    and built["extra"] == exp["extra"]
                    and built["tag"] == exp["tag"]
                )
                else 0
            )
            acc = (acc + built["a"] + built["extra"] + eq) % 1000003
        return acc

    return _run
