<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $len = $size > 0 ? (int)$size : 0;
        $a = [];
        $b = [];
        $c = [];
        for ($i = 0; $i < $len; $i++) {
            $a[$i] = 97 + (($i * 5 + 7) % 13);
            $b[$i] = 97 + (($i * 9 + 7) % 13);
            $c[$i] = 97 + (($i * 11 + 7) % 13);
        }

        return function ($count) use ($a, $b, $c, $len) {
            $k = $count < 0 ? 0 : ($count > $len ? $len : (int)$count);
            $prev = \array_fill(0, $k + 1, 0);
            $curr = \array_fill(0, $k + 1, 0);

            $editDist = static function (array $x, array $y, int $m, array &$buf0, array &$buf1): int {
                for ($j = 0; $j <= $m; $j++) {
                    $buf0[$j] = $j;
                }
                for ($i = 1; $i <= $m; $i++) {
                    $buf1[0] = $i;
                    $ca = $x[$i - 1];
                    $left = $i;
                    for ($j = 1; $j <= $m; $j++) {
                        $diag = $buf0[$j - 1];
                        if ($ca === $y[$j - 1]) {
                            $cost = $diag;
                        } else {
                            $up = $buf0[$j];
                            $mn = $diag < $up ? $diag : $up;
                            if ($left < $mn) {
                                $mn = $left;
                            }
                            $cost = $mn + 1;
                        }
                        $buf1[$j] = $cost;
                        $left = $cost;
                    }
                    $tmp = $buf0;
                    $buf0 = $buf1;
                    $buf1 = $tmp;
                }
                return $buf0[$m];
            };

            $d1 = $editDist($a, $b, $k, $prev, $curr);
            $d2 = $editDist($b, $c, $k, $prev, $curr);
            $d3 = $editDist($a, $c, $k, $prev, $curr);
            $res = $d1 * 10000 + $d2 * 100 + $d3;
            return (($res << 32) >> 32);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
