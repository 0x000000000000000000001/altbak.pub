<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $mod = function ($a, $b) {
            $r = $a % $b;
            return $r < 0 ? $r + $b : $r;
        };
        $runST = function ($f) {
            return $f();
        };
        $peekNum = function ($idx, &$arr) {
            return ($idx >= 0 && $idx < \count($arr)) ? $arr[$idx] : 0.0;
        };
        $pokeNum = function ($idx, $val, &$arr) {
            if ($idx >= 0 && $idx < \count($arr)) {
                $arr[$idx] = $val;
            }
        };

        $jLoop = null;
        $jLoop = function ($j, $n, $rowI, $rowK, $aik, &$b, &$c) use (&$jLoop, $peekNum, $pokeNum) {
            if ($j >= $n) {
                return;
            }
            $old = $peekNum($rowI + $j, $c);
            $pokeNum($rowI + $j, $old + $aik * $peekNum($rowK + $j, $b), $c);
            $jLoop($j + 1, $n, $rowI, $rowK, $aik, $b, $c);
        };

        $kLoop = null;
        $kLoop = function ($i, $k, $n, $rowI, &$a, &$b, &$c) use (&$kLoop, $peekNum, $jLoop) {
            if ($k >= $n) {
                return;
            }
            $aik = $peekNum($rowI + $k, $a);
            $jLoop(0, $n, $rowI, $k * $n, $aik, $b, $c);
            $kLoop($i, $k + 1, $n, $rowI, $a, $b, $c);
        };

        $iLoop = null;
        $iLoop = function ($i, $n, &$a, &$b, &$c) use (&$iLoop, $kLoop) {
            if ($i >= $n) {
                return;
            }
            $kLoop($i, 0, $n, $i * $n, $a, $b, $c);
            $iLoop($i + 1, $n, $a, $b, $c);
        };

        $sumMat = function ($total, &$c) use ($peekNum) {
            $acc = 0.0;
            for ($idx = 0; $idx < $total; $idx++) {
                $acc += $peekNum($idx, $c);
            }
            return $acc;
        };

        $matMul = function ($n, $a, $b) use ($runST, $iLoop, $sumMat) {
            return $runST(function () use ($n, $a, $b, $iLoop, $sumMat) {
                $c = \array_fill(0, $n * $n, 0.0);
                $iLoop(0, $n, $a, $b, $c);
                return $sumMat($n * $n, $c);
            });
        };

        $total = $size * $size;
        $a = [];
        $b = [];
        for ($i = 0; $i < $total; $i++) {
            $a[] = (float)$mod($i * 13 + 5, 23) * 0.25;
            $b[] = (float)$mod($i * 19 + 7, 29) * 0.25;
        }

        return function ($count) use ($a, $b, $matMul, $mod) {
            $ct = $count * $count;
            $sa = $ct === \count($a) ? $a : \array_slice($a, 0, $ct);
            $sb = $ct === \count($b) ? $b : \array_slice($b, 0, $ct);
            $s = $matMul($count, $sa, $sb);
            return (($mod((int)\floor($s * 10.0), 1000003) << 32) >> 32);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
