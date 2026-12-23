<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $checksum = function ($s) {
            $chars = $s === '' ? [] : \str_split($s);
            return \array_reduce($chars, function ($t, $c) {
                return $t + \ord($c);
            }, 0);
        };
        $input = \str_repeat('abc_foo_12', $size);
        return function ($_count) use ($input, $checksum) {
            return $checksum(\str_replace('foo', 'barbaz', $input));
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
