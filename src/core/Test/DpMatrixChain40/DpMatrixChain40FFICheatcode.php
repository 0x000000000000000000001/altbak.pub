<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $maxN = $size > 0 ? (int)$size : 0;
        $dims = [];
        for ($i = 0; $i <= $maxN; $i++) {
            $dims[$i] = 5 + (($i * 17 + 11) % 43);
        }

        return function ($count) use ($dims, $maxN) {
            $n = $count < 0 ? 0 : ($count > $maxN ? $maxN : (int)$count);
            if ($n <= 1) {
                return 0;
            }
            $dp = \array_fill(0, $n * $n, 0);
            for ($cl = 2; $cl <= $n; $cl++) {
                $maxI = $n - $cl;
                for ($i = 0; $i <= $maxI; $i++) {
                    $j = $i + $cl - 1;
                    $best = 1000000000;
                    $di = $dims[$i];
                    $dj1 = $dims[$j + 1];
                    $rowI = $i * $n;
                    for ($k = $i; $k < $j; $k++) {
                        $cost = $dp[$rowI + $k] + $dp[($k + 1) * $n + $j] + $di * $dims[$k + 1] * $dj1;
                        if ($cost < $best) {
                            $best = $cost;
                        }
                    }
                    $dp[$rowI + $j] = $best;
                }
            }
            $mod = (($dp[$n - 1] % 1000003) + 1000003) % 1000003;
            return (($mod << 32) >> 32);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
