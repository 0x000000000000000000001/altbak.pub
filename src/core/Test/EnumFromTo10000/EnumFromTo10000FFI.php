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
        $enumFromTo = function ($lo, $hi) {
            $out = [];
            for ($x = $lo; $x <= $hi; $x++) {
                $out[] = $x;
            }
            return $out;
        };
        return function ($count) use ($enumFromTo, $weightedChecksum) {
            return $weightedChecksum($enumFromTo(1, $count));
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
