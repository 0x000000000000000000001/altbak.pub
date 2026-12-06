<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $xs = [];
        for ($i = 0; $i < $size; $i++) {
            $xs[] = ($i * 41 + 7) % 5000;
        }
        return function ($count) use ($xs) {
            $slice = $count === \count($xs) ? $xs : \array_slice($xs, 0, $count);
            $yes = [];
            $no = [];
            foreach ($slice as $x) {
                if (($x % 3) === 0) {
                    $yes[] = $x;
                } else {
                    $no[] = $x;
                }
            }
            $idx = 0;
            $indexed = \array_map(function ($x) use (&$idx) {
                $res = ($x + $idx * 2) % 1000003;
                $idx++;
                return $res;
            }, $yes);
            $noLen = \count($no);
            $split = 0;
            while ($split < $noLen && $no[$split] < 4500) {
                $split++;
            }
            $rev = \array_reverse(\array_slice($no, 0, $split));
            $s1 = \array_reduce($indexed, function ($a, $b) {
                return ($a + $b) % 1000003;
            }, 0);
            $s2 = \array_reduce($rev, function ($a, $b) {
                return ($a + $b) % 1000003;
            }, 0);
            return ($s1 + $s2 + ($noLen - $split)) % 1000003;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
