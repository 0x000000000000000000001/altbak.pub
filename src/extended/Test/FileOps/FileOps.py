from pathlib import Path


def writeFileSync(path: str, content: str) -> None:
    p = Path(path)
    p.parent.mkdir(parents=True, exist_ok=True)
    p.write_text(content, encoding="utf-8")


def readFileSync(path: str) -> str:
    return Path(path).read_text(encoding="utf-8")


def loopE(n: int, action) -> None:
    for _ in range(n):
        action()
