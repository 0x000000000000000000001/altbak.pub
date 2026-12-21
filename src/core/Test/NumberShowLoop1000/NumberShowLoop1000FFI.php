<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $nums = [];
        for ($i = 0; $i < $size; $i++) {
            switch ($i % 4) {
                case 0:
                    $nums[] = (float)($i % 97) + 0.25;
                    break;
                case 1:
                    $nums[] = -((float)(($i % 53) + 1) + 0.5);
                    break;
                case 2:
                    $nums[] = (float)(($i % 89) + 1);
                    break;
                default:
                    $nums[] = (float)($i % 41) + 0.75;
                    break;
            }
        }
        $showNum = function ($x) {
            $s = (string)$x;
            return (\strpos($s, '.') === false && \strpos($s, 'e') === false && \strpos($s, 'E') === false)
                ? $s . '.0'
                : $s;
        };
        return function ($count) use ($nums, $showNum) {
            $xs = $count === \count($nums) ? $nums : \array_slice($nums, 0, $count);
            return \array_reduce($xs, function ($acc, $x) use ($showNum) {
                return $acc + \strlen($showNum($x));
            }, 0);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
