<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $input = \implode(',', \array_fill(0, $size, 'abc'));
        $checksum = function ($text) {
            $points = \array_map(function ($char) {
                return \mb_ord($char, 'UTF-8');
            }, \mb_str_split($text, 1, 'UTF-8'));
            return \array_reduce($points, function ($total, $point) {
                return $total + $point;
            }, 0);
        };
        return function ($count) use ($size, $input, $checksum) {
            $text = $count === $size ? $input : ($count > 0 ? \substr($input, 0, $count * 4 - 1) : '');
            $parts = \explode(',', $text);
            return \array_reduce($parts, function ($total, $part) use ($checksum) {
                return $total + $checksum($part);
            }, \count($parts));
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
