<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $input = [];
        for ($i = 0; $i < $size; $i++) {
            $input[] = ($i * 37 + 13) % 251;
        }
        return function ($count) use ($input) {
            $seen = [];
            $out = [];
            for ($i = 0; $i < $count; $i++) {
                $v = $input[$i];
                if (!isset($seen[$v])) {
                    $seen[$v] = true;
                    $out[] = $v;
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
