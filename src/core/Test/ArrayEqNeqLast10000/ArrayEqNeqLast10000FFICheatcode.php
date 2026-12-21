<?php
// Imperative native PHP implementation; preparation is outside the timed action.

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
        return function ($count) use ($left, $right) {
            for ($i = 0; $i < $count; $i++) {
                if ($left[$i] !== $right[$i]) {
                    return 0;
                }
            }
            return 1;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
