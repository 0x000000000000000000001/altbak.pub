<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($_size) {
    return function () {
        $weightedChecksum = function ($values) {
            $total = 0;
            $index = 0;
            foreach ($values as $value) {
                $total += (1 + ($index % 2)) * $value;
                $index++;
            }
            return $total;
        };
        return function ($count) use ($weightedChecksum) {
            $arr = [];
            $push = function ($v) use (&$arr) {
                return function () use (&$arr, $v) {
                    $arr[] = $v;
                };
            };
            for ($i = 1; $i <= $count; $i++) {
                $push($i)();
            }
            return $weightedChecksum($arr);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
