<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($_size) {
    return function () {
        $calc5 = function ($a) {
            return function ($b) use ($a) {
                return function ($c) use ($a, $b) {
                    return function ($d) use ($a, $b, $c) {
                        return function ($e) use ($a, $b, $c, $d) {
                            return ($a * 3 + $b * 2 + $c - $d + $e) % 1000003;
                        };
                    };
                };
            };
        };
        return function ($count) use ($calc5) {
            $acc = 1;
            for ($i = 0; $i < $count; $i++) {
                $acc = $calc5($acc)($i + 1)($i % 17)($i % 7)(($i % 13) + 1);
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
