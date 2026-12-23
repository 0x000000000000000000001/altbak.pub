<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($_size) {
    return function () {
        return function ($count) {
            $acc = 0;
            for ($i = 1; $i <= $count; $i++) {
                try {
                    $acc = $acc + $i;
                } catch (\Throwable $_e) {
                }
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
