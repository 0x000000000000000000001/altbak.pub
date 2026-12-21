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
        $ins = null;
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
            return null;
        };
        $popMin = null;
        $popMin = function ($t) use (&$popMin, $bal) {
            if ($t->l === null) {
                return [$t->k, $t->v, $t->r];
            }
            [$mk0, $mv0, $nl] = $popMin($t->l);
            return [$mk0, $mv0, $bal($t->k, $t->v, $nl, $t->r)];
        };
        $del = null;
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
        $findMin = function ($t) {
            if ($t === null) {
                return null;
            }
            $c = $t;
            while ($c->l !== null) {
                $c = $c->l;
            }
            return [$c->k, $c->v];
        };
        $findMax = function ($t) {
            if ($t === null) {
                return null;
            }
            $c = $t;
            while ($c->r !== null) {
                $c = $c->r;
            }
            return [$c->k, $c->v];
        };
        $countOrders = null;
        $countOrders = function ($t) use (&$countOrders) {
            if ($t === null) {
                return 0;
            }
            return $countOrders($t->l) + \count($t->v) + $countOrders($t->r);
        };

        $addLevel = function ($price, $ord, $m) use ($lookup, $ins) {
            $xs = $lookup($m, $price);
            if ($xs === null) {
                return $ins($m, $price, [$ord]);
            }
            $nxt = $xs;
            $nxt[] = $ord;
            return $ins($m, $price, $nxt);
        };

        $matchLevel = function ($qty0, $queue) {
            $rem = $qty0;
            $filled = 0;
            $kept = [];
            foreach ($queue as $o) {
                if ($rem <= 0) {
                    $kept[] = $o;
                } elseif ($o->qty <= $rem) {
                    $rem -= $o->qty;
                    $filled += $o->qty;
                } else {
                    $filled += $rem;
                    $kept[] = (object)[
                        'id' => $o->id,
                        'side' => $o->side,
                        'price' => $o->price,
                        'qty' => $o->qty - $rem,
                    ];
                    $rem = 0;
                }
            }
            return [$rem, $kept, $filled];
        };

        $matchBuy = null;
        $matchBuy = function ($ord, $bk) use (&$matchBuy, $findMin, $matchLevel, $del, $ins, $addLevel) {
            if ($ord->qty <= 0) {
                return $bk;
            }
            $minAsk = $findMin($bk->asks);
            if ($minAsk !== null && $minAsk[0] <= $ord->price) {
                $askPrice = $minAsk[0];
                [$rem, $rest, $filled] = $matchLevel($ord->qty, $minAsk[1]);
                $asks2 = \count($rest) === 0 ? $del($bk->asks, $askPrice) : $ins($bk->asks, $askPrice, $rest);
                $bk2 = (object)[
                    'bids' => $bk->bids,
                    'asks' => $asks2,
                    'volume' => ($bk->volume + $filled) % 1000003,
                    'turnover' => ($bk->turnover + $filled * $askPrice) % 1000003,
                ];
                $ord2 = (object)[
                    'id' => $ord->id,
                    'side' => $ord->side,
                    'price' => $ord->price,
                    'qty' => $rem,
                ];
                return $matchBuy($ord2, $bk2);
            }
            return (object)[
                'bids' => $addLevel($ord->price, $ord, $bk->bids),
                'asks' => $bk->asks,
                'volume' => $bk->volume,
                'turnover' => $bk->turnover,
            ];
        };

        $matchSell = null;
        $matchSell = function ($ord, $bk) use (&$matchSell, $findMax, $matchLevel, $del, $ins, $addLevel) {
            if ($ord->qty <= 0) {
                return $bk;
            }
            $maxBid = $findMax($bk->bids);
            if ($maxBid !== null && $maxBid[0] >= $ord->price) {
                $bidPrice = $maxBid[0];
                [$rem, $rest, $filled] = $matchLevel($ord->qty, $maxBid[1]);
                $bids2 = \count($rest) === 0 ? $del($bk->bids, $bidPrice) : $ins($bk->bids, $bidPrice, $rest);
                $bk2 = (object)[
                    'bids' => $bids2,
                    'asks' => $bk->asks,
                    'volume' => ($bk->volume + $filled) % 1000003,
                    'turnover' => ($bk->turnover + $filled * $bidPrice) % 1000003,
                ];
                $ord2 = (object)[
                    'id' => $ord->id,
                    'side' => $ord->side,
                    'price' => $ord->price,
                    'qty' => $rem,
                ];
                return $matchSell($ord2, $bk2);
            }
            return (object)[
                'bids' => $bk->bids,
                'asks' => $addLevel($ord->price, $ord, $bk->asks),
                'volume' => $bk->volume,
                'turnover' => $bk->turnover,
            ];
        };

        $processOrder = function ($bk, $ord) use ($matchBuy, $matchSell) {
            return $ord->side === 0 ? $matchBuy($ord, $bk) : $matchSell($ord, $bk);
        };

        $orders = [];
        for ($i = 0; $i < $size; $i++) {
            $orders[] = (object)[
                'id' => $i,
                'side' => ($i % 2 === 0) ? 0 : 1,
                'price' => 95 + (($i * 17 + 3) % 20),
                'qty' => 1 + (($i * 7 + 2) % 15),
            ];
        }

        return function ($count) use ($orders, $processOrder, $countOrders) {
            $slice = ($count === \count($orders)) ? $orders : \array_slice($orders, 0, $count);
            $final = \array_reduce(
                $slice,
                $processOrder,
                (object)['bids' => null, 'asks' => null, 'volume' => 0, 'turnover' => 0]
            );
            $bidCount = $countOrders($final->bids);
            $askCount = $countOrders($final->asks);
            return ($final->turnover + $final->volume * 7 + $bidCount * 13 + $askCount * 19) % 1000003;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
