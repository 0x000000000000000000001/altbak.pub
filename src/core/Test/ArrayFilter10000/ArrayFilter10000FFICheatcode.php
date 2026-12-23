<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $input = [];
        for ($i = 0; $i < $size; $i++) {
            $input[] = $i + 1;
        }
        return function ($count) use ($input) {
            $result = [];
            for ($i = 0; $i < $count; $i++) {
                $value = $input[$i];
                if (($value & 1) === 0) {
                    $result[] = $value;
                }
            }
            $total = 0;
            $len = \count($result);
            for ($i = 0; $i < $len; $i++) {
                $total += (1 + ($i & 1)) * $result[$i];
            }
            return $total;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
