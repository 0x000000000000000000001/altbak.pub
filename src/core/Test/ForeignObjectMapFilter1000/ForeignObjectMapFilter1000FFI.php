<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $obj = [];
        for ($i = 0; $i < $size; $i++) {
            $obj['k' . $i] = $i + 1;
        }
        return function ($_count) use ($obj) {
            $mapped = \array_map(function ($v) {
                return $v * 3 + 1;
            }, $obj);
            $filtered = \array_filter($mapped, function ($v) {
                return $v % 2 === 0;
            });
            $vals = \array_values($filtered);
            return \array_reduce($vals, function ($acc, $v) {
                return $acc + $v;
            }, \count($vals));
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
