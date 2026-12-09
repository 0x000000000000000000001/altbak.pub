<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $mod = function ($a, $b) {
            $r = $a % $b;
            return $r < 0 ? $r + $b : $r;
        };

        $rkCmp = function ($af, $at, $bf, $bt) {
            if ($af !== $bf) {
                return $af < $bf ? -1 : 1;
            }
            if ($at !== $bt) {
                return $at < $bt ? -1 : 1;
            }
            return 0;
        };

        $knH = function ($t) {
            return $t === null ? 0 : $t->h;
        };
        $knSz = function ($t) {
            return $t === null ? 0 : $t->sz;
        };
        $knMk = function ($k, $val, $freq, $tick, $l, $r) use ($knH, $knSz) {
            $hl = $knH($l);
            $hr = $knH($r);
            return (object)[
                'k' => $k,
                'val' => $val,
                'freq' => $freq,
                'tick' => $tick,
                'h' => 1 + ($hl > $hr ? $hl : $hr),
                'sz' => $knSz($l) + 1 + $knSz($r),
                'l' => $l,
                'r' => $r,
            ];
        };
        $knRotR = function ($n) use ($knMk) {
            $l = $n->l;
            return $knMk($l->k, $l->val, $l->freq, $l->tick, $l->l, $knMk($n->k, $n->val, $n->freq, $n->tick, $l->r, $n->r));
        };
        $knRotL = function ($n) use ($knMk) {
            $r = $n->r;
            return $knMk($r->k, $r->val, $r->freq, $r->tick, $knMk($n->k, $n->val, $n->freq, $n->tick, $n->l, $r->l), $r->r);
        };
        $knBal = function ($k, $val, $freq, $tick, $l, $r) use ($knH, $knMk, $knRotR, $knRotL) {
            $d = $knH($l) - $knH($r);
            if ($d > 1) {
                if ($knH($l->l) >= $knH($l->r)) {
                    return $knRotR($knMk($k, $val, $freq, $tick, $l, $r));
                }
                return $knRotR($knMk($k, $val, $freq, $tick, $knRotL($l), $r));
            }
            if ($d < -1) {
                if ($knH($r->r) >= $knH($r->l)) {
                    return $knRotL($knMk($k, $val, $freq, $tick, $l, $r));
                }
                return $knRotL($knMk($k, $val, $freq, $tick, $l, $knRotR($r)));
            }
            return $knMk($k, $val, $freq, $tick, $l, $r);
        };
        $knLookup = function ($t, $k) {
            $c = $t;
            while ($c !== null) {
                if ($k < $c->k) {
                    $c = $c->l;
                } elseif ($k > $c->k) {
                    $c = $c->r;
                } else {
                    return $c;
                }
            }
            return null;
        };
        $knInsert = null;
        $knInsert = function ($t, $k, $val, $freq, $tick) use (&$knInsert, $knMk, $knBal) {
            if ($t === null) {
                return $knMk($k, $val, $freq, $tick, null, null);
            }
            if ($k < $t->k) {
                return $knBal($t->k, $t->val, $t->freq, $t->tick, $knInsert($t->l, $k, $val, $freq, $tick), $t->r);
            }
            if ($k > $t->k) {
                return $knBal($t->k, $t->val, $t->freq, $t->tick, $t->l, $knInsert($t->r, $k, $val, $freq, $tick));
            }
            return $knMk($k, $val, $freq, $tick, $t->l, $t->r);
        };
        $knPopMin = null;
        $knPopMin = function ($t) use (&$knPopMin, $knBal) {
            if ($t->l === null) {
                return [$t->k, $t->val, $t->freq, $t->tick, $t->r];
            }
            [$mk, $mv, $mf, $mt, $nl] = $knPopMin($t->l);
            return [$mk, $mv, $mf, $mt, $knBal($t->k, $t->val, $t->freq, $t->tick, $nl, $t->r)];
        };
        $knDelete = null;
        $knDelete = function ($t, $k) use (&$knDelete, $knBal, $knPopMin) {
            if ($t === null) {
                return null;
            }
            if ($k < $t->k) {
                return $knBal($t->k, $t->val, $t->freq, $t->tick, $knDelete($t->l, $k), $t->r);
            }
            if ($k > $t->k) {
                return $knBal($t->k, $t->val, $t->freq, $t->tick, $t->l, $knDelete($t->r, $k));
            }
            if ($t->l === null) {
                return $t->r;
            }
            if ($t->r === null) {
                return $t->l;
            }
            [$mk, $mv, $mf, $mt, $nr] = $knPopMin($t->r);
            return $knBal($mk, $mv, $mf, $mt, $t->l, $nr);
        };

        $rnH = function ($t) {
            return $t === null ? 0 : $t->h;
        };
        $rnMk = function ($freq, $tick, $key, $l, $r) use ($rnH) {
            $hl = $rnH($l);
            $hr = $rnH($r);
            return (object)[
                'freq' => $freq,
                'tick' => $tick,
                'key' => $key,
                'h' => 1 + ($hl > $hr ? $hl : $hr),
                'l' => $l,
                'r' => $r,
            ];
        };
        $rnRotR = function ($n) use ($rnMk) {
            $l = $n->l;
            return $rnMk($l->freq, $l->tick, $l->key, $l->l, $rnMk($n->freq, $n->tick, $n->key, $l->r, $n->r));
        };
        $rnRotL = function ($n) use ($rnMk) {
            $r = $n->r;
            return $rnMk($r->freq, $r->tick, $r->key, $rnMk($n->freq, $n->tick, $n->key, $n->l, $r->l), $r->r);
        };
        $rnBal = function ($freq, $tick, $key, $l, $r) use ($rnH, $rnMk, $rnRotR, $rnRotL) {
            $d = $rnH($l) - $rnH($r);
            if ($d > 1) {
                if ($rnH($l->l) >= $rnH($l->r)) {
                    return $rnRotR($rnMk($freq, $tick, $key, $l, $r));
                }
                return $rnRotR($rnMk($freq, $tick, $key, $rnRotL($l), $r));
            }
            if ($d < -1) {
                if ($rnH($r->r) >= $rnH($r->l)) {
                    return $rnRotL($rnMk($freq, $tick, $key, $l, $r));
                }
                return $rnRotL($rnMk($freq, $tick, $key, $l, $rnRotR($r)));
            }
            return $rnMk($freq, $tick, $key, $l, $r);
        };
        $rnInsert = null;
        $rnInsert = function ($t, $freq, $tick, $key) use (&$rnInsert, $rkCmp, $rnMk, $rnBal) {
            if ($t === null) {
                return $rnMk($freq, $tick, $key, null, null);
            }
            $c = $rkCmp($freq, $tick, $t->freq, $t->tick);
            if ($c < 0) {
                return $rnBal($t->freq, $t->tick, $t->key, $rnInsert($t->l, $freq, $tick, $key), $t->r);
            }
            if ($c > 0) {
                return $rnBal($t->freq, $t->tick, $t->key, $t->l, $rnInsert($t->r, $freq, $tick, $key));
            }
            return $rnMk($freq, $tick, $key, $t->l, $t->r);
        };
        $rnFindMin = function ($t) {
            if ($t === null) {
                return null;
            }
            $c = $t;
            while ($c->l !== null) {
                $c = $c->l;
            }
            return $c;
        };
        $rnPopMin = null;
        $rnPopMin = function ($t) use (&$rnPopMin, $rnBal) {
            if ($t->l === null) {
                return [$t->freq, $t->tick, $t->key, $t->r];
            }
            [$mf, $mt, $mk, $nl] = $rnPopMin($t->l);
            return [$mf, $mt, $mk, $rnBal($t->freq, $t->tick, $t->key, $nl, $t->r)];
        };
        $rnDelete = null;
        $rnDelete = function ($t, $freq, $tick) use (&$rnDelete, $rkCmp, $rnBal, $rnPopMin) {
            if ($t === null) {
                return null;
            }
            $c = $rkCmp($freq, $tick, $t->freq, $t->tick);
            if ($c < 0) {
                return $rnBal($t->freq, $t->tick, $t->key, $rnDelete($t->l, $freq, $tick), $t->r);
            }
            if ($c > 0) {
                return $rnBal($t->freq, $t->tick, $t->key, $t->l, $rnDelete($t->r, $freq, $tick));
            }
            if ($t->l === null) {
                return $t->r;
            }
            if ($t->r === null) {
                return $t->l;
            }
            [$mf, $mt, $mk, $nr] = $rnPopMin($t->r);
            return $rnBal($mf, $mt, $mk, $t->l, $nr);
        };

        $lfuGet = function ($k, $st) use ($mod, $knLookup, $knInsert, $rnDelete, $rnInsert) {
            $e = $knLookup($st->byKey, $k);
            if ($e === null) {
                return (object)[
                    'cap' => $st->cap,
                    'tick' => $st->tick,
                    'byKey' => $st->byKey,
                    'byRank' => $st->byRank,
                    'acc' => $mod($st->acc * 5 + 1, 1000003),
                ];
            }
            $t = $st->tick + 1;
            $f = $e->freq + 1;
            $byRank = $rnInsert($rnDelete($st->byRank, $e->freq, $e->tick), $f, $t, $k);
            $byKey = $knInsert($st->byKey, $k, $e->val, $f, $t);
            return (object)[
                'cap' => $st->cap,
                'tick' => $t,
                'byKey' => $byKey,
                'byRank' => $byRank,
                'acc' => $mod($st->acc * 5 + $e->val, 1000003),
            ];
        };

        $lfuPut = function ($k, $val, $st) use ($knLookup, $knSz, $knInsert, $knDelete, $rnFindMin, $rnDelete, $rnInsert) {
            $t = $st->tick + 1;
            $e = $knLookup($st->byKey, $k);
            if ($e !== null) {
                $f = $e->freq + 1;
                $byRank = $rnInsert($rnDelete($st->byRank, $e->freq, $e->tick), $f, $t, $k);
                $byKey = $knInsert($st->byKey, $k, $val, $f, $t);
                return (object)[
                    'cap' => $st->cap,
                    'tick' => $t,
                    'byKey' => $byKey,
                    'byRank' => $byRank,
                    'acc' => $st->acc,
                ];
            }
            $byKey1 = $st->byKey;
            $byRank1 = $st->byRank;
            if ($knSz($st->byKey) >= $st->cap) {
                $minNode = $rnFindMin($st->byRank);
                if ($minNode !== null) {
                    $byKey1 = $knDelete($st->byKey, $minNode->key);
                    $byRank1 = $rnDelete($st->byRank, $minNode->freq, $minNode->tick);
                }
            }
            return (object)[
                'cap' => $st->cap,
                'tick' => $t,
                'byKey' => $knInsert($byKey1, $k, $val, 1, $t),
                'byRank' => $rnInsert($byRank1, 1, $t, $k),
                'acc' => $st->acc,
            ];
        };

        $stepOp = function ($st, $op) use ($lfuGet, $lfuPut) {
            return $op->isPut ? $lfuPut($op->k, $op->v, $st) : $lfuGet($op->k, $st);
        };

        $ops = [];
        for ($i = 0; $i < $size; $i++) {
            $k = $mod($i * 29 + 7, 180);
            if ($i % 3 === 0) {
                $ops[] = (object)['isPut' => true, 'k' => $k, 'v' => $mod($i * 13 + 3, 997)];
            } else {
                $ops[] = (object)['isPut' => false, 'k' => $k, 'v' => 0];
            }
        }

        return function ($count) use ($ops, $stepOp) {
            $slice = $count === \count($ops) ? $ops : \array_slice($ops, 0, $count);
            $init = (object)['cap' => 128, 'tick' => 0, 'byKey' => null, 'byRank' => null, 'acc' => 0];
            $final = \array_reduce($slice, $stepOp, $init);
            return (($final->acc << 32) >> 32);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
