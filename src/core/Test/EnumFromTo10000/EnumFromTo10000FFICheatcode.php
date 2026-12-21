<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($_size) {
    return function () {
        return function ($count) {
            $arr = [];
            for ($i = 0; $i < $count; $i++) {
                $arr[] = $i + 1;
            }
            $total = 0;
            for ($i = 0; $i < $count; $i++) {
                $total += (1 + ($i & 1)) * $arr[$i];
            }
            return $total;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
