<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $input = [];
        for ($i = 0; $i < $size; $i++) {
            $input[] = $i + 1;
        }
        $find = function ($pred, $xs) {
            foreach ($xs as $x) {
                if ($pred($x)) {
                    return $x;
                }
            }
            return null;
        };
        return function ($count) use ($input, $find) {
            $xs = $count === \count($input) ? $input : \array_slice($input, 0, $count);
            $a = $find(function ($x) {
                return $x === 9999;
            }, $xs);
            $b = $find(function ($x) {
                return $x === -1;
            }, $xs);
            return ($a === null ? 0 : $a) + ($b === null ? -1 : $b);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
