<?php
// FP-style native PHP implementation (persistent AVL ordered map); preparation is outside the timed action.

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
        $ins = null;
        $ins = function ($t, $k, $v) use (&$ins, $mk, $bal) {
            if ($t === null) {
                return $mk($k, $v, null, null);
            }
            $cmp = \strcmp($k, $t->k);
            if ($cmp < 0) {
                return $bal($t->k, $t->v, $ins($t->l, $k, $v), $t->r);
            }
            if ($cmp > 0) {
                return $bal($t->k, $t->v, $t->l, $ins($t->r, $k, $v));
            }
            return $mk($k, $v, $t->l, $t->r);
        };
        $lookup = function ($t, $k) {
            $c = $t;
            while ($c !== null) {
                $cmp = \strcmp($k, $c->k);
                if ($cmp < 0) {
                    $c = $c->l;
                } elseif ($cmp > 0) {
                    $c = $c->r;
                } else {
                    return $c->v;
                }
            }
            return 0;
        };
        $foldBalances = null;
        $foldBalances = function ($t, $acc) use (&$foldBalances) {
            if ($t === null) {
                return $acc;
            }
            $acc = $foldBalances($t->l, $acc);
            $acc = ($acc * 3 + $t->v) % 1000003;
            return $foldBalances($t->r, $acc);
        };

        $applyTx = function ($st, $tx) use ($lookup, $ins) {
            if ($tx->tag === 0) {
                $cur = $lookup($st->balances, $tx->acc);
                return (object)[
                    'balances' => $ins($st->balances, $tx->acc, $cur + $tx->amt),
                    'rejected' => $st->rejected,
                    'fees' => $st->fees,
                ];
            }
            if ($tx->tag === 1) {
                $cur = $lookup($st->balances, $tx->acc);
                if ($cur < $tx->amt) {
                    return (object)[
                        'balances' => $st->balances,
                        'rejected' => $st->rejected + 1,
                        'fees' => $st->fees,
                    ];
                }
                return (object)[
                    'balances' => $ins($st->balances, $tx->acc, $cur - $tx->amt),
                    'rejected' => $st->rejected,
                    'fees' => $st->fees,
                ];
            }
            $fee = \intdiv($tx->amt, 50);
            if ($fee < 1) {
                $fee = 1;
            }
            $curSrc = $lookup($st->balances, $tx->src);
            if ($tx->src === $tx->dst || $curSrc < $tx->amt + $fee) {
                return (object)[
                    'balances' => $st->balances,
                    'rejected' => $st->rejected + 1,
                    'fees' => $st->fees,
                ];
            }
            $curDst = $lookup($st->balances, $tx->dst);
            $b1 = $ins($st->balances, $tx->src, $curSrc - $tx->amt - $fee);
            $b2 = $ins($b1, $tx->dst, $curDst + $tx->amt);
            return (object)[
                'balances' => $b2,
                'rejected' => $st->rejected,
                'fees' => ($st->fees + $fee) % 1000003,
            ];
        };

        $accts = [];
        for ($i = 0; $i < 64; $i++) {
            $accts[] = 'acct_' . $i;
        }
        $txs = [];
        for ($i = 0; $i < $size; $i++) {
            if ($i < 64) {
                $txs[] = (object)['tag' => 0, 'acc' => $accts[$i], 'amt' => 500 + (($i * 37) % 500)];
            } else {
                $m = $i % 5;
                if ($m === 0) {
                    $txs[] = (object)['tag' => 0, 'acc' => $accts[($i * 7) % 64], 'amt' => 50 + (($i * 13) % 200)];
                } elseif ($m === 1) {
                    $txs[] = (object)['tag' => 1, 'acc' => $accts[($i * 11) % 64], 'amt' => 30 + (($i * 17) % 300)];
                } else {
                    $txs[] = (object)[
                        'tag' => 2,
                        'src' => $accts[($i * 13 + 3) % 64],
                        'dst' => $accts[($i * 29 + 7) % 64],
                        'amt' => 20 + (($i * 19) % 180),
                    ];
                }
            }
        }

        return function ($count) use ($txs, $applyTx, $foldBalances) {
            $slice = ($count === \count($txs)) ? $txs : \array_slice($txs, 0, $count);
            $final = \array_reduce(
                $slice,
                $applyTx,
                (object)['balances' => null, 'rejected' => 0, 'fees' => 0]
            );
            $balSum = $foldBalances($final->balances, 0);
            return ($balSum + $final->fees * 7 + $final->rejected * 19) % 1000003;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
