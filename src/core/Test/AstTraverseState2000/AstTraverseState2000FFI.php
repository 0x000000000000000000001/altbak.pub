<?php
// FP-style native PHP implementation; preparation is outside the timed action.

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
        $rewrite = null;
        $rewrite = function ($n, $st) use (&$rewrite) {
            if ($n->tag <= 1) {
                return [(object)['tag' => $n->tag, 'iv' => $n->iv], $st];
            }
            if ($n->tag === 2) {
                $rFn = $rewrite($n->a, $st);
                $fn = $rFn[0];
                $s = $rFn[1];
                $args = [];
                foreach ($n->args as $ch) {
                    $r = $rewrite($ch, $s);
                    $args[] = $r[0];
                    $s = $r[1];
                }
                return [(object)['tag' => 2, 'a' => $fn, 'args' => $args], $s];
            }
            if ($n->tag === 3) {
                $r1 = $rewrite($n->a, $st);
                $r2 = $rewrite($n->b, $r1[1]);
                return [(object)['tag' => 3, 'iv' => $n->iv + $r2[1], 'a' => $r1[0], 'b' => $r2[0]], $r2[1] + 1];
            }
            $s = $st;
            $pairs = [];
            foreach ($n->pairs as $p) {
                $rc = $rewrite($p[0], $s);
                $s = $rc[1];
                $rb = $rewrite($p[1], $s);
                $s = $rb[1];
                $pairs[] = [$rc[0], $rb[0]];
            }
            $rf = $rewrite($n->a, $s);
            return [(object)['tag' => 4, 'pairs' => $pairs, 'a' => $rf[0]], $rf[1]];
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
        return function ($count) use ($tree, $rewrite, $hash) {
            return $hash($rewrite($tree, 1)[0]);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
