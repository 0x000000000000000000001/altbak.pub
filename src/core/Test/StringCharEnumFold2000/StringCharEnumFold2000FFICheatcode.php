<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $big = \str_repeat("Hello_World_0123_éàü_PureScript_", $size);
        return function ($count) use ($big) {
            $codes = \unpack('N*', \mb_convert_encoding($big, 'UTF-32BE', 'UTF-8'));
            $n = \count($codes);
            $hash = 0;
            for ($i = 1; $i <= $n; $i++) {
                $c = $codes[$i];
                if ($c >= 97 && $c <= 122) {
                    $c -= 32;
                } elseif ($c >= 65 && $c <= 90) {
                    $c += 32;
                } elseif ($c >= 224 && $c <= 246) {
                    $c -= 32;
                }
                $hash = ($hash * 31 + $c) % 1000003;
            }
            return ($hash + $n) % 1000003;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
