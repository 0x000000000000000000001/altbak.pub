<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $unit = "a😀é";
        $unitBytes = \strlen($unit);
        $input = \str_repeat($unit, $size);
        return function ($count) use ($size, $unitBytes, $input) {
            $text = $count === $size ? $input : \substr($input, 0, $count * $unitBytes);
            return \mb_strlen($text, 'UTF-8');
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
