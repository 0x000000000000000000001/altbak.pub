<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($_size) {
    return function () {
        return function ($count) {
            $arr = [];
            for ($i = 1; $i <= $count; $i++) {
                $arr[] = $i;
            }
            $total = 0;
            $len = \count($arr);
            for ($i = 0; $i < $len; $i++) {
                $total += (1 + ($i & 1)) * $arr[$i];
            }
            return $total;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
