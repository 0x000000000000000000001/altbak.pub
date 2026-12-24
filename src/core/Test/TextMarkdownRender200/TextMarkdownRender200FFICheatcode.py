# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    lines = []
    for i in range(size):
        m = i % 5
        if m == 0:
            lines.append(f"# Section {i} with `code_{i}`")
        elif m == 1:
            lines.append(f"## Sub **bold{i}** item")
        elif m == 2:
            lines.append(f"- bullet `k{i}` and **val{i}**")
        elif m == 3:
            lines.append(f"### Note {i}")
        else:
            lines.append(f"Plain text line {i} with `inline` and **emphasis** end.")
    doc = "\n".join(lines)

    def _run(_count: int) -> int:
        parts: list[str] = []
        p = 0
        dlen = len(doc)
        first = True
        while p < dlen:
            nl = doc.find("\n", p)
            if nl < 0:
                nl = dlen
            if not first:
                parts.append("\n")
            first = False
            llen = nl - p
            close = "</p>"
            start = p
            if llen >= 3 and doc[p] == "#" and doc[p + 1] == "#" and doc[p + 2] == "#":
                parts.append("<h3>")
                close = "</h3>"
                start = p + 4
            elif llen >= 2 and doc[p] == "#" and doc[p + 1] == "#":
                parts.append("<h2>")
                close = "</h2>"
                start = p + 3
            elif llen >= 1 and doc[p] == "#":
                parts.append("<h1>")
                close = "</h1>"
                start = p + 2
            elif llen >= 2 and doc[p] == "-" and doc[p + 1] == " ":
                parts.append("<li>")
                close = "</li>"
                start = p + 2
            else:
                parts.append("<p>")

            i = start
            lit_start = start
            while i < nl:
                c = doc[i]
                if c == "`":
                    if i > lit_start:
                        parts.append(doc[lit_start:i])
                    e = doc.find("`", i + 1, nl)
                    if e < 0:
                        e = nl
                    parts.append("<code>")
                    parts.append(doc[i + 1 : e])
                    parts.append("</code>")
                    i = e + 1
                    lit_start = i
                elif c == "*" and i + 1 < nl and doc[i + 1] == "*":
                    if i > lit_start:
                        parts.append(doc[lit_start:i])
                    e = doc.find("*", i + 2, nl)
                    if e < 0:
                        e = nl
                    parts.append("<strong>")
                    parts.append(doc[i + 2 : e])
                    parts.append("</strong>")
                    i = e + 2
                    lit_start = i
                else:
                    i += 1
            if lit_start < nl:
                parts.append(doc[lit_start:nl])
            parts.append(close)
            p = nl + 1

        out = "".join(parts)
        h = 0
        for ch in out:
            h = (h * 31 + ord(ch)) % 1000003
        return (len(out) * 13 + h) % 1000003

    return _run
