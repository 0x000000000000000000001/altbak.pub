<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($_size) {
    return function () {
        $stepA = null;
        $stepB = null;
        $stepC = null;
        $stepA = function ($n, $acc) use (&$stepB) {
            return $n === 0 ? $acc : $stepB($n - 1, ($acc + $n) % 1000003);
        };
        $stepB = function ($n, $acc) use (&$stepC) {
            return $n === 0 ? $acc : $stepC($n - 1, ($acc + $n * 2 + 1) % 1000003);
        };
        $stepC = function ($n, $acc) use (&$stepA) {
            return $n === 0 ? $acc : $stepA($n - 1, ($acc + ($n % 17) + 3) % 1000003);
        };
        $runRounds = null;
        $runRounds = function ($r, $depth, $total) use (&$runRounds, &$stepA) {
            return $r === 0 ? $total : $runRounds($r - 1, $depth, $total + $stepA($depth, $r));
        };
        return function ($count) use (&$runRounds) {
            return $runRounds(10, $count, 0);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
