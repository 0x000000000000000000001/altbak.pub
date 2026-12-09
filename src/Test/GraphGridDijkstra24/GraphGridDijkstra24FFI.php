<?php
// FP-style native PHP implementation (persistent AVL map and leftist min-heap); preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $inf = 1000000000;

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
        $mapGet = function ($t, $k) use ($inf) {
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
            return $inf;
        };

        $heapRank = function ($h) {
            return $h === null ? 0 : $h->rk;
        };
        $mkHeap = function ($d, $u, $a, $b) use ($heapRank) {
            $ra = $heapRank($a);
            $rb = $heapRank($b);
            if ($ra >= $rb) {
                return (object)['rk' => $rb + 1, 'd' => $d, 'u' => $u, 'l' => $a, 'r' => $b];
            }
            return (object)['rk' => $ra + 1, 'd' => $d, 'u' => $u, 'l' => $b, 'r' => $a];
        };
        $heapMerge = null;
        $heapMerge = function ($h1, $h2) use (&$heapMerge, $mkHeap) {
            if ($h1 === null) {
                return $h2;
            }
            if ($h2 === null) {
                return $h1;
            }
            if ($h1->d <= $h2->d) {
                return $mkHeap($h1->d, $h1->u, $h1->l, $heapMerge($h1->r, $h2));
            }
            return $mkHeap($h2->d, $h2->u, $h2->l, $heapMerge($h1, $h2->r));
        };
        $heapPush = function ($h, $d, $u) use ($heapMerge) {
            return $heapMerge((object)['rk' => 1, 'd' => $d, 'u' => $u, 'l' => null, 'r' => null], $h);
        };

        $fixtureSize = $size > 0 ? (int)$size : 0;
        $total0 = $fixtureSize * $fixtureSize;
        $weights = \array_map(
            function ($i) {
                return 1 + (($i * 29 + 13) % 19);
            },
            $total0 > 0 ? \range(0, $total0 - 1) : []
        );

        return function ($count) use ($weights, $fixtureSize, $mapIns, $mapGet, $heapMerge, $heapPush) {
            $sz = $count < 0 ? 0 : ($count > $fixtureSize ? $fixtureSize : (int)$count);
            if ($sz === 0) {
                return 0;
            }
            $total = $sz * $sz;
            $w0 = $weights[0];
            $dist = $mapIns(null, 0, $w0);
            $heap = $heapPush(null, $w0, 0);

            while ($heap !== null) {
                $d = $heap->d;
                $u = $heap->u;
                $heap = $heapMerge($heap->l, $heap->r);
                if ($d > $mapGet($dist, $u)) {
                    continue;
                }
                $r = \intdiv($u, $sz);
                $c = $u % $sz;
                $nbs = [];
                if ($r > 0) {
                    $nbs[] = $u - $sz;
                }
                if ($r + 1 < $sz) {
                    $nbs[] = $u + $sz;
                }
                if ($c > 0) {
                    $nbs[] = $u - 1;
                }
                if ($c + 1 < $sz) {
                    $nbs[] = $u + 1;
                }
                [$dist, $heap] = \array_reduce(
                    $nbs,
                    function ($st, $v) use ($d, $weights, $mapGet, $mapIns, $heapPush) {
                        [$dm, $hp] = $st;
                        $nd = $d + $weights[$v];
                        if ($nd < $mapGet($dm, $v)) {
                            return [$mapIns($dm, $v, $nd), $heapPush($hp, $nd, $v)];
                        }
                        return $st;
                    },
                    [$dist, $heap]
                );
            }

            $res = \array_reduce(
                \range(0, $total - 1),
                function ($acc, $i) use ($dist, $mapGet) {
                    return ($acc * 7 + $mapGet($dist, $i)) % 1000003;
                },
                0
            );
            return (($res << 32) >> 32);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
