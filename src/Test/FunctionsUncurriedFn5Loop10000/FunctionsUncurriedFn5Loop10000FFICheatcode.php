<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($_size) {
    return function () {
        $calc5 = function ($a, $b, $c, $d, $e) {
            return ($a * 3 + $b * 2 + $c - $d + $e) % 1000003;
        };
        return function ($count) use ($calc5) {
            $acc = 1;
            for ($i = 0; $i < $count; $i++) {
                $acc = $calc5($acc, $i + 1, $i % 17, $i % 7, ($i % 13) + 1);
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
