<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $input = \str_repeat("let value42 = (alpha + beta9) * 123 - gamma\n", $size);
        $re = '/\G([a-zA-Z_][a-zA-Z0-9_]*|[0-9]+|[+*\/=()-]+|[ \t\n]+)/';
        return function ($_count) use ($input, $re) {
            $offset = 0;
            $len = \strlen($input);
            $idx = 0;
            $acc = 0;
            while ($offset < $len) {
                $m = [];
                if (\preg_match($re, $input, $m, 0, $offset) !== 1 || $m[0] === '') {
                    break;
                }
                $mlen = \strlen($m[0]);
                $acc += $mlen * (1 + ($idx % 3));
                $offset += $mlen;
                $idx++;
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
