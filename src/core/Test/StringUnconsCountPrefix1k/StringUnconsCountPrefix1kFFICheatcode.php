<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $input = \str_repeat('alpha123 + beta_45 = gamma9; ', $size);
        $identMask = 'abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_';
        return function ($_count) use ($input, $identMask) {
            $pos = 0;
            $idx = 0;
            $acc = 0;
            $n = \strlen($input);
            while ($pos < $n) {
                $code = \ord($input[$pos++]);
                if (($code >= 97 && $code <= 122) || ($code >= 65 && $code <= 90) || ($code >= 48 && $code <= 57) || $code === 95) {
                    $restLen = \strspn($input, $identMask, $pos);
                    $pos += $restLen;
                    $acc += (1 + $restLen) * (1 + ($idx % 3)) + $code;
                } else {
                    $acc += $code;
                }
                $idx++;
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
