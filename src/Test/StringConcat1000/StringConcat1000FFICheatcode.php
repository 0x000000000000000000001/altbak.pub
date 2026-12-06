<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $input = \array_fill(0, $size, 'ab');
        return function ($count) use ($input) {
            $slice = $count === \count($input) ? $input : \array_slice($input, 0, $count);
            $result = \implode('', $slice);
            if ($result === '') {
                return 0;
            }
            return \array_sum(\unpack('N*', \mb_convert_encoding($result, 'UTF-32BE', 'UTF-8')));
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
