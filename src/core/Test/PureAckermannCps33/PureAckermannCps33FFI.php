<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($_size) {
    return function () {
        $ackCps = null;
        $ackCps = function ($m, $n, $k) use (&$ackCps) {
            if ($m === 0) {
                return $k($n + 1);
            }
            if ($n === 0) {
                return $ackCps($m - 1, 1, $k);
            }
            return $ackCps($m, $n - 1, function ($v) use (&$ackCps, $m, $k) {
                return $ackCps($m - 1, $v, $k);
            });
        };
        return function ($count) use (&$ackCps) {
            return $ackCps($count, 3, function ($x) {
                return $x;
            });
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
