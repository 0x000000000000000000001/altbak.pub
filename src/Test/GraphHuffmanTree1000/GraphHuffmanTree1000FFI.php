<?php
// FP-style native PHP implementation (persistent AVL freq map, leftist min-heap, immutable Huffman tree); preparation is outside the timed action.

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
        $mapInc = null;
        $mapInc = function ($t, $k) use (&$mapInc, $mkMap, $bal) {
            if ($t === null) {
                return $mkMap($k, 1, null, null);
            }
            if ($k < $t->k) {
                return $bal($t->k, $t->v, $mapInc($t->l, $k), $t->r);
            }
            if ($k > $t->k) {
                return $bal($t->k, $t->v, $t->l, $mapInc($t->r, $k));
            }
            return $mkMap($k, $t->v + 1, $t->l, $t->r);
        };
        $mapGet = function ($t, $k) {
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
            return 0;
        };

        $heapRank = function ($h) {
            return $h === null ? 0 : $h->rk;
        };
        $mkHeap = function ($val, $a, $b) use ($heapRank) {
            $ra = $heapRank($a);
            $rb = $heapRank($b);
            if ($ra >= $rb) {
                return (object)['rk' => $rb + 1, 'val' => $val, 'l' => $a, 'r' => $b];
            }
            return (object)['rk' => $ra + 1, 'val' => $val, 'l' => $b, 'r' => $a];
        };
        $heapMerge = null;
        $heapMerge = function ($h1, $h2) use (&$heapMerge, $mkHeap) {
            if ($h1 === null) {
                return $h2;
            }
            if ($h2 === null) {
                return $h1;
            }
            if ($h1->val->w <= $h2->val->w) {
                return $mkHeap($h1->val, $h1->l, $heapMerge($h1->r, $h2));
            }
            return $mkHeap($h2->val, $h2->l, $heapMerge($h1, $h2->r));
        };
        $heapPush = function ($h, $val) use ($heapMerge) {
            return $heapMerge((object)['rk' => 1, 'val' => $val, 'l' => null, 'r' => null], $h);
        };

        $buildTree = null;
        $buildTree = function ($heap) use (&$buildTree, $heapMerge, $heapPush) {
            if ($heap === null) {
                return (object)['leaf' => true, 'w' => 0, 'sym' => 0];
            }
            $a = $heap->val;
            $h1 = $heapMerge($heap->l, $heap->r);
            if ($h1 === null) {
                return $a;
            }
            $b = $h1->val;
            $h2 = $heapMerge($h1->l, $h1->r);
            $combined = (object)['leaf' => false, 'w' => $a->w + $b->w, 'l' => $a, 'r' => $b];
            return $buildTree($heapPush($h2, $combined));
        };

        $weightedDepthSum = null;
        $weightedDepthSum = function ($depth, $t) use (&$weightedDepthSum) {
            if ($t->leaf) {
                return ($t->w * $depth + $t->sym) % 1000003;
            }
            return ($weightedDepthSum($depth + 1, $t->l) + $weightedDepthSum($depth + 1, $t->r)) % 1000003;
        };

        $n0 = $size > 0 ? (int)$size : 0;
        $syms = \array_map(
            function ($i) {
                return ($i * 37 + 11) % 256;
            },
            $n0 > 0 ? \range(0, $n0 - 1) : []
        );
        $symRange = \range(0, 255);

        return function ($count) use ($syms, $symRange, $mapInc, $mapGet, $heapPush, $buildTree, $weightedDepthSum) {
            $total = \count($syms);
            $k = $count < 0 ? 0 : ($count > $total ? $total : (int)$count);
            $slice = $k === $total ? $syms : \array_slice($syms, 0, $k);
            $freqs = \array_reduce(
                $slice,
                function ($m, $s) use ($mapInc) {
                    return $mapInc($m, $s);
                },
                null
            );
            $initHeap = \array_reduce(
                $symRange,
                function ($hp, $sym) use ($freqs, $mapGet, $heapPush) {
                    $w = $mapGet($freqs, $sym);
                    if ($w > 0) {
                        return $heapPush($hp, (object)['leaf' => true, 'w' => $w, 'sym' => $sym]);
                    }
                    return $hp;
                },
                null
            );
            $tree = $buildTree($initHeap);
            $bits = $weightedDepthSum(0, $tree);
            $res = \array_reduce(
                $symRange,
                function ($acc, $sym) use ($freqs, $mapGet) {
                    return ($acc * 3 + $mapGet($freqs, $sym)) % 1000003;
                },
                $bits
            );
            return (($res << 32) >> 32);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
