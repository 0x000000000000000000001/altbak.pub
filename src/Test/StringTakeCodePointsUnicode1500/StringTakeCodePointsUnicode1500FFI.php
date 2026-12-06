<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $unit = "a😀é";
        $unitBytes = \strlen($unit);
        $input = \str_repeat($unit, $size);
        $checksum = function ($text) {
            $points = \array_map(function ($char) {
                return \mb_ord($char, 'UTF-8');
            }, \mb_str_split($text, 1, 'UTF-8'));
            return \array_reduce($points, function ($total, $point) {
                return $total + $point;
            }, 0);
        };
        return function ($count) use ($size, $unitBytes, $input, $checksum) {
            $text = $count === $size ? $input : \substr($input, 0, $count * $unitBytes);
            $take = $count + \intdiv($count, 2);
            $result = \mb_substr($text, 0, $take, 'UTF-8');
            return $checksum($result);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
