<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($_size) {
    return function () {
        return function ($count) {
            $acc = 0.0;
            for ($i = 0; $i < $count; $i++) {
                $x = $i * 0.001 + 1.0;
                $acc += \sqrt(\abs(\sin($x)) + \abs(\cos($x)) + 1.0);
            }
            return (int)\floor($acc * 100.0);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
