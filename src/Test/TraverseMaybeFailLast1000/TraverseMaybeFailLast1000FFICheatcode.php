<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $input = [];
        for ($i = 0; $i < $size; $i++) {
            $input[] = $i + 1;
        }
        return function ($count) use ($input) {
            $rejected = $count;
            $result = [];
            $valid = true;
            for ($i = 0; $i < $count; $i++) {
                $value = $input[$i];
                if ($value === $rejected) {
                    $valid = false;
                }
                $result[] = $value + 1;
            }
            if (!$valid) {
                return -1;
            }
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
