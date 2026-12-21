<?php
// FP-style native PHP implementation (persistent AVL map/set and two-list queue); preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $alphabet = ['a', 'b', 'c', 'd'];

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
        $mapIns = null;
        $mapIns = function ($t, $k, $v) use (&$mapIns, $mkMap, $bal) {
            if ($t === null) {
                return $mkMap($k, $v, null, null);
            }
            $cmp = \strcmp($k, $t->k);
            if ($cmp < 0) {
                return $bal($t->k, $t->v, $mapIns($t->l, $k, $v), $t->r);
            }
            if ($cmp > 0) {
                return $bal($t->k, $t->v, $t->l, $mapIns($t->r, $k, $v));
            }
            return $mkMap($k, $v, $t->l, $t->r);
        };
        $mapMember = function ($t, $k) {
            $c = $t;
            while ($c !== null) {
                $cmp = \strcmp($k, $c->k);
                if ($cmp < 0) {
                    $c = $c->l;
                } elseif ($cmp > 0) {
                    $c = $c->r;
                } else {
                    return true;
                }
            }
            return false;
        };
        $mapFoldl = null;
        $mapFoldl = function ($t, $acc, $f) use (&$mapFoldl) {
            if ($t === null) {
                return $acc;
            }
            $acc1 = $mapFoldl($t->l, $acc, $f);
            $acc2 = $f($acc1, $t->v);
            return $mapFoldl($t->r, $acc2, $f);
        };

        $neighbors = function ($dict, $word) use ($alphabet, $mapMember) {
            $out = [];
            for ($pos = 0; $pos < 4; $pos++) {
                $orig = $word[$pos];
                $pre = \substr($word, 0, $pos);
                $suf = \substr($word, $pos + 1);
                foreach ($alphabet as $ch) {
                    if ($ch === $orig) {
                        continue;
                    }
                    $cand = $pre . $ch . $suf;
                    if ($mapMember($dict, $cand)) {
                        $out[] = $cand;
                    }
                }
            }
            return $out;
        };

        $n0 = $size > 0 ? (int)$size : 0;
        $vocab = [];
        for ($i = 0; $i < $n0; $i++) {
            if ((($i * 7 + 3) % 10) < 7 || $i === 0 || $i === $n0 - 1) {
                $vocab[] = $alphabet[($i >> 6) & 3]
                    . $alphabet[($i >> 4) & 3]
                    . $alphabet[($i >> 2) & 3]
                    . $alphabet[$i & 3];
            }
        }

        return function ($count) use ($vocab, $mapIns, $mapMember, $mapFoldl, $neighbors) {
            $nw = \count($vocab);
            if ($count > 0 && $count < $nw) {
                $nw = (int)$count;
            } elseif ($count <= 0) {
                return 0;
            }
            $slice = $nw === \count($vocab) ? $vocab : \array_slice($vocab, 0, $nw);
            $dict = \array_reduce(
                $slice,
                function ($m, $w) use ($mapIns) {
                    return $mapIns($m, $w, 1);
                },
                null
            );

            $front = (object)['h' => ['aaaa', 0], 't' => null];
            $back = null;
            $dists = $mapIns(null, 'aaaa', 0);

            for (;;) {
                if ($front === null) {
                    if ($back === null) {
                        break;
                    }
                    while ($back !== null) {
                        $front = (object)['h' => $back->h, 't' => $front];
                        $back = $back->t;
                    }
                }
                [$w, $d] = $front->h;
                $front = $front->t;
                $nextD = $d + 1;
                [$dists, $back] = \array_reduce(
                    $neighbors($dict, $w),
                    function ($st, $nb) use ($nextD, $mapMember, $mapIns) {
                        [$dm, $bk] = $st;
                        if ($mapMember($dm, $nb)) {
                            return $st;
                        }
                        return [
                            $mapIns($dm, $nb, $nextD),
                            (object)['h' => [$nb, $nextD], 't' => $bk],
                        ];
                    },
                    [$dists, $back]
                );
            }

            $res = $mapFoldl($dists, 0, function ($acc, $d) {
                return ($acc * 31 + $d + 1) % 1000003;
            });
            return (($res << 32) >> 32);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
