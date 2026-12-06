<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $ints = [];
        $nums = [];
        $px = [];
        $py = [];
        for ($i = 0; $i < $size; $i++) {
            $ints[$i] = ($i * 13 + 5) % 97;
            $nums[$i] = (($i % 2) === 0 ? 1.5 : 0.5) + (($i % 5) === 0 ? 2.0 : 0.25);
            $px[$i] = $i % 53;
            $py[$i] = ($i * 7) % 41;
        }
        return function ($count) use ($ints, $nums, $px, $py) {
            $s1 = 0;
            $s2 = 0.0;
            $s3 = 0;
            $sx = 0;
            $sy = 0;
            for ($i = 0; $i < $count; $i++) {
                $v = $ints[$i];
                $s1 += $v;
                $s2 += $nums[$i];
                $s3 += $v;
                $sx = ($sx + $px[$i]) % 1000003;
                $sy = ($sy + $py[$i]) % 1000003;
            }
            return (($s1 % 1000003) + ((int)\floor($s2) % 1000003) + ($s3 % 1000003) + (($sx + $sy) % 1000003)) % 1000003;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
