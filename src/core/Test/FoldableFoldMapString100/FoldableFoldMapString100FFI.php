<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $input = [];
        for ($i = 0; $i < $size; $i++) {
            $input[] = $i + 1;
        }
        $checksum = function ($s) {
            $chars = $s === '' ? [] : \str_split($s);
            return \array_reduce($chars, function ($t, $c) {
                return $t + \ord($c);
            }, 0);
        };
        return function ($count) use ($input, $checksum) {
            $xs = $count === \count($input) ? $input : \array_slice($input, 0, $count);
            $joined = \array_reduce($xs, function ($acc, $x) {
                return $acc . $x . ',';
            }, '');
            return $checksum($joined);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
