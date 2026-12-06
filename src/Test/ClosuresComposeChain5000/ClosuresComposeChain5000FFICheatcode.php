<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $sa = [];
        $sb = [];
        $sc = [];
        for ($i = 0; $i < $size; $i++) {
            $sa[$i] = (($i * 7 + 3) % 19) + 1;
            $sb[$i] = ($i * 13 + 5) % 97;
            $sc[$i] = ($i * 29 + 11) % 251;
        }
        return function ($count) use ($sa, $sb, $sc) {
            $acc = 7;
            for ($k = 10; $k > 0; $k--) {
                $x = $acc + $k;
                for ($i = 0; $i < $count; $i++) {
                    $x = (($x * $sa[$i] + $sb[$i]) ^ $sc[$i]) & 1048575;
                }
                $acc = ($acc + $x) % 1000003;
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
