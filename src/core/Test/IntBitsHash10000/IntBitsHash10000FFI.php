<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $jsMul = function ($a, $b) {
            return (((int)((float)$a * (float)$b)) << 32) >> 32;
        };
        $mix32 = function ($h, $x) use ($jsMul) {
            $h1 = $jsMul($h ^ $x, 16777619);
            $h2 = (((($h1 << 13) << 32) >> 32) | (($h1 & 0xffffffff) >> 19));
            $h2 = ($h2 << 32) >> 32;
            $t = (($jsMul($h2, 5) + 386429219) << 32) >> 32;
            return (($t ^ (($h2 & 0xffffffff) >> 16)) << 32) >> 32;
        };
        $xs = [];
        for ($i = 0; $i < $size; $i++) {
            $a = $jsMul($i, -1640531535);
            $b = (($i * 31 + 17) << 32) >> 32;
            $xs[] = (($a ^ $b) << 32) >> 32;
        }
        return function ($count) use ($xs, $mix32) {
            $slice = $count === \count($xs) ? $xs : \array_slice($xs, 0, $count);
            return \array_reduce($slice, $mix32, -2128831035) & 2147483647;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
