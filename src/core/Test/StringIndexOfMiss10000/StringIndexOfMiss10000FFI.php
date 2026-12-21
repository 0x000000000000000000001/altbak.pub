<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $input = \str_repeat('a', $size) . 'needle';
        $indexOf = function ($pattern, $value) {
            $pos = \strpos($value, $pattern);
            // These fixtures contain ASCII only, so byte and UTF-16 indices coincide.
            return $pos === false ? null : (object) ['value' => $pos];
        };
        $fromMaybe = function ($fallback, $maybe) {
            return $maybe === null ? $fallback : $maybe->value;
        };
        return function ($count) use ($size, $input, $indexOf, $fromMaybe) {
            $text = $count === $size ? $input : \substr($input, 0, $count) . 'needle';
            return $fromMaybe(-1, $indexOf('absent', $text));
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
