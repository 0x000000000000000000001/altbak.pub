<?php
// Imperative native PHP implementation; preparation is outside the timed action.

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
        $tree = $buildTree($depth, 5);
        return function ($_count) use ($tree) {
            $out = [];
            $stack = [$tree];
            $top = 0;
            while ($top >= 0) {
                $n = $stack[$top];
                $top--;
                $out[] = $n->v;
                if (!$n->leaf) {
                    $stack[++$top] = $n->r;
                    $stack[++$top] = $n->l;
                }
            }
            $acc = 0;
            $len = \count($out);
            for ($i = 0; $i < $len; $i++) {
                $acc = ($acc * 31 + $out[$i]) % 1000003;
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
