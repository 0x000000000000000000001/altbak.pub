<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $adj = [];
        for ($u = 0; $u < $size; $u++) {
            $base = $u * 3;
            $adj[$base] = ($u * 3 + 1) % $size;
            $adj[$base + 1] = ($u * 7 + 5) % $size;
            $adj[$base + 2] = ($u + 13) % $size;
        }
        return function ($count) use ($adj) {
            $vis = \array_fill(0, $count, 0);
            $qNode = [];
            $qDepth = [];
            $head = 0;
            $tail = 0;
            $acc = 0;
            $vis[0] = 1;
            $qNode[$tail] = 0;
            $qDepth[$tail] = 0;
            $tail++;
            while ($head < $tail) {
                $node = $qNode[$head];
                $depth = $qDepth[$head];
                $head++;
                $base = $node * 3;
                for ($k = 0; $k < 3; $k++) {
                    $nxt = $adj[$base + $k];
                    if (!$vis[$nxt]) {
                        $vis[$nxt] = 1;
                        $qNode[$tail] = $nxt;
                        $qDepth[$tail] = $depth + 1;
                        $tail++;
                    }
                }
                $acc = ($acc + $node * 17 + $depth * 31) % 1000003;
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
