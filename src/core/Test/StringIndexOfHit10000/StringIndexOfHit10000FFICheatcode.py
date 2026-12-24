# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    fixture = "a" * size + "needle"

    def _run(count: int) -> int:
        text = fixture if count == size else fixture[:count] + "needle"
        return text.find("needle")

    return _run
