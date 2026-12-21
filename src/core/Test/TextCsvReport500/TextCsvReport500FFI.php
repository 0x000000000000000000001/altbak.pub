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
            return null;
        };
        $foldInOrder = null;
        $foldInOrder = function ($t, $acc) use (&$foldInOrder) {
            if ($t === null) {
                return $acc;
            }
            $acc = $foldInOrder($t->l, $acc);
            $st = $t->v;
            $acc = ($acc * 31 + $st->count * 7 + $st->totalCents + $st->maxCents) % 1000003;
            return $foldInOrder($t->r, $acc);
        };

        $parseCsvFields = function ($line) {
            $acc = [];
            $cur = '';
            $inQ = false;
            $n = \strlen($line);
            $i = 0;
            while ($i < $n) {
                $c = $line[$i];
                if ($c === '"') {
                    if ($inQ && $i + 1 < $n && $line[$i + 1] === '"') {
                        $cur .= '"';
                        $i += 2;
                    } else {
                        $inQ = !$inQ;
                        $i++;
                    }
                } elseif ($c === ',' && !$inQ) {
                    $acc[] = $cur;
                    $cur = '';
                    $i++;
                } else {
                    $cur .= $c;
                    $i++;
                }
            }
            $acc[] = $cur;
            return $acc;
        };

        $parseIntSimple = function ($s) {
            $n = \strlen($s);
            $acc = 0;
            for ($i = 0; $i < $n; $i++) {
                $d = \ord($s[$i]) - 48;
                if ($d >= 0 && $d <= 9) {
                    $acc = $acc * 10 + $d;
                } else {
                    break;
                }
            }
            return $acc;
        };

        $cats = ['books', 'food', 'tech', 'home', 'music', 'games', 'tools', 'sport'];
        $lines = [];
        for ($i = 0; $i < $size; $i++) {
            $cat = $cats[$i % 8];
            $qty = 1 + (($i * 3) % 9);
            $price = 100 + (($i * 47 + 19) % 900);
            $note = ($i % 5 === 0) ? ('"item, ' . $i . '"') : ('item_' . $i);
            $lines[] = $i . ',' . $cat . ',' . $qty . ',' . $price . ',' . $note;
        }
        $csv = \implode("\n", $lines);

        return function ($_count) use ($csv, $parseCsvFields, $parseIntSimple, $lookup, $ins, $foldInOrder) {
            $rows = \explode("\n", $csv);
            $agg = \array_reduce($rows, function ($m, $line) use ($parseCsvFields, $parseIntSimple, $lookup, $ins) {
                $cols = $parseCsvFields($line);
                $cat = $cols[1] ?? '';
                if ($cat === '') {
                    return $m;
                }
                $qty = $parseIntSimple($cols[2] ?? '0');
                $price = $parseIntSimple($cols[3] ?? '0');
                $amt = $qty * $price;
                $st = $lookup($m, $cat);
                if ($st === null) {
                    return $ins($m, $cat, (object)['count' => 1, 'totalCents' => $amt, 'maxCents' => $amt]);
                }
                return $ins($m, $cat, (object)[
                    'count' => $st->count + 1,
                    'totalCents' => $st->totalCents + $amt,
                    'maxCents' => $amt > $st->maxCents ? $amt : $st->maxCents,
                ]);
            }, null);
            return $foldInOrder($agg, 0);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
