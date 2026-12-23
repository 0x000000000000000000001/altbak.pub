<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $xs0 = [];
        $ys0 = [];
        for ($i = 0; $i < $size; $i++) {
            $x = $i + 1;
            $xs0[] = $x;
            $ys0[] = ($x % 500) + 1;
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
        return function ($count) use ($xs0, $ys0, $weightedChecksum) {
            $xs = $count === \count($xs0) ? $xs0 : \array_slice($xs0, 0, $count);
            $ys = $count === \count($ys0) ? $ys0 : \array_slice($ys0, 0, $count);
            $zipped = \array_map(function ($x, $y) {
                return [$x, $y];
            }, $xs, $ys);
            $left = \array_map(function ($p) {
                return $p[0];
            }, $zipped);
            $right = \array_map(function ($p) {
                return $p[1];
            }, $zipped);
            return $weightedChecksum($left) + $weightedChecksum($right);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
