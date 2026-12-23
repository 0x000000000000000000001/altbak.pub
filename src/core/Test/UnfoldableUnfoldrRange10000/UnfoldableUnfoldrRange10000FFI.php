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
        $unfoldr = function ($f, $seed) {
            $out = [];
            $s = $seed;
            while (true) {
                $step = $f($s);
                if ($step === null) {
                    return $out;
                }
                $out[] = $step[0];
                $s = $step[1];
            }
        };
        return function ($count) use ($unfoldr, $weightedChecksum) {
            $arr = $unfoldr(function ($i) use ($count) {
                return $i > $count ? null : [$i, $i + 1];
            }, 1);
            return $weightedChecksum($arr);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
