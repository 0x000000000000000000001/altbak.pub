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
            $xs = $count === \count($input) ? $input : \array_slice($input, 0, $count);
            $mapped = \array_map(function ($x) {
                return $x % 3 === 0 ? null : $x * 2 + 1;
            }, $xs);
            $out = \array_values(\array_filter($mapped, function ($v) {
                return $v !== null;
            }));
            return $weightedChecksum($out);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
