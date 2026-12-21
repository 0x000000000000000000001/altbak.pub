<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $alpha = ['a', 'b', 'c', 'd'];
        $n0 = $size > 0 ? (int)$size : 0;
        $words = [];
        for ($i = 0; $i < $n0; $i++) {
            if ((($i * 7 + 3) % 10) < 7 || $i === 0 || $i === $n0 - 1) {
                $words[] = $alpha[($i >> 6) & 3]
                    . $alpha[($i >> 4) & 3]
                    . $alpha[($i >> 2) & 3]
                    . $alpha[$i & 3];
            }
        }
        $totalWords = \count($words);

        return function ($count) use ($words, $totalWords, $alpha) {
            $nw = $totalWords;
            if ($count > 0 && $count < $nw) {
                $nw = (int)$count;
            } elseif ($count <= 0) {
                return 0;
            }

            $dict = [];
            $dist = \array_fill(0, $nw, -1);
            for ($i = 0; $i < $nw; $i++) {
                $dict[$words[$i]] = $i;
            }

            $q = [];
            $qh = 0;
            $qt = 0;
            if (isset($dict['aaaa'])) {
                $start = $dict['aaaa'];
                $dist[$start] = 0;
                $q[$qt++] = $start;
            }

            while ($qh < $qt) {
                $u = $q[$qh++];
                $cand = $words[$u];
                $nextD = $dist[$u] + 1;
                for ($pos = 0; $pos < 4; $pos++) {
                    $orig = $cand[$pos];
                    for ($c = 0; $c < 4; $c++) {
                        $ch = $alpha[$c];
                        if ($ch === $orig) {
                            continue;
                        }
                        $cand[$pos] = $ch;
                        if (isset($dict[$cand])) {
                            $v = $dict[$cand];
                            if ($dist[$v] < 0) {
                                $dist[$v] = $nextD;
                                $q[$qt++] = $v;
                            }
                        }
                    }
                    $cand[$pos] = $orig;
                }
            }

            $total = 0;
            for ($i = 0; $i < $nw; $i++) {
                if ($dist[$i] >= 0) {
                    $total = ($total * 31 + $dist[$i] + 1) % 1000003;
                }
            }
            return (($total << 32) >> 32);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
