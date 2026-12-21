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
        $traverseWithIndexMaybe = function ($f, $xs) {
            $out = [];
            $len = \count($xs);
            for ($i = 0; $i < $len; $i++) {
                $v = $f($i, $xs[$i]);
                if ($v === null) {
                    return null;
                }
                $out[] = $v;
            }
            return $out;
        };
        return function ($count) use ($input, $traverseWithIndexMaybe, $weightedChecksum) {
            $xs = $count === \count($input) ? $input : \array_slice($input, 0, $count);
            $res = $traverseWithIndexMaybe(function ($i, $x) {
                return $x > 0 ? $x + ($i % 7) : null;
            }, $xs);
            return $res === null ? -1 : $weightedChecksum($res);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
