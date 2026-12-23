<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $input = [];
        for ($i = 0; $i < $size; $i++) {
            $input[] = $i + 1;
        }
        return function ($count) use ($input) {
            $arr = $count === \count($input) ? $input : \array_slice($input, 0, $count);
            for ($i = 0; $i < $count; $i++) {
                $arr[$i] = $arr[$i] + 1;
            }
            $total = 0;
            for ($i = 0; $i < $count; $i++) {
                $total += (1 + ($i & 1)) * $arr[$i];
            }
            return $total;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
