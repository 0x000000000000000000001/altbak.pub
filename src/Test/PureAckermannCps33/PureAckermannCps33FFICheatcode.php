<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($_size) {
    return function () {
        return function ($count) {
            $stack = [$count];
            $sp = 1;
            $n = 3;
            while ($sp > 0) {
                $m = $stack[--$sp];
                if ($m === 0) {
                    $n++;
                } elseif ($n === 0) {
                    $stack[$sp++] = $m - 1;
                    $n = 1;
                } else {
                    $stack[$sp++] = $m - 1;
                    $stack[$sp++] = $m;
                    $n--;
                }
            }
            return $n;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
