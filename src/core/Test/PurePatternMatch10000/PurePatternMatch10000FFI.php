<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $mkOp = function ($i) {
            switch ($i % 6) {
                case 0:
                    return (object) ['tag' => 'Lit', 'a' => $i % 97];
                case 1:
                    return (object) ['tag' => 'Neg', 'a' => $i % 53];
                case 2:
                    return (object) ['tag' => 'Add', 'a' => $i % 41, 'b' => $i % 29];
                case 3:
                    return (object) ['tag' => 'Sub', 'a' => $i % 83, 'b' => $i % 19];
                case 4:
                    return (object) ['tag' => 'Mul', 'a' => $i % 17, 'b' => ($i % 13) + 1];
                default:
                    return (object) ['tag' => 'Select', 'a' => $i % 3, 'b' => $i % 61, 'c' => $i % 37];
            }
        };
        $evalOp = function ($op) {
            switch ($op->tag) {
                case 'Lit':
                    return $op->a;
                case 'Neg':
                    return -$op->a;
                case 'Add':
                    return $op->a + $op->b;
                case 'Sub':
                    return $op->a - $op->b;
                case 'Mul':
                    return $op->a * $op->b;
                default:
                    return $op->a === 0 ? $op->b : $op->c;
            }
        };
        $ops = [];
        for ($i = 0; $i < $size; $i++) {
            $ops[] = $mkOp($i);
        }
        return function ($count) use ($ops, $evalOp) {
            $slice = $count === \count($ops) ? $ops : \array_slice($ops, 0, $count);
            return \array_reduce($slice, function ($acc, $op) use ($evalOp) {
                return $acc + $evalOp($op);
            }, 0);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
