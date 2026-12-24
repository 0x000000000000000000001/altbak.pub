# Imperative native Python implementation (direct key count on record).


def runRowToListFFICheatcode(_limit: int) -> int:
    rec = {"a": 1, "b": "two", "c": True, "d": 4.0, "e": "five"}
    return len(rec)
