<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $words = [];
        for ($i = 0; $i < $size; $i++) {
            $words[] = 'word_' . (($i * 73 + 19) % 97) . '_' . $i;
        }
        return function ($count) use ($words) {
            $xs = $count === \count($words) ? $words : \array_slice($words, 0, $count);
            \sort($xs, \SORT_STRING);
            $acc = 0;
            $len = \count($xs);
            for ($idx = 0; $idx < $len; $idx++) {
                $s = $xs[$idx];
                $acc += (1 + ($idx % 3)) * (\strlen($s) * 17 + \ord($s[5]));
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
