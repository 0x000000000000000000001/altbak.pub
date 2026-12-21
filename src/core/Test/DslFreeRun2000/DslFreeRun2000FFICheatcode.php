<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        return function ($count) {
            $st = 17;
            $em = 0;
            for ($x = 0; $x < $count; $x++) {
                $st = ($st + $x * 3 + 7) % 1000003;
                if (($x & 3) === 0) {
                    $em = ($em * 31 + $st) % 1000003;
                }
            }
            return ($st * 7 + $em) % 1000003;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
