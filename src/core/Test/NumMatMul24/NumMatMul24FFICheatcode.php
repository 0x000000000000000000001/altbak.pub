<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $total = $size * $size;
        $a = [];
        $b = [];
        for ($i = 0; $i < $total; $i++) {
            $a[$i] = (float)(($i * 13 + 5) % 23) * 0.25;
            $b[$i] = (float)(($i * 19 + 7) % 29) * 0.25;
        }
        $aRows = [];
        $bRows = [];
        for ($r = 0; $r < $size; $r++) {
            $aRows[$r] = \array_slice($a, $r * $size, $size);
            $bRows[$r] = \array_slice($b, $r * $size, $size);
        }
        return function ($count) use ($size, $a, $b, $aRows, $bRows) {
            $s = 0.0;
            if ($count === $size) {
                $zeroRow = \array_fill(0, $count, 0.0);
                for ($i = 0; $i < $count; $i++) {
                    $cRow = $zeroRow;
                    $aRow = $aRows[$i];
                    for ($k = 0; $k < $count; $k++) {
                        $aik = $aRow[$k];
                        $bRow = $bRows[$k];
                        for ($j = 0; $j < $count; $j++) {
                            $cRow[$j] += $aik * $bRow[$j];
                        }
                    }
                    for ($j = 0; $j < $count; $j++) {
                        $s += $cRow[$j];
                    }
                }
            } else {
                $zeroRow = \array_fill(0, $count, 0.0);
                for ($i = 0; $i < $count; $i++) {
                    $cRow = $zeroRow;
                    $rowI = $i * $count;
                    for ($k = 0; $k < $count; $k++) {
                        $aik = $a[$rowI + $k];
                        $rowK = $k * $count;
                        for ($j = 0; $j < $count; $j++) {
                            $cRow[$j] += $aik * $b[$rowK + $j];
                        }
                    }
                    for ($j = 0; $j < $count; $j++) {
                        $s += $cRow[$j];
                    }
                }
            }
            $r = ((int)\floor($s * 10.0)) % 1000003;
            if ($r < 0) {
                $r += 1000003;
            }
            return (($r << 32) >> 32);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
