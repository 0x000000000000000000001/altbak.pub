<?php
// FP-style native PHP implementation (merge sort and persistent AVL union-find); preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $ht = function ($t) {
            return $t === null ? 0 : $t->h;
        };
        $mkMap = function ($k, $v, $l, $r) use ($ht) {
            $hl = $ht($l);
            $hr = $ht($r);
            return (object)[
                'k' => $k,
                'v' => $v,
                'l' => $l,
                'r' => $r,
                'h' => 1 + ($hl > $hr ? $hl : $hr),
            ];
        };
        $rotR = function ($n) use ($mkMap) {
            $l = $n->l;
            return $mkMap($l->k, $l->v, $l->l, $mkMap($n->k, $n->v, $l->r, $n->r));
        };
        $rotL = function ($n) use ($mkMap) {
            $r = $n->r;
            return $mkMap($r->k, $r->v, $mkMap($n->k, $n->v, $n->l, $r->l), $r->r);
        };
        $bal = function ($k, $v, $l, $r) use ($ht, $mkMap, $rotR, $rotL) {
            $d = $ht($l) - $ht($r);
            if ($d > 1) {
                if ($ht($l->l) >= $ht($l->r)) {
                    return $rotR($mkMap($k, $v, $l, $r));
                }
                return $rotR($mkMap($k, $v, $rotL($l), $r));
            }
            if ($d < -1) {
                if ($ht($r->r) >= $ht($r->l)) {
                    return $rotL($mkMap($k, $v, $l, $r));
                }
                return $rotL($mkMap($k, $v, $l, $rotR($r)));
            }
            return $mkMap($k, $v, $l, $r);
        };
        $mapIns = null;
        $mapIns = function ($t, $k, $v) use (&$mapIns, $mkMap, $bal) {
            if ($t === null) {
                return $mkMap($k, $v, null, null);
            }
            if ($k < $t->k) {
                return $bal($t->k, $t->v, $mapIns($t->l, $k, $v), $t->r);
            }
            if ($k > $t->k) {
                return $bal($t->k, $t->v, $t->l, $mapIns($t->r, $k, $v));
            }
            return $mkMap($k, $v, $t->l, $t->r);
        };
        $mapGetOr = function ($t, $k, $def) {
            $c = $t;
            while ($c !== null) {
                if ($k < $c->k) {
                    $c = $c->l;
                } elseif ($k > $c->k) {
                    $c = $c->r;
                } else {
                    return $c->v;
                }
            }
            return $def;
        };

        $mergeSort = null;
        $mergeSort = function ($xs) use (&$mergeSort) {
            $len = \count($xs);
            if ($len <= 1) {
                return $xs;
            }
            $mid = $len >> 1;
            $left = $mergeSort(\array_slice($xs, 0, $mid));
            $right = $mergeSort(\array_slice($xs, $mid));
            $out = [];
            $i = 0;
            $j = 0;
            $nl = \count($left);
            $nr = \count($right);
            while ($i < $nl && $j < $nr) {
                if ($left[$i]->w <= $right[$j]->w) {
                    $out[] = $left[$i++];
                } else {
                    $out[] = $right[$j++];
                }
            }
            while ($i < $nl) {
                $out[] = $left[$i++];
            }
            while ($j < $nr) {
                $out[] = $right[$j++];
            }
            return $out;
        };

        $findRoot = null;
        $findRoot = function ($x, $parent) use (&$findRoot, $mapGetOr, $mapIns) {
            $p = $mapGetOr($parent, $x, $x);
            if ($p === $x) {
                return [$x, $parent];
            }
            [$root, $parent1] = $findRoot($p, $parent);
            $parent2 = ($root === $p) ? $parent1 : $mapIns($parent1, $x, $root);
            return [$root, $parent2];
        };

        $fixtureN = $size > 0 ? (int)$size : 0;
        $edges = [];
        for ($u = 0; $u < $fixtureN; $u++) {
            $edges[] = (object)['u' => $u, 'v' => ($u + 1) % $fixtureN, 'w' => 1 + (($u * 17 + 3) % 997)];
            $edges[] = (object)['u' => $u, 'v' => ($u * 7 + 13) % $fixtureN, 'w' => 1 + (($u * 31 + 11) % 997)];
            $edges[] = (object)['u' => $u, 'v' => ($u * 13 + 29) % $fixtureN, 'w' => 1 + (($u * 47 + 5) % 997)];
        }

        return function ($count) use ($edges, $fixtureN, $mergeSort, $findRoot, $mapGetOr, $mapIns) {
            $n = $count < 0 ? 0 : ($count > $fixtureN ? $fixtureN : (int)$count);
            if ($n <= 1) {
                return 0;
            }
            $m = $n * 3;
            $slice = $m === \count($edges) ? $edges : \array_slice($edges, 0, $m);
            $sorted = $mergeSort($slice);
            $limit = $n - 1;
            $st = \array_reduce(
                $sorted,
                function ($cur, $e) use ($n, $limit, $findRoot, $mapGetOr, $mapIns) {
                    if ($cur->taken >= $limit || $e->u >= $n || $e->v >= $n) {
                        return $cur;
                    }
                    [$ru, $p1] = $findRoot($e->u, $cur->parent);
                    [$rv, $p2] = $findRoot($e->v, $p1);
                    if ($ru === $rv) {
                        return (object)['parent' => $p2, 'rank' => $cur->rank, 'taken' => $cur->taken, 'total' => $cur->total];
                    }
                    $rku = $mapGetOr($cur->rank, $ru, 0);
                    $rkv = $mapGetOr($cur->rank, $rv, 0);
                    if ($rku < $rkv) {
                        $p3 = $mapIns($p2, $ru, $rv);
                        $r3 = $cur->rank;
                    } elseif ($rku > $rkv) {
                        $p3 = $mapIns($p2, $rv, $ru);
                        $r3 = $cur->rank;
                    } else {
                        $p3 = $mapIns($p2, $rv, $ru);
                        $r3 = $mapIns($cur->rank, $ru, $rku + 1);
                    }
                    return (object)[
                        'parent' => $p3,
                        'rank' => $r3,
                        'taken' => $cur->taken + 1,
                        'total' => ($cur->total + $e->w) % 1000003,
                    ];
                },
                (object)['parent' => null, 'rank' => null, 'taken' => 0, 'total' => 0]
            );
            $res = ($st->total * 13 + $st->taken) % 1000003;
            return (($res << 32) >> 32);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
