<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $input = [];
        for ($i = 0; $i < $size; $i++) {
            $input[] = $i + 1;
        }
        return function ($count) use ($input) {
            $slice = $count === \count($input) ? $input : \array_slice($input, 0, $count);
            return \array_reduce($slice, function ($total, $value) {
                return $total + $value;
            }, 0);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
