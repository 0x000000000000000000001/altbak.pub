<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $input = [];
        for ($i = 0; $i < $size; $i++) {
            $input[] = $i + 1;
        }
        return function ($count) use ($input) {
            $out = [];
            for ($i = 0; $i < $count; $i++) {
                $x = $input[$i];
                if ($x % 3 !== 0) {
                    $out[] = $x * 2 + 1;
                }
            }
            $total = 0;
            $len = \count($out);
            for ($i = 0; $i < $len; $i++) {
                $total += (1 + ($i & 1)) * $out[$i];
            }
            return $total;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
