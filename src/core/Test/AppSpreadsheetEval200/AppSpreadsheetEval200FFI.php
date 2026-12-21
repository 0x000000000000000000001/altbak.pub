<?php
// FP-style native PHP implementation (persistent AVL memo map); preparation is outside the timed action.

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

        $mod = function ($a, $b) {
            $r = $a % $b;
            return $r < 0 ? $r + $b : $r;
        };

        $evalFormula = null;
        $evalCell = function ($sheet, $idx, $memo) use (&$evalFormula, $lookup, $ins) {
            $cached = $lookup($memo, $idx);
            if ($cached !== null) {
                return [$cached, $memo];
            }
            if ($idx < 0 || $idx >= \count($sheet)) {
                return [0, $memo];
            }
            [$v, $memo1] = $evalFormula($sheet, $sheet[$idx], $memo);
            return [$v, $ins($memo1, $idx, $v)];
        };

        $evalFormula = function ($sheet, $f, $memo) use (&$evalFormula, $evalCell, $mod) {
            $tag = $f->tag;
            if ($tag === 0) {
                return [$f->v, $memo];
            }
            if ($tag === 1) {
                return $evalCell($sheet, $f->idx, $memo);
            }
            if ($tag === 2) {
                [$va, $m1] = $evalFormula($sheet, $f->a, $memo);
                [$vb, $m2] = $evalFormula($sheet, $f->b, $m1);
                return [$mod($va + $vb, 1000003), $m2];
            }
            if ($tag === 3) {
                [$va, $m1] = $evalFormula($sheet, $f->a, $memo);
                [$vb, $m2] = $evalFormula($sheet, $f->b, $m1);
                return [$mod($va * $vb, 1000003), $m2];
            }
            if ($tag === 4) {
                $acc = 0;
                $m = $memo;
                for ($i = $f->lo; $i <= $f->hi; $i++) {
                    [$v, $m] = $evalCell($sheet, $i, $m);
                    $acc = $mod($acc + $v, 1000003);
                }
                return [$acc, $m];
            }
            [$vc, $m1] = $evalFormula($sheet, $f->c, $memo);
            if ($mod($vc, 2) === 0) {
                return $evalFormula($sheet, $f->t, $m1);
            }
            return $evalFormula($sheet, $f->e, $m1);
        };

        $sheet = [];
        for ($i = 0; $i < $size; $i++) {
            if ($i < 20) {
                $sheet[] = (object)['tag' => 0, 'v' => 3 + (($i * 11 + 5) % 47)];
            } else {
                $m = $i % 5;
                if ($m === 0) {
                    $sheet[] = (object)[
                        'tag' => 2,
                        'a' => (object)['tag' => 1, 'idx' => $i - 1],
                        'b' => (object)[
                            'tag' => 3,
                            'a' => (object)['tag' => 1, 'idx' => $i - 7],
                            'b' => (object)['tag' => 0, 'v' => 3],
                        ],
                    ];
                } elseif ($m === 1) {
                    $sheet[] = (object)['tag' => 4, 'lo' => $i > 8 ? $i - 8 : 0, 'hi' => $i - 1];
                } elseif ($m === 2) {
                    $sheet[] = (object)[
                        'tag' => 5,
                        'c' => (object)['tag' => 1, 'idx' => $i - 3],
                        't' => (object)[
                            'tag' => 2,
                            'a' => (object)['tag' => 1, 'idx' => $i - 2],
                            'b' => (object)['tag' => 0, 'v' => 11],
                        ],
                        'e' => (object)[
                            'tag' => 3,
                            'a' => (object)['tag' => 1, 'idx' => $i - 5],
                            'b' => (object)['tag' => 0, 'v' => 2],
                        ],
                    ];
                } elseif ($m === 3) {
                    $sheet[] = (object)[
                        'tag' => 3,
                        'a' => (object)['tag' => 1, 'idx' => ($i * 3) % $i],
                        'b' => (object)[
                            'tag' => 2,
                            'a' => (object)['tag' => 1, 'idx' => $i - 1],
                            'b' => (object)['tag' => 0, 'v' => 1],
                        ],
                    ];
                } else {
                    $sheet[] = (object)[
                        'tag' => 2,
                        'a' => (object)['tag' => 4, 'lo' => $i > 5 ? $i - 5 : 0, 'hi' => $i - 1],
                        'b' => (object)['tag' => 1, 'idx' => $i - 9],
                    ];
                }
            }
        }

        return function ($count) use ($sheet, $evalCell, $mod) {
            $slice = ($count === \count($sheet)) ? $sheet : \array_slice($sheet, 0, $count);
            $n = \count($slice);
            $memo = null;
            $acc = 0;
            for ($i = 0; $i < $n; $i++) {
                [$v, $memo] = $evalCell($slice, $i, $memo);
                $acc = $mod($acc * 7 + $v, 1000003);
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
