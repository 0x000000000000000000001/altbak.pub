<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $xs = [];
        for ($i = 0; $i < $size; $i++) {
            $xs[] = (($i + 1) * 73 + 19) % 199;
        }
        return function ($count) use ($xs) {
            $sorted = $count === \count($xs) ? $xs : \array_slice($xs, 0, $count);
            \usort($sorted, function ($a, $b) {
                return $a <=> $b;
            });
            $groups = [];
            $gCount = 0;
            foreach ($sorted as $v) {
                if ($gCount > 0 && $groups[$gCount - 1][0] === $v) {
                    $groups[$gCount - 1][] = $v;
                } else {
                    $groups[] = [$v];
                    $gCount++;
                }
            }
            return \array_reduce($groups, function ($acc, $g) {
                return ($acc * 31 + $g[0] * \count($g)) % 1000003;
            }, 0);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
