<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $input = \array_fill(0, $size, 'ab');
        $checksum = function ($text) {
            $points = \array_map(function ($char) {
                return \mb_ord($char, 'UTF-8');
            }, \mb_str_split($text, 1, 'UTF-8'));
            return \array_reduce($points, function ($total, $point) {
                return $total + $point;
            }, 0);
        };
        return function ($count) use ($input, $checksum) {
            $slice = $count === \count($input) ? $input : \array_slice($input, 0, $count);
            $joined = \array_reduce($slice, function ($text, $part) {
                return $text . $part;
            }, '');
            return $checksum($joined);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
