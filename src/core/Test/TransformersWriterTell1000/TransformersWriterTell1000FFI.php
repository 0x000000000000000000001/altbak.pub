<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($depth) {
    return function () use ($depth) {
        $buildTree = function ($d, $seed) use (&$buildTree) {
            if ($d <= 0) {
                return (object)['leaf' => true, 'v' => ($seed * 17 + 3) % 997];
            }
            return (object)[
                'leaf' => false,
                'v' => ($seed * 31 + $d) % 997,
                'l' => $buildTree($d - 1, $seed * 2 + 1),
                'r' => $buildTree($d - 1, $seed * 2 + 2),
            ];
        };
        $collect = function ($t) use (&$collect) {
            if ($t->leaf) {
                return function ($tail) use ($t) {
                    return (object)['h' => $t->v, 't' => $tail];
                };
            }
            return function ($tail) use ($t, &$collect) {
                $right = $collect($t->r)($tail);
                $left = $collect($t->l)($right);
                return (object)['h' => $t->v, 't' => $left];
            };
        };
        $tree = $buildTree($depth, 5);
        return function ($_count) use ($tree, $collect) {
            $xs = $collect($tree)(null);
            $acc = 0;
            while ($xs !== null) {
                $acc = ($acc * 31 + $xs->h) % 1000003;
                $xs = $xs->t;
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
