<?php
// Imperative native PHP implementation; preparation is outside the timed action.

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
        return function ($count) use ($chunks) {
            $xs = $count === \count($chunks) ? $chunks : \array_slice($chunks, 0, $count);
            $flat = $xs === [] ? [] : \array_merge(...$xs);
            $total = 0;
            foreach ($flat as $i => $v) {
                $total += (1 + ($i & 1)) * $v;
            }
            return $total;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
