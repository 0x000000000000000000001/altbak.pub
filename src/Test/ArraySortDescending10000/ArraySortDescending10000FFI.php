<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $input = [];
        for ($i = 0; $i < $size; $i++) {
            $input[] = $size - $i;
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
        return function ($count) use ($input, $weightedChecksum) {
            $copy = $count === \count($input) ? $input : \array_slice($input, 0, $count);
            \usort($copy, function ($left, $right) {
                return $left <=> $right;
            });
            return $weightedChecksum($copy);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
