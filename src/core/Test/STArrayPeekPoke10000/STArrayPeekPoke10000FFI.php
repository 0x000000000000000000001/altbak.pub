<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $input = [];
        for ($i = 0; $i < $size; $i++) {
            $input[] = $i + 1;
        }
        $weightedChecksum = function ($values) {
            $total = 0;
            $index = 0;
            foreach ($values as $value) {
                $total += (1 + ($index % 2)) * $value;
                $index++;
            }
            return $total;
        };
        return function ($count) use ($input, $weightedChecksum) {
            $arr = $count === \count($input) ? $input : \array_slice($input, 0, $count);
            $peek = function ($i) use (&$arr) {
                return function () use (&$arr, $i) {
                    return ($i >= 0 && $i < \count($arr)) ? $arr[$i] : null;
                };
            };
            $poke = function ($i, $v) use (&$arr) {
                return function () use (&$arr, $i, $v) {
                    if ($i >= 0 && $i < \count($arr)) {
                        $arr[$i] = $v;
                    }
                };
            };
            for ($i = 0; $i < $count; $i++) {
                $v = $peek($i)();
                if ($v !== null) {
                    $poke($i, $v + 1)();
                }
            }
            return $weightedChecksum($arr);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
