<?php
// FP-style native PHP implementation (persistent AVL ordered map); preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $mkKey = function ($i) {
            return ($i * 7919 + 104729) % 100003;
        };
        $ht = function ($t) {
            return $t === null ? 0 : $t->h;
        };
        $mk = function ($k, $v, $l, $r) use ($ht) {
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
        $rotR = function ($n) use ($mk) {
            $l = $n->l;
            return $mk($l->k, $l->v, $l->l, $mk($n->k, $n->v, $l->r, $n->r));
        };
        $rotL = function ($n) use ($mk) {
            $r = $n->r;
            return $mk($r->k, $r->v, $mk($n->k, $n->v, $n->l, $r->l), $r->r);
        };
        $bal = function ($k, $v, $l, $r) use ($ht, $mk, $rotR, $rotL) {
            $d = $ht($l) - $ht($r);
            if ($d > 1) {
                if ($ht($l->l) >= $ht($l->r)) {
                    return $rotR($mk($k, $v, $l, $r));
                }
                return $rotR($mk($k, $v, $rotL($l), $r));
            }
            if ($d < -1) {
                if ($ht($r->r) >= $ht($r->l)) {
                    return $rotL($mk($k, $v, $l, $r));
                }
                return $rotL($mk($k, $v, $l, $rotR($r)));
            }
            return $mk($k, $v, $l, $r);
        };
        $ins = function ($t, $k, $v) use (&$ins, $mk, $bal) {
            if ($t === null) {
                return $mk($k, $v, null, null);
            }
            if ($k < $t->k) {
                return $bal($t->k, $t->v, $ins($t->l, $k, $v), $t->r);
            }
            if ($k > $t->k) {
                return $bal($t->k, $t->v, $t->l, $ins($t->r, $k, $v));
            }
            return $mk($k, $v, $t->l, $t->r);
        };
        $lookup = function ($t, $k) {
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
        $popMin = function ($t) use (&$popMin, $bal) {
            if ($t->l === null) {
                return [$t->k, $t->v, $t->r];
            }
            [$mk0, $mv0, $nl] = $popMin($t->l);
            return [$mk0, $mv0, $bal($t->k, $t->v, $nl, $t->r)];
        };
        $del = function ($t, $k) use (&$del, $bal, $popMin) {
            if ($t === null) {
                return null;
            }
            if ($k < $t->k) {
                return $bal($t->k, $t->v, $del($t->l, $k), $t->r);
            }
            if ($k > $t->k) {
                return $bal($t->k, $t->v, $t->l, $del($t->r, $k));
            }
            if ($t->l === null) {
                return $t->r;
            }
            if ($t->r === null) {
                return $t->l;
            }
            [$mk0, $mv0, $nr] = $popMin($t->r);
            return $bal($mk0, $mv0, $t->l, $nr);
        };
        $sumSize = function ($t) use (&$sumSize) {
            if ($t === null) {
                return [0, 0];
            }
            [$ls, $lc] = $sumSize($t->l);
            [$rs, $rc] = $sumSize($t->r);
            return [$ls + $t->v + $rs, $lc + 1 + $rc];
        };

        $pairs = [];
        $queries = [];
        for ($i = 0; $i < $size; $i++) {
            $pairs[] = [$mkKey($i), $i + 1];
            $queries[] = ($i % 2 === 0) ? $mkKey($i) : $mkKey($i + $size);
        }
        $delCount = $size >> 2;
        $deletes = [];
        for ($i = 0; $i < $delCount; $i++) {
            $deletes[] = $mkKey($i * 4);
        }

        return function ($_count) use ($pairs, $queries, $deletes, $ins, $lookup, $del, $sumSize) {
            $m0 = \array_reduce($pairs, function ($m, $p) use ($ins) {
                return $ins($m, $p[0], $p[1]);
            }, null);
            $lsum = \array_reduce($queries, function ($acc, $k) use ($lookup, $m0) {
                return $acc + $lookup($m0, $k);
            }, 0);
            $m1 = \array_reduce($deletes, function ($m, $k) use ($del) {
                return $del($m, $k);
            }, $m0);
            [$rsum, $sz] = $sumSize($m1);
            return $lsum + $rsum + $sz;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
