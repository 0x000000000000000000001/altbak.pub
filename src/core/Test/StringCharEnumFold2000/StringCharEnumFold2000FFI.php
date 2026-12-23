<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $transformCode = function ($code) {
            if ($code >= 97 && $code <= 122) {
                return $code - 32;
            }
            if ($code >= 65 && $code <= 90) {
                return $code + 32;
            }
            if ($code >= 224 && $code <= 246) {
                return $code - 32;
            }
            return $code;
        };
        $big = \str_repeat("Hello_World_0123_éàü_PureScript_", $size);
        return function ($count) use ($big, $transformCode) {
            $chars = \array_map(function ($c) use ($transformCode) {
                return \mb_chr($transformCode(\mb_ord($c, 'UTF-8')), 'UTF-8');
            }, \mb_str_split($big, 1, 'UTF-8'));
            $rebuilt = \implode('', $chars);
            $rebuiltChars = \mb_str_split($rebuilt, 1, 'UTF-8');
            $hash = \array_reduce($rebuiltChars, function ($acc, $c) {
                return ($acc * 31 + \mb_ord($c, 'UTF-8')) % 1000003;
            }, 0);
            return ($hash + \count($rebuiltChars)) % 1000003;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
