<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $exprs = [];
        for ($i = 0; $i < $size; $i++) {
            $a = (($i * 7 + 3) % 40) + 1;
            $b = (($i * 11 + 5) % 30) + 1;
            $c = (($i * 13 + 2) % 15) + 1;
            $d = (($i * 5 + 1) % 12) + 1;
            $exprs[$i] = '(' . $a . '+' . $b . ')*' . $c . '-(' . $d . '*' . ($c + 1) . '+' . $a . ')+(' . $b . '+' . $d . ')*3';
        }
        return function ($count) use ($exprs) {
            $s = '';
            $len = 0;
            $pos = 0;
            $expr = null;
            $atom = function () use (&$s, &$len, &$pos, &$expr) {
                if ($s[$pos] === '(') {
                    $pos++;
                    $v = $expr();
                    $pos++;
                    return $v;
                }
                $v = 0;
                while ($pos < $len) {
                    $d = \ord($s[$pos]) - 48;
                    if ($d < 0 || $d > 9) {
                        break;
                    }
                    $v = $v * 10 + $d;
                    $pos++;
                }
                return $v;
            };
            $term = function () use (&$s, &$len, &$pos, $atom) {
                $v = $atom();
                while ($pos < $len && $s[$pos] === '*') {
                    $pos++;
                    $v *= $atom();
                }
                return $v;
            };
            $expr = function () use (&$s, &$len, &$pos, $term) {
                $v = $term();
                while ($pos < $len) {
                    $ch = $s[$pos];
                    if ($ch === '+') {
                        $pos++;
                        $v += $term();
                    } elseif ($ch === '-') {
                        $pos++;
                        $v -= $term();
                    } else {
                        break;
                    }
                }
                return $v;
            };
            $acc = 0;
            for ($i = 0; $i < $count; $i++) {
                $s = $exprs[$i];
                $len = \strlen($s);
                $pos = 0;
                $acc = ((($acc + $expr() + 1000003) % 1000003) + 1000003) % 1000003;
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
