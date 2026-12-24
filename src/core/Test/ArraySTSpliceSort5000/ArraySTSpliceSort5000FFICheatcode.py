# Imperative native Python implementation; preparation is outside the timed action.

MOD = 1000003


def makeAction(size: int):
    xs = [(i * 79 + 17) % 5000 for i in range(size)]

    def _run(count: int) -> int:
        st = xs[:count]
        for i in range(50):
            idx = i * 50
            st[idx : idx + 2] = (idx + 1, idx + 2, idx + 3)
        n = len(st)
        s = n - 5 if n >= 5 else 0
        st[s : s + 2] = (999, 998)
        st.append(777)
        for i in range(500):
            st[i * 7] = (i * 53 + 11) % 1000
        st.append(42)
        st.sort()
        acc = 0
        for x in st:
            acc = (acc * 3 + x) % MOD
        return acc

    return _run
