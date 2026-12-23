<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $isIdent = function ($code) {
            return ($code >= 97 && $code <= 122)
                || ($code >= 65 && $code <= 90)
                || ($code >= 48 && $code <= 57)
                || $code === 95;
        };
        $countPrefix = function ($s) use ($isIdent) {
            $i = 0;
            $len = \strlen($s);
            while ($i < $len && $isIdent(\ord($s[$i]))) {
                $i++;
            }
            return $i;
        };
        $input = \str_repeat('alpha123 + beta_45 = gamma9; ', $size);
        return function ($_count) use ($input, $isIdent, $countPrefix) {
            $rem = $input;
            $idx = 0;
            $acc = 0;
            while ($rem !== '') {
                $code = \ord($rem[0]);
                $tail = \substr($rem, 1);
                if ($isIdent($code)) {
                    $restLen = $countPrefix($tail);
                    $acc += (1 + $restLen) * (1 + ($idx % 3)) + $code;
                    $rem = \substr($tail, $restLen);
                } else {
                    $acc += $code;
                    $rem = $tail;
                }
                $idx++;
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
