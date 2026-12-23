<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $unit = "a😀é";
        $unitBytes = \strlen($unit);
        $input = \str_repeat($unit, $size);
        $toCodePointArray = function ($value) {
            return \array_map(function ($char) {
                return \mb_ord($char, 'UTF-8');
            }, \mb_str_split($value, 1, 'UTF-8'));
        };
        return function ($count) use ($size, $unitBytes, $input, $toCodePointArray) {
            $text = $count === $size ? $input : \substr($input, 0, $count * $unitBytes);
            return \count($toCodePointArray($text));
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
