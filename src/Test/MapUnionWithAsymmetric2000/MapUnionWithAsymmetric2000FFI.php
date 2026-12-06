<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $deltas = [];
        for ($i = 0; $i < $size; $i++) {
            $k1 = 'sym_' . (($i * 11 + 3) % 503);
            $v1 = ($i % 17) + 1;
            $k2 = 'sym_' . (($i * 7 + 1) % 503);
            $v2 = ($i % 13) + 1;
            $deltas[] = $k1 === $k2 ? [[$k2, $v2]] : [[$k1, $v1], [$k2, $v2]];
        }
        return function ($count) use ($deltas) {
            $slice = $count === \count($deltas) ? $deltas : \array_slice($deltas, 0, $count);
            $merged = [];
            foreach ($slice as $delta) {
                foreach ($delta as $entry) {
                    $k = $entry[0];
                    $merged[$k] = ($merged[$k] ?? 0) + $entry[1];
                }
            }
            $total = \array_reduce($merged, function ($acc, $v) {
                return ($acc + $v) % 1000000007;
            }, 0);
            return $total + \count($merged);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
