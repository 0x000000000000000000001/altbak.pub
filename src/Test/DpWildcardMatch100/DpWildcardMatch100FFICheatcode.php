<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $n = $size > 0 ? (int)$size : 0;
        $txts = [];
        $pats = [];
        for ($s = 0; $s < $n; $s++) {
            $txt = [];
            for ($i = 0; $i < 100; $i++) {
                $txt[$i] = 2 + (($i * 3 + $s) % 4);
            }
            $pat = [];
            for ($j = 0; $j < 66; $j++) {
                if ($j === 65 || ($j % 11) === 0) {
                    $pat[$j] = 0;
                } elseif (($j % 7) === 0) {
                    $pat[$j] = 1;
                } else {
                    $extra = (($s % 3) === 0 && $j === 50) ? 1 : 0;
                    $pat[$j] = 2 + (($j * 3 + $s + $extra) % 4);
                }
            }
            $txts[$s] = $txt;
            $pats[$s] = $pat;
        }

        return function ($count) use ($txts, $pats, $n) {
            $k = $count < 0 ? 0 : ($count > $n ? $n : (int)$count);
            $acc = 0;
            $emptyRow = \array_fill(0, 67, false);
            for ($s = 0; $s < $k; $s++) {
                $t = $txts[$s];
                $p = $pats[$s];
                $prev = $emptyRow;
                $curr = $emptyRow;
                $prev[0] = true;
                for ($j = 1; $j <= 66 && $p[$j - 1] === 0; $j++) {
                    $prev[$j] = true;
                }
                for ($i = 1; $i <= 100; $i++) {
                    $curr[0] = false;
                    $tc = $t[$i - 1];
                    $left = false;
                    for ($j = 1; $j <= 66; $j++) {
                        $pc = $p[$j - 1];
                        if ($pc === 0) {
                            $ok = $prev[$j] || $left;
                        } elseif ($pc === 1 || $pc === $tc) {
                            $ok = $prev[$j - 1];
                        } else {
                            $ok = false;
                        }
                        $curr[$j] = $ok;
                        $left = $ok;
                    }
                    $tmp = $prev;
                    $prev = $curr;
                    $curr = $tmp;
                }
                $acc = ((($acc * 2 + ($prev[66] ? 1 : 0)) << 32) >> 32);
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
