<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $input = [];
        for ($i = 0; $i < $size; $i++) {
            $input[] = $i + 1;
        }
        return function ($count) use ($input) {
            $out = '';
            for ($i = 0; $i < $count; $i++) {
                $out .= $input[$i] . ',';
            }
            $total = 0;
            $len = \strlen($out);
            for ($i = 0; $i < $len; $i++) {
                $total += \ord($out[$i]);
            }
            return $total;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
