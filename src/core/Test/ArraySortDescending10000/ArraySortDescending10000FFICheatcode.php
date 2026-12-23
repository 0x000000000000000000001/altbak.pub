<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $input = [];
        for ($i = 0; $i < $size; $i++) {
            $input[] = $size - $i;
        }
        return function ($count) use ($input) {
            $result = $count === \count($input) ? $input : \array_slice($input, 0, $count);
            \sort($result, \SORT_NUMERIC);
            $total = 0;
            for ($i = 0; $i < $count; $i++) {
                $total += (1 + ($i & 1)) * $result[$i];
            }
            return $total;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
