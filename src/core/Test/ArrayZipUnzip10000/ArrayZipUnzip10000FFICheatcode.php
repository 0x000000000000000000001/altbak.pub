<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $xs = [];
        $ys = [];
        for ($i = 0; $i < $size; $i++) {
            $x = $i + 1;
            $xs[] = $x;
            $ys[] = ($x % 500) + 1;
        }
        return function ($count) use ($xs, $ys) {
            $zipped = [];
            for ($i = 0; $i < $count; $i++) {
                $zipped[] = [$xs[$i], $ys[$i]];
            }
            $left = [];
            $right = [];
            for ($i = 0; $i < $count; $i++) {
                $pair = $zipped[$i];
                $left[] = $pair[0];
                $right[] = $pair[1];
            }
            $total = 0;
            for ($i = 0; $i < $count; $i++) {
                $total += (1 + ($i & 1)) * ($left[$i] + $right[$i]);
            }
            return $total;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
