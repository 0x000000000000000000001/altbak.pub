<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $half = $size >> 1;
        $left = [];
        $right = [];
        for ($i = 0; $i < $size; $i++) {
            $left['k' . $i] = $i + 1;
            $right['k' . ($i + $half)] = $i + 10001;
        }
        return function ($_count) use ($left, $right) {
            $merged = \array_merge($right, $left);
            $total = 0;
            $sz = 0;
            foreach ($merged as $v) {
                $total += $v;
                $sz++;
            }
            return $total + $sz;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
