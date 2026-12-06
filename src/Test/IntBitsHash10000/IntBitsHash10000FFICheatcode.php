<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $xs = [];
        for ($i = 0; $i < $size; $i++) {
            $a = (((int)((float)$i * -1640531535.0)) << 32) >> 32;
            $b = (($i * 31 + 17) << 32) >> 32;
            $xs[$i] = (($a ^ $b) << 32) >> 32;
        }
        return function ($count) use ($xs) {
            $h = -2128831035;
            for ($i = 0; $i < $count; $i++) {
                $h1 = (((int)((float)($h ^ $xs[$i]) * 16777619.0)) << 32) >> 32;
                $h2 = ((($h1 << 13) | (($h1 & 0xffffffff) >> 19)) << 32) >> 32;
                $t = (((((int)((float)$h2 * 5.0)) << 32) >> 32) + 386429219);
                $h = ((($t << 32) >> 32) ^ (($h2 & 0xffffffff) >> 16));
                $h = ($h << 32) >> 32;
            }
            return $h & 2147483647;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
