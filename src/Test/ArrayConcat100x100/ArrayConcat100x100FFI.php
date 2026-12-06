<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $chunks = [];
        for ($i = 0; $i < $size; $i++) {
            $chunk = [];
            $base = $i * 100 + 1;
            for ($j = 0; $j < 100; $j++) {
                $chunk[] = $base + $j;
            }
            $chunks[] = $chunk;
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
        return function ($count) use ($chunks, $weightedChecksum) {
            $xs = $count === \count($chunks) ? $chunks : \array_slice($chunks, 0, $count);
            $flat = $xs === [] ? [] : \array_merge(...$xs);
            return $weightedChecksum($flat);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
