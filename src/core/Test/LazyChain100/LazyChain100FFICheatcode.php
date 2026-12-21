<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($_size) {
    return function () {
        return function ($count) {
            $total = 0;
            for ($r = 10; $r > 0; $r--) {
                $x = $r;
                for ($k = $count; $k > 0; $k--) {
                    $x = ($x + $k) % 1000003;
                    $x = ($x * 2 + 1) % 1000003;
                    $x = ($x + $k) % 1000003;
                }
                $total += $x;
            }
            return $total;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
