<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($_size) {
    return function () {
        return function ($count) {
            $st = 1;
            $ref = 7;
            $mul = 1103515245;
            $bias = 12345;
            $mask = 1048575;
            for ($i = 0; $i < $count; $i++) {
                $st = ($st * $mul + $bias + $i) & $mask;
                if (($i & 3) === 0) {
                    $ref = ($ref + $st) & $mask;
                }
            }
            return ($st + $ref) & $mask;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
