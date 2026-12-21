<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $mkVal = function ($i) {
            switch ($i % 6) {
                case 0:
                    return (object)['tag' => 0];
                case 1:
                    return (object)['tag' => 1, 'b' => ($i % 2) === 0];
                case 2:
                    return (object)['tag' => 2, 'a' => $i * 7];
                case 3:
                    return (object)['tag' => 3, 's' => 'str_' . ($i % 31)];
                case 4:
                    return (object)['tag' => 4, 'a' => $i, 's' => 'p_' . ($i % 19)];
                default:
                    return (object)['tag' => 5, 'a' => $i, 's' => 'n_' . ($i % 23), 'c' => $i * 3];
            }
        };
        $cmpVal = function ($x, $y) {
            if ($x->tag !== $y->tag) {
                return $x->tag < $y->tag ? -1 : 1;
            }
            switch ($x->tag) {
                case 0:
                    return 0;
                case 1:
                    return $x->b === $y->b ? 0 : ($x->b ? 1 : -1);
                case 2:
                    return $x->a <=> $y->a;
                case 3:
                    return \strcmp($x->s, $y->s);
                case 4:
                    return $x->a !== $y->a ? ($x->a <=> $y->a) : \strcmp($x->s, $y->s);
                default:
                    if ($x->a !== $y->a) {
                        return $x->a <=> $y->a;
                    }
                    $sc = \strcmp($x->s, $y->s);
                    if ($sc !== 0) {
                        return $sc;
                    }
                    return $x->c <=> $y->c;
            }
        };
        $showVal = function ($x) {
            switch ($x->tag) {
                case 0:
                    return 'GNull';
                case 1:
                    return '(GBool ' . ($x->b ? 'true' : 'false') . ')';
                case 2:
                    return '(GInt ' . $x->a . ')';
                case 3:
                    return '(GStr "' . $x->s . '")';
                case 4:
                    return '(GPair ' . $x->a . ' "' . $x->s . '")';
                default:
                    return '(GNode ' . $x->a . ' "' . $x->s . '" ' . $x->c . ')';
            }
        };
        $xs = [];
        for ($i = 0; $i < $size; $i++) {
            $xs[] = $mkVal($i);
        }
        return function ($count) use ($xs, $cmpVal, $showVal) {
            $acc = 0;
            for ($i = 0; $i + 1 < $count; $i++) {
                $a = $xs[$i];
                $b = $xs[$i + 1];
                $c = $cmpVal($a, $b);
                $eqBit = $c === 0 ? 1 : 0;
                $cmpBit = $c < 0 ? 2 : ($c === 0 ? 3 : 5);
                $showLen = ($i % 4) === 0 ? \strlen($showVal($a)) : 0;
                $acc = ($acc + $eqBit + $cmpBit + $showLen) % 1000003;
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
