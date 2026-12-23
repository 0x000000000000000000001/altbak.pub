<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $input = \str_repeat("let value42 = (alpha + beta9) * 123 - gamma\n", $size);
        $re = '/\A([a-zA-Z_][a-zA-Z0-9_]*|[0-9]+|[+*\/=()-]+|[ \t\n]+)/';
        return function ($_count) use ($input, $re) {
            $rem = $input;
            $idx = 0;
            $acc = 0;
            while ($rem !== '') {
                $m = [];
                if (\preg_match($re, $rem, $m) !== 1 || $m[0] === '') {
                    break;
                }
                $len = \strlen($m[0]);
                $acc += $len * (1 + ($idx % 3));
                $rem = \substr($rem, $len);
                $idx++;
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
