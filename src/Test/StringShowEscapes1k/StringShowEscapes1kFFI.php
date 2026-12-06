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
        $showStr = function ($s) {
            return \json_encode($s, \JSON_UNESCAPED_SLASHES);
        };
        $input = \str_repeat("line\"a\\b\tc\n123456789", $size);
        return function ($_count) use ($input, $showStr, $checksum) {
            return $checksum($showStr($input));
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
