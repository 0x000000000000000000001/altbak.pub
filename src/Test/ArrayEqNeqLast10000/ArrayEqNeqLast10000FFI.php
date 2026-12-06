<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $left = [];
        $right = [];
        for ($i = 0; $i < $size; $i++) {
            $left[] = $i + 1;
            $right[] = $i + 1;
        }
        if ($size > 0) {
            $right[$size - 1] = $size + 1;
        }
        $eqArray = function ($equal, $xs, $ys) {
            $len = \count($xs);
            if ($len !== \count($ys)) {
                return false;
            }
            for ($i = 0; $i < $len; $i++) {
                if (!$equal($xs[$i], $ys[$i])) {
                    return false;
                }
            }
            return true;
        };
        return function ($count) use ($left, $right, $eqArray) {
            $leftSlice = $count === \count($left) ? $left : \array_slice($left, 0, $count);
            $rightSlice = $count === \count($right) ? $right : \array_slice($right, 0, $count);
            return $eqArray(function ($a, $b) {
                return $a === $b;
            }, $leftSlice, $rightSlice) ? 1 : 0;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
