<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $input = [];
        for ($i = 0; $i < $size; $i++) {
            $input[] = $i + 1;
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
            $slice = $count === \count($input) ? $input : \array_slice($input, 0, $count);
            $filtered = \array_values(\array_filter($slice, function ($value) {
                return $value % 2 === 0;
            }));
            return $weightedChecksum($filtered);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
