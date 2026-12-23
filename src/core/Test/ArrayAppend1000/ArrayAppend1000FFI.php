<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $left = [];
        $right = [];
        for ($i = 0; $i < $size; $i++) {
            $left[] = $i + 1;
            $right[] = $size + $i + 1;
        }
        $weightedChecksum = function ($values) {
            $total = 0;
            $index = 0;
            foreach ($values as $value) {
                $total += (1 + ($index % 2)) * $value;
                $index++;
            }
            return $total;
        };
        return function ($count) use ($left, $right, $weightedChecksum) {
            $leftSlice = $count === \count($left) ? $left : \array_slice($left, 0, $count);
            $rightSlice = $count === \count($right) ? $right : \array_slice($right, 0, $count);
            return $weightedChecksum(\array_merge($leftSlice, $rightSlice));
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
