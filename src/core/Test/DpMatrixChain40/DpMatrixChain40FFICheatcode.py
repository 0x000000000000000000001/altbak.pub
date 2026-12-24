# Imperative native Python implementation; preparation is outside the timed action.

MOD = 1000003


def makeAction(size: int):
    max_n = size if size > 0 else 0
    dims = [5 + ((i * 17 + 11) % 43) for i in range(max_n + 1)]

    def _run(count: int) -> int:
        n = 0 if count < 0 else (max_n if count > max_n else count)
        if n <= 1:
            return 0
        dp = [0] * (n * n)
        for cl in range(2, n + 1):
            max_i = n - cl
            for i in range(max_i + 1):
                j = i + cl - 1
                best = 1000000000
                di = dims[i]
                dj1 = dims[j + 1]
                row_i = i * n
                for k in range(i, j):
                    cost = dp[row_i + k] + dp[(k + 1) * n + j] + di * dims[k + 1] * dj1
                    if cost < best:
                        best = cost
                dp[row_i + j] = best
        return dp[n - 1] % MOD

    return _run
