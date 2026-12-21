<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $xs = [];
        for ($i = 0; $i < $size; $i++) {
            $xs[$i] = (($i + 1) * 73 + 19) % 199;
        }
        return function ($count) use ($xs) {
            $buf = $count === \count($xs) ? $xs : \array_slice($xs, 0, $count);
            \sort($buf, \SORT_NUMERIC);
            $acc = 0;
            $i = 0;
            while ($i < $count) {
                $v = $buf[$i];
                $j = $i + 1;
                while ($j < $count && $buf[$j] === $v) {
                    $j++;
                }
                $acc = ($acc * 31 + $v * ($j - $i)) % 1000003;
                $i = $j;
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
