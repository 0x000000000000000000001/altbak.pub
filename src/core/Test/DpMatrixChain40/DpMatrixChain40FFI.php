<?php
// FP-style native PHP implementation (persistent AVL DP table); preparation is outside the timed action.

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
            return 0;
        };

        $maxN = $size > 0 ? (int)$size : 0;
        $dims = \array_map(
            function ($i) {
                return 5 + (($i * 17 + 11) % 43);
            },
            \range(0, $maxN)
        );

        return function ($count) use ($dims, $maxN, $ins, $lookup) {
            $n = $count < 0 ? 0 : ($count > $maxN ? $maxN : (int)$count);
            if ($n <= 1) {
                return 0;
            }
            $dp = \array_reduce(
                \range(2, $n),
                function ($dpLen, $chainLen) use ($n, $dims, $ins, $lookup) {
                    $maxI = $n - $chainLen;
                    return \array_reduce(
                        \range(0, $maxI),
                        function ($dpI, $i) use ($chainLen, $n, $dims, $ins, $lookup) {
                            $j = $i + $chainLen - 1;
                            $di = $dims[$i];
                            $dj1 = $dims[$j + 1];
                            $best = \array_reduce(
                                \range($i, $j - 1),
                                function ($acc, $k) use ($i, $j, $n, $di, $dj1, $dims, $dpI, $lookup) {
                                    $leftCost = $i === $k ? 0 : $lookup($dpI, $i * $n + $k);
                                    $rightCost = ($k + 1) === $j ? 0 : $lookup($dpI, ($k + 1) * $n + $j);
                                    $cost = $leftCost + $rightCost + $di * $dims[$k + 1] * $dj1;
                                    return $cost < $acc ? $cost : $acc;
                                },
                                1000000000
                            );
                            return $ins($dpI, $i * $n + $j, $best);
                        },
                        $dpLen
                    );
                },
                null
            );
            $res = $lookup($dp, $n - 1);
            $mod = (($res % 1000003) + 1000003) % 1000003;
            return (($mod << 32) >> 32);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
