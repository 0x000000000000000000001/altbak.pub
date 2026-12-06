<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $words = [];
        for ($i = 0; $i < $size; $i++) {
            $words[] = 'word_' . (($i * 73 + 19) % 97) . '_' . $i;
        }
        $sortStrings = function ($xs) {
            $copy = $xs;
            \sort($copy, \SORT_STRING);
            return $copy;
        };
        $foldlWithIndex = function ($f, $init, $xs) {
            $acc = $init;
            $idx = 0;
            foreach ($xs as $s) {
                $acc = $f($idx, $acc, $s);
                $idx++;
            }
            return $acc;
        };
        return function ($count) use ($words, $sortStrings, $foldlWithIndex) {
            $slice = $count === \count($words) ? $words : \array_slice($words, 0, $count);
            $sorted = $sortStrings($slice);
            return $foldlWithIndex(function ($idx, $acc, $s) {
                return $acc + (1 + ($idx % 3)) * (\strlen($s) * 17 + \ord($s[5]));
            }, 0, $sorted);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
