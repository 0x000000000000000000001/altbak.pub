<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $input = [];
        for ($i = 0; $i < $size; $i++) {
            $input[] = $i + 1;
        }
        return function ($count) use ($input) {
            $a = 0;
            for ($i = 0; $i < $count; $i++) {
                if ($input[$i] === 9999) {
                    $a = $input[$i];
                    break;
                }
            }
            $b = -1;
            for ($i = 0; $i < $count; $i++) {
                if ($input[$i] === -1) {
                    $b = $input[$i];
                    break;
                }
            }
            return $a + $b;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
