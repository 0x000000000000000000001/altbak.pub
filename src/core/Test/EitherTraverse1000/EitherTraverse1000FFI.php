<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $xs = [];
        for ($i = 0; $i < $size; $i++) {
            $xs[] = $i + 1;
        }
        $traverseEither = function ($arr, $limit) {
            $out = [];
            foreach ($arr as $x) {
                if ($x > $limit) {
                    return ['ok' => false, 'err' => 'overflow'];
                }
                $out[] = $x * 3 + 1;
            }
            return ['ok' => true, 'val' => $out];
        };
        return function ($count) use ($xs, $traverseEither) {
            $slice = $count === \count($xs) ? $xs : \array_slice($xs, 0, $count);
            $r1 = $traverseEither($slice, 2000);
            $s1 = $r1['ok']
                ? \array_reduce($r1['val'], function ($a, $b) {
                    return ($a + $b) % 1000003;
                }, 0)
                : -1;
            $r2 = $traverseEither($slice, 950);
            $s2 = $r2['ok'] ? \count($r2['val']) : 77;
            return $s1 + $s2;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
