<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $mod = function ($a, $b) {
            $r = $a % $b;
            return $r < 0 ? $r + $b : $r;
        };

        $kvH = function ($t) {
            return $t === null ? 0 : $t->h;
        };
        $kvSz = function ($t) {
            return $t === null ? 0 : $t->sz;
        };
        $kvMk = function ($k, $val, $tick, $l, $r) use ($kvH, $kvSz) {
            $hl = $kvH($l);
            $hr = $kvH($r);
            return (object)[
                'k' => $k,
                'val' => $val,
                'tick' => $tick,
                'h' => 1 + ($hl > $hr ? $hl : $hr),
                'sz' => $kvSz($l) + 1 + $kvSz($r),
                'l' => $l,
                'r' => $r,
            ];
        };
        $kvRotR = function ($n) use ($kvMk) {
            $l = $n->l;
            return $kvMk($l->k, $l->val, $l->tick, $l->l, $kvMk($n->k, $n->val, $n->tick, $l->r, $n->r));
        };
        $kvRotL = function ($n) use ($kvMk) {
            $r = $n->r;
            return $kvMk($r->k, $r->val, $r->tick, $kvMk($n->k, $n->val, $n->tick, $n->l, $r->l), $r->r);
        };
        $kvBal = function ($k, $val, $tick, $l, $r) use ($kvH, $kvMk, $kvRotR, $kvRotL) {
            $d = $kvH($l) - $kvH($r);
            if ($d > 1) {
                if ($kvH($l->l) >= $kvH($l->r)) {
                    return $kvRotR($kvMk($k, $val, $tick, $l, $r));
                }
                return $kvRotR($kvMk($k, $val, $tick, $kvRotL($l), $r));
            }
            if ($d < -1) {
                if ($kvH($r->r) >= $kvH($r->l)) {
                    return $kvRotL($kvMk($k, $val, $tick, $l, $r));
                }
                return $kvRotL($kvMk($k, $val, $tick, $l, $kvRotR($r)));
            }
            return $kvMk($k, $val, $tick, $l, $r);
        };
        $kvLookup = function ($t, $k) {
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
        $kvInsert = null;
        $kvInsert = function ($t, $k, $val, $tick) use (&$kvInsert, $kvMk, $kvBal) {
            if ($t === null) {
                return $kvMk($k, $val, $tick, null, null);
            }
            if ($k < $t->k) {
                return $kvBal($t->k, $t->val, $t->tick, $kvInsert($t->l, $k, $val, $tick), $t->r);
            }
            if ($k > $t->k) {
                return $kvBal($t->k, $t->val, $t->tick, $t->l, $kvInsert($t->r, $k, $val, $tick));
            }
            return $kvMk($k, $val, $tick, $t->l, $t->r);
        };
        $kvPopMin = null;
        $kvPopMin = function ($t) use (&$kvPopMin, $kvBal) {
            if ($t->l === null) {
                return [$t->k, $t->val, $t->tick, $t->r];
            }
            [$mk, $mv, $mt, $nl] = $kvPopMin($t->l);
            return [$mk, $mv, $mt, $kvBal($t->k, $t->val, $t->tick, $nl, $t->r)];
        };
        $kvDelete = null;
        $kvDelete = function ($t, $k) use (&$kvDelete, $kvBal, $kvPopMin) {
            if ($t === null) {
                return null;
            }
            if ($k < $t->k) {
                return $kvBal($t->k, $t->val, $t->tick, $kvDelete($t->l, $k), $t->r);
            }
            if ($k > $t->k) {
                return $kvBal($t->k, $t->val, $t->tick, $t->l, $kvDelete($t->r, $k));
            }
            if ($t->l === null) {
                return $t->r;
            }
            if ($t->r === null) {
                return $t->l;
            }
            [$mk, $mv, $mt, $nr] = $kvPopMin($t->r);
            return $kvBal($mk, $mv, $mt, $t->l, $nr);
        };

        $tkH = function ($t) {
            return $t === null ? 0 : $t->h;
        };
        $tkMk = function ($tick, $key, $l, $r) use ($tkH) {
            $hl = $tkH($l);
            $hr = $tkH($r);
            return (object)[
                'tick' => $tick,
                'key' => $key,
                'h' => 1 + ($hl > $hr ? $hl : $hr),
                'l' => $l,
                'r' => $r,
            ];
        };
        $tkRotR = function ($n) use ($tkMk) {
            $l = $n->l;
            return $tkMk($l->tick, $l->key, $l->l, $tkMk($n->tick, $n->key, $l->r, $n->r));
        };
        $tkRotL = function ($n) use ($tkMk) {
            $r = $n->r;
            return $tkMk($r->tick, $r->key, $tkMk($n->tick, $n->key, $n->l, $r->l), $r->r);
        };
        $tkBal = function ($tick, $key, $l, $r) use ($tkH, $tkMk, $tkRotR, $tkRotL) {
            $d = $tkH($l) - $tkH($r);
            if ($d > 1) {
                if ($tkH($l->l) >= $tkH($l->r)) {
                    return $tkRotR($tkMk($tick, $key, $l, $r));
                }
                return $tkRotR($tkMk($tick, $key, $tkRotL($l), $r));
            }
            if ($d < -1) {
                if ($tkH($r->r) >= $tkH($r->l)) {
                    return $tkRotL($tkMk($tick, $key, $l, $r));
                }
                return $tkRotL($tkMk($tick, $key, $l, $tkRotR($r)));
            }
            return $tkMk($tick, $key, $l, $r);
        };
        $tkInsert = null;
        $tkInsert = function ($t, $tick, $key) use (&$tkInsert, $tkMk, $tkBal) {
            if ($t === null) {
                return $tkMk($tick, $key, null, null);
            }
            if ($tick < $t->tick) {
                return $tkBal($t->tick, $t->key, $tkInsert($t->l, $tick, $key), $t->r);
            }
            if ($tick > $t->tick) {
                return $tkBal($t->tick, $t->key, $t->l, $tkInsert($t->r, $tick, $key));
            }
            return $tkMk($tick, $key, $t->l, $t->r);
        };
        $tkFindMin = function ($t) {
            if ($t === null) {
                return null;
            }
            $c = $t;
            while ($c->l !== null) {
                $c = $c->l;
            }
            return $c;
        };
        $tkPopMin = null;
        $tkPopMin = function ($t) use (&$tkPopMin, $tkBal) {
            if ($t->l === null) {
                return [$t->tick, $t->key, $t->r];
            }
            [$mt, $mk, $nl] = $tkPopMin($t->l);
            return [$mt, $mk, $tkBal($t->tick, $t->key, $nl, $t->r)];
        };
        $tkDelete = null;
        $tkDelete = function ($t, $tick) use (&$tkDelete, $tkBal, $tkPopMin) {
            if ($t === null) {
                return null;
            }
            if ($tick < $t->tick) {
                return $tkBal($t->tick, $t->key, $tkDelete($t->l, $tick), $t->r);
            }
            if ($tick > $t->tick) {
                return $tkBal($t->tick, $t->key, $t->l, $tkDelete($t->r, $tick));
            }
            if ($t->l === null) {
                return $t->r;
            }
            if ($t->r === null) {
                return $t->l;
            }
            [$mt, $mk, $nr] = $tkPopMin($t->r);
            return $tkBal($mt, $mk, $t->l, $nr);
        };

        $lruGet = function ($k, $st) use ($mod, $kvLookup, $kvInsert, $tkDelete, $tkInsert) {
            $found = $kvLookup($st->byKey, $k);
            if ($found === null) {
                return (object)[
                    'cap' => $st->cap,
                    'tick' => $st->tick,
                    'byKey' => $st->byKey,
                    'byTick' => $st->byTick,
                    'acc' => $mod($st->acc * 3 + 1, 1000003),
                ];
            }
            $t = $st->tick + 1;
            $byTick = $tkInsert($tkDelete($st->byTick, $found->tick), $t, $k);
            $byKey = $kvInsert($st->byKey, $k, $found->val, $t);
            return (object)[
                'cap' => $st->cap,
                'tick' => $t,
                'byKey' => $byKey,
                'byTick' => $byTick,
                'acc' => $mod($st->acc * 3 + $found->val, 1000003),
            ];
        };

        $lruPut = function ($k, $val, $st) use ($kvLookup, $kvSz, $kvInsert, $kvDelete, $tkFindMin, $tkDelete, $tkInsert) {
            $t = $st->tick + 1;
            $found = $kvLookup($st->byKey, $k);
            if ($found !== null) {
                $byTick = $tkInsert($tkDelete($st->byTick, $found->tick), $t, $k);
                $byKey = $kvInsert($st->byKey, $k, $val, $t);
                return (object)[
                    'cap' => $st->cap,
                    'tick' => $t,
                    'byKey' => $byKey,
                    'byTick' => $byTick,
                    'acc' => $st->acc,
                ];
            }
            $byKey1 = $st->byKey;
            $byTick1 = $st->byTick;
            if ($kvSz($st->byKey) >= $st->cap) {
                $oldest = $tkFindMin($st->byTick);
                if ($oldest !== null) {
                    $byKey1 = $kvDelete($st->byKey, $oldest->key);
                    $byTick1 = $tkDelete($st->byTick, $oldest->tick);
                }
            }
            return (object)[
                'cap' => $st->cap,
                'tick' => $t,
                'byKey' => $kvInsert($byKey1, $k, $val, $t),
                'byTick' => $tkInsert($byTick1, $t, $k),
                'acc' => $st->acc,
            ];
        };

        $stepOp = function ($st, $op) use ($lruGet, $lruPut) {
            return $op->isPut ? $lruPut($op->k, $op->v, $st) : $lruGet($op->k, $st);
        };

        $ops = [];
        for ($i = 0; $i < $size; $i++) {
            $k = $mod($i * 37 + 13, 192);
            if ($i % 3 === 0) {
                $ops[] = (object)['isPut' => true, 'k' => $k, 'v' => $mod($i * 11 + 5, 997)];
            } else {
                $ops[] = (object)['isPut' => false, 'k' => $k, 'v' => 0];
            }
        }

        return function ($count) use ($ops, $stepOp) {
            $slice = $count === \count($ops) ? $ops : \array_slice($ops, 0, $count);
            $init = (object)['cap' => 128, 'tick' => 0, 'byKey' => null, 'byTick' => null, 'acc' => 0];
            $final = \array_reduce($slice, $stepOp, $init);
            return (($final->acc << 32) >> 32);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
