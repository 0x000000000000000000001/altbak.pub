<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $half = $size >> 1;
        $left = [];
        $right = [];
        for ($i = 0; $i < $size; $i++) {
            $left['k' . $i] = $i + 1;
            $right['k' . ($i + $half)] = $i + 10001;
        }
        return function ($_count) use ($left, $right) {
            $merged = \array_merge($right, $left);
            $vals = \array_values($merged);
            return \array_reduce($vals, function ($acc, $v) {
                return $acc + $v;
            }, \count($vals));
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
