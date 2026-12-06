<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $evalExpr = null;
        $evalExpr = function ($e) use (&$evalExpr) {
            if ($e->tag === 0) {
                return $e->v;
            }
            if ($e->tag === 1) {
                return $evalExpr($e->l) + $evalExpr($e->r);
            }
            if ($e->tag === 2) {
                return $evalExpr($e->l) - $evalExpr($e->r);
            }
            return $evalExpr($e->l) * $evalExpr($e->r);
        };
        $parseNat = function ($s, $i) {
            $len = \strlen($s);
            $j = $i;
            $v = 0;
            while ($j < $len) {
                $c = \ord($s[$j]) - 48;
                if ($c < 0 || $c > 9) {
                    break;
                }
                $v = $v * 10 + $c;
                $j++;
            }
            return $j > $i ? (object)['ok' => true, 'i' => $j, 'v' => $v] : (object)['ok' => false, 'i' => $i];
        };
        $parseExpr = null;
        $parseAtom = function ($s, $i) use (&$parseExpr, $parseNat) {
            $len = \strlen($s);
            if ($i < $len && $s[$i] === '(') {
                $r = $parseExpr($s, $i + 1);
                if ($r->ok && $r->i < $len && $s[$r->i] === ')') {
                    return (object)['ok' => true, 'i' => $r->i + 1, 'v' => $r->v];
                }
                return (object)['ok' => false, 'i' => $i];
            }
            $n = $parseNat($s, $i);
            return $n->ok ? (object)['ok' => true, 'i' => $n->i, 'v' => (object)['tag' => 0, 'v' => $n->v]] : (object)['ok' => false, 'i' => $i];
        };
        $parseTerm = function ($s, $i) use ($parseAtom) {
            $len = \strlen($s);
            $r = $parseAtom($s, $i);
            if (!$r->ok) {
                return $r;
            }
            while ($r->i < $len && $s[$r->i] === '*') {
                $rhs = $parseAtom($s, $r->i + 1);
                if (!$rhs->ok) {
                    break;
                }
                $r = (object)['ok' => true, 'i' => $rhs->i, 'v' => (object)['tag' => 3, 'l' => $r->v, 'r' => $rhs->v]];
            }
            return $r;
        };
        $parseExpr = function ($s, $i) use ($parseTerm) {
            $len = \strlen($s);
            $r = $parseTerm($s, $i);
            if (!$r->ok) {
                return $r;
            }
            while ($r->i < $len) {
                $ch = $s[$r->i];
                if ($ch !== '+' && $ch !== '-') {
                    break;
                }
                $rhs = $parseTerm($s, $r->i + 1);
                if (!$rhs->ok) {
                    break;
                }
                $r = (object)['ok' => true, 'i' => $rhs->i, 'v' => (object)['tag' => $ch === '+' ? 1 : 2, 'l' => $r->v, 'r' => $rhs->v]];
            }
            return $r;
        };

        $exprs = [];
        for ($i = 0; $i < $size; $i++) {
            $a = (($i * 7 + 3) % 40) + 1;
            $b = (($i * 11 + 5) % 30) + 1;
            $c = (($i * 13 + 2) % 15) + 1;
            $d = (($i * 5 + 1) % 12) + 1;
            $exprs[] = '(' . $a . '+' . $b . ')*' . $c . '-(' . $d . '*' . ($c + 1) . '+' . $a . ')+(' . $b . '+' . $d . ')*3';
        }
        return function ($count) use ($exprs, $parseExpr, $evalExpr) {
            $slice = $count === \count($exprs) ? $exprs : \array_slice($exprs, 0, $count);
            return \array_reduce($slice, function ($acc, $s) use ($parseExpr, $evalExpr) {
                $r = $parseExpr($s, 0);
                return $r->ok ? ((($acc + $evalExpr($r->v) + 1000003) % 1000003) + 1000003) % 1000003 : $acc - 1;
            }, 0);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
