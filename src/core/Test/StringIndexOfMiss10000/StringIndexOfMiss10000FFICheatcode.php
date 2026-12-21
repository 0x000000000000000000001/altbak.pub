<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $input = \str_repeat('a', $size) . 'needle';
        return function ($count) use ($size, $input) {
            $text = $count === $size ? $input : \substr($input, 0, $count) . 'needle';
            $pos = \strpos($text, 'absent');
            return $pos === false ? -1 : $pos;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
