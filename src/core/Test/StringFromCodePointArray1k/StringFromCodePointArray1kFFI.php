<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $sample = \str_repeat("a\u{1F600}\u{00E9}", $size) . 'z';
        $cps = \array_map(function ($c) {
            return \mb_ord($c, 'UTF-8');
        }, \mb_str_split($sample, 1, 'UTF-8'));
        $fromCodePoints = function ($codes) {
            return \implode('', \array_map(function ($cp) {
                return \mb_chr($cp, 'UTF-8');
            }, $codes));
        };
        $checksum = function ($s) {
            return \array_reduce(\mb_str_split($s, 1, 'UTF-8'), function ($t, $c) {
                return $t + \mb_ord($c, 'UTF-8');
            }, 0);
        };
        return function ($_count) use ($cps, $fromCodePoints, $checksum) {
            return $checksum($fromCodePoints($cps));
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
