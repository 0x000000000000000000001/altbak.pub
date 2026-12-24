# FP-style native Python implementation; preparation is outside the timed action.


def _index_of(pattern: str, text: str) -> int | None:
    pos = text.find(pattern)
    return None if pos < 0 else pos


def _from_maybe(fallback: int, maybe: int | None) -> int:
    return fallback if maybe is None else maybe


def makeAction(size: int):
    fixture = "a" * size + "needle"

    def _run(count: int) -> int:
        text = fixture if count == size else fixture[:count] + "needle"
        return _from_maybe(-1, _index_of("absent", text))

    return _run
