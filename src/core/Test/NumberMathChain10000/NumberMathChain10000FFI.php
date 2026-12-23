<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($_size) {
    return function () {
        $step = function ($i, $acc) {
            $x = $i * 0.001 + 1.0;
            return $acc + \sqrt(\abs(\sin($x)) + \abs(\cos($x)) + 1.0);
        };
        return function ($count) use ($step) {
            $acc = 0.0;
            for ($i = 0; $i < $count; $i++) {
                $acc = $step($i, $acc);
            }
            return (int)\floor($acc * 100.0);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
