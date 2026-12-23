<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $pairs = [];
        for ($i = 0; $i < $size; $i++) {
            $pairs[] = ['k' . $i, $i + 1];
        }
        return function ($count) use ($pairs) {
            $xs = $count === \count($pairs) ? $pairs : \array_slice($pairs, 0, $count);
            $obj = \array_column($xs, 1, 0);
            $vals = \array_values($obj);
            return \array_reduce($vals, function ($acc, $v) {
                return $acc + $v;
            }, \count($vals));
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
