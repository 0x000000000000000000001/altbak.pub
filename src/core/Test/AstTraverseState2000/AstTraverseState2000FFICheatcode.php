<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $build = null;
        $build = function ($n, $seed) use (&$build) {
            if ($n <= 1) {
                return ($seed % 2) === 0
                    ? (object)['tag' => 0, 'iv' => $seed % 19]
                    : (object)['tag' => 1, 'iv' => $seed % 31];
            }
            $m = $seed % 3;
            if ($m === 0) {
                $k = $n - 1;
                $a = \intdiv($k, 3);
                $b = \intdiv($k - $a, 2);
                $c = $k - $a - $b;
                return (object)[
                    'tag' => 2,
                    'a' => $build($a, ($seed * 3 + 1) % 1000003),
                    'args' => [
                        $build($b, ($seed * 5 + 2) % 1000003),
                        $build($c, ($seed * 7 + 3) % 1000003),
                    ],
                ];
            }
            if ($m === 1) {
                $leftN = \intdiv($n - 1, 2);
                $rightN = $n - 1 - $leftN;
                return (object)[
                    'tag' => 3,
                    'iv' => $seed % 97,
                    'a' => $build($leftN, ($seed * 11 + 5) % 1000003),
                    'b' => $build($rightN, ($seed * 13 + 7) % 1000003),
                ];
            }
            $k = $n - 1;
            $a = \intdiv($k, 3);
            $b = \intdiv($k - $a, 2);
            $c = $k - $a - $b;
            return (object)[
                'tag' => 4,
                'pairs' => [
                    [
                        $build($a, ($seed * 17 + 1) % 1000003),
                        $build($b, ($seed * 19 + 2) % 1000003),
                    ],
                ],
                'a' => $build($c, ($seed * 23 + 3) % 1000003),
            ];
        };
        $hash = null;
        $hash = function ($n) use (&$hash) {
            if ($n->tag === 0) {
                return ($n->iv * 3 + 1) % 1000003;
            }
            if ($n->tag === 1) {
                return ($n->iv * 5 + 2) % 1000003;
            }
            if ($n->tag === 2) {
                $acc = $hash($n->a) * 7 + 3;
                foreach ($n->args as $ch) {
                    $acc = ($acc * 31 + $hash($ch)) % 1000003;
                }
                return $acc;
            }
            if ($n->tag === 3) {
                return ($n->iv * 11 + $hash($n->a) * 13 + $hash($n->b) * 17 + 5) % 1000003;
            }
            $acc = $hash($n->a) + 7;
            foreach ($n->pairs as $p) {
                $acc = ($acc * 29 + $hash($p[0]) * 19 + $hash($p[1]) * 23) % 1000003;
            }
            return $acc;
        };
        $tree = $build($size, 17);
        return function ($count) use ($tree, $hash) {
            $st = 1;
            $rw = null;
            $rw = function ($n) use (&$rw, &$st) {
                if ($n->tag <= 1) {
                    return (object)['tag' => $n->tag, 'iv' => $n->iv];
                }
                if ($n->tag === 2) {
                    $a = $rw($n->a);
                    $args = [];
                    foreach ($n->args as $ch) {
                        $args[] = $rw($ch);
                    }
                    return (object)['tag' => 2, 'a' => $a, 'args' => $args];
                }
                if ($n->tag === 3) {
                    $a = $rw($n->a);
                    $b = $rw($n->b);
                    $v = $n->iv + $st;
                    $st++;
                    return (object)['tag' => 3, 'iv' => $v, 'a' => $a, 'b' => $b];
                }
                $pairs = [];
                foreach ($n->pairs as $p) {
                    $pairs[] = [$rw($p[0]), $rw($p[1])];
                }
                return (object)['tag' => 4, 'pairs' => $pairs, 'a' => $rw($n->a)];
            };
            return $hash($rw($tree));
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
