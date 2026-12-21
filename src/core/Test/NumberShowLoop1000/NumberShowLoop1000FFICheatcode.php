<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $nums = [];
        for ($i = 0; $i < $size; $i++) {
            $r = $i & 3;
            if ($r === 0) {
                $nums[] = (float)($i % 97) + 0.25;
            } elseif ($r === 1) {
                $nums[] = -((float)(($i % 53) + 1) + 0.5);
            } elseif ($r === 2) {
                $nums[] = (float)(($i % 89) + 1);
            } else {
                $nums[] = (float)($i % 41) + 0.75;
            }
        }
        return function ($count) use ($nums) {
            $acc = 0;
            for ($i = 0; $i < $count; $i++) {
                $s = (string)$nums[$i];
                if (\strpos($s, '.') === false && \strpos($s, 'e') === false && \strpos($s, 'E') === false) {
                    $s .= '.0';
                }
                $acc += \strlen($s);
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
