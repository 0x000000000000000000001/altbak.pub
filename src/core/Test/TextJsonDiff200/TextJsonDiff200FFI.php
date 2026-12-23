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
            return null;
        };
        $toListGo = null;
        $toListGo = function ($t, &$dst) use (&$toListGo) {
            if ($t === null) {
                return;
            }
            $toListGo($t->l, $dst);
            $dst[] = [$t->k, $t->v];
            $toListGo($t->r, $dst);
        };
        $toList = function ($t) use ($toListGo) {
            $dst = [];
            $toListGo($t, $dst);
            return $dst;
        };

        $eqJVal = null;
        $eqJVal = function ($a, $b) use (&$eqJVal, $toList) {
            if ($a->tag !== $b->tag) {
                return false;
            }
            $tag = $a->tag;
            if ($tag === 0) {
                return true;
            }
            if ($tag === 1) {
                return $a->b === $b->b;
            }
            if ($tag === 2) {
                return $a->n === $b->n;
            }
            if ($tag === 3) {
                return $a->s === $b->s;
            }
            if ($tag === 4) {
                $na = \count($a->xs);
                if ($na !== \count($b->xs)) {
                    return false;
                }
                for ($i = 0; $i < $na; $i++) {
                    if (!$eqJVal($a->xs[$i], $b->xs[$i])) {
                        return false;
                    }
                }
                return true;
            }
            $sa = $toList($a->m);
            $sb = $toList($b->m);
            $na = \count($sa);
            if ($na !== \count($sb)) {
                return false;
            }
            for ($i = 0; $i < $na; $i++) {
                if ($sa[$i][0] !== $sb[$i][0] || !$eqJVal($sa[$i][1], $sb[$i][1])) {
                    return false;
                }
            }
            return true;
        };

        $diffObj = null;
        $diffObj = function ($a, $b) use (&$diffObj, $toList, $lookup, $eqJVal) {
            $onA = \array_reduce($toList($a), function ($acc, $kv) use ($b, $lookup, $eqJVal, $diffObj) {
                $k = $kv[0];
                $va = $kv[1];
                $vb = $lookup($b, $k);
                if ($vb === null) {
                    $acc[] = (object)['tag' => 1, 'k' => $k];
                    return $acc;
                }
                if ($eqJVal($va, $vb)) {
                    return $acc;
                }
                if ($va->tag === 5 && $vb->tag === 5) {
                    $sub = $diffObj($va->m, $vb->m);
                    if (\count($sub) > 0) {
                        $acc[] = (object)['tag' => 3, 'k' => $k, 'ps' => $sub];
                    }
                    return $acc;
                }
                $acc[] = (object)['tag' => 2, 'k' => $k, 'v' => $vb];
                return $acc;
            }, []);
            return \array_reduce($toList($b), function ($acc, $kv) use ($a, $lookup) {
                if ($lookup($a, $kv[0]) === null) {
                    $acc[] = (object)['tag' => 0, 'k' => $kv[0], 'v' => $kv[1]];
                }
                return $acc;
            }, $onA);
        };

        $scorePatch = null;
        $scorePatch = function ($p) use (&$scorePatch) {
            $tag = $p->tag;
            if ($tag === 0) {
                return 3;
            }
            if ($tag === 1) {
                return 5;
            }
            if ($tag === 2) {
                $v = $p->v;
                if ($v->tag === 2) {
                    return 7 + ((($v->n % 19) + 19) % 19);
                }
                if ($v->tag === 1) {
                    return $v->b ? 11 : 13;
                }
                return 17;
            }
            return \array_reduce($p->ps, function ($a, $sp) use ($scorePatch) {
                return ($a * 3 + $scorePatch($sp)) % 1000003;
            }, 1);
        };

        $mkNode = function ($variant, $i) use ($ins) {
            $ver = ($variant === 1 && $i % 4 === 0) ? 2 : 1;
            $tag = ($variant === 1 && $i % 6 === 0) ? 'new' : 'old';
            $meta = null;
            $meta = $ins($meta, 'ver', (object)['tag' => 2, 'n' => $ver]);
            $meta = $ins($meta, 'tag', (object)['tag' => 3, 's' => $tag]);

            $scoreAdd = ($i % 5 === 0) ? 7 : 0;
            $flagAdd = ($i % 9 === 0) ? 1 : 0;
            $base = null;
            $base = $ins($base, 'id', (object)['tag' => 2, 'n' => $i]);
            $base = $ins($base, 'score', (object)['tag' => 2, 'n' => ($i * 13 + $variant * $scoreAdd) % 500]);
            $base = $ins($base, 'flag', (object)['tag' => 1, 'b' => (($i + $variant * $flagAdd) % 2 === 0)]);
            $base = $ins($base, 'meta', (object)['tag' => 5, 'm' => $meta]);
            if ($variant === 0 && $i % 11 === 0) {
                return $ins($base, 'legacy', (object)['tag' => 0]);
            }
            if ($variant === 1 && $i % 13 === 0) {
                return $ins($base, 'extra', (object)['tag' => 2, 'n' => $i + 1]);
            }
            return $base;
        };

        $lefts = [];
        $rights = [];
        for ($i = 0; $i < $size; $i++) {
            $lefts[] = $mkNode(0, $i);
            $rights[] = $mkNode(1, $i);
        }

        return function ($count) use ($lefts, $rights, $diffObj, $scorePatch) {
            $total = 0;
            for ($i = 0; $i < $count; $i++) {
                $ps = $diffObj($lefts[$i], $rights[$i]);
                foreach ($ps as $p) {
                    $total = ($total * 7 + $scorePatch($p)) % 1000003;
                }
            }
            return $total;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
