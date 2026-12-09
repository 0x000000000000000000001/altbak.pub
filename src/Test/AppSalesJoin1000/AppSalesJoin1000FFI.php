<?php
// FP-style native PHP implementation (persistent AVL ordered maps); preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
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

        $pIns = null;
        $pIns = function ($t, $k, $v) use (&$pIns, $mk, $bal) {
            if ($t === null) {
                return $mk($k, $v, null, null);
            }
            if ($k < $t->k) {
                return $bal($t->k, $t->v, $pIns($t->l, $k, $v), $t->r);
            }
            if ($k > $t->k) {
                return $bal($t->k, $t->v, $t->l, $pIns($t->r, $k, $v));
            }
            return $mk($k, $v, $t->l, $t->r);
        };
        $pLookup = function ($t, $k) {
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
            return null;
        };

        $cmpKey = function ($a, $b) {
            if ($a[0] !== $b[0]) {
                return $a[0] < $b[0] ? -1 : 1;
            }
            if ($a[1] !== $b[1]) {
                return $a[1] < $b[1] ? -1 : 1;
            }
            return 0;
        };
        $gIns = null;
        $gIns = function ($t, $k, $v) use (&$gIns, $mk, $bal, $cmpKey) {
            if ($t === null) {
                return $mk($k, $v, null, null);
            }
            $c = $cmpKey($k, $t->k);
            if ($c < 0) {
                return $bal($t->k, $t->v, $gIns($t->l, $k, $v), $t->r);
            }
            if ($c > 0) {
                return $bal($t->k, $t->v, $t->l, $gIns($t->r, $k, $v));
            }
            return $mk($k, $v, $t->l, $t->r);
        };
        $gLookup = function ($t, $k) use ($cmpKey) {
            $c = $t;
            while ($c !== null) {
                $cmp = $cmpKey($k, $c->k);
                if ($cmp < 0) {
                    $c = $c->l;
                } elseif ($cmp > 0) {
                    $c = $c->r;
                } else {
                    return $c->v;
                }
            }
            return null;
        };
        $gValuesGo = null;
        $gValuesGo = function ($t, &$dst) use (&$gValuesGo) {
            if ($t === null) {
                return;
            }
            $gValuesGo($t->l, $dst);
            $dst[] = $t->v;
            $gValuesGo($t->r, $dst);
        };

        $prods = [];
        for ($i = 0; $i < 100; $i++) {
            $cost = 20 + (($i * 19 + 5) % 180);
            $prods[] = (object)[
                'prodId' => $i,
                'cat' => $i % 10,
                'unitPrice' => $cost + 10 + (($i * 13) % 90),
                'cost' => $cost,
            ];
        }
        $sales = [];
        for ($i = 0; $i < $size; $i++) {
            $sales[] = (object)[
                'prodId' => ($i * 37 + 11) % 120,
                'region' => ($i * 7 + 3) % 8,
                'qty' => 1 + (($i * 5) % 12),
            ];
        }

        return function ($count) use ($prods, $sales, $pIns, $pLookup, $gIns, $gLookup, $gValuesGo) {
            $prodMap = \array_reduce($prods, function ($m, $p) use ($pIns) {
                return $pIns($m, $p->prodId, $p);
            }, null);
            $slice = ($count === \count($sales)) ? $sales : \array_slice($sales, 0, $count);
            $grouped = \array_reduce($slice, function ($m, $s) use ($prodMap, $pLookup, $gLookup, $gIns) {
                $p = $pLookup($prodMap, $s->prodId);
                if ($p === null) {
                    return $m;
                }
                $key = [$s->region, $p->cat];
                $rev = $s->qty * $p->unitPrice;
                $prof = $s->qty * ($p->unitPrice - $p->cost);
                $g = $gLookup($m, $key);
                if ($g === null) {
                    return $gIns($m, $key, (object)['revenue' => $rev, 'profit' => $prof, 'units' => $s->qty]);
                }
                return $gIns($m, $key, (object)[
                    'revenue' => $g->revenue + $rev,
                    'profit' => $g->profit + $prof,
                    'units' => $g->units + $s->qty,
                ]);
            }, null);

            $sorted = [];
            $gValuesGo($grouped, $sorted);
            // PHP 8 usort is guaranteed stable, preserving ascending (region, cat) tie order.
            \usort($sorted, function ($a, $b) {
                return $b->profit <=> $a->profit;
            });
            return \array_reduce($sorted, function ($acc, $g) {
                return ($acc * 31 + $g->revenue + $g->profit * 3 + $g->units) % 1000003;
            }, 0);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
