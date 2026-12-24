# Imperative native Python implementation; preparation is outside the timed action.


_ESC_TABLE = str.maketrans({"\\": "\\\\", '"': '\\"', "\n": "\\n"})


def makeAction(size: int):
    names = [f'item_{i}\\"ok' if i % 7 == 0 else f"item_{i}" for i in range(size)]

    def _run(count: int) -> int:
        parts = ["["]
        for i in range(count):
            if i > 0:
                parts.append(",")
            parts.append('{"id":')
            parts.append(str(i))
            parts.append(',"name":"')
            parts.append(names[i].translate(_ESC_TABLE))
            parts.append('","active":')
            parts.append("true" if (i & 1) == 0 else "false")
            parts.append(',"tags":[')
            parts.append(str(i % 5))
            parts.append(",")
            parts.append(str((i * 3) % 11))
            parts.append(",")
            parts.append("null" if (i & 3) == 0 else '"std"')
            parts.append("]}")
        parts.append("]")
        out = "".join(parts)
        h = 0
        for ch in out:
            h = (h * 31 + ord(ch)) % 1000003
        return (len(out) * 17 + h) % 1000003

    return _run
