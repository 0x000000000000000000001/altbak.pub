<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $ops = [];
        for ($i = 0; $i < $size; $i++) {
            $ops[] = ($i * 37 + 13) % 997;
        }
        return function ($count) use ($ops) {
            $r0 = 42;
            $r1 = 43;
            $acc = 0;
            for ($i = 0; $i < $count; $i++) {
                $op = $ops[$i];
                $kind = $op % 5;
                if ($kind === 0) {
                    $nr0 = ($r0 + $op * 3 + 7) % 1000003;
                    $acc = ($acc + $r0) % 1000003;
                    $r0 = $nr0;
                } elseif ($kind === 1) {
                    $nr1 = ($r1 + $r0 + 11) % 1000003;
                    $acc = ($acc + $r1) % 1000003;
                    $r1 = $nr1;
                } elseif ($kind === 2) {
                    $r0 = ($r0 * 3 + $r1 + 1) % 1000003;
                } elseif ($kind === 3) {
                    $acc = ($acc + ($op % 15 === 3 ? 17 : $op)) % 1000003;
                } else {
                    $t = $r0;
                    $acc = ($acc + $r0 + $r1) % 1000003;
                    $r0 = $r1;
                    $r1 = $t;
                }
            }
            return ($acc + $r0 * 7 + $r1 * 13) % 1000003;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
