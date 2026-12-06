<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $unit = "a😀é";
        $unitBytes = \strlen($unit);
        $input = \str_repeat($unit, $size);
        return function ($count) use ($size, $unitBytes, $input) {
            $text = $count === $size ? $input : \substr($input, 0, $count * $unitBytes);
            $take = $count + \intdiv($count, 2);
            $result = \mb_substr($text, 0, $take, 'UTF-8');
            if ($result === '') {
                return 0;
            }
            return \array_sum(\unpack('N*', \mb_convert_encoding($result, 'UTF-32BE', 'UTF-8')));
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
