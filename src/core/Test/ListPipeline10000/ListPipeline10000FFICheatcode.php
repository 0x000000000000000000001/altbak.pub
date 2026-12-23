<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        return function ($count) {
            $m = $count >> 1;
            $arr = [];
            for ($i = 0; $i < $m; $i++) {
                $arr[$i] = ((($i + 1) * 2) * 3 + 1) % 1000003;
            }
            $acc = 0;
            for ($i = 0; $i < $m; $i++) {
                $acc = ($acc + (($arr[$i] + $arr[$m - 1 - $i]) % 1000003)) % 1000003;
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
