<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $xs = [];
        for ($i = 0; $i < $size; $i++) {
            $xs[$i] = ($i * 79 + 17) % 5000;
        }
        return function ($count) use ($xs) {
            $st = $count === \count($xs) ? $xs : \array_slice($xs, 0, $count);
            for ($i = 0; $i < 50; $i++) {
                $idx = $i * 50;
                \array_splice($st, $idx, 2, [$idx + 1, $idx + 2, $idx + 3]);
            }
            \array_splice($st, -5, 2, [999, 998]);
            \array_splice($st, 999999, 5, [777]);
            for ($i = 0; $i < 500; $i++) {
                $st[$i * 7] = ($i * 53 + 11) % 1000;
            }
            $st[] = 42;
            \sort($st, \SORT_NUMERIC);
            $acc = 0;
            $n = \count($st);
            for ($i = 0; $i < $n; $i++) {
                $acc = ($acc * 3 + $st[$i]) % 1000003;
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
