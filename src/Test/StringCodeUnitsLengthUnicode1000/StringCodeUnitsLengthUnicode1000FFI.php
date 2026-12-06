<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $unit = "a😀é";
        $unitBytes = \strlen($unit);
        $input = \str_repeat($unit, $size);
        $codeUnitLength = function ($value) {
            return \intdiv(\strlen(\mb_convert_encoding($value, 'UTF-16LE', 'UTF-8')), 2);
        };
        return function ($count) use ($size, $unitBytes, $input, $codeUnitLength) {
            $text = $count === $size ? $input : \substr($input, 0, $count * $unitBytes);
            return $codeUnitLength($text);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
