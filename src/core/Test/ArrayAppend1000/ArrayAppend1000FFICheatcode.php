<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $left = [];
        $right = [];
        for ($i = 0; $i < $size; $i++) {
            $left[] = $i + 1;
            $right[] = $size + $i + 1;
        }
        return function ($count) use ($left, $right) {
            $leftSlice = $count === \count($left) ? $left : \array_slice($left, 0, $count);
            $rightSlice = $count === \count($right) ? $right : \array_slice($right, 0, $count);
            $result = \array_merge($leftSlice, $rightSlice);
            $total = 0;
            $len = \count($result);
            for ($i = 0; $i < $len; $i++) {
                $total += (1 + ($i & 1)) * $result[$i];
            }
            return $total;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
